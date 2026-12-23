package play

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/undotest"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The sources of the random player: each one reads what the app offers now and gives the picks
// of one kind. A pick draws everything it needs when it is made, so that doing it again is the
// same request with a new idempotency key.

// undoPick is one thing the player may do.
type undoPick struct {
	source, name string
	do           func() error
}

// undoSource is a source and how often it is drawn: its weight against those of the others.
type undoSource struct {
	weight int
	picks  func(*undoPlayer) []undoPick
}

// undoWaiting are the sources of what waits for an answer, which holds the rest of the fight.
func undoWaiting() []undoSource {
	return []undoSource{
		{6, (*undoPlayer).damagePicks},
		{6, (*undoPlayer).windowPicks},
		{4, (*undoPlayer).offerPicks},
		{6, (*undoPlayer).saveAndRevealPicks},
		{3, (*undoPlayer).contestAnswerPicks},
	}
}

// undoSources are all the sources. What a turn is made of weighs more than the master's corrections: a fight is played,
// not only corrected.
func undoSources() []undoSource {
	return append(undoWaiting(), []undoSource{
		{5, (*undoPlayer).attackPicks},
		{5, (*undoPlayer).spellPicks},
		{4, (*undoPlayer).actionPicks},
		{3, (*undoPlayer).movePicks},
		{5, (*undoPlayer).readiedPicks},
		{2, (*undoPlayer).endTurnPicks},
		{2, (*undoPlayer).contestPicks},
		{6, (*undoPlayer).mountPicks},
		{6, (*undoPlayer).shapePicks},
		{5, (*undoPlayer).creaturePicks},
		{1, (*undoPlayer).hitPointPicks},
		{1, (*undoPlayer).conditionPicks},
		{1, (*undoPlayer).masterPicks},
		{4, (*undoPlayer).legendaryPicks},
		{1, (*undoPlayer).favorPicks},
		{1, (*undoPlayer).lastingPicks},
		{1, (*undoPlayer).hidePicks},
		{1, (*undoPlayer).bodyPicks},
		{1, (*undoPlayer).gearPicks},
	}...)
}

// drawSource takes a source drawn by weight out of the list.
func (p *undoPlayer) drawSource(from []undoSource) (undoSource, []undoSource) {
	total := 0
	for _, s := range from {
		total += s.weight
	}
	n, at := p.rng.IntN(total), 0
	for n >= from[at].weight {
		n -= from[at].weight
		at++
	}
	return from[at], slices.Delete(slices.Clone(from), at, at+1)
}

// undoCall sends one request and keeps only the error.
func undoCall[Req, Res any](p *undoPlayer, fn func(context.Context, *connect.Request[Req]) (*connect.Response[Res], error), req *Req) error {
	_, err := fn(p.t.Context(), connect.NewRequest(req))
	return err
}

// combatants are those of the fight, by label.
func (p *undoPlayer) combatants() []*playv1.Combatant {
	out := slices.Clone(p.e.GetCombatants())
	slices.SortFunc(out, func(a, b *playv1.Combatant) int { return strings.Compare(a.GetLabel(), b.GetLabel()) })
	return out
}

func (p *undoPlayer) labels() []string {
	var out []string
	for _, c := range p.combatants() {
		out = append(out, c.GetLabel())
	}
	return out
}

func (p *undoPlayer) byID(id string) *playv1.Combatant {
	for _, c := range p.e.GetCombatants() {
		if c.GetId() == id {
			return c
		}
	}
	return nil
}

// label is the label of the combatant, empty for any other ID.
func (p *undoPlayer) label(id string) string { return p.byID(id).GetLabel() }

// userOf is who plays the combatant: its player, else the master.
func (p *undoPlayer) userOf(c *playv1.Combatant) *user {
	if u := p.owners[c.GetCharacterId()]; u != nil {
		return u
	}
	if u := p.owners[c.GetOwnerCharacterId()]; u != nil {
		return u
	}
	return p.a.master
}

// turnActors are the combatants whose turn it is, by label.
func (p *undoPlayer) turnActors() []*playv1.Combatant {
	var out []*playv1.Combatant
	for _, c := range p.combatants() {
		if c.GetId() == p.e.GetCurrentCombatantId() || slices.Contains(p.e.GetTurnGroupIds(), c.GetId()) {
			out = append(out, c)
		}
	}
	return out
}

// optionsOf is the turn options of the combatant as who plays it reads them; nil when the app
// refuses them.
func (p *undoPlayer) optionsOf(c *playv1.Combatant) *playv1.GetTurnOptionsResponse {
	if o, ok := p.opts[c.GetId()]; ok {
		return o
	}
	res, err := p.userOf(c).combat.GetTurnOptions(p.t.Context(), connect.NewRequest(&playv1.GetTurnOptionsRequest{
		CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(),
	}))
	var out *playv1.GetTurnOptionsResponse
	if p.read("GetTurnOptions", err) {
		out = res.Msg
	}
	p.opts[c.GetId()] = out
	return out
}

// read says a read worked. A refusal only leaves the source without picks; an internal error fails the test.
func (p *undoPlayer) read(call string, err error) bool {
	if code := connect.CodeOf(err); err != nil && (code == connect.CodeInternal || code == connect.CodeUnknown) {
		p.t.Errorf("%s seed %d step %d: %s: %v", p.fight, p.seed, p.step, call, err)
	}
	return err == nil
}

// inOrder sorts a list the app gives by when its items were made, the same instant for those of one action, by what the
// items say: the IDs of the combatants read as their labels and the others are left out.
func inOrder[T any](p *undoPlayer, list []T) []T {
	key := func(v T) string {
		raw, err := json.Marshal(v)
		if err != nil {
			p.t.Fatalf("write an item of a list: %v", err)
		}
		return undotest.UUIDText.ReplaceAllStringFunc(string(raw), p.label)
	}
	out := slices.Clone(list)
	slices.SortStableFunc(out, func(a, b T) int { return strings.Compare(key(a), key(b)) })
	return out
}

func (p *undoPlayer) chance(x float64) bool { return p.rng.Float64() < x }

// sample draws up to n different items of list, in a random order.
func sample[T any](p *undoPlayer, list []T, n int) []T {
	out := slices.Clone(list)
	p.rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out[:max(0, min(n, len(out)))]
}

func one[T any](p *undoPlayer, list []T) (out T) {
	if len(list) > 0 {
		out = list[p.rng.IntN(len(list))]
	}
	return out
}

// reachableTargets are the targets of list in reach, by label.
func reachableTargets(list []*playv1.TargetInReach) []*playv1.TargetInReach {
	var out []*playv1.TargetInReach
	for _, t := range list {
		if !t.GetTooFar() && !t.GetUntargetable() {
			out = append(out, t)
		}
	}
	slices.SortFunc(out, func(a, b *playv1.TargetInReach) int { return strings.Compare(a.GetLabel(), b.GetLabel()) })
	return out
}

func (p *undoPlayer) pick(source, name string, do func() error) undoPick {
	return undoPick{source: source, name: name, do: do}
}

// Attacks.

func (p *undoPlayer) attackPicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		o := p.optionsOf(c)
		for _, att := range o.GetOptions().GetAttacks() {
			if !att.GetEnabled() {
				continue
			}
			for _, tg := range p.mostlyFoes(c, reachableTargets(attackTargetsOf(o, att.GetAttack().GetKey()))) {
				out = append(out, p.attackPick(c, att, tg, o.GetExtraAction().GetAvailable()))
			}
		}
	}
	return out
}

// mostlyFoes is list without the allies of c, nine times in ten and when a foe is in it.
func (p *undoPlayer) mostlyFoes(c *playv1.Combatant, list []*playv1.TargetInReach) []*playv1.TargetInReach {
	foes := slices.DeleteFunc(slices.Clone(list), func(t *playv1.TargetInReach) bool { return isFoe(p.byID(t.GetCombatantId())) == isFoe(c) })
	if len(foes) == 0 || p.chance(0.1) {
		return list
	}
	return foes
}

// spendsFavor says the roll of c spends its Inspiration: half of the times it holds one.
func (p *undoPlayer) spendsFavor(c *playv1.Combatant) bool {
	return p.holders[c.GetCharacterId()] && p.chance(0.5)
}

func attackTargetsOf(o *playv1.GetTurnOptionsResponse, key string) []*playv1.TargetInReach {
	for _, a := range o.GetAttackTargets() {
		if a.GetAttackKey() == key {
			return a.GetTargets()
		}
	}
	return nil
}

func (p *undoPlayer) attackPick(c *playv1.Combatant, att *rulesv1.AttackOption, tg *playv1.TargetInReach, extra bool) undoPick {
	key := att.GetAttack().GetKey()
	req := &playv1.RollAttackRequest{
		CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), AttackerId: c.GetId(), AttackKey: key, TargetId: tg.GetCombatantId(),
		Roll: &playv1.RollAttackRequest_RollInApp{RollInApp: true}, UseExtraAction: extra && p.chance(0.3),
	}
	name := fmt.Sprintf("RollAttack %s %s > %s", c.GetLabel(), key, tg.GetLabel())
	var powers []string
	for _, pw := range att.GetPowerAttacks() {
		if !pw.GetDisabled() {
			powers = append(powers, pw.GetKey())
		}
	}
	if len(powers) > 0 && p.chance(0.3) {
		req.PowerAttackKey = one(p, powers)
		name += " power " + req.PowerAttackKey
	}
	if req.UseExtraAction {
		name += " extra action"
	}
	if p.spendsFavor(c) {
		req.SpendFavor = true
		name += " favor"
	}
	return p.attackCall("attack", name, p.userOf(c), req)
}

func (p *undoPlayer) attackCall(source, name string, u *user, req *playv1.RollAttackRequest) undoPick {
	return p.pick(source, name, func() error {
		r := proto.Clone(req).(*playv1.RollAttackRequest)
		r.IdempotencyKey = newKey()
		return undoCall(p, u.combat.RollAttack, r)
	})
}

// Spells.

func (p *undoPlayer) spellPicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		o := p.optionsOf(c)
		for _, sp := range o.GetOptions().GetSpells() {
			if sp.GetEnabled() {
				out = append(out, p.spellPick(c, o, sp))
			}
		}
	}
	return out
}

// oneAttackRoll says the casting makes a single attack roll, the only one an Inspiration can be spent on.
func (p *undoPlayer) oneAttackRoll(req *playv1.CastSpellRequest) bool {
	rays := slices.Contains([]string{"spell:scorching-ray", "spell:eldritch-blast"}, req.GetSpellKey())
	details, ok := p.a.h.content.SpellDetails(req.GetSpellKey())
	return ok && details.AttackType != "" && !rays && len(req.GetTargets()) == 1
}

func undoSpellTargets(o *playv1.GetTurnOptionsResponse, key string) *playv1.SpellTargets {
	for _, s := range o.GetSpellTargets() {
		if s.GetSpellKey() == key {
			return s
		}
	}
	return nil
}

