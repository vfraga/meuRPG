package play

import (
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rollbonus"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The flat bonus a table spell's roll_bonus effect adds to attack rolls, saving throws and ability
// checks counts wherever a die of Bênção would, and shows as a source of the roll like the bonus
// of a skill.

// rollBonusesOf lists the flat bonuses the effects on a combatant add to a roll of the kind
// (rules.RollAppliesAttack, ...Save or ...Check), one for each effect.
func rollBonusesOf(states map[string][]playdb.CombatantState, id, applies string) []rollbonus.Bonus {
	var out []rollbonus.Bonus
	for _, st := range effectsOn(states, id) {
		if n := combat.RollBonus(effectModifiers(st), applies); n != 0 {
			out = append(out, rollbonus.Bonus{Key: conv.OrZero(st.SourceKey), Value: n, Hidden: !st.PlayerVisible, OwnerOnly: st.Audience == audienceOwner})
		}
	}
	return out
}

// withRollBonus is the saving throw with the flat bonus the effects on the combatant add to it.
func withRollBonus(save link.Save, states map[string][]playdb.CombatantState, id, applies string) link.Save {
	save.Bonus += rollbonus.Total(rollBonusesOf(states, id, applies))
	return save
}
