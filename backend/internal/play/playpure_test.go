package play

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The parts of the play scenarios' runner that need no database.

func TestPlayInitiativeFaces(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		order    []string
		bonus    map[string]int
		halfling map[string]bool
		want     map[string]int
	}{
		{"the highest faces that fall", []string{"a", "b", "c"}, map[string]int{"a": 2, "c": 5}, nil, map[string]int{"a": 20, "b": 20, "c": 14}},
		{"a halfling never gets a 1", []string{"a", "b"}, map[string]int{"a": -18}, map[string]bool{"b": true}, nil},
		{"the same total without the halfling", []string{"a", "b"}, map[string]int{"a": -18}, nil, map[string]int{"a": 20, "b": 1}},
		{"an impossible order", []string{"a", "b"}, map[string]int{"a": -19}, nil, nil},
	}
	for _, tc := range tests {
		got, err := initiativeFaces(tc.order, tc.bonus, tc.halfling)
		if (err != nil) != (tc.want == nil) || (err == nil && !mapsEqual(got, tc.want)) {
			t.Errorf("%s: faces %v, error %v; want %v", tc.name, got, err, tc.want)
		}
	}
}

func mapsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func TestPlayRefusalReason(t *testing.T) {
	t.Parallel()
	withDetail := connect.NewError(connect.CodeFailedPrecondition, errors.New("x"))
	detail, err := connect.NewErrorDetail(&playv1.EncounterBlocked{Reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PRONE})
	if err != nil {
		t.Fatal(err)
	}
	withDetail.AddDetail(detail)
	for name, tc := range map[string]struct {
		err  error
		want string
	}{
		"the member of the detail": {withDetail, "not_prone"},
		"the code when no detail":  {connect.NewError(connect.CodeAborted, errors.New("x")), "aborted"},
		"an invalid argument":      {connect.NewError(connect.CodeInvalidArgument, errors.New("x")), "invalid_argument"},
	} {
		if got := refusalReason(tc.err); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

func TestPlayWantedFields(t *testing.T) {
	t.Parallel()
	e := scenariotest.PlayExpect{
		Read: "roll", Sel: map[string]any{"who": "hero"},
		Want: map[string]json.RawMessage{"total": json.RawMessage("15"), "faces": json.RawMessage("[10]"), "outcome": json.RawMessage(`"hit"`), "absent": json.RawMessage("true")},
	}
	got := observed{"total": 15, "faces": []int32{10}, "outcome": "miss"}
	problems := wantedFields(e, got)
	if len(problems) != 2 || !strings.Contains(problems[0].text, "absent is not read") || !strings.Contains(problems[1].text, `outcome is "miss"`) {
		t.Errorf("problems %v, want the absent and the outcome", problems)
	}
}

func TestPlayEnumWord(t *testing.T) {
	t.Parallel()
	if got := enumWord(playv1.AttackOutcome_ATTACK_OUTCOME_CRITICAL_HIT, "ATTACK_OUTCOME_"); got != "critical_hit" {
		t.Errorf("enumWord = %q", got)
	}
	if got := playUpper("damage-type:slashing"); got != "SLASHING" || playUpper("advantage") != "ADVANTAGE" {
		t.Errorf("upper = %q", got)
	}
}

func TestPlayFullSheetDefaults(t *testing.T) {
	t.Parallel()
	m := scenariotest.PartyMember{Label: "hero", Setup: scenariotest.Setup{
		Classes: []scenariotest.Class{{Class: "class:fighter", Level: 1, Subclass: "subclass:x"}}, Race: "race:human", Weapons: []string{"equipment:longsword"},
		Choices: scenariotest.Choices{Features: []string{"feature:a"}, Languages: map[string][]string{"o": {"language:elvish"}}},
	}}
	f := fullSheet(m)
	if f.GetBaseScores().GetStrength() != 15 || f.GetBaseScores().GetCharisma() != 8 || f.GetBackgroundKey() != "background:acolyte" {
		t.Errorf("defaults: %v", f)
	}
	if f.GetClasses()[0].GetSubclassKey() != "subclass:x" || len(f.GetFeatureChoiceKeys()) != 2 || f.GetWeaponKeys()[0] != "equipment:longsword" {
		t.Errorf("sheet: %v", f)
	}
}

func TestPlayTakeDefaults(t *testing.T) {
	t.Parallel()
	open := &charactersv1.Choice{Missing: 2, Picked: []string{"b"}, Options: []*charactersv1.ChoiceOption{
		{Key: "a", StoredKey: "sa", ReasonPt: "no"}, {Key: "b", StoredKey: "sb"}, {Key: "c", StoredKey: "sc"}, {Key: "d", StoredKey: "sd", NeedsText: true}, {Key: "e", StoredKey: "se"},
	}}
	advisory := &charactersv1.Choice{Missing: 1, Advisory: true, Options: []*charactersv1.ChoiceOption{{Key: "x", StoredKey: "sx"}}}
	full := &charactersv1.FullSheet{}
	groups := []*charactersv1.ChoiceGroup{{Choices: []*charactersv1.Choice{open, advisory}}}
	if !takeDefaults(groups, full) || !slices.Equal(full.FeatureChoiceKeys, []string{"sc", "se"}) {
		t.Errorf("took %v", full.FeatureChoiceKeys)
	}
	increase := &charactersv1.Choice{Kind: charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT, Missing: 2, Options: []*charactersv1.ChoiceOption{{Key: "ability:str"}}}
	paid := &charactersv1.FullSheet{BaseScores: abilityScores(defaultScores)}
	if !takeDefaults([]*charactersv1.ChoiceGroup{{Choices: []*charactersv1.Choice{increase}}}, paid) ||
		paid.GetBaseScores().GetStrength() != 13 || paid.GetExtraAbilityBonuses().GetStrength() != 2 || len(paid.GetFeatureChoiceKeys()) != 0 {
		t.Errorf("an increase: %v", paid)
	}
}

func TestPlayMonsterGroups(t *testing.T) {
	t.Parallel()
	cs := []scenariotest.Creature{{Label: "a", Monster: "monster:azer"}, {Label: "b", Basic: &scenariotest.BasicCreature{}}, {Label: "c", Monster: "monster:azer"}, {Label: "d", Monster: "monster:zombie"}}
	first, later := monsterGroups(cs)
	if len(first) != 2 || first[0].Label != "a" || first[1].Label != "d" || len(later) != 1 || later[0].Label != "c" || monstersOf(cs) != 3 {
		t.Errorf("first %v later %v", first, later)
	}
}

func TestPlayVitalsRequest(t *testing.T) {
	t.Parallel()
	if vitalsRequest(scenariotest.PartyMember{}) != nil {
		t.Error("a member with nothing to correct asks nothing")
	}
	hp := 3
	temp, pact := 2, 1
	m := scenariotest.PartyMember{HP: &hp, TempHP: &temp, Spent: &scenariotest.PlaySpent{
		SpellSlots: map[string]int{"1": 2}, PactSlots: &pact, HitDice: map[string]int{"d10": 1}, Resources: map[string]int{"resource:ki": 1},
	}}
	r := vitalsRequest(m)
	if r.GetHitPointsCurrent() != 3 || r.GetHitPointsTemporary() != 2 || r.GetSpellSlotsUsed()[0].GetLevel() != 1 || r.GetPactSlotsUsed() != 1 ||
		r.GetResourcesUsed()[0].GetKey() != "ki" || r.GetHitDiceUsedByDie()[10] != 1 {
		t.Errorf("request %v", r)
	}
}

func TestPlayVitalsRequestSendsAZero(t *testing.T) {
	t.Parallel()
	zero := 0
	r := vitalsRequest(scenariotest.PartyMember{TempHP: &zero, Spent: &scenariotest.PlaySpent{PactSlots: &zero}})
	if r == nil || r.HitPointsTemporary == nil || r.GetHitPointsTemporary() != 0 || r.PactSlotsUsed == nil || r.GetPactSlotsUsed() != 0 {
		t.Errorf("a 0 the setup names is sent: %v", r)
	}
	if r := vitalsRequest(scenariotest.PartyMember{TempHP: &zero}); r == nil || r.HitPointsCurrent != nil || r.PactSlotsUsed != nil {
		t.Errorf("a field the setup does not name is not sent: %v", r)
	}
}

// TestPlayActWithNoCallFails needs no database: an act that would make no call fails and is not accepted.
func TestPlayActWithNoCallFails(t *testing.T) {
	t.Parallel()
	named := scenariotest.ActArgs{Who: "hero", Key: "effect:x"}
	emptySpent := scenariotest.ActArgs{Who: "hero", Spent: &scenariotest.PlaySpent{}}
	for name, tc := range map[string]struct {
		p    *playRun
		act  func(*playRun, scenariotest.ActArgs)
		args scenariotest.ActArgs
	}{
		"adjust_vitals naming no field":     {&playRun{}, (*playRun).adjustVitals, named},
		"adjust_vitals with an empty spent": {&playRun{}, (*playRun).adjustVitals, emptySpent},
		"end_effect outside a combat":       {&playRun{}, (*playRun).endEffect, named},
		"end_effect in a combat":            {&playRun{encID: "e"}, (*playRun).endEffect, named},
	} {
		err := guard(func() { tc.act(tc.p, tc.args) })
		if err == nil || tc.p.actErr != nil {
			t.Errorf("%s: error %v, result %v, want a failed run", name, err, tc.p.actErr)
		}
	}
}

func TestPlayStrictReset(t *testing.T) {
	t.Parallel()
	r := &scriptedRoller{}
	r.queueDice(scriptedDie{20, 3}, scriptedDie{20, 4})
	_, _ = r.Roll(20)
	if got := r.strictProblems(); len(got) == 0 {
		t.Fatal("a die left over was not a problem before the reset")
	}
	r.strictReset()
	if got := r.strictProblems(); len(got) != 0 {
		t.Errorf("problems after a reset: %v", got)
	}
}

func TestPlayReadTakesOnlyItsSelectors(t *testing.T) {
	t.Parallel()
	p := &playRun{}
	err := guard(func() { p.observe(scenariotest.PlayExpect{Read: "result", Sel: map[string]any{"who": "hero"}}) })
	if err == nil || !strings.Contains(err.Error(), "takes the selectors") {
		t.Errorf("a selector the read does not take: error %v", err)
	}
	err = guard(func() { p.observe(scenariotest.PlayExpect{Read: "no_such_read", Sel: map[string]any{}}) })
	if err == nil || !strings.Contains(err.Error(), "does not read no_such_read") {
		t.Errorf("a read the table lacks: error %v", err)
	}
}

func TestPlaySelSquare(t *testing.T) {
	t.Parallel()
	col, row := selSquare(map[string]any{"at": []any{3.0, 7.0}}, "at")
	if col != 3 || row != 7 {
		t.Errorf("square = (%d, %d), want (3, 7)", col, row)
	}
	if err := guard(func() { selSquare(map[string]any{"at": "x"}, "at") }); err == nil {
		t.Error("a selector that is no square did not fail")
	}
}

func TestPlayUnknownExclusions(t *testing.T) {
	t.Parallel()
	files := []scenariotest.PlayFile{{Scenarios: []scenariotest.PlayScenario{{Name: "known"}}}}
	excluded := map[string]string{"combat/known": "why", "combat/gone": "why", "map/other": "why"}
	got := unknownExclusions("combat", files, excluded)
	if len(got) != 1 || !strings.Contains(got[0], "combat/gone") {
		t.Errorf("unknownExclusions = %v, want one problem naming combat/gone", got)
	}
	if got := unknownExclusions("creatures", files, excluded); len(got) != 0 {
		t.Errorf("unknownExclusions of another family = %v, want none", got)
	}
}

// TestPlayActsHoldEveryAct has every act the format accepts, in a combat and outside one, in the runner's table, and no other.
func TestPlayActsHoldEveryAct(t *testing.T) {
	t.Parallel()
	format := slices.Concat(scenariotest.CombatActs(), scenariotest.OutsideActs())
	for _, name := range format {
		if _, ok := playActs[name]; !ok {
			t.Errorf("the act %s has no entry in playActs", name)
		}
	}
	for name := range playActs {
		if !slices.Contains(format, name) {
			t.Errorf("playActs holds %s, which is no act of the format", name)
		}
	}
}

func TestPlayNumbersAreRangeChecked(t *testing.T) {
	t.Parallel()
	if got := int32Of(-7); got != -7 {
		t.Errorf("int32Of(-7) = %d", got)
	}
	if err := guard(func() { int32Of(math.MaxInt32 + 1) }); err == nil {
		t.Error("a number past the int32 range did not fail")
	}
	if got, other := keyNumber("d10", "d"), keyNumber("3", ""); got != 10 || other != 3 {
		t.Errorf("keyNumber = %d and %d, want 10 and 3", got, other)
	}
	if err := guard(func() { keyNumber("dx", "d") }); err == nil {
		t.Error("a key that is no number did not fail")
	}
}

func TestPlayActResultIsItsFirstRefusal(t *testing.T) {
	t.Parallel()
	first := connect.NewError(connect.CodeFailedPrecondition, errors.New("x"))
	p := &playRun{}
	if !p.refused(first) || p.refused(nil) {
		t.Fatal("refused did not say which call was refused")
	}
	if got := readResult(p, nil); got["value"] != "refused" || got["reason"] != "failed_precondition" {
		t.Errorf("result after a refused link and an accepted one = %v, want the first refusal", got)
	}
	p.refused(connect.NewError(connect.CodeAborted, errors.New("y")))
	if got := readResult(p, nil); got["reason"] != "failed_precondition" {
		t.Errorf("a second refusal replaced the first: %v", got)
	}
}

func damageLine(typ string, total int32) *playv1.CombatLogDamage {
	return &playv1.CombatLogDamage{DamageTypeKey: typ, Amount: total, Roll: &playv1.DiceRoll{Faces: []int32{total}}}
}

func TestPlayReadDamageOfTwoLines(t *testing.T) {
	t.Parallel()
	lines := []*playv1.CombatLogDamage{damageLine("fire", 6), damageLine("cold", 3)}
	for typ, want := range map[string]int{"fire": 6, "cold": 3} {
		if got := readDamageLines(lines, typ)["rolled"]; got != want {
			t.Errorf("%s: rolled = %v, want %d", typ, got, want)
		}
	}
	if got := readDamageLines(lines, "acid"); got["absent"] != true {
		t.Errorf("a type no line holds = %v, want absent", got)
	}
	if err := guard(func() { readDamageLines(lines, "") }); err == nil {
		t.Error("a read without a type of two lines did not fail")
	}
	same := []*playv1.CombatLogDamage{damageLine("fire", 6), damageLine("fire", 2)}
	if err := guard(func() { readDamageLines(same, "fire") }); err == nil {
		t.Error("a read of a type two lines hold did not fail")
	}
	if got := readDamageLines(lines[:1], ""); got["amount"] != 6 {
		t.Errorf("a read without a type of one line = %v", got)
	}
}

func TestPlaySelfRunFailsOnStrictDice(t *testing.T) {
	t.Parallel()
	r := &scriptedRoller{}
	r.queueDice(scriptedDie{20, 3}, scriptedDie{20, 4})
	_, _ = r.Roll(20)
	p := &playRun{h: &harness{roller: r}}
	err := guard(p.failOnStrictDice)
	if err == nil || !strings.Contains(err.Error(), "1 dice left over") {
		t.Errorf("a die left over: error = %v", err)
	}
	r.strictReset()
	if err := guard(p.failOnStrictDice); err != nil {
		t.Errorf("a roller with no problem failed: %v", err)
	}
}

func TestPlayRemovalRunThatFailsPrintsItsText(t *testing.T) {
	t.Parallel()
	moved := movedFrom(nil, errors.New("the step x was refused"))
	if got := proofText(moved); !strings.Contains(got, "run (the step x was refused)") {
		t.Errorf("proof line = %q, want the error's text", got)
	}
	if got := movedFrom([]playProblem{{read: "hit_points"}, {read: "dice"}}, nil); !slices.Equal(got, []string{"hit_points", "dice"}) {
		t.Errorf("a run that played moved %v, want its problems' reads", got)
	}
}

func TestPlayQuantityCountsEntries(t *testing.T) {
	t.Parallel()
	items := []*charactersv1.SheetMagicItem{{Key: "item:potion"}, {Key: "item:rope"}, {Key: "item:potion"}}
	if got := quantityOf(items, "item:potion"); got != 2 {
		t.Errorf("two entries of one consumable count %d, want 2", got)
	}
	if got := quantityOf(items, "item:none"); got != 0 {
		t.Errorf("no entry counts %d, want 0", got)
	}
}

func TestPlayAnswersOffer(t *testing.T) {
	t.Parallel()
	act := func(name string, a scenariotest.ActArgs) scenariotest.Act {
		return scenariotest.Act{Name: name, Args: a}
	}
	cases := map[string]struct {
		later []scenariotest.Act
		want  bool
	}{
		"nothing later": {nil, false},
		"decline":       {[]scenariotest.Act{act("decline_opportunity", scenariotest.ActArgs{Mover: "m", Reactor: "r"})}, true},
		"skip":          {[]scenariotest.Act{act("skip_opportunity", scenariotest.ActArgs{Mover: "m", Reactor: "r"})}, true},
		"attack":        {[]scenariotest.Act{act("attack", scenariotest.ActArgs{Who: "r", AnswersOffer: "m"})}, true},
		"other reactor": {[]scenariotest.Act{act("decline_opportunity", scenariotest.ActArgs{Mover: "m", Reactor: "x"})}, false},
		"plain attack":  {[]scenariotest.Act{act("attack", scenariotest.ActArgs{Who: "r", Target: "m"})}, false},
	}
	for name, c := range cases {
		if got := answersOffer(c.later, "m", "r"); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

// TestPlayZoneReadNeedsASpellOfTheContent fails a zone read of a misspelled spell and still reads Spirit Guardians.
func TestPlayZoneReadNeedsASpellOfTheContent(t *testing.T) {
	t.Parallel()
	content, err := testRules()
	if err != nil {
		t.Fatalf("rules.LoadSRD() error = %v", err)
	}
	if err := guard(func() { requireSpell(content, "spell:spirit-guardians") }); err != nil {
		t.Errorf("spell:spirit-guardians: %v, want it read", err)
	}
	p := &playRun{h: &harness{content: content}}
	err = guard(func() { playReadZone(p, map[string]any{"spell": "spell:spirit-guardianz"}) })
	if err == nil || !strings.Contains(err.Error(), "is no spell of the content") {
		t.Errorf("a zone read of spell:spirit-guardianz: %v, want the content message", err)
	}
}

func TestPlayExcludedButRun(t *testing.T) {
	t.Parallel()
	files := []scenariotest.PlayFile{{Name: "f", Row: "rule:x", Scenarios: []scenariotest.PlayScenario{{Name: "f"}}}}
	rows := []scenariotest.ManifestRow{{Key: "rule:x", Status: "runs", Proof: []string{"TestPlayScenariosCombat"}}}
	if got := excludedButRun("combat", files, map[string]string{"combat/f": "why"}, rows); len(got) != 1 {
		t.Errorf("an excluded scenario of a runs row: %v, want one problem", got)
	}
	if got := excludedButRun("combat", files, nil, rows); len(got) != 0 {
		t.Errorf("no exclusion: %v", got)
	}
	two := []scenariotest.PlayFile{{Name: "g", Row: "rule:x", Scenarios: []scenariotest.PlayScenario{{Name: "g1"}, {Name: "g2"}}}}
	if got := excludedButRun("combat", two, map[string]string{"combat/g2": "why"}, rows); len(got) != 1 {
		t.Errorf("a file of two cases where only the second is excluded: %v, want one problem", got)
	}
	rows[0].Status = "gap"
	if got := excludedButRun("combat", files, map[string]string{"combat/f": "why"}, rows); len(got) != 0 {
		t.Errorf("a row that is not runs: %v", got)
	}
}
