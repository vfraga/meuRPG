package rules

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The own numbers of a table creature: ability scores, speeds, size, text actions and Mending dice. The base is
// the SRD's aboleth, which lists some saving throws and skills and leaves the others to its scores. The names
// of the actions are invented.

const (
	cannonKey   = "creature:canhao@mesa"
	cannonBase  = "monster:aboleth"
	warningShot = "Disparo de Aviso"
)

func speedFt(n int) *int { return &n }

func allScores(n int) map[Ability]int {
	out := map[Ability]int{}
	for _, a := range AllAbilities() {
		out[a] = n
	}
	return out
}

func plainCannon() TableCreature {
	return TableCreature{TableEntry: TableEntry{Key: cannonKey, NamePT: "Canhão"}, BaseKey: cannonBase}
}

func fullCannon() TableCreature {
	c := plainCannon()
	c.AbilityScores = allScores(30)
	c.Speeds = TableCreatureSpeeds{WalkFt: speedFt(0), FlyFt: speedFt(30), ClimbFt: speedFt(20)}
	c.Size = "Huge"
	c.TextActions = []TableCreatureTextAction{{NamePT: warningShot, TextPT: "O canhão estala alto."}}
	c.MendingDice = "2d6"
	return c
}

func textActions(n int) []TableCreatureTextAction {
	out := make([]TableCreatureTextAction, n)
	for i := range out {
		out[i] = TableCreatureTextAction{NamePT: fmt.Sprintf("Sinal %d", i), TextPT: "Um sinal."}
	}
	return out
}

func violatesAt(err error, field, reason string) bool {
	var oe *OverlayError
	if !errors.As(err, &oe) {
		return false
	}
	return slices.ContainsFunc(oe.Violations(), func(v *OverlayError) bool { return strings.HasSuffix(v.Field, field) && v.Reason == reason })
}

type creatureRefusal struct {
	name          string
	edit          func(*TableCreature)
	field, reason string
}

func scoreAndSpeedRefusals() []creatureRefusal {
	score := func(a Ability, n int) func(*TableCreature) {
		return func(c *TableCreature) { c.AbilityScores = map[Ability]int{a: n} }
	}
	speeds := func(s TableCreatureSpeeds) func(*TableCreature) {
		return func(c *TableCreature) { c.Speeds = s }
	}
	return []creatureRefusal{
		{"a score of 31", score(STR, 31), ".ability_scores.strength", ReasonValue},
		{"a negative score", score(CHA, -1), ".ability_scores.charisma", ReasonValue},
		{"a walking speed of 601", speeds(TableCreatureSpeeds{WalkFt: speedFt(601)}), ".speeds.walk_ft", ReasonValue},
		{"a negative fly speed", speeds(TableCreatureSpeeds{FlyFt: speedFt(-1)}), ".speeds.fly_ft", ReasonValue},
		{"a swim speed of 601", speeds(TableCreatureSpeeds{SwimFt: speedFt(601)}), ".speeds.swim_ft", ReasonValue},
		{"a negative climb speed", speeds(TableCreatureSpeeds{ClimbFt: speedFt(-5)}), ".speeds.climb_ft", ReasonValue},
		{"a burrow speed of 601", speeds(TableCreatureSpeeds{BurrowFt: speedFt(601)}), ".speeds.burrow_ft", ReasonValue},
		{"a size that is not one", func(c *TableCreature) { c.Size = "Colossal" }, ".size", ReasonValue},
	}
}

func textAndDiceRefusals() []creatureRefusal {
	action := func(name, text string) func(*TableCreature) {
		return func(c *TableCreature) { c.TextActions = []TableCreatureTextAction{{NamePT: name, TextPT: text}} }
	}
	dice := func(d string) func(*TableCreature) { return func(c *TableCreature) { c.MendingDice = d } }
	return []creatureRefusal{
		{"nine text actions", func(c *TableCreature) { c.TextActions = textActions(9) }, ".text_actions", ReasonLimit},
		{"an action with no name", action("", "Um sinal."), ".text_actions[0].name_pt", ReasonName},
		{"a name of 81 characters", action(strings.Repeat("a", 81), "Um sinal."), ".text_actions[0].name_pt", ReasonName},
		{"the name of an action of the base", action("Tentacle", "Um sinal."), ".text_actions[0].name_pt", ReasonName},
		{"a name twice", func(c *TableCreature) { c.TextActions = append(textActions(1), textActions(1)...) }, ".text_actions[1].name_pt", ReasonName},
		{"an action with no text", action(warningShot, ""), ".text_actions[0].text_pt", ReasonText},
		{"a text of 4001 characters", action(warningShot, strings.Repeat("a", 4001)), ".text_actions[0].text_pt", ReasonText},
		{"dice with a modifier", dice("2d6+1"), ".mending_dice", ReasonValue},
		{"dice that add the ability modifier", dice("1d6+MOD"), ".mending_dice", ReasonValue},
		{"a fixed number", dice("7"), ".mending_dice", ReasonValue},
		{"words", dice("muito"), ".mending_dice", ReasonValue},
	}
}

