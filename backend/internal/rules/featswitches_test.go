package rules

import (
	"slices"
	"testing"
	"testing/fstest"
)

// The two switches of #867 the rules read: medium_armor_mastery and concentration_advantage. The words are literals,
// as a table writes them; the content is invented.

const (
	switchFeat = "feat:treino-da-mesa" + tableSuffix
	halfPlate  = "equipment:half-plate-armor"
)

// derivedSwitch derives a level 1 fighter with that DEX score (before the human's +1) and armor, holding a table feat
// with the effects.
func derivedSwitch(t *testing.T, dex int, armor string, effects ...Effect) Derived {
	t.Helper()
	b := standard("class:fighter", 1)
	b.BaseScores[DEX] = dex - 1
	b.Armor = armor
	b.Feats = []string{switchFeat}
	return Derive(b, withOverlay(t, featWith(switchFeat, effects...)))
}

func TestMediumArmorMasteryChangesOnlyMediumArmor(t *testing.T) {
	t.Parallel()
	mastery := Effect{Type: "flag", Flag: "medium_armor_mastery"}
	late := Effect{Type: "flag", Flag: "medium_armor_mastery", When: "level() >= 10"}
	for _, tc := range []struct {
		name            string
		dex             int
		armor           string
		effects         []Effect
		wantAC, stealth int
	}{
		{"half plate, DEX 16", 16, halfPlate, []Effect{mastery}, 18, 0},
		{"half plate, DEX 14", 14, halfPlate, []Effect{mastery}, 17, 0},
		{"half plate, DEX 18", 18, halfPlate, []Effect{mastery}, 18, 0},
		{"light armor", 18, "equipment:padded-armor", []Effect{mastery}, 15, 1},
		{"heavy armor", 18, "equipment:chain-mail", []Effect{mastery}, 16, 1},
		{"without the flag", 18, halfPlate, nil, 17, 1},
		{"a when that does not hold", 18, halfPlate, []Effect{late}, 17, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := derivedSwitch(t, tc.dex, tc.armor, tc.effects...)
			if d.ArmorClass != tc.wantAC {
				t.Errorf("AC = %d, want %d", d.ArmorClass, tc.wantAC)
			}
			if got := hintTargets(d, "skill:stealth"); got != tc.stealth {
				t.Errorf("Stealth hints = %d, want %d", got, tc.stealth)
			}
		})
	}
}

// checkMastery puts half plate on b (DEX 18) and checks the mastery.
func checkMastery(t *testing.T, c *Content, b Build) {
	t.Helper()
	b.BaseScores = map[Ability]int{STR: 15, DEX: 17, CON: 13, INT: 12, WIS: 10, CHA: 14}
	b.Armor = halfPlate
	d := Derive(b, c)
	if d.ArmorClass != 18 || hintTargets(d, "skill:stealth") != 0 {
		t.Errorf("AC = %d, Stealth hints = %d, want 18 and 0", d.ArmorClass, hintTargets(d, "skill:stealth"))
	}
	if !slices.Contains(d.Flags, "medium_armor_mastery") {
		t.Errorf("Flags = %v, want the mastery", d.Flags)
	}
}

func TestMediumArmorMasteryFromATableFeature(t *testing.T) {
	t.Parallel()
	o := rollOverlay([]Effect{{Type: "flag", Flag: "medium_armor_mastery"}}, nil)
	c, err := loadForTest(t).With(o)
	if err != nil {
		t.Fatalf("With() error = %v", err)
	}
	checkMastery(t, c, rollBuild(3))
}

func TestMediumArmorMasteryFromATableInvocation(t *testing.T) {
	t.Parallel()
	option := crowGazeOption()
	option.Effects = []Effect{{Type: "flag", Flag: "medium_armor_mastery"}}
	c, err := loadForTest(t).With(optionsOverlay(option))
	if err != nil {
		t.Fatalf("With() error = %v", err)
	}
	checkMastery(t, c, warlock(5, tome, crowGaze))
}

func TestMediumArmorMasteryFromAnItem(t *testing.T) {
	t.Parallel()
	const ring = "item:ring-of-resistance-fire"
	c := loadForTest(t)
	delete(c.c.effects, ring) // the ring keeps its attunement and gives the flag instead
	body := `{"effects":{"` + ring + `":[{"type":"flag","flag":"medium_armor_mastery"}]}}`
	if err := c.c.loadEffectFile(fstest.MapFS{"effects/item_effects.json": {Data: []byte(body)}}, "effects/item_effects.json"); err != nil {
		t.Fatalf("an item with the flag: %v", err)
	}
	checkMastery(t, c, itemBuild(attuned(ring)))
}

func TestConcentrationAdvantageIsAFlagOfAFeatAndOfATableOption(t *testing.T) {
	t.Parallel()
	const flag = "concentration_advantage"
	option := crowGazeOption()
	option.Effects = []Effect{{Type: "flag", Flag: flag}}
	for name, tc := range map[string]struct {
		overlay Overlay
		build   Build
	}{
		"feat":   {featWith(switchFeat, Effect{Type: "flag", Flag: flag}), func() Build { b := standard("class:wizard", 4); b.Feats = []string{switchFeat}; return b }()},
		"option": {optionsOverlay(option), warlock(5, tome, crowGaze)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, err := loadForTest(t).With(tc.overlay)
			if err != nil {
				t.Fatalf("With() error = %v", err)
			}
			if d := Derive(tc.build, c); !slices.Contains(d.Flags, flag) {
				t.Errorf("Flags = %v, want %s", d.Flags, flag)
			}
		})
	}
}
