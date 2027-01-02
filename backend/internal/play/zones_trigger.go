package play

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/dice"
	"github.com/PuraFome/meuRPG/backend/internal/play/against"
	"github.com/PuraFome/meuRPG/backend/internal/play/contestrule"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// What a zone does to the creature it catches: the saving throw and the damage of the spell, through
// the paths the cast and the effects that last already use. The creature makes the spell's saving
// throw as a cast makes it for a target (spellSave); the damage is a pending damage like the one an
// effect's trigger opens (an NPC takes it at once, a player's character waits for the master), halved
// when the save is passed, and the concentration check of the damage runs as for any damage.

// The reasons a zone caught a creature, as the event keeps them.
const (
	zoneWhyEnter = "zone_enter"
	zoneWhyStart = "zone_start"
	zoneWhyCast  = "zone_cast" // standing in the area when the spell was cast
	zoneWhyEnd   = "zone_end"  // ended its turn inside
	zoneWhyMove  = "zone_move" // traveled through the area (Spike Growth)
	zoneWhyRAM   = "zone_ram"  // the sphere was rolled into it (Flaming Sphere)
)

// eventZoneTriggered is a creature caught by a spell's area, eventZoneMoved the area changing place
// (Moonbeam moved, Cloudkill drifting), eventZoneMembersSet who is in it edited; all carry a lastingEvent.
const (
	eventZoneTriggered  = "spell_zone_triggered"
	eventZoneMoved      = "spell_zone_moved"
	eventZoneMembersSet = "spell_zone_members_set"
)

// caughtKinds are the actions that carry a creature into an area: their event keeps what the area did (keepCaught).
var caughtKinds = []string{eventCombatantMoved, eventCombatantMounted, eventCombatantDismounted, eventSpellCast, eventHitRider}

// zoneCatch is one creature a zone catches now.
type zoneCatch struct {
	z     *zone
	who   playdb.Combatant
	why   string
	mark  string
	round int32
	// made is the event of the cast the catch belongs to (a catch at the cast): what the catch changes is
	// written into it, so that the undo of the cast puts it back. nil for a catch outside a cast.
	made *actionEvent
	// times is how many times the damage dice count; 0 counts them once.
	times int
}

// spares says the zone leaves the creature alone: the caster and the caster's allies for the zones
// that spare them.
func (z *zone) spares(owner, who playdb.Combatant) bool {
	return z.def.SparesAllies && (who.ID == owner.ID || who.Side == owner.Side)
}

// asks says the zone catches a creature for this reason: it was inside at the cast, it came in, it began
// its turn inside, it ended its turn inside, or the sphere ran into it.
func (z *zone) asks(why string) bool {
	switch why {
	case zoneWhyStart:
		return z.def.OnStart
	case zoneWhyCast:
		return z.def.OnCast
	case zoneWhyEnd:
		return z.def.OnTurnEnd
	case zoneWhyRAM:
		return z.def.NearFt > 0
	}
	return z.def.OnEnter
}

// catches reports whether the creature is one the zone can catch: in the fight's space (on the map, or a combat without
// one), standing, not spared and not yet hit on this turn.
func (z *zone) catches(owner, who playdb.Combatant, mark string) bool {
	return (z.members != nil || placed(who)) && !who.Defeated && !z.spares(owner, who) && !z.hitOn(who.ID, mark)
}

// asksNoSave says the catch asks no saving throw.
// A wall asks its saving throw only of who stands in it at the cast.
func (z *zone) asksNoSave(why string) bool {
	return z.row.SaveAbility == "" || (z.def.Kind == zonedef.Wall && why != zoneWhyCast)
}

