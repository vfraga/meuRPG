package rules

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A bonus_damage option whose amount is dice, not a fixed number (dice and dice_sides). The names are invented.

func dieBonus(dice string, sides int, damageType string) Effect {
	return Effect{Type: "spell_modifier", AppliesTo: SpellAppliesCantrip, SpellChange: SpellChangeBonusDamage, Dice: dice, DiceSides: sides, DamageType: damageType}
}

func TestABonusDamageOfDiceIsRefusedWithTheExtraDamagesShapes(t *testing.T) {
	t.Parallel()
	const at = "subclasses[0].levels[0].features[0].effects[0]"
	withChange := func(change string, e Effect) Effect {
		e.SpellChange = change
		return e
	}
	for _, tc := range []struct {
		name   string
		effect Effect
		reason string
		fields []string // any of them
	}{
		{"neither a value nor dice", Effect{Type: "spell_modifier", AppliesTo: SpellAppliesCantrip, SpellChange: SpellChangeBonusDamage}, ReasonValue, []string{".value"}},
		{"a value and dice", func() Effect { e := dieBonus("1", 8, ""); e.Value = "2"; return e }(), ReasonValue, []string{".value", ".dice"}},
		{"sides without dice", dieBonus("", 8, ""), ReasonValue, []string{".dice"}},
		{"dice without sides", dieBonus("1", 0, ""), ReasonValue, []string{".dice_sides"}},
		{"a die the menu does not have", dieBonus("1", 7, ""), ReasonValue, []string{".dice_sides"}},
		{"a d20", dieBonus("1", 20, ""), ReasonValue, []string{".dice_sides"}},
		{"dice that do not compile", dieBonus("mod(", 8, ""), ReasonFormula, []string{".dice"}},
		{"a swap with dice", withChange(SpellChangeDamageTypeSwap, Effect{Type: "spell_modifier", AppliesTo: SpellAppliesCantrip, From: []string{"damage-type:fire", "damage-type:cold"}, Dice: "1", DiceSides: 8}), ReasonValue, []string{".dice"}},
		{"extra dice per slot with dice", withChange(SpellChangeExtraDice, Effect{Type: "spell_modifier", AppliesTo: SpellAppliesCantrip, Count: 1, Dice: "1", DiceSides: 8}), ReasonValue, []string{".dice"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o := spellModifierOverlay(tc.effect)
			o.Strict = []string{optSubclass}
			_, err := loadForTest(t).With(o)
			var oe *OverlayError
			if !errors.As(err, &oe) || oe.Reason != tc.reason || !slices.ContainsFunc(tc.fields, func(f string) bool { return oe.Field == at+f }) {
				t.Errorf("error = %v, want reason %s at %v", err, tc.reason, tc.fields)
			}
		})
	}
}

// intField reads an int of the worked-out modifier by name: Dice and Sides do not exist before the change.
func intField(t *testing.T, m SpellModifier, name string) int {
	t.Helper()
	f := reflect.ValueOf(m).FieldByName(name)
	if !f.IsValid() || !f.CanInt() {
		t.Fatalf("SpellModifier has no int field %s", name)
	}
	return int(f.Int())
}

func TestASpellModifierOfDiceIsWorkedOutWithThem(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, dice string
		want       int // the number of dice at fighter 5; 0 leaves the effect out
	}{
		{"one die", "1", 1},
		{"a formula", "prof()", 3},
		{"more dice than the extra damage takes", "21", 0},
		{"no die", "0", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e := dieBonus(tc.dice, 8, "damage-type:cold")
			e.AppliesTo = "school:evocation"
			d := Derive(optBuild(5), withOverlay(t, spellModifierOverlay(e)))
			if tc.want == 0 {
				wantLeftOut(t, d)
				return
			}
			wantDice(t, d, tc.want)
		})
	}
}

func wantLeftOut(t *testing.T, d Derived) {
	t.Helper()
	raw, _ := json.Marshal(d.Issues)
	if len(d.SpellModifiers) != 0 || !strings.Contains(string(raw), "dano da opção de magia") {
		t.Errorf("modifiers = %+v, issues %s; want the effect left out with its issue", d.SpellModifiers, raw)
	}
}

func wantDice(t *testing.T, d Derived, want int) {
	t.Helper()
	if len(d.SpellModifiers) != 1 {
		t.Fatalf("spell modifiers = %+v, want one: issues %+v", d.SpellModifiers, d.Issues)
	}
	m := d.SpellModifiers[0]
	if dice, sides := intField(t, m, "Dice"), intField(t, m, "Sides"); dice != want || sides != 8 || m.Bonus != 0 || m.BonusType != "damage-type:cold" {
		t.Errorf("modifier = %+v, want %dd8 of cold and no fixed bonus", m, want)
	}
}

// The die is rolled with the damage: the cantrip's line and its damage number stay those of the spell (a guard).
func TestADieLeavesTheCantripsAttackLineAsItWas(t *testing.T) {
	t.Parallel()
	for name, bonusType := range map[string]string{"the spell's type": "", "another type": "damage-type:cold"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := cantripLineWith(t, pensantus(), "spell:fire-bolt", []Effect{dieBonus("1", 8, bonusType)})
			wantCantripLine(t, a, "1d10", DiceFormula{Count: 1, Sides: 10}, "1d10")
			if len(a.DamageBonuses) != 0 {
				t.Errorf("DamageBonuses = %+v, want none: the line has no field for dice", a.DamageBonuses)
			}
		})
	}
}

func TestTheMenuOffersAFixedNumberOrDiceForTheBonusDamage(t *testing.T) {
	t.Parallel()
	menu := withOverlay(t, spellModifierOverlay()).EffectMenu()
	i := slices.IndexFunc(menu.Lists, func(l MenuList) bool { return l.Name == ListSpellChanges })
	j := slices.IndexFunc(menu.Types, func(ty MenuType) bool { return ty.Type == "spell_modifier" })
	if i < 0 || j < 0 {
		t.Fatal("no spell_modifier on the menu")
	}
	k := slices.IndexFunc(menu.Lists[i].Values, func(v MenuValue) bool { return v.Key == SpellChangeBonusDamage })
	if v := menu.Lists[i].Values[k]; v.NamePT != "Dano extra" || !strings.Contains(v.HintPT, "fixo") || !strings.Contains(v.HintPT, "dado") {
		t.Errorf("the change = %q (%q), want \"Dano extra\" with a hint that says fixed or dice", v.NamePT, v.HintPT)
	}
	for _, name := range []string{"dice", "dice_sides"} {
		if !slices.ContainsFunc(menu.Types[j].Fields, func(f MenuField) bool { return f.Name == name }) {
			t.Errorf("the menu type has no %s field", name)
		}
	}
}