func (p *undoPlayer) spellPick(c *playv1.Combatant, o *playv1.GetTurnOptionsResponse, sp *rulesv1.SpellOption) undoPick {
	key := sp.GetSpell().GetKey()
	req := &playv1.CastSpellRequest{
		CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CasterId: c.GetId(), SpellKey: key,
		Roll: &playv1.CastSpellRequest_RollInApp{RollInApp: true}, MaterialConfirmed: true,
	}
	level := p.spellSlot(req, sp)
	tg := undoSpellTargets(o, key)
	p.spellAim(req, tg, int(level-sp.GetSpell().GetLevel()), level)
	p.spellChoices(req, c, sp, tg)
	p.spellSummon(req, level)
	name := fmt.Sprintf("CastSpell %s %s %s", c.GetLabel(), key, p.describeCast(req))
	if p.oneAttackRoll(req) && p.spendsFavor(c) {
		req.SpendFavor = true
		name += " favor"
	}
	u := p.userOf(c)
	return p.pick("spell", name, func() error {
		r := proto.Clone(req).(*playv1.CastSpellRequest)
		r.IdempotencyKey = newKey()
		return undoCall(p, u.combat.CastSpell, r)
	})
}

// spellSlot puts a free slot in the request and returns the level of the casting.
func (p *undoPlayer) spellSlot(req *playv1.CastSpellRequest, sp *rulesv1.SpellOption) int32 {
	var free []*rulesv1.SlotChoice
	for _, s := range sp.GetSlots() {
		if s.GetFree() > 0 {
			free = append(free, s)
		}
	}
	if g := sp.GetGrant(); g != nil && (len(free) == 0 || p.chance(0.5)) {
		req.GrantedBy = g.GetSourceKey()
		return max(g.GetCastLevel(), sp.GetSpell().GetLevel())
	}
	if len(free) == 0 {
		return sp.GetSpell().GetLevel()
	}
	s := one(p, free)
	req.Slot = &playv1.SpellSlot{Level: s.GetLevel(), Pact: s.GetPact(), Resource: s.GetResource()}
	return s.GetLevel()
}

// spellAim fills the targets, the area, the destination and the wall of a casting.
func (p *undoPlayer) spellAim(req *playv1.CastSpellRequest, tg *playv1.SpellTargets, above int, level int32) {
	switch tg.GetPlacement() {
	case playv1.AreaPlacement_AREA_PLACEMENT_POINT:
		if t := one(p, p.standing()); t != nil {
			req.Area = &playv1.CastSpellRequest_Origin{Origin: &playv1.SpellOrigin{Col: t.GetCol(), Row: t.GetRow()}}
		}
	case playv1.AreaPlacement_AREA_PLACEMENT_DIRECTION:
		req.Area = &playv1.CastSpellRequest_Direction{Direction: p.direction()}
	case playv1.AreaPlacement_AREA_PLACEMENT_CASTER:
	default:
		p.spellTargets(req, tg, above, level)
	}
	if tg.GetTeleportRangeFt() > 0 {
		col, row := p.square()
		req.Destination = &playv1.SpellOrigin{Col: col, Row: row}
	}
	if strings.Contains(req.GetSpellKey(), "wall-of") {
		req.Wall = &playv1.SpellWall{Ring: p.chance(0.3), Direction: p.direction(), LengthFt: toInt32(10 * (1 + p.rng.IntN(3)))}
	}
}

// standing are the combatants on the map that are not defeated, by label.
func (p *undoPlayer) standing() []*playv1.Combatant {
	var out []*playv1.Combatant
	for _, c := range p.combatants() {
		if !c.GetDefeated() {
			out = append(out, c)
		}
	}
	return out
}

func (p *undoPlayer) square() (int32, int32) {
	cols, rows := max(int(p.e.GetGridColumns()), 8), max(int(p.e.GetGridRows()), 8)
	return toInt32(p.rng.IntN(cols)), toInt32(p.rng.IntN(rows))
}

func (p *undoPlayer) direction() *playv1.SpellDirection {
	dirs := [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}}
	d := one(p, dirs)
	return &playv1.SpellDirection{Dx: d[0], Dy: d[1]}
}

func (p *undoPlayer) spellTargets(req *playv1.CastSpellRequest, tg *playv1.SpellTargets, above int, level int32) {
	list := reachableTargets(tg.GetTargets())
	if len(list) == 0 {
		return
	}
	darts := int32(0)
	for _, d := range tg.GetDarts() {
		if d.GetSlotLevel() == level {
			darts = d.GetDarts()
		}
	}
	if darts > 0 {
		p.spreadDarts(req, list, int(darts))
		return
	}
	most := max(1, int(tg.GetMaxTargets())+above*int(tg.GetTargetsPerLevel()))
	if tg.GetExtraTargetPerLevel() {
		most += above
	}
	for _, t := range sample(p, list, 1+p.rng.IntN(most)) {
		req.Targets = append(req.Targets, &playv1.SpellTarget{CombatantId: t.GetCombatantId()})
	}
}

// spreadDarts gives the darts one by one to targets drawn with repetition.
func (p *undoPlayer) spreadDarts(req *playv1.CastSpellRequest, list []*playv1.TargetInReach, darts int) {
	counts := make([]int32, len(list))
	for range darts {
		counts[p.rng.IntN(len(list))]++
	}
	for i, n := range counts {
		if n > 0 {
			req.Targets = append(req.Targets, &playv1.SpellTarget{CombatantId: list[i].GetCombatantId(), Darts: n})
		}
	}
}

// spellChoices fills the damage type, the ability, the table's options and the metamagic.
func (p *undoPlayer) spellChoices(req *playv1.CastSpellRequest, c *playv1.Combatant, sp *rulesv1.SpellOption, tg *playv1.SpellTargets) {
	key := req.GetSpellKey()
	if strings.Contains(key, "chromatic-orb") || strings.Contains(key, "dragons-breath") || strings.Contains(key, "protection-from-energy") {
		req.DamageTypeKey = one(p, []string{"damage-type:acid", "damage-type:cold", "damage-type:fire", "damage-type:lightning"})
	}
	if strings.Contains(key, "enhance-ability") || strings.Contains(key, "hex") {
		req.AbilityKey = one(p, []string{"ability:str", "ability:dex", "ability:wis"})
	}
	for _, o := range sp.GetTableOptions() {
		if o.GetAllowed() && p.chance(0.3) {
			req.SpellOptions = append(req.SpellOptions, &playv1.SpellOptionChoice{Key: o.GetKey(), DamageTypeKey: one(p, o.GetDamageTypeKeys())})
		}
	}
	if req.GetSpellKey() != "" && sp.GetAlsoSteed() {
		req.AlsoSteed = p.chance(0.5)
	}
	p.spellMetamagic(req, c, sp, tg)
}

func (p *undoPlayer) spellMetamagic(req *playv1.CastSpellRequest, c *playv1.Combatant, sp *rulesv1.SpellOption, tg *playv1.SpellTargets) {
	var allowed []*rulesv1.MetamagicOption
	for _, m := range sp.GetMetamagicOptions() {
		if m.GetAllowed() {
			allowed = append(allowed, m)
		}
	}
	if len(allowed) == 0 || !p.chance(0.35) {
		return
	}
	choice := &playv1.MetamagicChoice{Key: one(p, allowed).GetKey()}
	var others []string
	for _, t := range reachableTargets(tg.GetTargets()) {
		if t.GetCombatantId() != c.GetId() {
			others = append(others, t.GetCombatantId())
		}
	}
	switch {
	case strings.Contains(choice.GetKey(), "twinned"):
		choice.TargetIds = sample(p, others, 1)
	case strings.Contains(choice.GetKey(), "careful"):
		choice.CarefulIds = sample(p, others, 2)
	case strings.Contains(choice.GetKey(), "heightened"):
		choice.HeightenedId = one(p, others)
	}
	req.Metamagic = []*playv1.MetamagicChoice{choice}
}

// spellSummon picks what a summoning spell brings.
func (p *undoPlayer) spellSummon(req *playv1.CastSpellRequest, level int32) {
	choices, err := p.a.h.content.SummonOptions(req.GetSpellKey(), int(level), rules.Build{})
	if err != nil || len(choices.Options) == 0 {
		return
	}
	i := p.rng.IntN(len(choices.Options))
	o := choices.Options[i]
	forms := []string{"monster:wolf"}
	if len(o.Forms) > 0 {
		forms = nil
		for _, f := range o.Forms {
			forms = append(forms, f.Key)
		}
	}
	summon := &playv1.SummonChoice{Option: toInt32(i)}
	for range o.Count {
		summon.CreatureKeys = append(summon.CreatureKeys, one(p, forms))
	}
	summon.CreatureType = one(p, o.TypeChoices)
	req.Summon = summon
}

// describeCast is the casting without its IDs.
func (p *undoPlayer) describeCast(req *playv1.CastSpellRequest) string {
	var parts []string
	if s := req.GetSlot(); s != nil {
		parts = append(parts, fmt.Sprintf("slot %d pact %v %s", s.GetLevel(), s.GetPact(), s.GetResource()))
	}
	for _, t := range req.GetTargets() {
		parts = append(parts, fmt.Sprintf("> %s x%d", p.label(t.GetCombatantId()), t.GetDarts()))
	}
	if o := req.GetOrigin(); o != nil {
		parts = append(parts, fmt.Sprintf("at %d,%d", o.GetCol(), o.GetRow()))
	}
	if d := req.GetDirection(); d != nil {
		parts = append(parts, fmt.Sprintf("towards %d,%d", d.GetDx(), d.GetDy()))
	}
	if d := req.GetDestination(); d != nil {
		parts = append(parts, fmt.Sprintf("to %d,%d", d.GetCol(), d.GetRow()))
	}
	for _, m := range req.GetMetamagic() {
		parts = append(parts, m.GetKey())
	}
	for _, o := range req.GetSpellOptions() {
		parts = append(parts, o.GetKey())
	}
	parts = append(parts, req.GetDamageTypeKey(), req.GetAbilityKey(), strings.Join(req.GetSummon().GetCreatureKeys(), "+"), req.GetGrantedBy())
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " ")
}

// Standard and feature actions.

func (p *undoPlayer) actionPicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		o := p.optionsOf(c)
		all := slices.Concat(o.GetOptions().GetStandardActions(), o.GetOptions().GetFeatureActions())
		for _, a := range all {
			if a.GetEnabled() {
				out = append(out, p.actionPicksOf(c, o, a)...)
			}
		}
	}
	return out
}

func (p *undoPlayer) actionPicksOf(c *playv1.Combatant, o *playv1.GetTurnOptionsResponse, a *rulesv1.ActionOption) []undoPick {
	key := a.GetAction().GetKey()
	switch {
	case a.GetViaReadyAction():
		return p.readyPicks(c, o, key)
	case a.GetViaUseFeature():
		return []undoPick{p.featurePick(c, o, a)}
	case strings.Contains(key, "lay-on-hands"):
		return []undoPick{p.layOnHandsPick(c, o, key)}
	case strings.Contains(key, "bardic-inspiration"):
		return []undoPick{p.inspirationPick(c, o, key)}
	case strings.Contains(key, "flexible-casting"):
		return p.slotPicks(c, key)
	case slices.Contains([]string{actionHide, "standard:attack", "standard:cast-a-spell", "standard:help"}, key), strings.Contains(key, "wild-shape"):
		return nil // each has a source of its own
	}
	return []undoPick{p.takeActionPick(c, a)}
}

// alliesOf are the combatants on the side of c, itself included.
func (p *undoPlayer) alliesOf(c *playv1.Combatant) []*playv1.Combatant {
	var out []*playv1.Combatant
	for _, o := range p.combatants() {
		if isFoe(o) == isFoe(c) {
			out = append(out, o)
		}
	}
	return out
}

