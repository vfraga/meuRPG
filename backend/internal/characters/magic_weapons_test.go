package characters

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// These tests need no database.

// weaponTraitCreatures are the SRD creatures whose weapon attacks are magical by a trait
// (Magic, Angelic or Hellish Weapons).
var weaponTraitCreatures = []string{
	"androsphinx", "balor", "clay-golem", "couatl", "flesh-golem", "gynosphinx", "iron-golem",
	"marilith", "oni", "pit-fiend", "stone-golem", "unicorn",
	"deva", "planetar", "solar",
	"erinyes",
}

// npcDerivedOf is what a combat reads of the NPC made from the creature.
func npcDerivedOf(t *testing.T, content *rules.Content, key string) rules.Derived {
	t.Helper()
	basic, err := npcSheetFromCreature(content, key)
	if err != nil {
		t.Fatalf("npcSheetFromCreature(%s) error = %v", key, err)
	}
	return basicDerived(content, basic)
}

// checkMagical checks each attack's Magical: it is true exactly for the names in magical,
// or for all of them when magical is nil.
func checkMagical(t *testing.T, what string, d rules.Derived, magical []string) {
	t.Helper()
	if len(d.Attacks) == 0 {
		t.Fatalf("%s: no attacks", what)
	}
	for _, a := range d.Attacks {
		want := magical == nil || slices.Contains(magical, a.NamePT)
		if a.Magical != want {
			t.Errorf("%s, %s: magical = %v, want %v", what, a.NamePT, a.Magical, want)
		}
	}
}

// The NPC made from a creature with a weapon trait keeps its attacks magical.
func TestNpcOfAWeaponTraitCreatureHitsWithMagicalAttacks(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	for _, name := range weaponTraitCreatures {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkMagical(t, "NPC", npcDerivedOf(t, content, "monster:"+name), nil)
		})
	}
}

// So does a summoned or given creature, which reads the stat block.
func TestSummonedWeaponTraitCreatureHitsWithMagicalAttacks(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	for _, name := range weaponTraitCreatures {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d, ok := creatureDerived(content, "monster:"+name, "full")
			if !ok {
				t.Fatalf("creatureDerived(%s): not a creature", name)
			}
			checkMagical(t, "creature", d, nil)
		})
	}
}

// Without a weapon trait only a spell attack is magical, in the NPC and the creature alike.
func TestSpellAttacksAreMagicalForNpcsAndCreatures(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	for _, tc := range []struct {
		key     string
		magical []string
	}{
		{"monster:goblin", []string{}},
		{"monster:lich", []string{"Toque paralisante"}},
		{"monster:horned-devil", []string{"Lançar chama"}},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Parallel()
			checkMagical(t, "NPC", npcDerivedOf(t, content, tc.key), tc.magical)
			d, ok := creatureDerived(content, tc.key, "full")
			if !ok {
				t.Fatalf("creatureDerived(%s): not a creature", tc.key)
			}
			checkMagical(t, "creature", d, tc.magical)
		})
	}
}
