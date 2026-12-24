package spelloptions

import (
	"reflect"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// A bonus_damage option of dice. The names are invented.

// dieModifier is a bonus of 1d8 of the type (empty is the spell's own). Dice and Sides are set by name: they do
// not exist before the change.
func dieModifier(t *testing.T, key, damageType string) link.SpellModifier {
	t.Helper()
	m := link.SpellModifier{Key: key, NamePT: "Cinza", AppliesTo: rules.SpellAppliesDamageSpell, Change: rules.SpellChangeBonusDamage, BonusType: damageType}
	for name, v := range map[string]int64{"Dice": 1, "Sides": 8} {
		f := reflect.ValueOf(&m).Elem().FieldByName(name)
		if !f.IsValid() {
			t.Fatalf("link.SpellModifier has no field %s", name)
		}
		f.SetInt(v)
	}
	return m
}

// The base dice of the spell's damage are never changed by a die: its sides are its own.
func TestADieOfTheSpellsTypeLeavesTheSpellsDiceAndFixedBonus(t *testing.T) {
	t.Parallel()
	for name, typ := range map[string]string{"no type": "", "the spell's type": fireType} {
		got := Apply(burningFacts(), []link.SpellModifier{dieModifier(t, "die", typ)}, nil, 1).Damages
		if len(got) != 1 || got[0].Count != 3 || got[0].Sides != 6 || got[0].Bonus != 0 || got[0].DamageType != fireType {
			t.Errorf("%s: damages = %+v, want the plain 3d6 of fire", name, got)
		}
	}
}

// Of another type, on a spell with a saving throw, the die is a damage of its own, as the fixed bonus is.
func TestADieOfAnotherTypeIsADamageOfItsOwn(t *testing.T) {
	t.Parallel()
	got := Apply(burningFacts(), []link.SpellModifier{dieModifier(t, "die", coldType)}, nil, 1).Damages
	if len(got) != 2 || got[1].DamageType != coldType || got[1].Count != 1 || got[1].Sides != 8 || got[1].Bonus != 0 {
		t.Errorf("damages = %+v, want the fire dice and 1d8 of cold", got)
	}
}

// A die with a resource is ticked like a fixed one: it is listed with its uses and its cost.
func TestATickedDieIsListedWithItsUses(t *testing.T) {
	t.Parallel()
	m := dieModifier(t, "die", "")
	m.Resource = emberUses
	got := For(FactsOfSpell(burningFacts()), []link.SpellModifier{m}, &playv1.CharacterVitals{Resources: []*playv1.ResourceUsage{{Key: emberUses, Total: 2}}})
	if len(got) != 1 || got[0].GetAlwaysOn() || got[0].GetUsesLeft() != 2 || got[0].GetCost() != 1 || !got[0].GetAllowed() {
		t.Errorf("options = %v, want the ticked die with 2 uses", got)
	}
}