func (p *undoPlayer) takeActionPick(c *playv1.Combatant, a *rulesv1.ActionOption) undoPick {
	act := a.GetAction()
	req := &playv1.TakeActionRequest{
		CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(), ActionKey: act.GetKey(),
		Roll: &playv1.TakeActionRequest_RollInApp{RollInApp: true}, Frenzy: a.GetOffersFrenzy() && p.chance(0.5), EndState: act.GetStateActive(),
	}
	name := fmt.Sprintf("TakeAction %s %s", c.GetLabel(), act.GetKey())
	if act.GetCostMax() > 1 {
		req.Spend = toInt32(1 + p.rng.IntN(int(act.GetCostMax())))
		name += fmt.Sprintf(" spend %d", req.Spend)
	}
	allies := p.alliesOf(c)
	if act.GetHealPerPoint() != nil || act.GetTempHpPerPoint() > 0 {
		t := one(p, allies)
		req.HealTargetCombatantId = t.GetId()
		name += " heal " + t.GetLabel()
	}
	if strings.Contains(act.GetKey(), "preserve-life") {
		for _, t := range sample(p, allies, p.rng.IntN(3)) {
			hp := toInt32(1 + p.rng.IntN(8))
			req.PreserveLife = append(req.PreserveLife, &playv1.PreserveLifeHeal{CombatantId: t.GetId(), HitPoints: hp})
			name += fmt.Sprintf(" preserve %s %d", t.GetLabel(), hp)
		}
	}
	if o := p.opts[c.GetId()]; o.GetExtraAction().GetAvailable() && p.chance(0.3) {
		req.UseExtraAction = true
		name += " extra action"
	}
	if req.Frenzy {
		name += " frenzy"
	}
	u := p.userOf(c)
	return p.pick("action", name, func() error {
		r := proto.Clone(req).(*playv1.TakeActionRequest)
		r.IdempotencyKey = newKey()
		return undoCall(p, u.combat.TakeAction, r)
	})
}

// resourceTargets are the targets the app lists for an action, those it gives no reason to
// refuse; else the allies.
func (p *undoPlayer) resourceTargets(c *playv1.Combatant, lists []*playv1.ResourceTargets, key string) []string {
	var out []string
	for _, l := range lists {
		if l.GetActionKey() != key {
			continue
		}
		for _, t := range l.GetTargets() {
			if t.GetDisabledReasonPt() == "" {
				out = append(out, t.GetTarget().GetCombatantId())
			}
		}
	}
	if len(out) == 0 {
		for _, a := range p.alliesOf(c) {
			out = append(out, a.GetId())
		}
	}
	slices.SortFunc(out, func(a, b string) int { return strings.Compare(p.label(a), p.label(b)) })
	return out
}

func (p *undoPlayer) featurePick(c *playv1.Combatant, o *playv1.GetTurnOptionsResponse, a *rulesv1.ActionOption) undoPick {
	key := a.GetAction().GetKey()
	req := &playv1.UseFeatureRequest{CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(), ActionKey: key}
	name := fmt.Sprintf("UseFeature %s %s", c.GetLabel(), key)
	if a.GetTargetMax() > 0 {
		n := int(a.GetTargetMin()) + p.rng.IntN(int(a.GetTargetMax()-a.GetTargetMin())+1)
		req.TargetIds = sample(p, p.resourceTargets(c, o.GetFeatureTargets(), key), max(n, 1))
		for _, id := range req.TargetIds {
			name += " > " + p.label(id)
		}
	}
	if len(a.GetChoices()) > 0 {
		req.Choice = one(p, a.GetChoices()).GetKey()
		name += " " + req.Choice
	}
	u := p.userOf(c)
	return p.pick("action", name, func() error {
		r := proto.Clone(req).(*playv1.UseFeatureRequest)
		r.IdempotencyKey = newKey()
		return undoCall(p, u.feature.UseFeature, r)
	})
}

func (p *undoPlayer) layOnHandsPick(c *playv1.Combatant, o *playv1.GetTurnOptionsResponse, key string) undoPick {
	target := one(p, p.resourceTargets(c, o.GetResourceTargets(), key))
	amount := toInt32(1 + p.rng.IntN(8))
	cure := p.chance(0.2)
	u := p.userOf(c)
	campaign, enc, actor := p.a.campaignID, p.e.GetId(), c.GetId()
	name := fmt.Sprintf("UseLayOnHands %s > %s %d cure %v", c.GetLabel(), p.label(target), amount, cure)
	return p.pick("action", name, func() error {
		r := &playv1.UseLayOnHandsRequest{CampaignId: campaign, EncounterId: enc, ActorId: actor, TargetId: target, IdempotencyKey: newKey()}
		r.Effect = &playv1.UseLayOnHandsRequest_Amount{Amount: amount}
		if cure {
			r.Effect = &playv1.UseLayOnHandsRequest_Cure{Cure: playv1.LayOnHandsCure_LAY_ON_HANDS_CURE_POISON}
		}
		return undoCall(p, u.resource.UseLayOnHands, r)
	})
}

// slotPicks turn sorcery points into a slot, or a slot into points.
func (p *undoPlayer) slotPicks(c *playv1.Combatant, key string) []undoPick {
	level := toInt32(1 + p.rng.IntN(3))
	u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
	if key == flexibleCreate {
		return []undoPick{p.pick("action", fmt.Sprintf("CreateSpellSlot %s %d", c.GetLabel(), level), func() error {
			return undoCall(p, u.resource.CreateSpellSlot, &playv1.CreateSpellSlotRequest{CampaignId: campaign, EncounterId: enc, ActorId: id, SlotLevel: level, IdempotencyKey: newKey()})
		})}
	}
	return []undoPick{p.pick("action", fmt.Sprintf("ConvertSpellSlot %s %d", c.GetLabel(), level), func() error {
		return undoCall(p, u.resource.ConvertSpellSlot, &playv1.ConvertSpellSlotRequest{CampaignId: campaign, EncounterId: enc, ActorId: id, SlotLevel: level, IdempotencyKey: newKey()})
	})}
}

func (p *undoPlayer) inspirationPick(c *playv1.Combatant, o *playv1.GetTurnOptionsResponse, key string) undoPick {
	target := one(p, p.resourceTargets(c, o.GetResourceTargets(), key))
	u := p.userOf(c)
	campaign, enc, actor := p.a.campaignID, p.e.GetId(), c.GetId()
	name := fmt.Sprintf("GiveBardicInspiration %s > %s", c.GetLabel(), p.label(target))
	return p.pick("action", name, func() error {
		return undoCall(p, u.resource.GiveBardicInspiration, &playv1.GiveBardicInspirationRequest{
			CampaignId: campaign, EncounterId: enc, ActorId: actor, TargetId: target, IdempotencyKey: newKey(),
		})
	})
}

// readyPicks readies an attack, a spell and a move.
func (p *undoPlayer) readyPicks(c *playv1.Combatant, o *playv1.GetTurnOptionsResponse, key string) []undoPick {
	base := &playv1.ReadyActionRequest{CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(), TriggerText: "quando ele chegar perto"}
	var out []undoPick
	add := func(kind playv1.ReadiedKind, what string, edit func(*playv1.ReadyActionRequest)) {
		req := proto.Clone(base).(*playv1.ReadyActionRequest)
		req.Kind = kind
		edit(req)
		u := p.userOf(c)
		out = append(out, p.pick("action", fmt.Sprintf("ReadyAction %s %s %s %s", c.GetLabel(), key, what, p.label(req.GetTargetCombatantId())), func() error {
			r := proto.Clone(req).(*playv1.ReadyActionRequest)
			r.IdempotencyKey = newKey()
			return undoCall(p, u.ready.ReadyAction, r)
		}))
	}
	foe := one(p, p.foesOf(c))
	if att := one(p, o.GetOptions().GetAttacks()); att != nil {
		add(playv1.ReadiedKind_READIED_KIND_ATTACK, att.GetAttack().GetKey(), func(r *playv1.ReadyActionRequest) {
			r.ActionKey, r.TargetCombatantId = att.GetAttack().GetKey(), foe.GetId()
		})
	}
	if sp := one(p, o.GetOptions().GetSpells()); sp != nil {
		add(playv1.ReadiedKind_READIED_KIND_SPELL, sp.GetSpell().GetKey(), func(r *playv1.ReadyActionRequest) {
			r.SpellKey, r.SlotLevel, r.TargetCombatantId = sp.GetSpell().GetKey(), sp.GetSpell().GetLevel(), foe.GetId()
		})
	}
	add(playv1.ReadiedKind_READIED_KIND_MOVE, "move", func(*playv1.ReadyActionRequest) {})
	return out
}

// isFoe says the combatant fights the party.
func isFoe(c *playv1.Combatant) bool {
	if c.GetSide() == playv1.CombatantSide_COMBATANT_SIDE_UNSPECIFIED {
		return c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_NPC
	}
	return c.GetSide() == playv1.CombatantSide_COMBATANT_SIDE_ENEMY
}

// foesOf are the standing combatants of the other side.
func (p *undoPlayer) foesOf(c *playv1.Combatant) []*playv1.Combatant {
	var out []*playv1.Combatant
	for _, o := range p.standing() {
		if isFoe(o) != isFoe(c) {
			out = append(out, o)
		}
	}
	return out
}

// Movement.

func (p *undoPlayer) movePicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		if p.theatre {
			out = append(out, p.spendMovementPicks(c)...)
		} else {
			out = append(out, p.walkPicks(c)...)
		}
	}
	return out
}

func (p *undoPlayer) spendMovementPicks(c *playv1.Combatant) []undoPick {
	left := int(c.GetMovementLeftFt()) / 5
	if left < 1 {
		return nil
	}
	ft := toInt32(5 * (1 + p.rng.IntN(left)))
	u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
	return []undoPick{p.pick("move", fmt.Sprintf("SpendMovement %s %d", c.GetLabel(), ft), func() error {
		return undoCall(p, u.combat.SpendMovement, &playv1.SpendMovementRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, DistanceFt: ft, IdempotencyKey: newKey()})
	})}
}

func (p *undoPlayer) walkPicks(c *playv1.Combatant) []undoPick {
	res, err := p.userOf(c).combat.GetMoveOptions(p.t.Context(), connect.NewRequest(&playv1.GetMoveOptionsRequest{
		CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(),
	}))
	if !p.read("GetMoveOptions", err) {
		return nil
	}
	squares := slices.Clone(res.Msg.GetReachable())
	slices.SortFunc(squares, func(a, b *playv1.ReachableSquare) int {
		return int(a.GetRow()*100+a.GetCol()) - int(b.GetRow()*100+b.GetCol())
	})
	var out []undoPick
	for _, s := range sample(p, squares, 4) {
		req := &playv1.MoveCombatantRequest{CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(), Col: s.GetCol(), Row: s.GetRow()}
		if p.chance(0.15) {
			req.Jump = one(p, []playv1.JumpKind{playv1.JumpKind_JUMP_KIND_LONG, playv1.JumpKind_JUMP_KIND_HIGH})
			if req.Jump == playv1.JumpKind_JUMP_KIND_HIGH {
				req.JumpHeightDft = 30
			}
		}
		out = append(out, p.moveCall("move", fmt.Sprintf("MoveCombatant %s %d,%d %s", c.GetLabel(), s.GetCol(), s.GetRow(), req.GetJump()), p.userOf(c), req))
	}
	return out
}

