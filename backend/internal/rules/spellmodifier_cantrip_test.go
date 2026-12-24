package rules

import (
	"fmt"
	"testing"
)

// An always-on bonus_damage option on the attack line of a cantrip that rolls to hit. The names are invented.

func focusBonus(appliesTo, value, damageType string) Effect {
	return Effect{Type: "spell_modifier", AppliesTo: appliesTo, SpellChange: SpellChangeBonusDamage, Value: value, DamageType: damageType}
}

// cantripLineWith derives b with one table feat per list of effects and answers the cantrip's attack line.
func cantripLineWith(t *testing.T, b Build, key string, feats ...[]Effect) Attack {
	t.Helper()
	o := Overlay{Revision: 1}
	for i, effects := range feats {
		k := fmt.Sprintf("feat:foco-ardente-%d", i) + tableSuffix
		o.Feats = append(o.Feats, TableFeat{
			TableEntry: TableEntry{Key: k, NamePT: fmt.Sprintf("Foco Ardente %d", i)}, DescPT: []string{"Uma opção de magia."}, Effects: effects,
		})
		b.Feats = append(b.Feats, k)
	}
	d := Derive(b, withOverlay(t, o))
	if len(d.SpellModifiers) != len(feats) {
		t.Fatalf("spell modifiers = %+v, want %d: issues %+v", d.SpellModifiers, len(feats), d.Issues)
	}
	a, ok := attackOf(d, key)
	if !ok {
		t.Fatalf("no %s attack", key)
	}
	return a
}

func wantCantripLine(t *testing.T, a Attack, damage string, dice DiceFormula, spellDice string) {
	t.Helper()
	if a.Damage != damage || a.DamageDice != dice || a.SpellDice != spellDice {
		t.Errorf("damage %q (dice %+v, spell dice %q), want %q (%+v, %q)", a.Damage, a.DamageDice, a.SpellDice, damage, dice, spellDice)
	}
}

func TestAnAlwaysOnBonusDamageIsOnTheCantripsAttackLine(t *testing.T) {
	t.Parallel()
	const fire, frost = "spell:fire-bolt", "spell:ray-of-frost"
	d10, d10plus3 := DiceFormula{Count: 1, Sides: 10}, DiceFormula{Count: 1, Sides: 10, Bonus: 3}
	for _, tc := range []struct {
		name, cantrip, damage, spellDice string
		dice                             DiceFormula
		effect                           Effect
	}{
		{"cantrips", fire, "1d10+3", "1d10", d10plus3, focusBonus(SpellAppliesCantrip, "3", "")},
		{"spells that deal damage", fire, "1d10+3", "1d10", d10plus3, focusBonus(SpellAppliesDamageSpell, "3", "")},
		{"its school", fire, "1d10+3", "1d10", d10plus3, focusBonus("school:evocation", "3", "")},
		{"its damage type", fire, "1d10+3", "1d10", d10plus3, focusBonus("damage-type:fire", "3", "")},
		{"a bonus of the line's own type", fire, "1d10+3", "1d10", d10plus3, focusBonus(SpellAppliesCantrip, "3", "damage-type:fire")},
		{"a bonus of another type", fire, "1d10", "1d10", d10, focusBonus(SpellAppliesCantrip, "3", "damage-type:cold")},
		{"another damage type", fire, "1d10", "1d10", d10, focusBonus("damage-type:cold", "3", "")},
		{"another school", fire, "1d10", "1d10", d10, focusBonus("school:necromancy", "3", "")},
		{"a cantrip of another type", frost, "1d8", "1d8", DiceFormula{Count: 1, Sides: 8}, focusBonus("damage-type:fire", "3", "")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantCantripLine(t, cantripLineWith(t, pensantus(), tc.cantrip, []Effect{tc.effect}), tc.damage, tc.dice, tc.spellDice)
		})
	}
}

func TestAnOptionWithAResourceLeavesTheCantripsAttackLine(t *testing.T) {
	t.Parallel()
	paid := focusBonus(SpellAppliesCantrip, "3", "")
	paid.Resource = optUses
	a := cantripLineWith(t, pensantus(), "spell:fire-bolt", []Effect{{Type: "resource", Resource: optUses, Max: "3", Recharge: "long_rest"}, paid})
	wantCantripLine(t, a, "1d10", DiceFormula{Count: 1, Sides: 10}, "1d10")
}

func TestTwoAlwaysOnBonusesAddUpOnTheCantripsAttackLine(t *testing.T) {
	t.Parallel()
	a := cantripLineWith(t, pensantus(), "spell:fire-bolt", []Effect{focusBonus(SpellAppliesCantrip, "3", "")}, []Effect{focusBonus("school:evocation", "2", "")})
	wantCantripLine(t, a, "1d10+5", DiceFormula{Count: 1, Sides: 10, Bonus: 5}, "1d10")
}

func TestAnAlwaysOnBonusDamageIsOnEldritchBlastsLineAndKeepsItsBeams(t *testing.T) {
	t.Parallel()
	b := standard("class:warlock", 5)
	b.Cantrips = []string{"spell:eldritch-blast"}
	a := cantripLineWith(t, b, "spell:eldritch-blast", []Effect{focusBonus(SpellAppliesCantrip, "3", "")})
	wantCantripLine(t, a, "1d10+3", DiceFormula{Count: 1, Sides: 10, Bonus: 3}, "1d10")
	if a.Beams != 2 {
		t.Errorf("Beams = %d, want 2", a.Beams)
	}
}

func TestAnAlwaysOnBonusOfAnotherTypeIsABonusPartOfTheCantripsLine(t *testing.T) {
	t.Parallel()
	a := cantripLineWith(t, pensantus(), "spell:fire-bolt", []Effect{focusBonus(SpellAppliesCantrip, "3", "damage-type:cold")})
	if len(a.DamageBonuses) != 1 || a.DamageBonuses[0].Amount != 3 || a.DamageBonuses[0].DamageType != "damage-type:cold" || a.DamageBonuses[0].DamageTypeNamePT == "" {
		t.Errorf("DamageBonuses = %+v, want 3 of cold", a.DamageBonuses)
	}
}