func TestTheNumbersOfATableCreatureAreRefusedPastTheirLimits(t *testing.T) {
	t.Parallel()
	srd := loadForTest(t)
	for _, tc := range slices.Concat(scoreAndSpeedRefusals(), textAndDiceRefusals()) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cr := plainCannon()
			tc.edit(&cr)
			if _, err := srd.With(creatureOverlay(cr)); !violatesAt(err, tc.field, tc.reason) {
				t.Errorf("With() error = %v, want %s at %s", err, tc.reason, tc.field)
			}
		})
	}
}

// A guard: the values at the limits are not refused.
func TestTheNumbersOfATableCreatureAreAcceptedAtTheirLimits(t *testing.T) {
	t.Parallel()
	low, high := plainCannon(), plainCannon()
	low.AbilityScores = allScores(1)
	low.Speeds = TableCreatureSpeeds{WalkFt: speedFt(0), FlyFt: speedFt(0), SwimFt: speedFt(0), ClimbFt: speedFt(0), BurrowFt: speedFt(0)}
	high.AbilityScores = allScores(30)
	high.Speeds = TableCreatureSpeeds{WalkFt: speedFt(600), FlyFt: speedFt(600), SwimFt: speedFt(600), ClimbFt: speedFt(600), BurrowFt: speedFt(600)}
	high.TextActions = textActions(8)
	high.TextActions[0] = TableCreatureTextAction{NamePT: strings.Repeat("a", 80), TextPT: strings.Repeat("a", 4000)}
	high.MendingDice = "2d6"
	for name, cr := range map[string]TableCreature{"the lowest": low, "the highest": high} {
		if _, err := loadForTest(t).With(creatureOverlay(cr)); err != nil {
			t.Errorf("%s values: %v", name, err)
		}
	}
}

func saveBonuses(d Derived) map[Ability]int {
	out := map[Ability]int{}
	for _, s := range d.SavingThrows {
		out[s.Ability] = s.Bonus
	}
	return out
}

func TestTheScoresChangeWhatTheBaseDoesNotList(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, creatureOverlay(fullCannon()))
	base, _ := c.MonsterDerived(cannonBase)
	d, _ := c.MonsterDerived(cannonKey)
	for _, a := range AllAbilities() {
		if got := scoreOf(d, a); got != 30 {
			t.Errorf("%s score = %d, want 30 (the long and high jumps come from the scores)", a, got)
		}
	}
	// The aboleth lists Constitution +6, Intelligence +8, Wisdom +6, History +12 and Perception +10.
	if got, want := saveBonuses(d), (map[Ability]int{STR: 10, DEX: 10, CON: 6, INT: 8, WIS: 6, CHA: 10}); !reflect.DeepEqual(got, want) {
		t.Errorf("saves = %v, want %v", got, want)
	}
	for key, want := range map[string]int{"skill:history": 12, "skill:perception": 10, "skill:athletics": 10, "skill:stealth": 10} {
		if got := skillBonus(t, d, key); got != want {
			t.Errorf("%s = %d, want %d", key, got, want)
		}
	}
	if d.Initiative != 10 || d.PassiveInvestigation != 20 {
		t.Errorf("initiative %d and passive investigation %d, want 10 and 20", d.Initiative, d.PassiveInvestigation)
	}
	if !reflect.DeepEqual(d.Attacks, rekeyed(base.Attacks, cannonBase, cannonKey)) || d.HitPointsMax != base.HitPointsMax {
		t.Errorf("attacks %+v and hit points %d, want the base's to-hit, damage and hit points", d.Attacks, d.HitPointsMax)
	}
}