func (p *undoPlayer) moveCall(source, name string, u *user, req *playv1.MoveCombatantRequest) undoPick {
	return p.pick(source, name, func() error {
		r := proto.Clone(req).(*playv1.MoveCombatantRequest)
		r.IdempotencyKey = newKey()
		return undoCall(p, u.combat.MoveCombatant, r)
	})
}

// Pending damage.

// pendingDamages are the damages that wait for a roll, an apply or a discard, as the master
// reads them in the options of every combatant.
func (p *undoPlayer) pendingDamages() []*playv1.PendingDamage {
	var out []*playv1.PendingDamage
	seen := map[string]bool{}
	for _, c := range p.combatants() {
		res, err := p.a.master.combat.GetTurnOptions(p.t.Context(), connect.NewRequest(&playv1.GetTurnOptionsRequest{
			CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(),
		}))
		if !p.read("GetTurnOptions", err) {
			continue
		}
		for _, d := range res.Msg.GetPendingDamages() {
			open := d.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL ||
				d.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED
			if open && !seen[d.GetId()] {
				seen[d.GetId()] = true
				out = append(out, d)
			}
		}
	}
	out = inOrder(p, out)
	slices.SortStableFunc(out, func(a, b *playv1.PendingDamage) int {
		return strings.Compare(p.damageName(a), p.damageName(b))
	})
	return out
}

func (p *undoPlayer) damageName(d *playv1.PendingDamage) string {
	return fmt.Sprintf("%s>%s %s %s %d critical %v", p.label(d.GetAttackerId()), p.label(d.GetTargetId()), d.GetAttackKey(), d.GetStatus(), d.GetAmount(), d.GetCritical())
}

// damageExtras marks some of the extras the player may add to the damage: a smite with its slot, a maneuver.
func (p *undoPlayer) damageExtras(d *playv1.PendingDamage) (extras []*playv1.SelectedExtra, said string) {
	for _, part := range d.GetParts() {
		if !part.GetChoosable() || !part.GetAvailable() || !p.chance(0.5) {
			continue
		}
		x := &playv1.SelectedExtra{Key: part.GetKey()}
		if slot := one(p, part.GetSlotOptions()); slot != nil {
			x.SlotLevel, x.Pact = slot.GetLevel(), slot.GetPact()
		}
		extras = append(extras, x)
		said += fmt.Sprintf(" + %s %d", x.GetKey(), x.GetSlotLevel())
	}
	return extras, said
}

func (p *undoPlayer) damagePicks() []undoPick {
	var out []undoPick
	for _, d := range p.pendingDamages() {
		name := p.damageName(d)
		campaign, enc, id := p.a.campaignID, p.e.GetId(), d.GetId()
		if d.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
			u := p.userOf(p.byID(d.GetAttackerId()))
			extras, said := p.damageExtras(d)
			out = append(out, p.pick("damage", "RollDamage "+name+said, func() error {
				return undoCall(p, u.combat.RollDamage, &playv1.RollDamageRequest{
					CampaignId: campaign, EncounterId: enc, PendingDamageId: id, IdempotencyKey: newKey(), Roll: &playv1.RollDamageRequest_RollInApp{RollInApp: true},
					SelectedExtras: extras, ExtrasChosen: len(extras) > 0,
				})
			}))
		} else {
			out = append(out, p.applyPick(name, id))
		}
		if !p.chance(0.2) {
			continue
		}
		out = append(out, p.pick("damage", "DiscardPendingDamage "+name, func() error {
			return undoCall(p, p.a.master.combat.DiscardPendingDamage, &playv1.DiscardPendingDamageRequest{CampaignId: campaign, EncounterId: enc, PendingDamageId: id, IdempotencyKey: newKey()})
		}))
	}
	return out
}

// applyPick applies a rolled damage, sometimes with another amount.
func (p *undoPlayer) applyPick(name, id string) undoPick {
	var amount *int32
	if p.chance(0.15) {
		n := toInt32(p.rng.IntN(12))
		amount, name = &n, fmt.Sprintf("%s as %d", name, n)
	}
	campaign, enc := p.a.campaignID, p.e.GetId()
	return p.pick("damage", "ApplyPendingDamage "+name, func() error {
		return undoCall(p, p.a.master.combat.ApplyPendingDamage, &playv1.ApplyPendingDamageRequest{
			CampaignId: campaign, EncounterId: enc, PendingDamageId: id, IdempotencyKey: newKey(), Amount: amount,
		})
	})
}

// End of turn.

func (p *undoPlayer) endTurnPicks() []undoPick { return []undoPick{p.endTurnPick(p.chance(0.5))} }

func (p *undoPlayer) endTurnPick(discard bool) undoPick {
	campaign, enc, cur := p.a.campaignID, p.e.GetId(), p.e.GetCurrentCombatantId()
	c := p.byID(cur)
	u := p.a.master
	if c != nil && !discard {
		u = p.userOf(c)
	}
	return p.pick("end turn", fmt.Sprintf("EndTurn %s discard %v", p.label(cur), discard), func() error {
		return undoCall(p, u.combat.EndTurn, &playv1.EndTurnRequest{
			CampaignId: campaign, EncounterId: enc, IdempotencyKey: newKey(), ExpectedCombatantId: cur, DiscardPendingDamage: discard,
		})
	})
}

// Reaction windows.

func (p *undoPlayer) windowPicks() []undoPick {
	var out []undoPick
	for _, w := range inOrder(p, p.e.GetReactionWindows()) {
		if w.GetStatus() != playv1.ReactionWindowStatus_REACTION_WINDOW_STATUS_OPEN {
			continue
		}
		if w.GetKind() == playv1.ReactionKind_REACTION_KIND_OPPORTUNITY && p.cuttingWordsWait() {
			continue
		}
		u := p.a.master
		if w.GetReactorIsPlayer() {
			u = p.userOf(p.byID(w.GetReactorId()))
		}
		name := fmt.Sprintf("%s of %s", w.GetKind(), p.label(w.GetReactorId()))
		switch {
		case w.GetConcentrationSave() != nil:
			out = append(out, p.concentrationPicks(u, name, w)...)
		case w.GetEffectSave() != nil:
			out = append(out, p.effectSavePicks(u, name, w)...)
		case w.GetContest() == nil:
			out = append(out, p.reactionPicks(u, name, w)...)
		}
	}
	out = append(out, p.promptPicks()...)
	slices.SortStableFunc(out, func(a, b undoPick) int { return strings.Compare(a.name, b.name) })
	return out
}

// cuttingWordsWait says an attack waits for the answer to Cutting Words. If the opportunity it was rolled for is given up
// meanwhile, the app takes no answer any more and the combat cannot go on: the player leaves the opportunities alone.
func (p *undoPlayer) cuttingWordsWait() bool {
	return slices.ContainsFunc(p.e.GetReactionWindows(), func(w *playv1.ReactionWindow) bool {
		return w.GetKind() == playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS && w.GetStatus() == playv1.ReactionWindowStatus_REACTION_WINDOW_STATUS_OPEN
	})
}

// asPlayerOrMaster does it as the player, or as the master when the window is the master's to answer.
func (p *undoPlayer) asPlayerOrMaster(u *user, do func(*user) error) error {
	err := do(u)
	if connect.CodeOf(err) == connect.CodePermissionDenied && u != p.a.master {
		return do(p.a.master)
	}
	return err
}

func (p *undoPlayer) concentrationPicks(u *user, name string, w *playv1.ReactionWindow) []undoPick {
	campaign, enc, id := p.a.campaignID, p.e.GetId(), w.GetId()
	face := toInt32(1 + p.rng.IntN(20))
	favor := p.spendsFavor(p.byID(w.GetReactorId()))
	pick := func(how string, edit func(*playv1.ResolveConcentrationSaveRequest)) undoPick {
		return p.pick("window", "ResolveConcentrationSave "+name+" "+how, func() error {
			r := &playv1.ResolveConcentrationSaveRequest{CampaignId: campaign, EncounterId: enc, WindowId: id, IdempotencyKey: newKey()}
			edit(r)
			return p.asPlayerOrMaster(u, func(u *user) error { return undoCall(p, u.combat.ResolveConcentrationSave, r) })
		})
	}
	return []undoPick{
		pick(fmt.Sprintf("in app favor %v", favor), func(r *playv1.ResolveConcentrationSaveRequest) {
			r.SpendFavor = favor
			r.Roll = &playv1.ResolveConcentrationSaveRequest_RollInApp{RollInApp: true}
		}),
		pick(fmt.Sprintf("d20 %d", face), func(r *playv1.ResolveConcentrationSaveRequest) {
			r.Roll = &playv1.ResolveConcentrationSaveRequest_D20Face{D20Face: face}
		}),
		pick("keep", func(r *playv1.ResolveConcentrationSaveRequest) {
			r.Roll = &playv1.ResolveConcentrationSaveRequest_Keep{Keep: true}
		}),
	}
}

func (p *undoPlayer) effectSavePicks(u *user, name string, w *playv1.ReactionWindow) []undoPick {
	campaign, enc, id := p.a.campaignID, p.e.GetId(), w.GetId()
	pick := func(how string, edit func(*playv1.RollEffectSaveRequest)) undoPick {
		return p.pick("window", "RollEffectSave "+name+" "+how, func() error {
			r := &playv1.RollEffectSaveRequest{CampaignId: campaign, EncounterId: enc, WindowId: id, IdempotencyKey: newKey()}
			edit(r)
			return p.asPlayerOrMaster(u, func(u *user) error { return undoCall(p, u.lasting.RollEffectSave, r) })
		})
	}
	return []undoPick{
		pick("in app", func(r *playv1.RollEffectSaveRequest) {
			r.Roll = &playv1.RollEffectSaveRequest_RollInApp{RollInApp: true}
		}),
		pick("skip", func(r *playv1.RollEffectSaveRequest) { r.Roll = &playv1.RollEffectSaveRequest_Skip{Skip: true} }),
	}
}

// offeredSlot is one of the slots the window offers, or nil: it asks for none, or the pick is the use without a slot.
func (p *undoPlayer) offeredSlot(w *playv1.ReactionWindow) *playv1.SpellSlot {
	slots := slices.Concat(w.GetShield().GetSlots(), w.GetCounterspell().GetSlotOptions(), w.GetFeatherFall().GetSlotOptions())
	for _, o := range w.GetHellishRebuke().GetOptions() {
		if o.GetSlot() != nil {
			slots = append(slots, o.GetSlot())
		}
	}
	s := one(p, slots)
	if s == nil {
		return nil
	}
	return &playv1.SpellSlot{Level: s.GetLevel(), Pact: s.GetPact(), Resource: s.GetResource()}
}

