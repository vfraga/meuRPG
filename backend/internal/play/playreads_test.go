package play

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The reads of the play scenarios' runner, by name.
// A read answers the fields it can be asked for as a map.
// The scenario names the fields it wants, and each must be equal.
// A read the table lacks fails its scenario.
// A read takes only the selectors it lists, and an unknown selector fails.

// observed is what a read saw: its fields by name.
type observed map[string]any

type readFunc func(p *playRun, sel map[string]any) observed

// playRead is a read and the selectors it takes.
type playRead struct {
	takes []string
	read  readFunc
}

var playReads = map[string]playRead{
	"result":           {nil, readResult},
	"attacks_left":     {[]string{"who"}, readAttacksLeft},
	"economy":          {[]string{"who", "which"}, readEconomy},
	"conditions":       {[]string{"who"}, readConditions},
	"movement":         {[]string{"who", "which"}, readMovement},
	"roll":             {[]string{"who", "kind", "index"}, readRoll},
	"damage":           {[]string{"target", "type"}, readDamage},
	"hit_points":       {[]string{"who", "which"}, playReadHitPoints},
	"defeated":         {[]string{"who"}, playReadDefeated},
	"condition_source": {[]string{"who", "condition"}, playReadConditionSource},
	"exhaustion":       {[]string{"who"}, playReadExhaustion},
	"effects":          {[]string{"who"}, playReadEffects},
	"concentration":    {[]string{"who"}, playReadConcentration},
	"position":         {[]string{"who"}, playReadPosition},
	"speed":            {[]string{"who", "kind"}, playReadSpeed},
	"terrain":          {[]string{"at"}, playReadTerrain},
	"move_cost":        {[]string{"who", "to"}, playReadMoveCost},
	"sees":             {[]string{"who", "target"}, playReadSees},
	"zone":             {[]string{"spell", "owner"}, playReadZone},
	"creature":         {[]string{"monster", "which", "kind", "key", "ability", "name"}, playReadCreature},
	"count":            {[]string{"who", "count", "which"}, playReadCount},
	"state":            {[]string{"who"}, playReadState},
	"death_saves":      {[]string{"who", "which"}, playReadDeathSaves},
	"door":             {[]string{"at"}, playReadDoor},
	"hidden":           {[]string{"who"}, playReadHidden},
	"armor_class":      {[]string{"who", "which", "index"}, playReadArmorClass},
	"hit_die":          {[]string{"who"}, playReadHitDie},
}

// playProblem is a wanted field a read did not have.
type playProblem struct{ read, text string }

func (p *playRun) observe(e scenariotest.PlayExpect) observed {
	read, ok := playReads[e.Read]
	if !ok {
		playFail("the runner does not read %s", e.Read)
	}
	for _, k := range slices.Sorted(maps.Keys(e.Sel)) {
		if !slices.Contains(read.takes, k) {
			playFail("read %s takes the selectors %v, not %s", e.Read, read.takes, k)
		}
	}
	return read.read(p, e.Sel)
}

// readsBefore takes the reads that want a change, before the act; the others are nil.
func (p *playRun) readsBefore(expects []scenariotest.PlayExpect) []observed {
	out := make([]observed, len(expects))
	for i, e := range expects {
		if _, wants := e.Want["change"]; wants {
			out[i] = p.observe(e)
		}
	}
	return out
}

// compare takes every read and lists the wanted fields it does not have.
func (p *playRun) compare(expects []scenariotest.PlayExpect, before []observed) []playProblem {
	var out []playProblem
	for i, e := range expects {
		got := p.observe(e)
		if before[i] != nil {
			got["change"] = changeOf(e, before[i], got)
		}
		out = append(out, wantedFields(e, got)...)
	}
	return out
}

func changeOf(e scenariotest.PlayExpect, before, after observed) int {
	was, ok1 := before["value"].(int)
	now, ok2 := after["value"].(int)
	if !ok1 || !ok2 {
		playFail("read %s has no number to take a change of", e.Read)
	}
	return now - was
}

// wantedFields lists the fields the expect wants that the read did not see so.
func wantedFields(e scenariotest.PlayExpect, got observed) []playProblem {
	var out []playProblem
	for _, field := range slices.Sorted(maps.Keys(e.Want)) {
		have, ok := got[field]
		if !ok || !sameJSONValue(have, e.Want[field]) {
			out = append(out, playProblem{e.Read, fmt.Sprintf("read %s %v: %s is %s, want %s", e.Read, e.Sel, field, playShow(have, ok), e.Want[field])})
		}
	}
	return out
}

