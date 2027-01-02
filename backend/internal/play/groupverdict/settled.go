// Package groupverdict says when the verdict of a group check is settled.
package groupverdict

import "github.com/PuraFome/meuRPG/backend/internal/rules/combat"

// Settled says no answer still to come can change the verdict: enough of the asked passed already, or not even every
// missing one passing would be enough.
func Settled(passed, missing, asked int) bool {
	needed := combat.GroupCheckNeeded(asked)
	return passed >= needed || passed+missing < needed
}
