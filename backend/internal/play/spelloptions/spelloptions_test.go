package spelloptions

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The names are invented.
const (
	emberUses = "brasas"
	fireType  = "damage-type:fire"
	coldType  = "damage-type:cold"
)

func burningFacts() link.Spell {
	return link.Spell{
		Key: "spell:burning-hands", Level: 1, School: "school:evocation",
		Damages: []link.Dice{{Count: 3, Sides: 6, DamageType: fireType}},
	}
}

func TestSpellOptionsFitTheSpellsTheyNameAndOnlyWhenTheyDealDamage(t *testing.T) {
	t.Parallel()
	sp := burningFacts()
	f := FactsOfSpell(sp)
	for _, tc := range []struct {
		appliesTo string
		fits      bool
	}{
		{rules.SpellAppliesDamageSpell, true},
		{rules.SpellAppliesCantrip, false},
		{"school:evocation", true},
		{"school:necromancy", false},
		{fireType, true},
		{coldType, false},
	} {
		if got := f.Fits(link.SpellModifier{AppliesTo: tc.appliesTo}); got != tc.fits {
			t.Errorf("applies_to %q: fits = %v, want %v", tc.appliesTo, got, tc.fits)
		}
	}
	cantrip := FactsOfSpell(link.Spell{Level: 0, Damages: []link.Dice{{Count: 1, Sides: 10, DamageType: fireType}}})
	if !cantrip.Fits(link.SpellModifier{AppliesTo: rules.SpellAppliesCantrip}) {
		t.Error("a cantrip that deals damage does not fit cantrip")
	}
	if FactsOfSpell(link.Spell{Level: 1, School: "school:evocation"}).Fits(link.SpellModifier{AppliesTo: "school:evocation"}) {
		t.Error("a spell with no damage fits an option")
	}
}

func TestATypeSwapOffersTheOtherTypesOfItsList(t *testing.T) {
	t.Parallel()
	swap := link.SpellModifier{Change: rules.SpellChangeDamageTypeSwap, From: []string{fireType, coldType, "damage-type:lightning"}}
	got := FactsOfSpell(burningFacts()).SwapTypes(swap)
	if len(got) != 2 || got[0] != coldType || got[1] != "damage-type:lightning" {
		t.Errorf("swap types = %v, want cold and lightning", got)
	}
	if got := FactsOfSpell(link.Spell{Damages: []link.Dice{{DamageType: "damage-type:acid"}}}).SwapTypes(swap); got != nil {
		t.Errorf("a spell of a type outside the list offers %v, want none", got)
	}
}

func TestOptionsChangeTheDamageOfTheSpell(t *testing.T) {
	t.Parallel()
	swap := link.SpellModifier{Key: "swap", AppliesTo: "school:evocation", Change: rules.SpellChangeDamageTypeSwap, From: []string{fireType, coldType}}
	bonus := link.SpellModifier{Key: "bonus", AppliesTo: "damage_spell", Change: rules.SpellChangeBonusDamage, Bonus: 2}
	cold := link.SpellModifier{Key: "cold", AppliesTo: fireType, Change: rules.SpellChangeBonusDamage, Bonus: 3, BonusType: coldType, Resource: emberUses}
	dice := link.SpellModifier{Key: "dice", AppliesTo: "school:evocation", Change: rules.SpellChangeExtraDice, ExtraDice: 1}
	mods := []link.SpellModifier{swap, bonus, cold, dice}
	damages := func(sp link.Spell) []link.Dice { return sp.Damages }
	tests := []struct {
		name  string
		ticks []Tick
		slot  int
		want  []link.Dice
	}{
		{"only the always-on bonus", nil, 1, []link.Dice{{Count: 3, Sides: 6, Bonus: 2, DamageType: fireType}}},
		{"the swap turns the type, the bonus follows it", []Tick{{Mod: swap, Pick: coldType}}, 1, []link.Dice{{Count: 3, Sides: 6, Bonus: 2, DamageType: coldType}}},
		{
			"a ticked bonus of another type is a part of its own",
			[]Tick{{Mod: cold}},
			1,
			[]link.Dice{{Count: 3, Sides: 6, Bonus: 2, DamageType: fireType}, {Bonus: 3, DamageType: coldType}},
		},
		{"a higher slot adds the dice, the lower one does not", nil, 3, []link.Dice{{Count: 3 + 2, Sides: 6, Bonus: 2, DamageType: fireType}}},
	}
	for _, tc := range tests {
		got := damages(Apply(burningFacts(), mods, tc.ticks, tc.slot))
		if len(got) != len(tc.want) {
			t.Errorf("%s: damages = %+v, want %+v", tc.name, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s: damages = %+v, want %+v", tc.name, got, tc.want)
			}
		}
	}
	// The spell the options were applied to is left as it was.
	original := burningFacts()
	Apply(original, mods, []Tick{{Mod: swap, Pick: coldType}}, 3)
	if original.Damages[0].DamageType != fireType || original.Damages[0].Bonus != 0 || original.Damages[0].Count != 3 {
		t.Errorf("the options changed the spell's own damages: %+v", original.Damages)
	}
}