// rekeyed is the base's attacks under the table creature's key.
func rekeyed(attacks []Attack, from, to string) []Attack {
	out := slices.Clone(attacks)
	for i := range out {
		out[i].Key = strings.Replace(out[i].Key, from, to, 1)
	}
	return out
}

func TestEachSpeedIsKeptOrReplaced(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, creatureOverlay(fullCannon()))
	d, _ := c.MonsterDerived(cannonKey)
	// The aboleth walks 10 ft. and swims 40 ft.
	got := []int{d.SpeedWalkFt, d.SpeedFlyFt, d.SpeedSwimFt, d.SpeedClimbFt, d.SpeedBurrowFt}
	if want := []int{0, 30, 40, 20, 0}; !slices.Equal(got, want) {
		t.Errorf("walk, fly, swim, climb, burrow = %v, want %v", got, want)
	}
	block, _ := c.CreatureByKey(cannonKey)
	got = []int{block.SpeedWalkFt, block.SpeedFlyFt, block.SpeedSwimFt, block.SpeedClimbFt, block.SpeedBurrowFt}
	if want := []int{0, 30, 40, 20, 0}; !slices.Equal(got, want) || !block.CanFly {
		t.Errorf("stat block speeds = %v (can fly %v), want %v and it flies", got, block.CanFly, want)
	}
}

func TestTheStatBlockHasTheSizeAndTheTextActions(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, creatureOverlay(fullCannon()))
	block, _ := c.CreatureByKey(cannonKey)
	if block.Size != "Huge" || block.SizeNamePT != sizeNamePT["Huge"] {
		t.Errorf("size = %q (%q), want Huge", block.Size, block.SizeNamePT)
	}
	i := slices.IndexFunc(block.Actions, func(a CreatureAction) bool { return a.Name == warningShot })
	if i < 0 || block.Actions[i].Text != "O canhão estala alto." || block.Actions[i].HasAttack {
		t.Errorf("actions = %+v, want %q as a text with no attack roll", block.Actions, warningShot)
	}
}

func TestTheResolvedCreatureCarriesTheOwnNumbersAndSurvivesJSON(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, creatureOverlay(fullCannon()))
	r, ok := c.ResolveCreature(cannonKey, owner(5, 3, nil, nil), 0)
	if !ok {
		t.Fatal("no creature")
	}
	want := fullCannon()
	got := TableCreature{
		TableEntry: want.TableEntry, BaseKey: want.BaseKey,
		AbilityScores: r.AbilityScores, Speeds: r.Speeds, Size: r.Size, TextActions: r.TextActions, MendingDice: r.MendingDice,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("resolved = %+v, want the entry's numbers %+v", got, want)
	}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back ResolvedCreature
	if err := json.Unmarshal(raw, &back); err != nil || !reflect.DeepEqual(back, r) {
		t.Errorf("round trip: %v, %+v, want %+v", err, back, r)
	}
	// A snapshot stored without the fields reads them from the entry, as the resistances are read.
	d, _, ok := c.ResolvedDerived(ResolvedCreature{Key: cannonKey})
	if !ok || scoreOf(d, STR) != 30 || d.SpeedFlyFt != 30 {
		t.Errorf("an old snapshot: ok %v, Strength %d, fly %d, want 30 and 30", ok, scoreOf(d, STR), d.SpeedFlyFt)
	}
}

// A guard: an entry with none of the fields is the base's.
func TestACreatureWithNoNumbersOfItsOwnIsTheBases(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, creatureOverlay(plainCannon()))
	base, _ := c.CreatureByKey(cannonBase)
	block, _ := c.CreatureByKey(cannonKey)
	if !reflect.DeepEqual(block.Abilities, base.Abilities) || !reflect.DeepEqual(block.Saves, base.Saves) || block.Size != base.Size {
		t.Errorf("scores, saves and size differ from the base's: %+v", block)
	}
	if block.SpeedWalkFt != base.SpeedWalkFt || block.SpeedSwimFt != base.SpeedSwimFt || len(block.Actions) != len(base.Actions) {
		t.Errorf("speeds or actions differ from the base's: %+v", block)
	}
	r, _ := c.ResolveCreature(cannonKey, owner(5, 3, nil, nil), 0)
	if r.AbilityScores != nil || r.Speeds != (TableCreatureSpeeds{}) || r.Size != "" || r.TextActions != nil || r.MendingDice != "" {
		t.Errorf("resolved = %+v, want none of the own numbers", r)
	}
}