func (p *undoPlayer) reactionPicks(u *user, name string, w *playv1.ReactionWindow) []undoPick {
	campaign, enc, id := p.a.campaignID, p.e.GetId(), w.GetId()
	slot := p.offeredSlot(w)
	pick := func(answer playv1.ReactionChoice, s *playv1.SpellSlot) undoPick {
		return p.pick("window", fmt.Sprintf("AnswerReaction %s %s slot %d", name, answer, s.GetLevel()), func() error {
			return p.asPlayerOrMaster(u, func(u *user) error {
				return undoCall(p, u.combat.AnswerReaction, &playv1.AnswerReactionRequest{
					CampaignId: campaign, EncounterId: enc, WindowId: id, Answer: answer, Slot: s, IdempotencyKey: newKey(),
					Roll: &playv1.AnswerReactionRequest_RollInApp{RollInApp: true},
				})
			})
		})
	}
	if w.GetKind() == playv1.ReactionKind_REACTION_KIND_OPPORTUNITY { // the attack itself is made from the offer
		return []undoPick{pick(playv1.ReactionChoice_REACTION_CHOICE_PASS, nil)}
	}
	return []undoPick{
		pick(playv1.ReactionChoice_REACTION_CHOICE_USE, slot),
		pick(playv1.ReactionChoice_REACTION_CHOICE_USE, nil),
		pick(playv1.ReactionChoice_REACTION_CHOICE_PASS, nil),
	}
}

// promptPicks answer the reactions to a hit that waits for its target.
func (p *undoPlayer) promptPicks() []undoPick {
	var out []undoPick
	for _, r := range inOrder(p, p.e.GetReactionPrompts()) {
		u := p.userOf(p.byID(r.GetTargetId()))
		campaign, enc, id := p.a.campaignID, p.e.GetId(), r.GetPendingDamageId()
		name := r.GetSpellKey() + " of " + p.label(r.GetTargetId())
		req := &playv1.UseReactionRequest{CampaignId: campaign, EncounterId: enc, PendingDamageId: id}
		if s := one(p, r.GetSlots()); s != nil {
			req.Slot = &playv1.SpellSlot{Level: s.GetLevel(), Pact: s.GetPact(), Resource: s.GetResource()}
		}
		out = append(out,
			p.pick("window", "UseReaction "+name, func() error {
				again := proto.Clone(req).(*playv1.UseReactionRequest)
				again.IdempotencyKey = newKey()
				return undoCall(p, u.combat.UseReaction, again)
			}),
			p.pick("window", "DeclineReaction "+name, func() error {
				return undoCall(p, u.combat.DeclineReaction, &playv1.DeclineReactionRequest{CampaignId: campaign, EncounterId: enc, PendingDamageId: id, IdempotencyKey: newKey()})
			}))
	}
	return out
}

// Opportunity offers.

func (p *undoPlayer) offerPicks() []undoPick {
	if p.cuttingWordsWait() {
		return nil
	}
	var out []undoPick
	for _, o := range inOrder(p, p.e.GetOpportunityOffers()) {
		u := p.userOf(p.byID(o.GetReactorId()))
		campaign, enc, id := p.a.campaignID, p.e.GetId(), o.GetId()
		name := p.label(o.GetReactorId()) + " on " + p.label(o.GetMoverId())
		for _, att := range o.GetAttacks() {
			req := &playv1.RollAttackRequest{
				CampaignId: campaign, EncounterId: enc, AttackerId: o.GetReactorId(), AttackKey: att.GetKey(), TargetId: o.GetMoverId(),
				Roll: &playv1.RollAttackRequest_RollInApp{RollInApp: true}, AsReaction: true, OpportunityOfferId: id,
			}
			out = append(out, p.attackCall("offer", "RollAttack opportunity "+name+" "+att.GetKey(), u, req))
		}
		out = append(out,
			p.pick("offer", "DeclineOpportunity "+name, func() error {
				return undoCall(p, u.combat.DeclineOpportunity, &playv1.DeclineOpportunityRequest{CampaignId: campaign, EncounterId: enc, OpportunityOfferId: id, IdempotencyKey: newKey()})
			}),
			p.pick("offer", "SkipOpportunity "+name, func() error {
				return undoCall(p, p.a.master.combat.SkipOpportunity, &playv1.SkipOpportunityRequest{CampaignId: campaign, EncounterId: enc, OpportunityOfferId: id, IdempotencyKey: newKey()})
			}))
	}
	slices.SortStableFunc(out, func(a, b undoPick) int { return strings.Compare(a.name, b.name) })
	return out
}

// What a combatant or the master owes: death saves, hit riders, rage, mount saves, hidden reveals,
// held rolls and readied actions.

func (p *undoPlayer) saveAndRevealPicks() []undoPick {
	return slices.Concat(p.deathSavePicks(), p.riderPicks(), p.ragePicks(), p.mountSavePicks(), p.revealPicks(), p.heldRollPicks())
}

func (p *undoPlayer) deathSavePicks() []undoPick {
	var out []undoPick
	for _, c := range p.combatants() {
		if !c.GetDeathSaveDue() {
			continue
		}
		u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
		out = append(out, p.pick("death save", "RollDeathSave "+c.GetLabel(), func() error {
			return undoCall(p, u.combat.RollDeathSave, &playv1.RollDeathSaveRequest{
				CampaignId: campaign, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey(), Roll: &playv1.RollDeathSaveRequest_RollInApp{RollInApp: true},
			})
		}))
	}
	return out
}

func (p *undoPlayer) riderPicks() []undoPick {
	var out []undoPick
	choices := []playv1.HitRiderChoice{
		playv1.HitRiderChoice_HIT_RIDER_CHOICE_PRONE, playv1.HitRiderChoice_HIT_RIDER_CHOICE_PUSH, playv1.HitRiderChoice_HIT_RIDER_CHOICE_NO_REACTIONS,
		playv1.HitRiderChoice_HIT_RIDER_CHOICE_STUN, playv1.HitRiderChoice_HIT_RIDER_CHOICE_DECLINE, playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY,
	}
	for _, r := range inOrder(p, p.e.GetHitRiders()) {
		u, campaign, enc, id := p.userOf(p.byID(r.GetAttackerId())), p.a.campaignID, p.e.GetId(), r.GetId()
		for _, ch := range choices {
			out = append(out, p.pick("hit rider", fmt.Sprintf("UseHitRider %s > %s %s %s", p.label(r.GetAttackerId()), p.label(r.GetTargetId()), r.GetKind(), ch), func() error {
				return undoCall(p, u.combat.UseHitRider, &playv1.UseHitRiderRequest{CampaignId: campaign, EncounterId: enc, RiderId: id, Choice: ch, IdempotencyKey: newKey()})
			}))
		}
	}
	return out
}

func (p *undoPlayer) ragePicks() []undoPick {
	c := p.byID(p.e.GetRagePendingCombatantId())
	if c == nil {
		return nil
	}
	u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
	var out []undoPick
	for _, end := range []bool{true, false} {
		out = append(out, p.pick("rage", fmt.Sprintf("AnswerRageEnd %s end %v", c.GetLabel(), end), func() error {
			return undoCall(p, u.combat.AnswerRageEnd, &playv1.AnswerRageEndRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, EndRage: end, IdempotencyKey: newKey()})
		}))
	}
	return out
}

func (p *undoPlayer) mountSavePicks() []undoPick {
	s := p.e.GetMountSave()
	if s == nil {
		return nil
	}
	u, campaign, enc, id := p.userOf(p.byID(s.GetRiderId())), p.a.campaignID, p.e.GetId(), s.GetRiderId()
	return []undoPick{p.pick("mount save", "RollMountSave "+p.label(id), func() error {
		return undoCall(p, u.combat.RollMountSave, &playv1.RollMountSaveRequest{
			CampaignId: campaign, EncounterId: enc, RiderId: id, IdempotencyKey: newKey(), Roll: &playv1.RollMountSaveRequest_RollInApp{RollInApp: true},
		})
	})}
}

func (p *undoPlayer) revealPicks() []undoPick {
	var out []undoPick
	for i, q := range inOrder(p, p.e.GetPendingHiddenReveals()) {
		campaign, enc, id := p.a.campaignID, p.e.GetId(), q.GetId()
		for _, reveal := range []bool{true, false} {
			out = append(out, p.pick("hidden reveal", fmt.Sprintf("ResolveHiddenReveal %d reveal %v", i, reveal), func() error {
				return undoCall(p, p.a.master.combat.ResolveHiddenReveal, &playv1.ResolveHiddenRevealRequest{
					CampaignId: campaign, EncounterId: enc, PendingRevealId: id, Reveal: reveal, IdempotencyKey: newKey(),
				})
			}))
		}
	}
	return out
}

func (p *undoPlayer) heldRollPicks() []undoPick {
	res, err := p.a.master.resource.ListHeldRolls(p.t.Context(), connect.NewRequest(&playv1.ListHeldRollsRequest{CampaignId: p.a.campaignID}))
	if !p.read("ListHeldRolls", err) {
		return nil
	}
	var out []undoPick
	for _, h := range inOrder(p, res.Msg.GetOffers()) {
		u := p.a.master
		if owner := p.owners[h.GetCharacterId()]; owner != nil {
			u = owner
		}
		for _, yes := range []bool{true, false} {
			out = append(out, p.heldRollPick(u, h, yes))
		}
	}
	slices.SortStableFunc(out, func(a, b undoPick) int { return strings.Compare(a.name, b.name) })
	return out
}

func (p *undoPlayer) heldRollPick(u *user, h *playv1.HeldRollOffer, yes bool) undoPick {
	campaign, id := p.a.campaignID, h.GetHoldId()
	name := fmt.Sprintf("AnswerHeldRoll %s %s %v", h.GetRollerLabel(), h.GetKind(), yes)
	return p.pick("held roll", name, func() error {
		r := &playv1.AnswerHeldRollRequest{CampaignId: campaign, HoldId: id, IdempotencyKey: newKey()}
		undoHeldAnswer(r, h, yes)
		return undoCall(p, u.resource.AnswerHeldRoll, r)
	})
}

// undoHeldAnswer answers the question of the held roll, yes or no.
func undoHeldAnswer(r *playv1.AnswerHeldRollRequest, h *playv1.HeldRollOffer, yes bool) {
	switch {
	case h.GetLucky() != nil:
		r.Answer = &playv1.AnswerHeldRollRequest_Lucky{Lucky: &playv1.LuckyAnswer{Reroll: yes, Roll: &playv1.LuckyAnswer_RollInApp{RollInApp: true}}}
	case h.GetDie() != nil:
		r.Answer = &playv1.AnswerHeldRollRequest_Die{Die: &playv1.DieAnswer{Use: yes, Roll: &playv1.DieAnswer_RollInApp{RollInApp: true}}}
	case h.GetIndomitable() != nil:
		r.Answer = &playv1.AnswerHeldRollRequest_Indomitable{Indomitable: &playv1.IndomitableAnswer{Reroll: yes, Roll: &playv1.IndomitableAnswer_RollInApp{RollInApp: true}}}
	case h.GetStrokeOfLuck() != nil:
		r.Answer = &playv1.AnswerHeldRollRequest_StrokeOfLuck{StrokeOfLuck: &playv1.StrokeOfLuckAnswer{Use: yes}}
	case h.GetReroll() != nil:
		r.Answer = &playv1.AnswerHeldRollRequest_Reroll{Reroll: &playv1.RerollAnswer{Reroll: yes}}
	default:
		r.Answer = &playv1.AnswerHeldRollRequest_CuttingWords{CuttingWords: &playv1.CuttingWordsAnswer{Cut: yes, Roll: &playv1.CuttingWordsAnswer_RollInApp{RollInApp: true}}}
	}
}