// catchZone catches a creature in a zone: it writes that the zone hit it on this turn, makes its saving
// throw and deals what the spell says.
func (s *Service) catchZone(ctx context.Context, c *combatTx, cs []playdb.Combatant, k zoneCatch) error {
	owner, ok := combatantByID(cs, k.z.row.OwnerID)
	if !ok || !k.z.asks(k.why) || !k.z.catches(owner, k.who, k.mark) {
		return nil
	}
	if proceed, err := s.markCaught(ctx, c, cs, k, owner); err != nil || !proceed {
		return err
	}
	if k.z.asksNoSave(k.why) {
		return s.catchWithoutSave(ctx, c, k, owner)
	}
	asked, err := s.asksTheSave(ctx, c, k.who)
	if err != nil {
		return err
	}
	if asked {
		return s.askZoneSave(ctx, c, cs, k, owner) // the creature is asked (zones_save.go)
	}
	return s.resolveCatch(ctx, c, cs, k, owner)
}

// markCaught writes that the zone hit the creature on this turn and does what the zone does before the save (the
// slowing). It says whether the catch goes on: a creature the web holds or has a save for already is not asked twice,
// and one immune to poison succeeds the retching save by itself.
func (s *Service) markCaught(ctx context.Context, c *combatTx, cs []playdb.Combatant, k zoneCatch, owner playdb.Combatant) (bool, error) {
	if k.z.def.Kind == zonedef.Restrain {
		if held, err := s.heldByZone(ctx, c, k.z, owner, k.who); err != nil || held {
			return false, err
		}
	}
	// A feature's answer that asked a save or slowed is undone only with what it keeps of the catch (undoableRiderAnswer).
	c.areaTouched = c.areaTouched || !k.z.asksNoSave(k.why) || k.z.def.Slows
	if err := shootCaught(ctx, c, slices.Contains(caughtKinds, c.kind)); err != nil {
		return false, err
	}
	if err := k.z.markHit(ctx, c, k.who.ID, k.mark); err != nil {
		return false, err
	}
	if k.z.def.Kind == zonedef.Retch {
		if immune, err := s.immuneToRetching(ctx, c, k.who); err != nil || immune {
			return false, err // nothing is asked
		}
	}
	if k.z.def.Slows && k.z.members == nil { // without a map the membership slows (withZoneSlow)
		if err := s.slowInZone(ctx, c, cs, k.z, owner, k.who); err != nil {
			return false, err
		}
	}
	return true, nil
}

// asksTheSave says the zone asks the creature for its saving throw instead of rolling it at once: a player's
// character rolls its own, and an NPC with Legendary Resistance and a use left is the master's to roll, so that the
// master may turn a failed save into a success (combat_legendary_resist.go). Every other NPC is rolled by the server.
func (s *Service) asksTheSave(ctx context.Context, c *combatTx, who playdb.Combatant) (bool, error) {
	if who.Kind == kindPlayer {
		return true, nil
	}
	resist, err := s.resistancesOf(ctx, c, []playdb.Combatant{who})
	return resist[who.ID].left > 0, err
}

// resolveCatch is the saving throw of a creature the zone caught, what it brings and its line.
func (s *Service) resolveCatch(ctx context.Context, c *combatTx, cs []playdb.Combatant, k zoneCatch, owner playdb.Combatant) error {
	hit, err := s.zoneSave(ctx, c, cs, k.z, owner, k.who)
	if err != nil {
		return err
	}
	dealt, err := s.applyZone(ctx, c, cs, k, owner, hit.Save != nil && hit.Save.Saved, &hit)
	if err != nil {
		return err
	}
	if k.made != nil { // a catch at the cast: the cast records every creature it caught, whatever its save
		k.made.Hits = append(k.made.Hits, hit)
	}
	writeZoneCaught(c, k, owner, hit, dealt)
	if dealt.landed {
		// What the damage opens on a creature the owner's player does not see holds nothing, as its save would.
		late, roller := c.lateAnswer, c.roller
		c.lateAnswer, c.roller = true, owner.ID
		err = s.afterDamage(ctx, c, k.who, damageLanded{dealer: owner.ID, key: k.z.row.SpellKey, pending: dealt.pending, hit: dealt.hit})
		c.lateAnswer, c.roller = late, roller
		return err
	}
	return nil
}

