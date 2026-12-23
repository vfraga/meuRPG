package combat

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The high elf's cantrip of a class that casts nothing is offered on the turn and outside a fight, once, with the
// numbers of Intelligence (SRD 5.1, Elf, High Elf, Cantrip).

func highElfFighter() rules.Build {
	return rules.Build{
		BaseScores: map[rules.Ability]int{rules.STR: 14, rules.DEX: 14, rules.CON: 14, rules.INT: 15, rules.WIS: 10, rules.CHA: 10},
		Race:       "race:elf", Subrace: "subrace:high-elf", Background: "background:acolyte",
		Classes:        []rules.ClassLevel{{Class: "class:fighter", Level: 1}},
		FeatureChoices: []string{rules.ScopedChoice("trait:high-elf-cantrip", "spell:fire-bolt")},
	}
}

// wantElfGrant checks the one grant of the option: Intelligence 16 and proficiency +2.
func wantElfGrant(t *testing.T, g SpellGrant) {
	t.Helper()
	if g.Source != "trait:high-elf-cantrip" || !g.AtWill || g.Ability != rules.INT || g.AttackBonus != 5 || g.SaveDC != 13 {
		t.Errorf("grant = %+v, want the trait's, at will, Intelligence, +5 and DC 13", g)
	}
}

func TestTheHighElfFightersCantripIsATurnOption(t *testing.T) {
	t.Parallel()
	got := Options(derive(t, highElfFighter()), TurnState{}, Usage{})
	var found []SpellOption
	for _, s := range got.Spells {
		if s.Spell.Key == "spell:fire-bolt" {
			found = append(found, s)
		}
	}
	if len(found) != 1 || !found[0].Enabled || found[0].Grant == nil {
		t.Fatalf("fire bolt = %+v, want one enabled option with a grant", found)
	}
	wantElfGrant(t, *found[0].Grant)
}

func TestTheHighElfFightersCantripIsListedOutsideAFight(t *testing.T) {
	t.Parallel()
	got := OutsideSpells(derive(t, highElfFighter()), Usage{})
	found := slices.DeleteFunc(got, func(o OutsideSpell) bool { return o.Spell.Key != "spell:fire-bolt" })
	if len(found) != 1 || !found[0].Enabled() || len(found[0].Grants) != 1 {
		t.Fatalf("fire bolt = %+v, want it once, enabled, with one grant", found)
	}
	wantElfGrant(t, found[0].Grants[0].SpellGrant)
}