func (p *undoPlayer) readiedPicks() []undoPick {
	var out []undoPick
	for _, c := range p.combatants() {
		if c.GetReadied().GetStatus() != playv1.ReadiedStatus_READIED_STATUS_WAITING {
			continue
		}
		u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetReadied().GetId()
		out = append(out,
			p.pick("readied", "FireReadied "+c.GetLabel(), func() error {
				return undoCall(p, p.a.master.ready.FireReadied, &playv1.FireReadiedRequest{CampaignId: campaign, EncounterId: enc, ReadiedId: id, IdempotencyKey: newKey()})
			}))
		if c.GetId() != p.e.GetCurrentCombatantId() {
			continue
		}
		out = append(out,
			p.pick("readied", "CancelReadied "+c.GetLabel(), func() error {
				return undoCall(p, u.ready.CancelReadied, &playv1.CancelReadiedRequest{CampaignId: campaign, EncounterId: enc, ReadiedId: id, IdempotencyKey: newKey()})
			}))
	}
	return out
}

// The master, at any time.

var undoConditions = []string{
	"condition:blinded", "condition:charmed", "condition:deafened", "condition:frightened", "condition:grappled", "condition:incapacitated",
	"condition:invisible", "condition:paralyzed", "condition:petrified", "condition:poisoned", "condition:prone", "condition:restrained",
	"condition:stunned", "condition:unconscious",
}

func (p *undoPlayer) setHitPoints(c *playv1.Combatant, source string, hp int32) undoPick {
	if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER {
		return p.setVitals(c, source, fmt.Sprintf("hit points %d", hp), func(r *playv1.AdjustCharacterVitalsRequest) { r.HitPointsCurrent = &hp })
	}
	return p.adjust(c, source, fmt.Sprintf("hit points %d", hp), func(r *playv1.AdjustCombatantHitPointsRequest) {
		r.Change = &playv1.AdjustCombatantHitPointsRequest_HitPoints{HitPoints: hp}
	})
}

func (p *undoPlayer) adjust(c *playv1.Combatant, source, what string, edit func(*playv1.AdjustCombatantHitPointsRequest)) undoPick {
	campaign, enc, id := p.a.campaignID, p.e.GetId(), c.GetId()
	return p.pick(source, fmt.Sprintf("AdjustCombatantHitPoints %s %s", c.GetLabel(), what), func() error {
		r := &playv1.AdjustCombatantHitPointsRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey()}
		edit(r)
		return undoCall(p, p.a.master.combat.AdjustCombatantHitPoints, r)
	})
}

// setVitals is the master's correction of a character's hit points: the app keeps them on the
// character and not on the combatant.
func (p *undoPlayer) setVitals(c *playv1.Combatant, source, what string, edit func(*playv1.AdjustCharacterVitalsRequest)) undoPick {
	campaign, char := p.a.campaignID, c.GetCharacterId()
	return p.pick(source, fmt.Sprintf("AdjustCharacterVitals %s %s", c.GetLabel(), what), func() error {
		r := &playv1.AdjustCharacterVitalsRequest{
			CampaignId: campaign, CharacterId: char, IdempotencyKey: newKey(), ExpectedRevision: p.a.master.revisionOf(p.t, campaign, char),
		}
		edit(r)
		return undoCall(p, p.a.master.play.AdjustCharacterVitals, r)
	})
}

// vitalsPicks correct the hit points of a character of the party: its own, or its beast's.
func (p *undoPlayer) vitalsPicks(c *playv1.Combatant) []undoPick {
	hp, temp := toInt32(p.rng.IntN(int(c.GetHitPointsMax())+1)), toInt32(1+p.rng.IntN(8))
	if p.chance(0.3) {
		hp = 0 // the death saves begin
	}
	out := []undoPick{p.setVitals(c, "hit points", fmt.Sprintf("temporary %d", temp), func(r *playv1.AdjustCharacterVitalsRequest) { r.HitPointsTemporary = &temp })}
	if c.GetWildShapeBeastKey() != "" {
		return append(out, p.setVitals(c, "hit points", fmt.Sprintf("beast hit points %d", hp), func(r *playv1.AdjustCharacterVitalsRequest) { r.WildShapeHitPointsCurrent = &hp }))
	}
	return append(out, p.setVitals(c, "hit points", fmt.Sprintf("hit points %d", hp), func(r *playv1.AdjustCharacterVitalsRequest) { r.HitPointsCurrent = &hp }))
}

func (p *undoPlayer) hitPointPicks() []undoPick {
	c := one(p, p.combatants())
	if c == nil {
		return nil
	}
	if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER {
		return p.vitalsPicks(c)
	}
	return p.creatureHitPointPicks(c)
}

func (p *undoPlayer) creatureHitPointPicks(c *playv1.Combatant) []undoPick {
	damage, heal, temp := toInt32(1+p.rng.IntN(12)), toInt32(1+p.rng.IntN(10)), toInt32(1+p.rng.IntN(8))
	return []undoPick{
		p.adjust(c, "hit points", fmt.Sprintf("damage %d", damage), func(r *playv1.AdjustCombatantHitPointsRequest) {
			r.Change = &playv1.AdjustCombatantHitPointsRequest_Damage{Damage: damage}
		}),
		p.adjust(c, "hit points", fmt.Sprintf("heal %d", heal), func(r *playv1.AdjustCombatantHitPointsRequest) {
			r.Change = &playv1.AdjustCombatantHitPointsRequest_Heal{Heal: heal}
		}),
		p.adjust(c, "hit points", fmt.Sprintf("temporary %d", temp), func(r *playv1.AdjustCombatantHitPointsRequest) { r.HitPointsTemporary = &temp }),
	}
}

func (p *undoPlayer) conditionPicks() []undoPick {
	c := one(p, p.combatants())
	if c == nil {
		return nil
	}
	cond := one(p, undoConditions)
	if len(c.GetConditions()) > 0 && p.chance(0.7) {
		cond = one(p, c.GetConditions())
	}
	keys := slices.DeleteFunc(slices.Clone(c.GetConditions()), func(k string) bool { return k == cond })
	if len(keys) == len(c.GetConditions()) {
		keys = append(keys, cond)
	}
	campaign, enc, id := p.a.campaignID, p.e.GetId(), c.GetId()
	return []undoPick{p.pick("conditions", fmt.Sprintf("SetCombatantConditions %s %v", c.GetLabel(), keys), func() error {
		return undoCall(p, p.a.master.combat.SetCombatantConditions, &playv1.SetCombatantConditionsRequest{
			CampaignId: campaign, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey(), Conditions: &playv1.ConditionList{Keys: keys},
		})
	})}
}

func (p *undoPlayer) masterPicks() []undoPick {
	return slices.Concat(p.concentrationEndPicks(), p.hiddenPicks())
}

func (p *undoPlayer) concentrationEndPicks() []undoPick {
	var out []undoPick
	for _, c := range p.combatants() {
		if c.GetConcentrationSpell() == "" {
			continue
		}
		u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
		out = append(out, p.pick("master", "EndConcentration "+c.GetLabel(), func() error {
			return undoCall(p, u.combat.EndConcentration, &playv1.EndConcentrationRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey()})
		}))
	}
	return out
}

func (p *undoPlayer) hiddenPicks() []undoPick {
	c := one(p, slices.DeleteFunc(p.combatants(), func(c *playv1.Combatant) bool { return c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER }))
	if c == nil {
		return nil
	}
	campaign, enc, id, hidden := p.a.campaignID, p.e.GetId(), c.GetId(), !c.GetHidden()
	return []undoPick{p.pick("master", fmt.Sprintf("SetCombatantHidden %s %v", c.GetLabel(), hidden), func() error {
		return undoCall(p, p.a.master.combat.SetCombatantHidden, &playv1.SetCombatantHiddenRequest{
			CampaignId: campaign, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey(), Hidden: hidden,
		})
	})}
}

// heroName is the name of a character of the party.
func (p *undoPlayer) heroName(id string) string {
	for _, h := range p.heroes {
		if h.id == id {
			return h.name
		}
	}
	return ""
}

func (p *undoPlayer) favorPicks() []undoPick {
	res, err := p.a.master.favor.GetFavor(p.t.Context(), connect.NewRequest(&playv1.GetFavorRequest{CampaignId: p.a.campaignID}))
	if !p.read("GetFavor", err) {
		return nil
	}
	campaign := p.a.campaignID
	var out []undoPick
	add := func(name string, do func() error) { out = append(out, p.pick("favor", name, do)) }
	if h := one(p, p.heroes); h != nil {
		add("GrantFavor "+h.name, func() error {
			return undoCall(p, p.a.master.favor.GrantFavor, &playv1.GrantFavorRequest{CampaignId: campaign, CharacterId: h.id, IdempotencyKey: newKey()})
		})
	}
	for _, holder := range inOrder(p, res.Msg.GetHolders()) {
		from, to := holder.GetCharacterId(), one(p, p.heroes).id
		u := p.owners[from]
		add(fmt.Sprintf("PassFavor %s > %s", p.heroName(from), p.heroName(to)), func() error {
			return undoCall(p, u.favor.PassFavor, &playv1.PassFavorRequest{CampaignId: campaign, FromCharacterId: from, ToCharacterId: to, IdempotencyKey: newKey()})
		})
	}
	p.favorAnswers(res.Msg, add)
	slices.SortStableFunc(out, func(a, b undoPick) int { return strings.Compare(a.name, b.name) })
	return out
}

// favorAnswers adds the answers to the passes and the refund prompts that wait.
func (p *undoPlayer) favorAnswers(favor *playv1.GetFavorResponse, add func(string, func() error)) {
	campaign := p.a.campaignID
	accept, give := p.chance(0.5), p.chance(0.5)
	for _, pass := range inOrder(p, favor.GetPasses()) {
		id, from := pass.GetId(), p.owners[pass.GetFromCharacterId()]
		names := pass.GetFromName() + " > " + pass.GetToName()
		add(fmt.Sprintf("AnswerFavorPass %s %v", names, accept), func() error {
			return undoCall(p, p.a.master.favor.AnswerFavorPass, &playv1.AnswerFavorPassRequest{CampaignId: campaign, PassId: id, Accept: accept, IdempotencyKey: newKey()})
		})
		add("CancelFavorPass "+names, func() error {
			return undoCall(p, from.favor.CancelFavorPass, &playv1.CancelFavorPassRequest{CampaignId: campaign, PassId: id, IdempotencyKey: newKey()})
		})
	}
	for _, prompt := range inOrder(p, favor.GetRefundPrompts()) {
		id := prompt.GetId()
		add(fmt.Sprintf("AnswerFavorRefund %s %v", prompt.GetCharacterName(), give), func() error {
			return undoCall(p, p.a.master.favor.AnswerFavorRefund, &playv1.AnswerFavorRefundRequest{CampaignId: campaign, PromptId: id, GiveBack: give, IdempotencyKey: newKey()})
		})
	}
}