// applyZone does what the zone does to a creature that made its save or did not: the damage of the
// spells that burn, the restraint of the web.
func (s *Service) applyZone(ctx context.Context, c *combatTx, cs []playdb.Combatant, k zoneCatch, owner playdb.Combatant, saved bool, h *castHit) (zoneDamageDealt, error) {
	switch {
	case k.z.def.Burns():
		return s.dealZoneDamage(ctx, c, k, saved)
	case saved:
	case k.z.def.Kind == zonedef.Retch:
		return zoneDamageDealt{}, s.retchOnTheTurn(ctx, c, k.who)
	case k.z.def.Kind == zonedef.Prone:
		return zoneDamageDealt{}, s.knockProne(ctx, c, k, h)
	default:
		return zoneDamageDealt{}, s.restrainInZone(ctx, c, cs, k, owner)
	}
	return zoneDamageDealt{}, nil
}

// zoneSave makes the creature's saving throw against the zone's spell, as a cast does for a target.
func (s *Service) zoneSave(ctx context.Context, c *combatTx, cs []playdb.Combatant, z *zone, owner, who playdb.Combatant) (castHit, error) {
	m := authz.Membership{CampaignID: c.session.CampaignID, Role: authz.RoleMaster}
	modes, err := s.spellModes(ctx, c, m, combatViewer{master: true}, cs, owner, nil, "")
	if err != nil {
		return castHit{}, err
	}
	sp := link.Spell{Key: z.row.SpellKey, SaveAbility: z.row.SaveAbility, SaveOnSuccess: "half", SaveDC: int(z.row.SaveDc)}
	hit := castHit{Target: who.ID}
	if err := s.spellSave(ctx, c, m, sp, owner, who, coverView{}, &hit, modes); err != nil {
		return castHit{}, err
	}
	return hit, nil
}

// zoneDamageDealt is the damage a zone dealt to a creature.
type zoneDamageDealt struct {
	amount  int32
	dtype   string
	pending playdb.PendingDamage
	hit     damageHit
	landed  bool
}

// dealZoneDamage rolls the damage of the zone, halves it for a creature that passed its save and lands
// it as the damage of an effect lands.
func (s *Service) dealZoneDamage(ctx context.Context, c *combatTx, k zoneCatch, saved bool) (zoneDamageDealt, error) {
	f, ok := rules.ParseDice(k.z.row.DamageDice)
	if !ok || f.Count < 1 {
		return zoneDamageDealt{}, nil
	}
	roll, err := dice.Roll(s.roller, dice.Expr{Count: f.Count, Sides: f.Sides, Modifier: f.Bonus})
	if err != nil {
		return zoneDamageDealt{}, fmt.Errorf("roll a zone's damage: %w", err)
	}
	total := roll.Total
	if saved {
		total /= 2
	}
	d, err := s.settleDamage(ctx, c, k.who, k.z.row.DamageType, clamp32(total, 0, math.MaxInt32))
	if err != nil {
		return zoneDamageDealt{}, err
	}
	status, resolved := pendingRolled, (*time.Time)(nil)
	if holdsHP(k.who) {
		status, resolved = pendingApplied, &c.now
	}
	p, err := c.q.InsertEffectPendingDamage(ctx, playdb.InsertEffectPendingDamageParams{
		EncounterID: c.enc.ID, TargetID: k.who.ID, Status: status, DiceCount: clamp32(f.Count, 0, 100), DiceSides: clamp32(f.Sides, 0, 100),
		DiceBonus: clamp32(f.Bonus, -1000, 1000), DamageType: k.z.row.DamageType, Faces: faces32(roll.Faces), Amount: &d.amount,
		RollTotal: new(conv.Int32(roll.Total)), CreatedAt: c.now, ResolvedAt: resolved, EffectSourceKey: &k.z.row.SpellKey,
	})
	if err != nil {
		return zoneDamageDealt{}, fmt.Errorf("open the zone's damage: %w", err)
	}
	hit, _, err := s.landSettled(ctx, c, p, &k.who, d)
	if err != nil {
		return zoneDamageDealt{}, err
	}
	amount := d.amount
	if d.steps.Changed { // a character's damage waits for the master: the line has what it takes as it stands
		amount, hit.Shown = d.steps.Amount, d.raw
	}
	return zoneDamageDealt{amount: amount, dtype: k.z.row.DamageType, pending: p, hit: hit, landed: hit.Applied}, nil
}

