package statblock

import (
	"fmt"
	"strconv"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// DamageDiceText writes a damage part's dice: "2d8 + 8", "1d6 - 1", or a flat "5".
func DamageDiceText(d rules.DiceFormula) string {
	if d.Count == 0 {
		return strconv.Itoa(d.Bonus)
	}
	text := fmt.Sprintf("%dd%d", d.Count, d.Sides)
	switch {
	case d.Bonus > 0:
		text += fmt.Sprintf(" + %d", d.Bonus)
	case d.Bonus < 0:
		text += fmt.Sprintf(" - %d", -d.Bonus)
	}
	return text
}

// AttackReachPT is a melee attack's reach in meters, or a ranged attack's range ("18 m / 72 m").
func AttackReachPT(a *rules.ActionAttack) string {
	if a.Melee {
		return reach.Meters(conv.Int32(a.ReachFt))
	}
	text := reach.Meters(conv.Int32(a.RangeFt))
	if a.LongRangeFt > 0 {
		text += " / " + reach.Meters(conv.Int32(a.LongRangeFt))
	}
	return text
}
