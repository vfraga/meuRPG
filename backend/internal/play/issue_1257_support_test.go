package play

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The helpers of the tests of the master's warning (#1257 and the issues that use it).

const (
	npcMage = "Mago Sombrio"
	// warningDetail is the type of the detail of the master's warning.
	warningDetail = "meurpg.play.v1.MasterRuleWarning"
)

const (
	ruleSpellRange  = playv1.MasterRule_MASTER_RULE_SPELL_RANGE
	ruleReach       = playv1.MasterRule_MASTER_RULE_REACH
	ruleTotalCover  = playv1.MasterRule_MASTER_RULE_TOTAL_COVER
	ruleActionUsed  = playv1.MasterRule_MASTER_RULE_ACTION_USED
	ruleTargetCount = playv1.MasterRule_MASTER_RULE_TARGET_COUNT
)

// brk is one break the warning names; target is an id, empty when the rule is about no target.
func brk(rule playv1.MasterRule, missingFt int32, target string) *playv1.MasterRuleBreak {
	return &playv1.MasterRuleBreak{Rule: rule, MissingFt: missingFt, TargetId: target}
}

// overCount is the break of a call with more targets, or rays, than the spell takes.
func overCount(limit int32) *playv1.MasterRuleBreak {
	return &playv1.MasterRuleBreak{Rule: ruleTargetCount, Limit: limit}
}

// rulesOf is each rule of the breaks once, in the order of the enum.
func rulesOf(breaks []*playv1.MasterRuleBreak) []playv1.MasterRule {
	var out []playv1.MasterRule
	for _, b := range breaks {
		out = append(out, b.GetRule())
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func sortBreaks(b []*playv1.MasterRuleBreak) {
	slices.SortFunc(b, func(x, y *playv1.MasterRuleBreak) int {
		return cmp.Or(cmp.Compare(x.GetRule(), y.GetRule()), cmp.Compare(x.GetTargetId(), y.GetTargetId()))
	})
}

// warningOf is the master's warning a failed_precondition carries.
func warningOf(t *testing.T, call string, err error) proto.Message {
	t.Helper()
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok || ce.Code() != connect.CodeFailedPrecondition {
		t.Fatalf("%s error = %v, want the master's warning (failed_precondition)", call, err)
	}
	var got []string
	for _, d := range ce.Details() {
		if d.Type() != warningDetail {
			got = append(got, d.Type())
			continue
		}
		m, derr := d.Value()
		if derr != nil {
			t.Fatalf("%s: read the detail: %v", call, derr)
		}
		return m
	}
	t.Fatalf("%s is refused with the details %v (%v), want %s", call, got, err, warningDetail)
	return nil
}

// wantSomeWarning checks the master's warning without its content.
func wantSomeWarning(t *testing.T, call string, err error) {
	t.Helper()
	warningOf(t, call, err)
}

// wantMasterWarned checks the warning names exactly these breaks, and each of their rules once in the order of the enum.
func wantMasterWarned(t *testing.T, call string, err error, breaks ...*playv1.MasterRuleBreak) {
	t.Helper()
	got, ok := warningOf(t, call, err).(*playv1.MasterRuleWarning)
	if !ok {
		t.Fatalf("%s: the detail is not a MasterRuleWarning", call)
	}
	got = proto.CloneOf(got)
	want := &playv1.MasterRuleWarning{Rules: rulesOf(breaks), Breaks: slices.Clone(breaks)}
	sortBreaks(got.Breaks)
	sortBreaks(want.Breaks)
	if !proto.Equal(got, want) {
		t.Errorf("%s warning = %v, want %v", call, got, want)
	}
}

// wantOnlyRule checks the warning names this rule alone.
func wantOnlyRule(t *testing.T, call string, err error, rule playv1.MasterRule) {
	t.Helper()
	got, ok := warningOf(t, call, err).(*playv1.MasterRuleWarning)
	if !ok || !slices.Equal(got.GetRules(), []playv1.MasterRule{rule}) {
		t.Errorf("%s warning = %v, want %v alone", call, got, rule)
	}
}

// ruleCall makes the call under test with these rules in confirmed_rules.
type ruleCall func(confirmed ...playv1.MasterRule) error

// warned is a call that breaks rules: who acts (empty outside a combat), the call and what the warning names.
type warned struct {
	actor  string
	call   ruleCall
	breaks []*playv1.MasterRuleBreak
	// answer, when set, is what still has to happen after the confirmed call for the action's line to be written.
	answer func(t *testing.T)
	// kept reads the rules of every line, or cast, that carries any.
	kept func(t *testing.T) [][]playv1.MasterRule
}

// wantGoes wants the call to go.
func wantGoes(t *testing.T, call string, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: error = %v", call, err)
	}
}

// wantRefusedUnwritten runs the call and wants the warning, with nothing written.
func (a *armed) wantRefusedUnwritten(t *testing.T, w warned, confirmed ...playv1.MasterRule) {
	t.Helper()
	events, spent := a.events(t), spentState{}
	if w.actor != "" {
		spent = a.spentBy(t, w.actor)
	}
	wantMasterWarned(t, "the call", w.call(confirmed...), w.breaks...)
	if got := a.events(t); got != events {
		t.Errorf("%d events after the warning with %v confirmed, want %d", got, confirmed, events)
	}
	if w.actor == "" {
		return
	}
	if got := a.spentBy(t, w.actor); got != spent {
		t.Errorf("after the warning with %v confirmed %+v, want %+v", confirmed, got, spent)
	}
}

// statesWarning is the whole rule for one call: warned, warned again when a broken rule is not confirmed, and gone
// with every rule confirmed, which the one line (or cast) of the action keeps, read once the action is answered.
func (a *armed) statesWarning(t *testing.T, w warned) {
	t.Helper()
	rules := rulesOf(w.breaks)
	a.wantRefusedUnwritten(t, w)
	partial := rules[:1]
	if len(rules) == 1 {
		partial = []playv1.MasterRule{otherRule(rules[0])}
	}
	a.wantRefusedUnwritten(t, w, partial...)
	if err := w.call(rules...); err != nil {
		t.Fatalf("the call with %v confirmed error = %v", rules, err)
	}
	if w.answer != nil {
		w.answer(t)
	}
	wantKept(t, "the master", w.kept(t), rules...)
}

// otherRule is a rule that is not this one.
func otherRule(r playv1.MasterRule) playv1.MasterRule {
	if r == ruleReach {
		return ruleSpellRange
	}
	return ruleReach
}

// wantKept checks that exactly one line or cast carries rules, and that they are these; none when no rule is given.
func wantKept(t *testing.T, who string, got [][]playv1.MasterRule, rules ...playv1.MasterRule) {
	t.Helper()
	if len(rules) == 0 {
		if len(got) != 0 {
			t.Errorf("%s reads the rules %v, want none", who, got)
		}
		return
	}
	if len(got) != 1 || !slices.Equal(got[0], rules) {
		t.Errorf("%s reads the rules %v, want %v on one of them alone", who, got, rules)
	}
}

// loggedRules are the rules of every line of the combat log that carries any, as u reads it.
func (a *armed) loggedRules(t *testing.T, u *user, e *playv1.Encounter) [][]playv1.MasterRule {
	t.Helper()
	var out [][]playv1.MasterRule
	for _, r := range a.log(t, u, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if len(en.GetRulesPassed()) > 0 {
				out = append(out, en.GetRulesPassed())
			}
		}
	}
	return out
}

