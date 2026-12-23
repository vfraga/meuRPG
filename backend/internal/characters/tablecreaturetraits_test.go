package characters

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Which names of a trait added to a table creature take effect: what the contract and the docs of RN-23 say.
// The adult red dragon has darkvision, blindsight and none of these traits; the wolf has no Legendary Resistance.
func TestWhichTraitNamesOfATableCreatureTakeEffect(t *testing.T) {
	t.Parallel()
	srd, err := rules.LoadSRD()
	if err != nil {
		t.Fatal(err)
	}
	const key = "creature:provado@mesa"
	magical := func(_ *rules.Content, d rules.Derived) bool { return d.Attacks[0].Magical }
	devils := func(_ *rules.Content, d rules.Derived) bool {
		return slices.ContainsFunc(d.Senses, func(s rules.Sense) bool { return s.Key == "devils-sight" })
	}
	hearing := func(_ *rules.Content, d rules.Derived) bool {
		return slices.ContainsFunc(d.Senses, func(s rules.Sense) bool { return s.NeedsHearing })
	}
	pack := func(c *rules.Content, d rules.Derived) bool { return traitsOf(c, d).PackTactics }
	resistance := func(c *rules.Content, d rules.Derived) bool { return traitsOf(c, d).MagicResistance }
	sensitivity := func(c *rules.Content, d rules.Derived) bool { return traitsOf(c, d).SunlightSensitivity }
	weakness := func(c *rules.Content, d rules.Derived) bool { return traitsOf(c, d).SunlightWeakness }
	evasion := func(c *rules.Content, d rules.Derived) bool { return traitsOf(c, d).Evasion }
	legendary := func(c *rules.Content, _ rules.Derived) bool {
		cr, _ := c.CreatureByKey(key)
		return rules.ReadLegendaryProfile(cr).ResistancePerDay > 0
	}
	const dragon, wolf = "monster:adult-red-dragon", "monster:wolf"
	cases := []struct {
		base, name string
		read       func(*rules.Content, rules.Derived) bool
		want       bool
	}{
		{dragon, "Angelic Weapons", magical, true},
		{dragon, "Hellish Weapons", magical, true},
		{dragon, "angelic weapons", magical, false}, // these are read as written
		{dragon, "Devil's Sight", devils, true},
		{dragon, "devil's sight", devils, false},
		{dragon, "Echolocation", hearing, true},
		{dragon, "Blind Senses", hearing, true},
		{dragon, "Pack Tactics", pack, true},
		{dragon, "PACK - TACTICS!", pack, true}, // these are read word by word
		{dragon, "PackTactics", pack, false},
		{dragon, "Magic Resistance", resistance, true},
		{dragon, "Sunlight Sensitivity", sensitivity, true},
		{dragon, "Sunlight Weakness", weakness, true},
		{dragon, "Evasion", evasion, true},
		{wolf, "Legendary Resistance", legendary, false}, // a table trait has no uses per day
		{wolf, "Legendary Resistance (3/Day)", legendary, false},
	}
	for _, tc := range cases {
		c, err := srd.With(rules.Overlay{Revision: 1, Creatures: []rules.TableCreature{{
			TableEntry: rules.TableEntry{Key: key, NamePT: "Provado"}, BaseKey: tc.base,
			Traits: []rules.TableCreatureTrait{{NamePT: tc.name, TextPT: "x"}},
		}}})
		if err != nil {
			t.Errorf("%q: %v", tc.name, err)
			continue
		}
		d, _ := c.MonsterDerived(key)
		base, _ := c.MonsterDerived(tc.base)
		if got := tc.read(c, d); got != tc.want || (tc.base == dragon && tc.read(c, base)) {
			t.Errorf("%q takes effect = %t, want %t, and none on the base", tc.name, got, tc.want)
		}
	}
}