func TestAnExtraDiceOptionOfADamageTypeGoesToThatTypesDice(t *testing.T) {
	t.Parallel()
	sp := link.Spell{Level: 1, Damages: []link.Dice{{Count: 2, Sides: 6, DamageType: coldType}, {Count: 1, Sides: 4, DamageType: fireType}}}
	m := link.SpellModifier{AppliesTo: fireType, Change: rules.SpellChangeExtraDice, ExtraDice: 2}
	got := Apply(sp, []link.SpellModifier{m}, nil, 3).Damages
	if got[0].Count != 2 || got[1].Count != 1+2*2 {
		t.Errorf("damages = %+v, want the extra dice on the fire part only", got)
	}
	if got := Apply(link.Spell{Level: 0, Damages: sp.Damages}, []link.SpellModifier{m}, nil, 0).Damages; got[1].Count != 1 {
		t.Errorf("a cantrip got extra dice: %+v", got)
	}
}

func TestTheCastSheetListsTheOptionsThatFitWithTheirUses(t *testing.T) {
	t.Parallel()
	mods := []link.SpellModifier{
		{Key: "swap", NamePT: "Troca", AppliesTo: "damage_spell", Change: rules.SpellChangeDamageTypeSwap, From: []string{fireType, coldType}},
		{Key: "paid", NamePT: "Paga", AppliesTo: "school:evocation", Change: rules.SpellChangeBonusDamage, Bonus: 1, Resource: emberUses},
		{Key: "free", NamePT: "Livre", AppliesTo: "damage_spell", Change: rules.SpellChangeExtraDice, ExtraDice: 1},
		{Key: "cantrips", NamePT: "Truques", AppliesTo: "cantrip", Change: rules.SpellChangeBonusDamage, Bonus: 1},
		{Key: "lonely", NamePT: "Sozinha", AppliesTo: "damage_spell", Change: rules.SpellChangeDamageTypeSwap, From: []string{fireType, "damage-type:acid"}},
	}
	vitals := &playv1.CharacterVitals{Resources: []*playv1.ResourceUsage{{Key: emberUses, Total: 2, Used: 2}}}
	got := For(FactsOfSpell(burningFacts()), mods, vitals)
	byKey := map[string]*rulesv1.SpellTableOption{}
	for _, o := range got {
		byKey[o.GetKey()] = o
	}
	if len(got) != 4 || byKey["cantrips"] != nil {
		t.Fatalf("options = %v, want the four that fit a leveled spell of damage", got)
	}
	if o := byKey["swap"]; o.GetAlwaysOn() || len(o.GetDamageTypeKeys()) != 1 || o.GetDamageTypeKeys()[0] != coldType || !o.GetAllowed() {
		t.Errorf("the swap = %v, want a free choice of cold", o)
	}
	if o := byKey["free"]; !o.GetAlwaysOn() {
		t.Errorf("the extra dice with no resource = %v, want always on", o)
	}
	if o := byKey["paid"]; o.GetAlwaysOn() || o.GetAllowed() || o.GetUsesLeft() != 0 || o.GetDisabledReasonPt() == "" || o.GetResource() != emberUses {
		t.Errorf("the paid bonus with no use left = %v, want it off with a reason", o)
	}
}
