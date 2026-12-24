// Package featurepay says whether a spell slot may pay a table feature's summon in place of a use (#874).
package featurepay

import (
	"errors"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Check says why the slot named cannot pay a feature's summon whose entry's lowest circle that pays is minLevel (0: none
// pays) and whose grant has usesLeft of a resource that costs cost; nil when it can. useLeft says the refusal is that a
// use is left, which goes first: the call is well formed. Whether a slot of the circle is free is the spend's to say.
func Check(minLevel int, slot *playv1.SpellSlot, usesLeft, cost int) (useLeft bool, err error) {
	switch {
	case minLevel == 0:
		return false, errors.New("no spell slot pays this summon")
	case usesLeft >= max(cost, 1):
		return true, errors.New("the feature has a use left: it pays before a spell slot")
	case int(slot.GetLevel()) < minLevel || slot.GetLevel() > rules.MaxSlotLevel || slot.GetResource() != "":
		return false, errors.New("slot must be a spell slot of at least the circle that pays this summon")
	}
	return false, nil
}