// writeZoneCaught writes the line of a creature caught by a zone: why, the saving throw, and the damage.
func writeZoneCaught(c *combatTx, k zoneCatch, owner playdb.Combatant, hit castHit, dealt zoneDamageDealt) {
	l := &lastingEvent{Key: k.z.row.SpellKey, Change: "failed", Targets: []string{k.who.ID}, Caster: owner.ID, Reason: k.why, Ability: k.z.row.SaveAbility, Amount: dealt.amount, Shown: dealt.hit.Shown, DType: dealt.dtype}
	if sv := hit.Save; sv != nil {
		l.D20, l.Total, l.DC = sv.D20, sv.Total, sv.DC
		if sv.Saved {
			l.Change = "saved"
		}
	}
	ev := actionEvent{
		Round: k.round, Secret: owner.Hidden || k.who.Hidden, Actor: owner.ID, Target: k.who.ID, Key: k.z.row.SpellKey,
		Pending: dealt.pending.ID, Lasting: l,
	}
	if hit.Save != nil {
		ev.countedRoll = hit.Save.countedRoll
	}
	if dealt.landed {
		ev.Applied, ev.Before, ev.After = dealt.hit.Applied, dealt.hit.Before, dealt.hit.After
	}
	c.queueZone(eventZoneTriggered, ev)
}

// heldByZone says the zone's spell already holds the creature or keeps a saving throw for it: it carries an
// effect of this spell.
func (s *Service) heldByZone(ctx context.Context, c *combatTx, z *zone, owner, who playdb.Combatant) (bool, error) {
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return false, fmt.Errorf("list the effects: %w", err)
	}
	return slices.ContainsFunc(rows, func(st playdb.CombatantState) bool {
		key := conv.OrZero(st.SourceKey)
		return st.CombatantID == who.ID && conv.OrZero(st.SourceID) == owner.ID && (key == z.row.SpellKey || key == z.def.RestrainKey)
	}), nil
}

// immuneToRetching says the creature is immune to what Stinking Cloud's gas does: to poison damage or to the poisoned
// condition (the SRD data has no "does not need to breathe").
func (s *Service) immuneToRetching(ctx context.Context, c *combatTx, who playdb.Combatant) (bool, error) {
	mods, err := s.roster.DamageModifiers(ctx, c.tx, c.session.CampaignID, who.CharacterID, conv.OrZero(who.MonsterKey))
	if err != nil {
		return false, err
	}
	if combat.AdjustForType(poisonProbe, against.PoisonDamage, mods) == 0 {
		return true, nil
	}
	immune, err := c.immuneToCondition(ctx, who, contestrule.CondPoisoned)
	if isCreature(who) && connect.CodeOf(err) == connect.CodeNotFound {
		return false, nil // a creature the content does not know has no stat block to be immune by
	}
	return immune, err
}

// poisonProbe is an amount of poison damage large enough that only an immunity takes all of it away.
const poisonProbe = 100

// retchOnTheTurn uses up the action of the creature's turn: it spends it retching.
func (s *Service) retchOnTheTurn(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	if err := c.q.SetCombatantEconomy(ctx, playdb.SetCombatantEconomyParams{
		ID: who.ID, ActionUsed: true, BonusActionUsed: who.BonusActionUsed, ReactionUsed: who.ReactionUsed, Dashed: who.Dashed,
	}); err != nil {
		return fmt.Errorf("spend the action: %w", err)
	}
	return nil
}

// knockProne knocks a creature prone: it stays so until it stands up. The condition it had before goes into h,
// for the undo.
func (s *Service) knockProne(ctx context.Context, c *combatTx, k zoneCatch, h *castHit) error {
	return s.giveCondition(ctx, c, k.who, contestrule.CondProne, h)
}

