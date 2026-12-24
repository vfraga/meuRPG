// Package loglines holds what is said of a combat log's lines by their kind alone: who reads them whatever the fog says,
// which say the master acted for a player, and how they are grouped by round.
package loglines

import playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"

// OwnerReads are the lines the owner of the acting combatant reads whatever the fog says (RN-10, RN-29), and for a consumable's
// use the receiver's owner too; the other players read a line by the table's visibility, the whole table a CONSUMABLE_USED line.
var OwnerReads = map[playv1.CombatLogKind]bool{
	playv1.CombatLogKind_COMBAT_LOG_KIND_RECHARGE_ROLLED:         true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_GEAR_SWAPPED:            true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_ITEM_CHARGE_SPENT:       true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_ITEM_LAST_CHARGE_ROLLED: true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_AMMUNITION_SPENT:        true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_CONSUMABLE_USED:         true,
}

// ActedForPlayer are the lines of what a character does on its turn: when the master's hand
// made one for a player's character, the line says so (his corrections of hit points, conditions
// and the like are the master's own tools, not an act for the character).
var ActedForPlayer = map[playv1.CombatLogKind]bool{
	playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK:                  true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST:              true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_DEATH_SAVE:              true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_MOVED:                   true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_ACTION:                  true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_GEAR_SWAPPED:            true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_ACTION_READIED:          true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_ITEM_CHARGE_SPENT:       true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_ITEM_LAST_CHARGE_ROLLED: true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_AMMUNITION_SPENT:        true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_CONSUMABLE_USED:         true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_FEATURE_USED:            true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_RESOURCE:                true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_WILD_SHAPE:              true,
	playv1.CombatLogKind_COMBAT_LOG_KIND_TURN_PART_ENDED:         true,
}

// AppendToRound puts a line in the group of its round: the last group when it is the
// round's, else a new one.
func AppendToRound(rounds []*playv1.CombatLogRound, out *playv1.CombatLogEntry) []*playv1.CombatLogRound {
	if n := len(rounds); n == 0 || rounds[n-1].Round != out.Round {
		rounds = append(rounds, &playv1.CombatLogRound{Round: out.Round})
	}
	last := rounds[len(rounds)-1]
	last.Entries = append(last.Entries, out)
	return rounds
}