func (p *undoPlayer) lastingPicks() []undoPick {
	res, err := p.a.master.lasting.ListLastingEffects(p.t.Context(), connect.NewRequest(&playv1.ListLastingEffectsRequest{CampaignId: p.a.campaignID, EncounterId: p.e.GetId()}))
	if !p.read("ListLastingEffects", err) {
		return nil
	}
	campaign, enc := p.a.campaignID, p.e.GetId()
	var out []undoPick
	if entry, t := one(p, res.Msg.GetCatalog()), one(p, p.standing()); entry != nil && t != nil {
		req := &playv1.AddLastingEffectRequest{CampaignId: campaign, EncounterId: enc, CatalogKey: entry.GetKey(), TargetIds: []string{t.GetId()}}
		name := fmt.Sprintf("AddLastingEffect %s > %s", entry.GetKey(), t.GetLabel())
		if caster := one(p, p.standing()); entry.GetHasCaster() && caster != nil {
			req.CasterId = caster.GetId()
			name += " by " + caster.GetLabel()
		}
		out = append(out, p.pick("lasting", name, func() error {
			r := proto.Clone(req).(*playv1.AddLastingEffectRequest)
			r.IdempotencyKey = newKey()
			return undoCall(p, p.a.master.lasting.AddLastingEffect, r)
		}))
	}
	for _, ef := range inOrder(p, res.Msg.GetEffects()) {
		id := ef.GetId()
		out = append(out, p.pick("lasting", fmt.Sprintf("EndLastingEffect %s %v", ef.GetSourceKey(), ef.GetTargetLabels()), func() error {
			return undoCall(p, p.a.master.lasting.EndLastingEffect, &playv1.EndLastingEffectRequest{
				CampaignId: campaign, EncounterId: enc, EffectId: id, IdempotencyKey: newKey(), Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS,
			})
		}))
	}
	slices.SortStableFunc(out, func(a, b undoPick) int { return strings.Compare(a.name, b.name) })
	return out
}

// legendaryPicks spend the legendary actions the app says can be used now: the plain ones, the
// attacks and a move.
func (p *undoPlayer) legendaryPicks() []undoPick {
	var out []undoPick
	for _, c := range p.combatants() {
		l := c.GetLegendary()
		if !l.GetUsableNow() {
			continue
		}
		for _, o := range l.GetOptions() {
			if o.GetAffordable() {
				out = append(out, p.legendaryPick(c, o)...)
			}
		}
	}
	return out
}

func (p *undoPlayer) legendaryPick(c *playv1.Combatant, o *playv1.LegendaryOption) []undoPick {
	campaign, enc, id, key := p.a.campaignID, p.e.GetId(), c.GetId(), o.GetKey()
	master := p.a.master
	if o.GetAttackKey() != "" {
		t := one(p, p.foesOf(c))
		req := &playv1.RollAttackRequest{
			CampaignId: campaign, EncounterId: enc, AttackerId: id, AttackKey: o.GetAttackKey(), TargetId: t.GetId(),
			Roll: &playv1.RollAttackRequest_RollInApp{RollInApp: true}, LegendaryOption: key,
		}
		return []undoPick{p.attackCall("legendary", fmt.Sprintf("RollAttack legendary %s %s > %s", c.GetLabel(), key, t.GetLabel()), master, req)}
	}
	col, row := p.square()
	req := &playv1.MoveCombatantRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, Col: col, Row: row, LegendaryOption: key}
	return []undoPick{
		p.pick("legendary", fmt.Sprintf("SpendLegendaryAction %s %s", c.GetLabel(), key), func() error {
			return undoCall(p, master.combat.SpendLegendaryAction, &playv1.SpendLegendaryActionRequest{
				CampaignId: campaign, EncounterId: enc, CombatantId: id, OptionKey: key, IdempotencyKey: newKey(),
			})
		}),
		p.moveCall("legendary", fmt.Sprintf("MoveCombatant legendary %s %s %d,%d", c.GetLabel(), key, col, row), master, req),
	}
}

// Contests: grapple, shove and escape, their answers and their ends.

func (p *undoPlayer) contestState() *playv1.GetContestStateResponse {
	res, err := p.a.master.contests.GetContestState(p.t.Context(), connect.NewRequest(&playv1.GetContestStateRequest{CampaignId: p.a.campaignID, EncounterId: p.e.GetId()}))
	if !p.read("GetContestState", err) {
		return nil
	}
	return res.Msg
}

func (p *undoPlayer) contestPicks() []undoPick {
	state := p.contestState()
	if slices.ContainsFunc(state.GetContests(), func(v *playv1.ContestView) bool { return len(p.contestAnswerPicksOf(v)) > 0 }) {
		return nil
	}
	var out []undoPick
	for _, c := range p.turnActors() {
		for _, o := range p.optionsOf(c).GetContestAttackOptions() {
			out = append(out, p.startContestPicks(c, o)...)
		}
	}
	for _, g := range state.GetGrapples() {
		out = append(out, p.grapplePicks(g)...)
	}
	slices.SortStableFunc(out, func(a, b undoPick) int { return strings.Compare(a.name, b.name) })
	return out
}

// contestAnswerPicks answer the open contests.
func (p *undoPlayer) contestAnswerPicks() []undoPick {
	var out []undoPick
	for _, v := range inOrder(p, p.contestState().GetContests()) {
		out = append(out, p.contestAnswerPicksOf(v)...)
	}
	slices.SortStableFunc(out, func(a, b undoPick) int { return strings.Compare(a.name, b.name) })
	return out
}

func (p *undoPlayer) startContest(c *playv1.Combatant, targetID string, purpose playv1.ContestPurpose, maneuver string) undoPick {
	u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
	favor := p.spendsFavor(c)
	name := fmt.Sprintf("StartContest %s > %s %s %s favor %v", c.GetLabel(), p.label(targetID), purpose, maneuver, favor)
	return p.pick("contest", name, func() error {
		return undoCall(p, u.contests.StartContest, &playv1.StartContestRequest{
			CampaignId: campaign, EncounterId: enc, InitiatorId: id, TargetId: targetID, Purpose: purpose, ManeuverKey: maneuver,
			Kind: playv1.ContestKind_CONTEST_KIND_CONTEST, Skill: playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, Roll: undoRollInApp(), IdempotencyKey: newKey(), SpendFavor: favor,
		})
	})
}

func undoRollInApp() *playv1.CheckRollInput {
	return &playv1.CheckRollInput{Roll: &playv1.CheckRollInput_RollInApp{RollInApp: true}}
}

func (p *undoPlayer) startContestPicks(c *playv1.Combatant, o *playv1.ContestAttackOption) []undoPick {
	purposes := map[playv1.ContestAttackOptionKind]playv1.ContestPurpose{
		playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE: playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE,
		playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_SHOVE:   playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE,
	}
	purpose, ok := purposes[o.GetKind()]
	if !ok || !o.GetEnabled() {
		return nil
	}
	maneuver := ""
	if m := one(p, o.GetManeuvers()); m.GetEnabled() && p.chance(0.3) {
		maneuver = m.GetKey()
	}
	var out []undoPick
	for _, t := range o.GetTargets() {
		if t.GetEligible() {
			out = append(out, p.startContest(c, t.GetCombatantId(), purpose, maneuver))
		}
	}
	return out
}

// grapplePicks release a grapple, and try to escape it on the grappled's turn.
func (p *undoPlayer) grapplePicks(g *playv1.GrappleView) []undoPick {
	grappler, grappled := p.byID(g.GetGrapplerId()), p.byID(g.GetGrappledId())
	if grappler == nil || grappled == nil {
		return nil
	}
	u, campaign, enc, id := p.userOf(grappler), p.a.campaignID, p.e.GetId(), g.GetGrappledId()
	out := []undoPick{p.pick("contest", "ReleaseGrapple "+grappler.GetLabel()+" > "+grappled.GetLabel(), func() error {
		return undoCall(p, u.contests.ReleaseGrapple, &playv1.ReleaseGrappleRequest{CampaignId: campaign, EncounterId: enc, GrappledId: id, IdempotencyKey: newKey()})
	})}
	if slices.ContainsFunc(p.turnActors(), func(c *playv1.Combatant) bool { return c.GetId() == id }) {
		out = append(out, p.startContest(grappled, grappler.GetId(), playv1.ContestPurpose_CONTEST_PURPOSE_ESCAPE, ""))
	}
	return out
}

func (p *undoPlayer) contestAnswerPicksOf(v *playv1.ContestView) []undoPick {
	campaign, enc, id := p.a.campaignID, p.e.GetId(), v.GetId()
	name := fmt.Sprintf("%s > %s", p.label(v.GetInitiatorId()), p.label(v.GetDefenderId()))
	closePick := p.pick("contest", "CloseContest "+name, func() error {
		return undoCall(p, p.a.master.contests.CloseContest, &playv1.CloseContestRequest{CampaignId: campaign, EncounterId: enc, ContestId: id, IdempotencyKey: newKey()})
	})
	switch v.GetStatus() {
	case playv1.ContestStatus_CONTEST_STATUS_AWAITING_DEFENDER:
		u := p.userOf(p.byID(v.GetDefenderId()))
		skill := one(p, []playv1.ContestSkill{playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, playv1.ContestSkill_CONTEST_SKILL_ACROBATICS})
		return []undoPick{p.pick("contest", fmt.Sprintf("RespondContest %s %s", name, skill), func() error {
			return undoCall(p, u.contests.RespondContest, &playv1.RespondContestRequest{
				CampaignId: campaign, EncounterId: enc, ContestId: id, Skill: skill, Roll: undoRollInApp(), IdempotencyKey: newKey(),
			})
		}), closePick}
	case playv1.ContestStatus_CONTEST_STATUS_AWAITING_OUTCOME:
		u := p.userOf(p.byID(v.GetInitiatorId()))
		var out []undoPick
		for _, outcome := range []playv1.ShoveOutcome{playv1.ShoveOutcome_SHOVE_OUTCOME_PRONE, playv1.ShoveOutcome_SHOVE_OUTCOME_PUSH, playv1.ShoveOutcome_SHOVE_OUTCOME_STAYS} {
			out = append(out, p.pick("contest", fmt.Sprintf("ResolveShove %s %s", name, outcome), func() error {
				return undoCall(p, u.contests.ResolveShove, &playv1.ResolveShoveRequest{CampaignId: campaign, EncounterId: enc, ContestId: id, Outcome: outcome, IdempotencyKey: newKey()})
			}))
		}
		return append(out, closePick)
	}
	return nil
}

// Hiding: the check, the master's answer and the reveal.

func (p *undoPlayer) hidePicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		out = append(out, p.hideOf(c)...)
	}
	state := p.contestState()
	campaign, enc := p.a.campaignID, p.e.GetId()
	for i, h := range inOrder(p, state.GetHideAttempts()) {
		if h.GetStatus() != playv1.HideAttemptStatus_HIDE_ATTEMPT_STATUS_PENDING {
			continue
		}
		id := h.GetId()
		for _, refuse := range []bool{false, true} {
			out = append(out, p.pick("hide", fmt.Sprintf("ResolveHide %d %s refuse %v", i, p.label(h.GetHiderId()), refuse), func() error {
				return undoCall(p, p.a.master.contests.ResolveHide, &playv1.ResolveHideRequest{CampaignId: campaign, EncounterId: enc, AttemptId: id, Refuse: refuse, IdempotencyKey: newKey()})
			}))
		}
	}
	for _, c := range p.combatants() {
		if !slices.Contains(state.GetHiddenIds(), c.GetId()) {
			continue
		}
		id := c.GetId()
		out = append(out, p.pick("hide", "RevealHider "+c.GetLabel(), func() error {
			return undoCall(p, p.a.master.contests.RevealHider, &playv1.RevealHiderRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey()})
		}))
	}
	return out
}