// restrainInZone restrains a creature that failed its save against the zone, with the zone's effect, as the
// failed save at the start of the turn of the web's effect does.
func (s *Service) restrainInZone(ctx context.Context, c *combatTx, cs []playdb.Combatant, k zoneCatch, owner playdb.Combatant) error {
	z, who := k.z, k.who
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	key := z.def.RestrainKey
	def, ok := content.CombatEffect(key)
	immune, err := c.immuneToCondition(ctx, who, condRestrained)
	if err != nil || immune || !ok {
		return err
	}
	made, err := s.addEffects(ctx, c, cs, effectSpec{
		key: key, sourceKind: "spell", def: def, caster: &owner, group: z.row.CastID, targets: []playdb.Combatant{who},
		dur: durationSpec{Kind: def.Duration.Kind}, concentration: z.row.Concentration, dc: &z.row.SaveDc,
	})
	if err != nil {
		return err
	}
	if k.made != nil { // in a cast: the cast's own event keeps the effects, for its undo
		keepCastEffects(k.made, key, made)
		return nil
	}
	if k.why == zoneWhyCast { // the answer of a creature caught at the cast: the cast's undo takes the effect away by its group
		return nil
	}
	return s.addedEvent(ctx, c, cs, made, key)
}

// zoneLine is an event a zone leaves, held until the change's own event is written.
type zoneLine struct {
	kind string
	ev   actionEvent
}

// queueZone holds the event of a zone for the end of the change.
func (c *combatTx) queueZone(kind string, ev actionEvent) {
	c.zoneOut = append(c.zoneOut, zoneLine{kind: kind, ev: ev})
}

// flushZoneLines writes the events the zones left, in order, after the change's own.
func flushZoneLines(ctx context.Context, c *combatTx) error {
	lines := c.zoneOut
	c.zoneOut = nil
	for _, l := range lines {
		if err := insertEvent(ctx, c, l.kind, &c.actorUserID, nil, l.ev); err != nil {
			return err
		}
	}
	return nil
}

// spiritGuardiansSlowedKey is the effect that halves the speed of a creature the aura caught, for its turn.
const spiritGuardiansSlowedKey = "effect:spirit-guardians-slowed"

// slowInZone halves the speed of a creature the zone caught, until the end of its turn (SRD 5.1, Spirit
// Guardians: the speed is halved in the area; the app holds it for the turn the creature is caught on).
func (s *Service) slowInZone(ctx context.Context, c *combatTx, cs []playdb.Combatant, z *zone, owner, who playdb.Combatant) error {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	def, ok := content.CombatEffect(spiritGuardiansSlowedKey)
	if !ok {
		return nil
	}
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	if slices.ContainsFunc(rows, func(st playdb.CombatantState) bool {
		return st.CombatantID == who.ID && conv.OrZero(st.SourceKey) == spiritGuardiansSlowedKey
	}) {
		return nil
	}
	made, err := s.addEffects(ctx, c, cs, effectSpec{
		key: spiritGuardiansSlowedKey, sourceKind: "spell", def: def, caster: &owner, group: z.row.CastID, targets: []playdb.Combatant{who},
		dur: durationSpec{Kind: def.Duration.Kind},
	})
	if err != nil {
		return err
	}
	return s.addedEvent(ctx, c, cs, made, spiritGuardiansSlowedKey)
}

// keepCastEffects writes the effects a catch at the cast put on creatures into the event of the cast.
func keepCastEffects(made *actionEvent, key string, rows []playdb.CombatantState) {
	if made.Lasting == nil {
		made.Lasting = &lastingEvent{Key: key, Change: "added"}
	}
	for _, r := range rows {
		made.Lasting.Targets = append(made.Lasting.Targets, r.CombatantID)
		made.Lasting.Effects = append(made.Lasting.Effects, r.ID)
	}
}

