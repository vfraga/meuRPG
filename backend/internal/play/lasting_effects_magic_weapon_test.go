package play

import (
	"fmt"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Magic Weapon: the bonus on the named weapon, its magical damage and what the card says.

// The slot sets the bonus: +1 with a 2nd or 3rd level slot, +2 with a 4th or 5th, +3 with a 6th.
func TestMagicWeaponBonusFollowsTheSlot(t *testing.T) {
	t.Parallel()
	for slot, plus := range map[int32]int32{2: 1, 3: 1, 4: 2, 5: 2, 6: 3} {
		t.Run(fmt.Sprintf("slot %d", slot), func(t *testing.T) {
			t.Parallel()
			a := newEnchanters(t)
			axe, bow := sheetLine(t, a.toren, battleaxe), sheetLine(t, a.toren, shortbowKey)
			e := a.castersFight(t, 1)
			a.enchant(t, e, slot, "Toren", battleaxe)
			e = a.passTo(t, e, "Toren")
			for who, u := range map[string]*user{"the master": a.master, "Toren's player": a.caio} {
				o := a.mustOptions(t, u, e, "Toren")
				wantLine(t, who+": the named weapon", o, axe, plus)
				wantLine(t, who+": the other weapon", o, bow, 0)
			}
			hit := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(15))
			if got := hit.GetRoll().GetD20().GetModifier(); got != axe.GetAttackBonus()+plus {
				t.Errorf("RollAttack with the named weapon: modifier %+d, want %+d", got, axe.GetAttackBonus()+plus)
			}
			dmg := a.mustDamage(t, a.caio, e, hit.GetPendingDamage().GetId(), inAppDamage).GetPendingDamage()
			if got := dmg.GetRoll().GetModifier(); got != axe.GetDamageDice().GetBonus()+plus {
				t.Errorf("damage of the named weapon: modifier %+d, want %+d", got, axe.GetDamageDice().GetBonus()+plus)
			}
			shot := a.mustAttack(t, a.caio, e, "Toren", shortbowKey, "Capitão Goblin", inAppRoll)
			if got := shot.GetRoll().GetD20().GetModifier(); got != bow.GetAttackBonus() {
				t.Errorf("RollAttack with the other weapon: modifier %+d, want %+d", got, bow.GetAttackBonus())
			}
		})
	}
}

// A grick halves the damage of nonmagical weapons: the enchanted rapier passes whole, the same
// bearer's battleaxe is halved.
func TestMagicWeaponDamageIsMagicalAgainstAResistantCreature(t *testing.T) {
	t.Parallel()
	a := newWeaponParty(t, []string{rapier, battleaxe}, nil)
	sword, axe := sheetLine(t, a.toren, rapier), sheetLine(t, a.toren, battleaxe)
	e := a.monsterSetup(t, true)
	a.h.roller.queue(1)
	added := a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Hidden = "monster:grick", 1, new(false)
	})
	grick := byLabelID(t, added.GetEncounter(), added.GetCombatantIds()[0])
	e = a.begin(t, a.get(t, a.master))
	e = a.passTo(t, e, "Pensantus")
	a.enchant(t, e, 2, "Toren", rapier)
	e = a.passTo(t, e, "Toren")

	before, _, _ := a.hp(t, grick)
	for _, key := range []string{rapier, battleaxe} {
		hit := a.mustAttack(t, a.caio, e, "Toren", key, grick, d20(15))
		a.mustDamage(t, a.caio, e, hit.GetPendingDamage().GetId(), typedDamage(6))
	}
	want := before - (6 + sword.GetDamageDice().GetBonus() + 1) - (6+axe.GetDamageDice().GetBonus())/2
	if got, _, _ := a.hp(t, grick); got != want {
		t.Errorf("the grick has %d hit points, want %d: the rapier whole, the battleaxe halved", got, want)
	}
}

// weaponModifier is the card's bonus on a weapon, nil when the reader has none.
func weaponModifier(card *playv1.LastingEffect) *playv1.EffectModifier {
	for _, m := range card.GetModifiers() {
		if m.GetKind() == playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_WEAPON_BONUS {
			return m
		}
	}
	return nil
}

// The card names the weapon and the bonus for the master, the bearer's player and the caster's
// player; a card the master hides is not read by the others.
func TestMagicWeaponCardNamesTheWeaponAndTheBonus(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	name := sheetLine(t, a.toren, battleaxe).GetNamePt()
	e := a.castersFight(t, 1)
	a.enchant(t, e, 4, "Toren", battleaxe)
	for who, u := range map[string]*user{"the master": a.master, "the bearer's player": a.caio, "the caster's player": a.ana} {
		card := cardOf(t, byLabel(t, a.get(t, u), "Toren"), magicWeaponKey)
		m := weaponModifier(card)
		if m.GetValue() != 2 || m.GetWeaponKey() != battleaxe || m.GetWeaponNamePt() != name {
			t.Errorf("%s reads the bonus %v, want +2 on %s (%q)", who, m, battleaxe, name)
		}
		raw, err := protojson.Marshal(card)
		if err != nil {
			t.Fatalf("Marshal(card) error = %v", err)
		}
		if want := "Vale para a arma de Toren. Se ela mudar de mãos, o mestre ajusta."; !strings.Contains(string(raw), want) {
			t.Errorf("%s: the card does not say %q: %s", who, want, raw)
		}
	}
	a.hideCard(t, e, a.mustMagic(t, "Toren").GetId())
	if card := cardOf(t, byLabel(t, a.get(t, a.bia), "Toren"), magicWeaponKey); card != nil {
		t.Errorf("another player reads the hidden card: %v", card)
	}
}