// outsideRules are the rules of every cast outside a combat that carries any, as u reads it.
func (a *armed) outsideRules(t *testing.T, u *user) [][]playv1.MasterRule {
	t.Helper()
	var out [][]playv1.MasterRule
	for _, c := range a.casts(t, u).GetLog() {
		if len(c.GetRulesPassed()) > 0 {
			out = append(out, c.GetRulesPassed())
		}
	}
	return out
}

func (a *armed) masterLines(e *playv1.Encounter) func(*testing.T) [][]playv1.MasterRule {
	return func(t *testing.T) [][]playv1.MasterRule { t.Helper(); return a.loggedRules(t, a.master, e) }
}

func (a *armed) masterCasts() func(*testing.T) [][]playv1.MasterRule {
	return func(t *testing.T) [][]playv1.MasterRule { t.Helper(); return a.outsideRules(t, a.master) }
}

// confirmingCast is the cast's edit with the rules in confirmed_rules.
func confirmingCast(edit func(*playv1.CastSpellRequest), rules []playv1.MasterRule) func(*playv1.CastSpellRequest) {
	return func(r *playv1.CastSpellRequest) {
		edit(r)
		r.ConfirmedRules = rules
	}
}

// confirmingAttack is the attack's edit with the rules in confirmed_rules.
func confirmingAttack(edit func(*playv1.RollAttackRequest), rules []playv1.MasterRule) func(*playv1.RollAttackRequest) {
	return func(r *playv1.RollAttackRequest) {
		edit(r)
		r.ConfirmedRules = rules
	}
}

// listedCall is the master's CastSpell of the caster at listed targets.
func (a *armed) listedCall(t *testing.T, e *playv1.Encounter, caster, spell string, slot int32, targets []*playv1.SpellTarget, roll func(*playv1.CastSpellRequest)) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := a.cast(t, a.master, e, caster, spell, slotOfLevel(slot), targets, confirmingCast(roll, confirmed))
		return err
	}
}

// attackCall is the master's RollAttack.
func (a *armed) attackCall(t *testing.T, e *playv1.Encounter, attacker, key, target string, roll func(*playv1.RollAttackRequest)) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := a.attack(t, a.master, e, attacker, key, target, confirmingAttack(roll, confirmed))
		return err
	}
}

// outsideCall is the master's CastSpellOutsideCombat of the caster.
func (a *armed) outsideCall(t *testing.T, caster *charactersv1.Character, spell string, targets ...*charactersv1.Character) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := a.castOut(t, a.master, caster, spell, slotOfLevel(1), false, targets,
			func(r *playv1.CastSpellOutsideCombatRequest) { r.ConfirmedRules = confirmed })
		return err
	}
}