func playShow(v any, ok bool) string {
	if !ok {
		return "not read"
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// sameJSONValue says whether the value, written as JSON, is the wanted one.
func sameJSONValue(have any, want json.RawMessage) bool {
	b, err := json.Marshal(have)
	if err != nil {
		return false
	}
	var x, y any
	if json.Unmarshal(b, &x) != nil || json.Unmarshal(want, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

func selString(sel map[string]any, key string) string {
	s, _ := sel[key].(string)
	return s
}

// combatant is a combatant of the combat as the master reads it.
func (p *playRun) combatant(label string) *playv1.Combatant {
	id := p.id(label)
	for _, c := range p.encounter().GetCombatants() {
		if c.GetId() == id {
			return c
		}
	}
	playFail("no combatant %q in the combat", label)
	return nil
}

func readResult(p *playRun, _ map[string]any) observed {
	if p.actErr == nil {
		return observed{"value": "accepted"}
	}
	return observed{"value": "refused", "reason": refusalReason(p.actErr)}
}

// refusalReason is the lower-case member of the blocked reason of whichever set sent the refusal, or the code's name.
func refusalReason(err error) string {
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok {
		return err.Error()
	}
	for _, d := range ce.Details() {
		if r := blockedMember(d); r != "" {
			return r
		}
	}
	return strings.ToLower(ce.Code().String())
}

func blockedMember(d *connect.ErrorDetail) string {
	msg, err := d.Value()
	if err != nil {
		return ""
	}
	m := msg.ProtoReflect()
	fd := m.Descriptor().Fields().ByName("reason")
	if !strings.HasSuffix(string(m.Descriptor().Name()), "Blocked") || fd == nil || fd.Enum() == nil {
		return ""
	}
	value := fd.Enum().Values().ByNumber(m.Get(fd).Enum())
	if value == nil {
		return ""
	}
	_, member, _ := strings.Cut(string(value.Name()), "_REASON_")
	return strings.ToLower(member)
}

func readAttacksLeft(p *playRun, sel map[string]any) observed {
	res := playCall(p, p.master.combat.GetTurnOptions, &playv1.GetTurnOptionsRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(selString(sel, "who")),
	})
	return observed{"value": int(res.GetOptions().GetEconomy().GetAttacksLeft())}
}

var economyFlags = map[string]func(*playv1.Combatant) bool{
	"action":             (*playv1.Combatant).GetActionUsed,
	"bonus_action":       (*playv1.Combatant).GetBonusActionUsed,
	"reaction":           (*playv1.Combatant).GetReactionUsed,
	"object_interaction": (*playv1.Combatant).GetObjectInteractionUsed,
}

func readEconomy(p *playRun, sel map[string]any) observed {
	flag, ok := economyFlags[selString(sel, "which")]
	if !ok {
		playFail("the runner does not read economy %q", selString(sel, "which"))
	}
	return observed{"value": flag(p.combatant(selString(sel, "who")))}
}

func readConditions(p *playRun, sel map[string]any) observed {
	if p.encID == "" {
		return observed{"value": p.characterConditions(selString(sel, "who"))}
	}
	keys := slices.Clone(p.combatant(selString(sel, "who")).GetConditions())
	slices.Sort(keys)
	if keys == nil {
		keys = []string{}
	}
	return observed{"value": keys}
}

var movementFields = map[string]func(*playv1.Combatant) int32{
	"used":  (*playv1.Combatant).GetMovementUsedDft,
	"left":  (*playv1.Combatant).GetMovementLeftDft,
	"speed": (*playv1.Combatant).GetSpeedDft,
}

func readMovement(p *playRun, sel map[string]any) observed {
	field, ok := movementFields[selString(sel, "which")]
	if !ok {
		playFail("the runner does not read movement %q", selString(sel, "which"))
	}
	return observed{"value": int(field(p.combatant(selString(sel, "who"))))}
}

// enumWord is the member of an enum as a scenario writes it: lower case, without the enum's prefix.
func enumWord(e fmt.Stringer, prefix string) string {
	return strings.ToLower(strings.TrimPrefix(e.String(), prefix))
}

// playRollKinds are the kinds of roll a read can take, each from the response of the act that rolled it.
var playRollKinds = map[string]readFunc{
	"attack": playReadRollOfAttack, "saving_throw": playReadSavingThrow, "ability_check": playReadAbilityCheck,
	"initiative": playReadInitiative, "death_save": playReadDeathSaveRoll,
}

func readRoll(p *playRun, sel map[string]any) observed {
	kind := selString(sel, "kind")
	read, ok := playRollKinds[kind]
	if !ok {
		playFail("the runner does not read a roll of kind %q", kind)
	}
	return read(p, sel)
}

// rollIndex is the index a roll read names, checked against the rolls the act made.
func rollIndex(sel map[string]any, made int, what string) int {
	index, _ := sel["index"].(float64)
	if index < 0 {
		playFail("the roll index %d is below 0", int(index))
	}
	if int(index) >= made {
		playFail("the act made %d %s rolls, none is number %d", made, what, int(index))
	}
	return int(index)
}

// playReadRollOfAttack reads the attack roll the act made, from the response of the call.
func playReadRollOfAttack(p *playRun, sel map[string]any) observed {
	index := rollIndex(sel, len(p.rolls), "attack")
	r := p.rolls[index]
	if who := selString(sel, "who"); r.GetAttackerId() != p.id(who) {
		playFail("the attack roll %d is not %s's", index, who)
	}
	d := r.GetD20()
	return observed{
		"faces": append([]int32{}, d.GetFaces()...), "modifier": int(d.GetModifier()), "total": int(d.GetTotal()),
		"mode": enumWord(r.GetMode(), "ROLL_MODE_"), "outcome": enumWord(r.GetOutcome(), "ATTACK_OUTCOME_"),
	}
}

// playReadSavingThrow reads the saving throw a target of the cast rolled, from the combat log as the master reads it.
// The response of the cast shows the caster's player no dice of a creature's save.
func playReadSavingThrow(p *playRun, sel map[string]any) observed {
	who := selString(sel, "who")
	if p.encID == "" {
		playFail("a saving throw is read in a combat")
	}
	var saves []*playv1.SaveResult
	for _, e := range p.actEntries() {
		for _, t := range e.GetSpell().GetTargets() {
			if t.GetTargetLabel() == who && t.GetSave() != nil {
				saves = append(saves, t.GetSave())
			}
		}
	}
	r := saves[rollIndex(sel, len(saves), "saving throw")]
	d := r.GetRoll()
	if d == nil {
		playFail("the save of %s shows no roll (automatic or sculpted: %v, %v)", who, r.GetAutoFailed(), r.GetSculpted())
	}
	return observed{
		"faces": append([]int32{}, d.GetFaces()...), "modifier": int(d.GetModifier()), "total": int(d.GetTotal()),
		"mode": enumWord(r.GetMode(), "ROLL_MODE_"), "outcome": enumWord(r.GetOutcome(), "SAVE_OUTCOME_"), "dc": int(r.GetDc()),
	}
}

// playReadAbilityCheck reads the Dexterity (Stealth) check of a Hide, from the response of the call.
func playReadAbilityCheck(p *playRun, sel map[string]any) observed {
	checks := rollsOf(p.checks, selString(sel, "who"))
	r := checks[rollIndex(sel, len(checks), "ability check")]
	return observed{
		"faces": append([]int32{}, r.GetFaces()...), "modifier": int(r.GetModifier()), "total": int(r.GetTotal()),
		"mode": enumWord(r.GetMode(), "ROLL_MODE_KIND_"),
	}
}

// playReadInitiative reads only the combatant's initiative bonus: the faces are the runner's own pick.
func playReadInitiative(p *playRun, sel map[string]any) observed {
	if _, ok := sel["index"]; ok {
		playFail("an initiative read takes no index")
	}
	return observed{"modifier": int(p.combatant(selString(sel, "who")).GetInitiativeBonus())}
}

// playReadDeathSaveRoll reads the death save the act rolled, from the response of the call.
func playReadDeathSaveRoll(p *playRun, sel map[string]any) observed {
	saves := rollsOf(p.saves, selString(sel, "who"))
	r := saves[rollIndex(sel, len(saves), "death save")]
	d := r.GetRoll()
	return observed{
		"faces": append([]int32{}, d.GetFaces()...), "modifier": int(d.GetModifier()), "total": int(d.GetTotal()),
		"outcome": enumWord(r.GetOutcome(), "DEATH_SAVE_OUTCOME_"), "successes": int(r.GetSuccesses()), "failures": int(r.GetFailures()),
	}
}

// logEntries are the entries of the combat log as the master reads it.
func (p *playRun) logEntries() []*playv1.CombatLogEntry {
	log := playCall(p, p.master.combat.ListCombatLog, &playv1.ListCombatLogRequest{CampaignId: p.camp, EncounterId: p.encID})
	var out []*playv1.CombatLogEntry
	for _, round := range log.GetRounds() {
		out = append(out, round.GetEntries()...)
	}
	return out
}

// markLog remembers the log entries that exist before the act.
func (p *playRun) markLog() {
	p.logSeen = map[string]bool{}
	if p.encID == "" {
		return
	}
	for _, e := range p.logEntries() {
		p.logSeen[e.GetId()] = true
	}
}

// actEntries are the log entries the act made, oldest first.
func (p *playRun) actEntries() []*playv1.CombatLogEntry {
	var out []*playv1.CombatLogEntry
	for _, e := range p.logEntries() {
		if !p.logSeen[e.GetId()] {
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(a, b *playv1.CombatLogEntry) int { return a.GetAt().AsTime().Compare(b.GetAt().AsTime()) })
	return out
}

// damagesOf are the damage lines an entry holds against the target: the entry's own, then those of the targets of a cast.
func damagesOf(e *playv1.CombatLogEntry, target string) []*playv1.CombatLogDamage {
	var lines []*playv1.CombatLogDamage
	if e.GetTargetLabel() == target {
		lines = append(lines, e.GetDamage())
	}
	for _, t := range e.GetSpell().GetTargets() {
		if t.GetTargetLabel() == target {
			lines = append(append(lines, t.GetDamage()), t.GetMoreDamages()...)
		}
	}
	return lines
}

// damageLinesOf are the damage lines against the target that the act made, an attack's or a cast's, oldest first.
// A healing line is not damage.
func (p *playRun) damageLinesOf(target string) []*playv1.CombatLogDamage {
	var found []*playv1.CombatLogDamage
	for _, e := range p.actEntries() {
		for _, d := range damagesOf(e, target) {
			if d != nil && !d.GetHealing() {
				found = append(found, d)
			}
		}
	}
	if len(found) == 0 {
		playFail("the act made no damage to %s in the combat log", target)
	}
	return found
}

func readDamage(p *playRun, sel map[string]any) observed {
	return readDamageLines(p.damageLinesOf(selString(sel, "target")), selString(sel, "type"))
}

// readDamageLines reads the damage lines the act made against one target.
// A read without a type needs a single line, and a read of a type needs a single part or line that holds it.
func readDamageLines(lines []*playv1.CombatLogDamage, typ string) observed {
	if typ == "" {
		if len(lines) != 1 {
			playFail("the act made %d damage lines to the target: read the damage with a type", len(lines))
		}
		d := lines[0]
		return observed{"rolled": int(d.GetRoll().GetTotal()), "amount": int(d.GetAmount())}
	}
	var held []observed
	for _, d := range lines {
		held = append(held, damageOfType(d, typ)...)
	}
	switch len(held) {
	case 0:
		return observed{"absent": true}
	case 1:
		return held[0]
	}
	playFail("%d parts or lines of the damage hold %s: read the damage without a type", len(held), typ)
	return nil
}

// damageOfType answers a type read of one damage line: one answer for each part or whole line that holds the type.
func damageOfType(d *playv1.CombatLogDamage, typ string) []observed {
	if len(d.GetParts()) == 0 {
		if o := wholeDamageOfType(d, typ); o["absent"] == nil {
			return []observed{o}
		}
		return nil
	}
	var held []observed
	for _, part := range d.GetParts() {
		if part.GetDamageTypeKey() == typ {
			held = append(held, partOfType(part, d.GetSteps(), typ))
		}
	}
	return held
}

// wholeDamageOfType answers a type read of a damage of one part, from its roll and its type.
func wholeDamageOfType(d *playv1.CombatLogDamage, typ string) observed {
	if d.GetDamageTypeKey() != typ {
		return observed{"absent": true}
	}
	rolled := 0
	for _, f := range d.GetRoll().GetFaces() {
		rolled += int(f)
	}
	return withStep(observed{"rolled": rolled, "flat": int(d.GetRoll().GetModifier())}, d.GetSteps(), typ)
}

func partOfType(part *playv1.DamagePartRoll, steps []*playv1.DamageStep, typ string) observed {
	return withStep(observed{"rolled": int(part.GetSum()), "flat": int(part.GetFlat())}, steps, typ)
}

// withStep adds the step the damage of the type went through, when one did.
func withStep(o observed, steps []*playv1.DamageStep, typ string) observed {
	for _, s := range steps {
		if s.GetDamageTypeKey() == typ {
			o["step"], o["before"], o["after"] = enumWord(s.GetKind(), "DAMAGE_STEP_KIND_"), int(s.GetBefore()), int(s.GetAfter())
			break
		}
	}
	return o
}