// hideOf are the Hide actions the options offer the combatant.
func (p *undoPlayer) hideOf(c *playv1.Combatant) []undoPick {
	o := p.optionsOf(c).GetOptions()
	var out []undoPick
	for _, a := range slices.Concat(o.GetStandardActions(), o.GetFeatureActions()) {
		key := a.GetAction().GetKey()
		if !a.GetEnabled() || !strings.Contains(key, "hide") {
			continue
		}
		u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
		out = append(out, p.pick("hide", "Hide "+c.GetLabel()+" "+key, func() error {
			return undoCall(p, u.contests.Hide, &playv1.HideRequest{
				CampaignId: campaign, EncounterId: enc, CombatantId: id, ActionKey: key, Roll: undoRollInApp(), IdempotencyKey: newKey(),
			})
		}))
	}
	return out
}

// The body: Help, standing up, ending a rage, mounting and dismounting.

func (p *undoPlayer) bodyPicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		out = append(out, p.helpPicks(c)...)
		if slices.Contains(c.GetConditions(), "condition:prone") {
			u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
			out = append(out, p.pick("stand up", "StandUp "+c.GetLabel(), func() error {
				return undoCall(p, u.combat.StandUp, &playv1.StandUpRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey()})
			}))
		}
		if p.heroClass(c.GetCharacterId()) == "class:barbarian" {
			out = append(out, p.endRagePick(c))
		}
	}
	return out
}

func (p *undoPlayer) endRagePick(c *playv1.Combatant) undoPick {
	u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
	return p.pick("rage", "EndRage "+c.GetLabel(), func() error {
		return undoCall(p, u.combat.EndRage, &playv1.EndRageRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, IdempotencyKey: newKey()})
	})
}

func (p *undoPlayer) helpPicks(c *playv1.Combatant) []undoPick {
	others := slices.DeleteFunc(p.alliesOf(c), func(o *playv1.Combatant) bool { return o.GetId() == c.GetId() || o.GetDefeated() })
	ally, foe := one(p, others), one(p, p.foesOf(c))
	if ally == nil || foe == nil {
		return nil
	}
	kind := one(p, []playv1.HelpKind{playv1.HelpKind_HELP_KIND_ATTACK, playv1.HelpKind_HELP_KIND_CHECK})
	u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
	req := &playv1.HelpRequest{CampaignId: campaign, EncounterId: enc, CombatantId: id, Kind: kind, AllyId: ally.GetId()}
	if kind == playv1.HelpKind_HELP_KIND_ATTACK {
		req.TargetId = foe.GetId()
	} else {
		req.TaskKey = "skill:perception"
	}
	name := fmt.Sprintf("Help %s %s ally %s foe %s", c.GetLabel(), kind, ally.GetLabel(), p.label(req.GetTargetId()))
	return []undoPick{p.pick("help", name, func() error {
		r := proto.Clone(req).(*playv1.HelpRequest)
		r.IdempotencyKey = newKey()
		return undoCall(p, u.contests.Help, r)
	})}
}

func (p *undoPlayer) mountPicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		out = append(out, p.mountPicksOf(c)...)
	}
	return out
}

func (p *undoPlayer) mountPicksOf(c *playv1.Combatant) []undoPick {
	m := p.optionsOf(c).GetOptions().GetMount()
	u, campaign, enc, id := p.userOf(c), p.a.campaignID, p.e.GetId(), c.GetId()
	var out []undoPick
	for _, choice := range m.GetMounts() {
		if choice.GetRefusal() != rulesv1.MountRefusal_MOUNT_REFUSAL_UNSPECIFIED {
			continue
		}
		mount := choice.GetCombatantId()
		out = append(out, p.pick("mount", "MountCombatant "+c.GetLabel()+" > "+p.label(mount), func() error {
			return undoCall(p, u.combat.MountCombatant, &playv1.MountCombatantRequest{CampaignId: campaign, EncounterId: enc, RiderId: id, MountId: mount, IdempotencyKey: newKey()})
		}))
	}
	if m.GetMountedOnId() != "" {
		sq := one(p, m.GetLanding())
		out = append(out, p.pick("mount", fmt.Sprintf("DismountCombatant %s %d,%d", c.GetLabel(), sq.GetCol(), sq.GetRow()), func() error {
			return undoCall(p, u.combat.DismountCombatant, &playv1.DismountCombatantRequest{
				CampaignId: campaign, EncounterId: enc, RiderId: id, Col: sq.GetCol(), Row: sq.GetRow(), IdempotencyKey: newKey(),
			})
		}))
	}
	return out
}

// Wild Shape and the familiar's eyes, of the characters of the party.

func (p *undoPlayer) shapePicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		if p.owners[c.GetCharacterId()] == nil {
			continue
		}
		switch p.heroClass(c.GetCharacterId()) {
		case "class:druid":
			out = append(out, p.wildShapePicks(c)...)
		default:
			if slices.ContainsFunc(p.combatants(), func(o *playv1.Combatant) bool { return o.GetOwnerCharacterId() == c.GetCharacterId() }) {
				out = append(out, p.sightPick(c))
			}
		}
	}
	return out
}

func (p *undoPlayer) heroClass(id string) string {
	for _, h := range p.heroes {
		if h.id == id {
			return h.class
		}
	}
	return ""
}

func (p *undoPlayer) wildShapePicks(c *playv1.Combatant) []undoPick {
	u, campaign, char := p.userOf(c), p.a.campaignID, c.GetCharacterId()
	if c.GetWildShapeBeastKey() != "" {
		return []undoPick{p.pick("wild shape", "LeaveWildShape "+c.GetLabel(), func() error {
			return undoCall(p, u.play.LeaveWildShape, &playv1.LeaveWildShapeRequest{CampaignId: campaign, CharacterId: char, IdempotencyKey: newKey()})
		})}
	}
	res, err := u.characters.ListWildShapeForms(p.t.Context(), connect.NewRequest(&charactersv1.ListWildShapeFormsRequest{CampaignId: campaign, CharacterId: char}))
	if !p.read("ListWildShapeForms", err) {
		return nil
	}
	var beasts []string
	for _, f := range res.Msg.GetForms() {
		beasts = append(beasts, f.GetKey())
	}
	slices.Sort(beasts)
	var out []undoPick
	for _, beast := range sample(p, beasts, 3) {
		out = append(out, p.pick("wild shape", "AssumeWildShape "+c.GetLabel()+" "+beast, func() error {
			return undoCall(p, u.play.AssumeWildShape, &playv1.AssumeWildShapeRequest{CampaignId: campaign, CharacterId: char, BeastKey: beast, IdempotencyKey: newKey()})
		}))
	}
	return out
}

func (p *undoPlayer) sightPick(c *playv1.Combatant) undoPick {
	u, campaign, char := p.userOf(c), p.a.campaignID, c.GetCharacterId()
	if c.GetFamiliarSightCreatureId() != "" {
		return p.pick("familiar sight", "StopFamiliarSight "+c.GetLabel(), func() error {
			return undoCall(p, u.play.StopFamiliarSight, &playv1.StopFamiliarSightRequest{CampaignId: campaign, CharacterId: char, IdempotencyKey: newKey()})
		})
	}
	return p.pick("familiar sight", "StartFamiliarSight "+c.GetLabel(), func() error {
		return undoCall(p, u.play.StartFamiliarSight, &playv1.StartFamiliarSightRequest{CampaignId: campaign, CharacterId: char, IdempotencyKey: newKey()})
	})
}

// Creatures' limited actions and the zones of spells.

func (p *undoPlayer) creaturePicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		for _, a := range c.GetLimitedActions() {
			if a.GetAvailable() {
				out = append(out, p.creatureActionPick(c, a.GetActionKey()))
			}
		}
	}
	for _, z := range inOrder(p, p.e.GetZones()) {
		out = append(out, p.zonePicks(z)...)
	}
	return out
}

func (p *undoPlayer) creatureActionPick(c *playv1.Combatant, key string) undoPick {
	req := &playv1.UseCreatureActionRequest{CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(), ActionKey: key}
	name := fmt.Sprintf("UseCreatureAction %s %s", c.GetLabel(), key)
	foes := p.foesOf(c)
	if t := one(p, foes); t != nil && p.chance(0.5) {
		req.Area = &playv1.UseCreatureActionRequest_Origin{Origin: &playv1.SpellOrigin{Col: t.GetCol(), Row: t.GetRow()}}
		name += fmt.Sprintf(" at %d,%d", t.GetCol(), t.GetRow())
	} else if p.chance(0.5) {
		d := p.direction()
		req.Area = &playv1.UseCreatureActionRequest_Direction{Direction: d}
		name += fmt.Sprintf(" towards %d,%d", d.GetDx(), d.GetDy())
	}
	for _, t := range sample(p, foes, 1+p.rng.IntN(3)) {
		req.TargetIds = append(req.TargetIds, t.GetId())
		name += " > " + t.GetLabel()
	}
	u := p.userOf(c)
	return p.pick("creature action", name, func() error {
		r := proto.Clone(req).(*playv1.UseCreatureActionRequest)
		r.IdempotencyKey = newKey()
		return undoCall(p, u.combat.UseCreatureAction, r)
	})
}

func (p *undoPlayer) zonePicks(z *playv1.SpellZone) []undoPick {
	u := p.a.master
	if owner := p.byID(z.GetOwnerCombatantId()); owner != nil {
		u = p.userOf(owner)
	}
	campaign, enc, id := p.a.campaignID, p.e.GetId(), z.GetId()
	col, row := p.square()
	name := z.GetSpellKey() + " of " + p.label(z.GetOwnerCombatantId())
	return []undoPick{
		p.pick("zone", fmt.Sprintf("MoveSpellZone %s %d,%d", name, col, row), func() error {
			return undoCall(p, u.combat.MoveSpellZone, &playv1.MoveSpellZoneRequest{
				CampaignId: campaign, EncounterId: enc, ZoneId: id, Origin: &playv1.SpellOrigin{Col: col, Row: row}, IdempotencyKey: newKey(),
			})
		}),
		p.pick("zone", "EndSpellZone "+name, func() error {
			return undoCall(p, u.combat.EndSpellZone, &playv1.EndSpellZoneRequest{CampaignId: campaign, EncounterId: enc, ZoneId: id, IdempotencyKey: newKey()})
		}),
	}
}

// gearPicks equip and take off the weapons and the shield of the character on turn.
func (p *undoPlayer) gearPicks() []undoPick {
	var out []undoPick
	for _, c := range p.turnActors() {
		if p.owners[c.GetCharacterId()] == nil {
			continue
		}
		u, campaign, char := p.userOf(c), p.a.campaignID, c.GetCharacterId()
		k := undoClasses()[p.heroClass(char)]
		keys := slices.Clone(k.weapons)
		if k.shield {
			keys = append(keys, "equipment:shield")
		}
		key, on := one(p, keys), p.chance(0.5)
		out = append(out, p.pick("gear", fmt.Sprintf("SetEquipped %s %s %v", c.GetLabel(), key, on), func() error {
			return undoCall(p, u.characters.SetEquipped, &charactersv1.SetEquippedRequest{CampaignId: campaign, CharacterId: char, Key: key, Equipped: on})
		}))
	}
	return out
}
