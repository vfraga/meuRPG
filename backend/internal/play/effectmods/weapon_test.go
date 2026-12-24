package effectmods

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// TestDefAtCastPutsTheWeaponBonusAtItsSlot says the bonus grows with the slot, sits on the weapon the spell was cast on,
// and leaves the catalog's own entry as it is.
func TestDefAtCastPutsTheWeaponBonusAtItsSlot(t *testing.T) {
	t.Parallel()
	def := &rules.EffectDef{Modifiers: []rules.EffectModifier{{Kind: rules.ModifierWeaponBonus, Value: 1}}}
	sword := link.Spell{Level: 2, WeaponKey: "weapon:longsword", WeaponName: "Espada longa"}
	for slot, want := range map[int]int{2: 1, 3: 1, 4: 2, 5: 2, 6: 3, 9: 3} {
		m := DefAtCast(def, sword, slot).Modifiers[0]
		if m.Value != want || m.WeaponKey != sword.WeaponKey || m.WeaponNamePT != sword.WeaponName {
			t.Errorf("slot %d: +%d on %q (%q), want +%d on the sword", slot, m.Value, m.WeaponKey, m.WeaponNamePT, want)
		}
	}
	if m := DefAtSlot(def, 4).Modifiers[0]; m.Value != 3 || m.WeaponKey != "" {
		t.Errorf("four levels above: %+v, want +3 and no weapon", m)
	}
	if m := def.Modifiers[0]; m.Value != 1 || m.WeaponKey != "" {
		t.Errorf("the catalog's entry changed: %+v", m)
	}
}
