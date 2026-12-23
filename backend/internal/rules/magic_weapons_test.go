package rules

import "testing"

// weaponTraitCreatures are the SRD creatures whose weapon attacks are magical by a trait
// (Magic, Angelic or Hellish Weapons).
var weaponTraitCreatures = []string{
	"androsphinx", "balor", "clay-golem", "couatl", "flesh-golem", "gynosphinx", "iron-golem",
	"marilith", "oni", "pit-fiend", "stone-golem", "unicorn",
	"deva", "planetar", "solar",
	"erinyes",
}

// A creature with one of the three weapon traits hits with magical weapon attacks.
func TestMagicWeaponTraitsMakeEveryWeaponAttackMagical(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, name := range weaponTraitCreatures {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkAttacksMagical(t, monsterDerived(t, c, "monster:"+name), func(Attack) bool { return true })
		})
	}
}

// A spell attack is magical whatever the traits; a weapon attack needs one of them.
func TestASpellAttackIsMagicalWithoutAWeaponTrait(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, key := range []string{"monster:goblin", "monster:lich", "monster:horned-devil"} {
		checkAttacksMagical(t, monsterDerived(t, c, key), func(a Attack) bool { return a.Kind == "spell" })
	}
}

// checkAttacksMagical checks each attack's Magical against want, and that there is an attack.
func checkAttacksMagical(t *testing.T, d Derived, want func(Attack) bool) {
	t.Helper()
	if len(d.Attacks) == 0 {
		t.Fatal("no attacks")
	}
	for _, a := range d.Attacks {
		if a.Magical != want(a) {
			t.Errorf("%s: magical = %v, want %v", a.Key+a.Name, a.Magical, want(a))
		}
	}
}
