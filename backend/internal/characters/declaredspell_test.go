package characters

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// A cast already declared keeps its spell when only the prepared list lost it: the sheet must still have a class that
// could cast it, on its list and at a level it reaches.
func TestADeclaredSpellNeedsAClassThatCouldCastIt(t *testing.T) {
	t.Parallel()
	srd, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD: %v", err)
	}
	of := func(class string, maxLevel int) rules.Derived {
		return rules.Derived{Spellcasting: []rules.Spellcasting{{Class: class, SpellList: class, MaxSpellLevel: maxLevel}}}
	}
	for name, tc := range map[string]struct {
		d    rules.Derived
		want bool
	}{
		"the class, at the spell's level": {of("class:wizard", 3), true},
		"the class, below the level":      {of("class:wizard", 2), false},
		"another class":                   {of("class:cleric", 3), false},
		"no class that casts":             {rules.Derived{}, false},
	} {
		got := withDeclaredSpell(tc.d, srd, "spell:fireball")
		if has := slices.ContainsFunc(got.Spells, func(s rules.CharacterSpell) bool { return s.Spell.Key == "spell:fireball" && s.Prepared }); has != tc.want {
			t.Errorf("%s: the spell is listed as prepared = %v, want %v", name, has, tc.want)
		}
	}
}