// carrierOf is the mount a rider goes on, or the creature itself: the one that touches the ground or not.
func carrierOf(cs []playdb.Combatant, who playdb.Combatant) playdb.Combatant {
	if who.MountedOnID != nil {
		if mount, ok := combatantByID(cs, *who.MountedOnID); ok {
			return mount
		}
	}
	return who
}

// spikeCatch hurts a creature for each step on which it had a square in a Spike Growth.
// Nobody is spared, and the same creature is hurt again on every move.
// A flier is not: it moves over the ground, as the ground's difficult terrain costs it nothing.
func (s *Service) spikeCatch(ctx context.Context, c *combatTx, z *zone, st zoneStep) error {
	n := st.SquaresIn(z.has)
	if n == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	who, ok := combatantByID(cs, st.Who)
	owner, okOwner := combatantByID(cs, z.row.OwnerID)
	if !ok || !okOwner || !placed(who) || who.Defeated || moverOf(carrierOf(cs, who)).Flier {
		return nil
	}
	return s.catchWithoutSave(ctx, c, zoneCatch{z: z, who: who, why: zoneWhyMove, round: c.enc.Round, times: n}, owner)
}

// spikesOnSpend is Spike Growth without a map: a member that spends movement, and the member that rides it, takes the
// dice once for each whole 5 feet of the distance of the spend, in one damage. A creature in the air takes none.
func (s *Service) spikesOnSpend(ctx context.Context, c *combatTx, cs []playdb.Combatant, mover playdb.Combatant, distanceDFt int) error {
	times := distanceDFt / (grid.FeetPerSquare * dftPerFt)
	if times == 0 {
		return nil
	}
	zs, err := listZones(ctx, c)
	if err != nil {
		return err
	}
	movers := []playdb.Combatant{mover}
	if rider := riderOf(cs, mover.ID); rider != nil {
		movers = append(movers, *rider)
	}
	movers = slices.DeleteFunc(movers, func(o playdb.Combatant) bool { return o.Defeated || moverOf(carrierOf(cs, o)).Flier })
	for _, z := range slices.DeleteFunc(zs, func(z *zone) bool { return z.members == nil || z.def.Kind != zonedef.Spikes }) {
		owner, ok := combatantByID(cs, z.row.OwnerID)
		if !ok {
			continue
		}
		for _, who := range slices.DeleteFunc(slices.Clone(movers), func(o playdb.Combatant) bool { return !z.inside(cs, o) }) {
			k := zoneCatch{z: z, who: who, why: zoneWhyMove, round: c.enc.Round, times: times}
			if err := s.catchWithoutSave(ctx, c, k, owner); err != nil {
				return err
			}
		}
	}
	return nil
}

// withZoneSlow halves the speed of each creature an aura that slows (Spirit Guardians) holds in a combat without a map,
// once, and never of one it spares. It is read from the membership and never stored: the slice is a copy where it changes.
func withZoneSlow(cs []playdb.Combatant, zs []*zone) []playdb.Combatant {
	out := cs
	for i, c := range cs {
		slows := func(z *zone) bool {
			owner, ok := combatantByID(cs, z.row.OwnerID)
			return ok && z.members != nil && z.def.Slows && z.inside(cs, c) && !z.spares(owner, c)
		}
		if !slices.ContainsFunc(zs, slows) {
			continue
		}
		if &out[0] == &cs[0] {
			out = slices.Clone(cs)
		}
		if out[i].EffectSpeedPct <= 0 {
			out[i].EffectSpeedPct = 100
		}
		out[i].EffectSpeedPct /= 2
	}
	return out
}

// slowedHere are the combatants with the speeds a combat without a map leaves them (withZoneSlow), for a change that
// spends movement.
func slowedHere(ctx context.Context, c *combatTx, cs []playdb.Combatant) ([]playdb.Combatant, error) {
	if !isTheatre(c.enc) {
		return cs, nil
	}
	zs, err := listZones(ctx, c)
	if err != nil {
		return nil, err
	}
	return withZoneSlow(cs, zs), nil
}
