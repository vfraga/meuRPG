package rules

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The item scenarios (testdata/scenarios/items, frozen) say what each magic item must change on the
// sheet. The test reads them: every expect must hold with the item, and must fail once the item's
// effects are taken out of the content, so that no row passes without its data.

type scnSetup struct {
	Character string `json:"character"`
	Attuned   bool   `json:"attuned"`
}

type scnRead struct {
	Read    string `json:"read"`
	Ability string `json:"ability"`
	Key     string `json:"key"`
	Which   string `json:"which"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Mode    string `json:"mode"`
	Delta   int    `json:"delta"`
	Gained  bool   `json:"gained"`
	RangeFt int    `json:"range_ft"`
}

type scnInactive struct {
	Setup scnSetup `json:"setup"`
	Why   string   `json:"why"`
}

type scenario struct {
	Row            string        `json:"row"`
	Rule           string        `json:"rule"`
	Setup          scnSetup      `json:"setup"`
	Expect         []scnRead     `json:"expect"`
	ExpectInactive []scnInactive `json:"expect_inactive"`
}

// scnBuild is the fixed character of a setup, with the item or without it.
func scnBuild(t *testing.T, s scnSetup, item string) Build {
	t.Helper()
	var b Build
	switch s.Character {
	case "unarmored":
		b = standard("class:wizard", 1)
	case "armored":
		b = standard("class:fighter", 1)
		b.Armor = "equipment:chain-mail"
		b.Shield = true
		b.FeatureChoices = []string{"feature:fighter-fighting-style-archery"}
	case "bows":
		b = standard("class:wizard", 1)
		b.Weapons = []string{"equipment:longbow", "equipment:shortbow", "equipment:crossbow-light", "equipment:longsword"}
	default:
		t.Fatalf("unknown character %q", s.Character)
	}
	if item != "" {
		b.MagicItems = []SheetMagicItem{{Key: item, Attuned: s.Attuned}}
	}
	return b
}

var scnPassives = map[string]func(Derived) int{
	"perception":    func(d Derived) int { return d.PassivePerception },
	"investigation": func(d Derived) int { return d.PassiveInvestigation },
	"insight":       func(d Derived) int { return d.PassiveInsight },
}

var scnSpeeds = map[string]func(Derived) int{
	"walk":   func(d Derived) int { return d.SpeedWalkFt },
	"fly":    func(d Derived) int { return d.SpeedFlyFt },
	"swim":   func(d Derived) int { return d.SpeedSwimFt },
	"climb":  func(d Derived) int { return d.SpeedClimbFt },
	"burrow": func(d Derived) int { return d.SpeedBurrowFt },
}

func scnSaves(d Derived, ability string) map[string]int {
	out := map[string]int{}
	for _, s := range d.SavingThrows {
		if ability == "all" || string(s.Ability) == ability {
			out["save "+string(s.Ability)] = s.Bonus
		}
	}
	return out
}

func scnSkills(d Derived, key string) map[string]int {
	out := map[string]int{}
	for _, s := range d.Skills {
		if key == "all" || s.Key == key {
			out[s.Key] = s.Bonus
		}
	}
	return out
}

func scnSenses(d Derived, key string) map[string]int {
	out := map[string]int{}
	for _, s := range d.Senses {
		if s.Key == key {
			out[s.Key] = s.RangeFt
		}
	}
	return out
}

// scnAttacks is the attack bonus or the damage bonus of the weapon's line.
func scnAttacks(d Derived, r scnRead) map[string]int {
	out := map[string]int{}
	for _, a := range d.Attacks {
		if a.Key != r.Key {
			continue
		}
		if r.Read == "attack_bonus" {
			out[a.Key] = a.AttackBonus
		} else {
			out[a.Key] = a.DamageDice.Bonus
		}
	}
	return out
}

// scnGainedReads are the reads that are no number: present or absent.
var scnGainedReads = []string{"hint", "resistance", "condition_immunity", "flag"}

// scnValues are the numbers a read looks at, by name; ok is false for a read that is no number.
func scnValues(d Derived, r scnRead) (vals map[string]int, ok bool) {
	one := func(v int) map[string]int { return map[string]int{r.Read: v} }
	switch r.Read {
	case "armor_class":
		return one(d.ArmorClass), true
	case "initiative":
		return one(d.Initiative), true
	case "saving_throw":
		return scnSaves(d, r.Ability), true
	case "skill":
		return scnSkills(d, r.Key), true
	case "sense":
		return scnSenses(d, r.Key), true
	case "attack_bonus", "attack_damage":
		return scnAttacks(d, r), true
	case "passive":
		if f := scnPassives[r.Which]; f != nil {
			return one(f(d)), true
		}
	case "speed":
		if f := scnSpeeds[r.Kind]; f != nil {
			return one(f(d)), true
		}
	}
	return nil, false
}

func scnKnown(r scnRead) bool {
	if slices.Contains(scnGainedReads, r.Read) {
		return true
	}
	_, ok := scnValues(Derived{}, r)
	return ok
}

// scnHint says whether the sheet has a hint of the read's target and mode; source is "" for any source.
func scnHint(d Derived, r scnRead, source string) bool {
	return slices.ContainsFunc(d.Hints, func(h Hint) bool {
		if source != "" && h.Source != source || h.Mode != r.Mode {
			return false
		}
		return r.Mode == "note" || h.Target == r.Target || slices.Contains(h.Targets, r.Target)
	})
}

// scnPresent says whether a gained read shows on the sheet.
func scnPresent(c *Content, d Derived, r scnRead, item string) bool {
	switch r.Read {
	case "hint":
		return scnHint(d, r, item)
	case "flag":
		return slices.Contains(d.Flags, r.Target)
	case "resistance":
		return slices.ContainsFunc(c.Resistances(d), func(x Resistance) bool { return x.Source == item })
	default:
		return slices.ContainsFunc(c.ConditionImmunities(d), func(x ConditionImmunity) bool { return x.Source == item })
	}
}

// scnSenseCheck wants the sense at the read's range or more with the item, and absent without it.
func scnSenseCheck(with, without Derived, r scnRead) []string {
	var out []string
	if got := scnSenses(with, r.Key)[r.Key]; got < r.RangeFt {
		out = append(out, fmt.Sprintf("sense %s: %d ft with the item, want %d or more", r.Key, got, r.RangeFt))
	}
	if got := scnSenses(without, r.Key); len(got) != 0 {
		out = append(out, fmt.Sprintf("sense %s present without the item", r.Key))
	}
	return out
}

// scnSenseAbsent says whether neither sheet has the read's sense.
func scnSenseAbsent(with, without Derived, r scnRead) bool {
	return len(scnSenses(with, r.Key)) == 0 && len(scnSenses(without, r.Key)) == 0
}

// scnCheck returns what differs between the sheet with the item and without it, against one read.
// A gained read must show with the item and not without; a delta read must move by its delta.
func scnCheck(c *Content, with, without Derived, r scnRead, item string) []string {
	if r.Read == "sense" && r.RangeFt > 0 {
		return scnSenseCheck(with, without, r)
	}
	if slices.Contains(scnGainedReads, r.Read) {
		if on, off := scnPresent(c, with, r, item), scnPresent(c, without, r, item); !on || off {
			return []string{fmt.Sprintf("%s %s %s: present with=%v without=%v, want true and false", r.Read, r.Target, r.Mode, on, off)}
		}
		return nil
	}
	a, _ := scnValues(with, r)
	b, _ := scnValues(without, r)
	if len(a) == 0 {
		return []string{fmt.Sprintf("%s: no value on the sheet", r.Read)}
	}
	var out []string
	for name, v := range a {
		if got := v - b[name]; got != r.Delta {
			out = append(out, fmt.Sprintf("%s %s: delta %d, want %d", r.Read, name, got, r.Delta))
		}
	}
	slices.Sort(out)
	return out
}

// scnMismatches checks every expect of the scenario against the content c.
func scnMismatches(t *testing.T, c *Content, s scenario) []string {
	t.Helper()
	with := Derive(scnBuild(t, s.Setup, s.Row), c)
	without := Derive(scnBuild(t, s.Setup, ""), c)
	var out []string
	for _, r := range s.Expect {
		out = append(out, scnCheck(c, with, without, r, s.Row)...)
	}
	return out
}

// scnInactiveMismatches checks that an inactive setup changes none of the reads of expect.
func scnInactiveMismatches(t *testing.T, c *Content, s scenario, in scnInactive) []string {
	t.Helper()
	with := Derive(scnBuild(t, in.Setup, s.Row), c)
	without := Derive(scnBuild(t, in.Setup, ""), c)
	var out []string
	for _, r := range s.Expect {
		zero := r
		zero.Delta = 0
		if r.Read == "sense" && r.RangeFt > 0 {
			if !scnSenseAbsent(with, without, r) {
				out = append(out, fmt.Sprintf("sense %s present although %s", r.Key, in.Why))
			}
			continue
		}
		if slices.Contains(scnGainedReads, r.Read) {
			if scnPresent(c, with, r, s.Row) || scnPresent(c, without, r, s.Row) {
				out = append(out, fmt.Sprintf("%s %s %s present although %s", r.Read, r.Target, r.Mode, in.Why))
			}
			continue
		}
		out = append(out, scnCheck(c, with, without, zero, s.Row)...)
	}
	return out
}

func scnLoad(t *testing.T) map[string]scenario {
	t.Helper()
	files, err := filepath.Glob("testdata/scenarios/items/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no item scenarios: %v", err)
	}
	out := map[string]scenario{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var s scenario
		if err := scenariotest.RefuseRepeatedKeys(raw); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out[strings.TrimSuffix(filepath.Base(f), ".json")] = s
	}
	return out
}

// scnBaseline checks that neither fixed character has, without items, what the scenarios look for.
func scnBaseline(t *testing.T, c *Content) {
	t.Helper()
	targeted := []scnRead{
		{Read: "hint", Target: "skill:stealth", Mode: "advantage"},
		{Read: "hint", Target: "skill:perception", Mode: "advantage"},
		{Read: "hint", Target: "save.all", Mode: "advantage"},
		{Read: "hint", Target: "skill:investigation", Mode: "advantage"},
	}
	for _, who := range []string{"unarmored", "armored"} {
		d := Derive(scnBuild(t, scnSetup{Character: who}, ""), c)
		if len(c.Resistances(d)) != 0 || len(c.ConditionImmunities(d)) != 0 || d.SpeedSwimFt != 0 || d.SpeedClimbFt != 0 {
			t.Errorf("%s: baseline has resistances, immunities, a swim speed or a climb speed", who)
		}
		if len(scnSenses(d, "darkvision")) != 0 {
			t.Errorf("%s: baseline has darkvision", who)
		}
		for _, r := range targeted {
			if scnHint(d, r, "") {
				t.Errorf("%s: baseline already has a hint for %s %s", who, r.Target, r.Mode)
			}
		}
	}
}

func scnValidate(t *testing.T, s scenario) {
	t.Helper()
	for _, r := range s.Expect {
		if !scnKnown(r) {
			t.Fatalf("%s: unknown read %+v", s.Row, r)
		}
	}
}

func TestItemScenarios(t *testing.T) {
	c := loadForTest(t)
	scnBaseline(t, c)
	for name, s := range scnLoad(t) {
		t.Run(name, func(t *testing.T) {
			scnValidate(t, s)
			if got := scnMismatches(t, c, s); len(got) > 0 {
				t.Errorf("with its data the row fails: %s", strings.Join(got, "; "))
			}
			for _, in := range s.ExpectInactive {
				if got := scnInactiveMismatches(t, c, s, in); len(got) > 0 {
					t.Errorf("inactive (%s): %s", in.Why, strings.Join(got, "; "))
				}
			}
			bare := c.WithoutEffectsOf(s.Row)
			got := scnMismatches(t, bare, s)
			if len(got) == 0 {
				t.Errorf("passes without its data")
			}
			t.Logf("without its data the expect differs: %s", strings.Join(got, "; "))
		})
	}
}