// spentState is what a call could have written for an actor.
type spentState struct {
	events                  int
	action, bonus, reaction bool
	attacks                 int
	slots                   string
}

func (a *armed) spentBy(t *testing.T, label string) spentState {
	t.Helper()
	c := byLabel(t, a.get(t, a.master), label)
	return spentState{
		events: a.events(t), action: c.GetActionUsed(), bonus: c.GetBonusActionUsed(), reaction: c.GetReactionUsed(),
		attacks: a.attacksOf(t, label), slots: a.usedOf(t, label),
	}
}

// wantWarnedUnspent runs the call and wants a warning, with nothing written for the actor.
func (a *armed) wantWarnedUnspent(t *testing.T, actor, call string, run func() error) {
	t.Helper()
	before := a.spentBy(t, actor)
	wantSomeWarning(t, call, run())
	if got := a.spentBy(t, actor); got != before {
		t.Errorf("%s: after the warning %+v, want %+v", call, got, before)
	}
}

// answersContest has the defender of the contest that waits answer it, as the master, and win: the contest's line
// is written when it is resolved.
func (x *cx) answersContest(t *testing.T) {
	t.Helper()
	for _, c := range x.state(t, x.master).GetContests() {
		if c.GetStatus() == playv1.ContestStatus_CONTEST_STATUS_AWAITING_DEFENDER {
			x.mustRespond(t, x.master, c.GetId(), playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, 20)
		}
	}
	for _, c := range x.state(t, x.master).GetContests() {
		if c.GetStatus() == playv1.ContestStatus_CONTEST_STATUS_AWAITING_OUTCOME {
			x.mustShove(t, x.master, c.GetId(), playv1.ShoveOutcome_SHOVE_OUTCOME_PRONE)
		}
	}
}

// flatMap is a map of ten rows with the walls and the half cover a test paints.
type flatMap struct {
	mu          sync.Mutex
	cols        int
	walls, half []grid.Square
}

func (o *flatMap) wall(sq ...grid.Square) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.walls = append(o.walls, sq...)
}

func (o *flatMap) Terrain(context.Context, pgx.Tx, string, string) (grid.Terrain, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	g := grid.Grid{Columns: o.cols, Rows: 10}
	t := grid.Terrain{Grid: g, Walls: grid.NewLayer(g), Difficult: grid.NewLayer(g), Cover: grid.NewCoverLayer(g), Surface: grid.NewSurfaceLayer(g)}
	for _, sq := range o.walls {
		t.Walls.Set(sq.Col, sq.Row, true)
	}
	for _, sq := range o.half {
		t.Cover.Set(sq.Col, sq.Row, grid.CoverHalf)
	}
	return t, nil
}

func (o *flatMap) Surface(ctx context.Context, tx pgx.Tx, mapID string, _ grid.Grid) (*grid.SurfaceLayer, error) {
	t, err := o.Terrain(ctx, tx, "", mapID)
	return t.Surface, err
}

// useFlatMap makes a map of cols columns the current one; call it before the combat starts.
func (a *armed) useFlatMap(t *testing.T, cols int) *flatMap {
	t.Helper()
	a.mapID = a.h.newMapOf(a.campaignID, cols, cols*50, 500)
	if _, err := a.master.play.SetCurrentMap(t.Context(), connect.NewRequest(&playv1.SetCurrentMapRequest{CampaignId: a.campaignID, MapId: a.mapID})); err != nil {
		t.Fatalf("SetCurrentMap() error = %v", err)
	}
	o := &flatMap{cols: cols}
	a.h.svc.terrain = o
	return o
}

// wizardNPC creates the NPC wizard of these tests (level 7) and returns its ID.
func (a *armed) wizardNPC(t *testing.T) string {
	t.Helper()
	spells := []string{holdPerson, magicMissileSpell, burningHands, mistyStep, scorchingRay, fireball}
	return a.master.bossCaster(t, a.campaignID, npcMage, 7, []string{fireBolt}, spells, spells)
}

// wizardFight starts a combat with the NPC wizard first and the three heroes, on the squares given (none without a map).
func (a *armed) wizardFight(t *testing.T, theatre bool, at map[string][2]int32) *playv1.Encounter {
	t.Helper()
	return a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.wizardNPC(t)}}, npcRolls: []int{20}, reveal: []string{npcMage},
		players: map[string]int32{"Pensantus": 10, "Toren": 9, "Brisa": 8}, at: at, theatre: theatre,
	})
}

// clericNPC creates an NPC cleric of level 5 with the healing spells and Revivify.
func (a *armed) clericNPC(t *testing.T, name string) *charactersv1.Character {
	t.Helper()
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 12, Intelligence: 10, Wisdom: 16, Charisma: 10},
		RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{classLevel("class:cleric", 5, "subclass:life")},
		PreparedSpellKeys: []string{cureWounds, healingWord, blessKey, revivify},
	}}}
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_BOSS, Name: name, Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(%s) error = %v", name, err)
	}
	return res.Msg.GetCharacter()
}
