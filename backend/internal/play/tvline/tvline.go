// Package tvline holds the sentence of a combat log entry as the table screen shows it, over the entry a player reads.
package tvline

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Of is the sentence of one entry a player reads. A name of table content (RN-23) is not told: the
// master may have hidden the entry, so the sentence says only that it was used.
func Of(e *playv1.CombatLogEntry) (string, bool) {
	actor, target := e.GetActorLabel(), e.GetTargetLabel()
	what := ""
	// A key with "@mesa" anywhere is table content (a spell, or an action of a table feature), which the master may
	// have hidden. The name of a stat-block action of an NPC is the creature's own, as a player reads it.
	if e.GetKeyNamePt() != "" && !rules.IsTableKeyAnywhere(e.GetKey()) {
		what = e.GetKeyNamePt()
	}
	switch e.GetKind() {
	case playv1.CombatLogKind_COMBAT_LOG_KIND_COMBAT_BEGUN:
		return "O combate começou", true
	case playv1.CombatLogKind_COMBAT_LOG_KIND_COMBAT_ENDED:
		return "O combate terminou", true
	case playv1.CombatLogKind_COMBAT_LOG_KIND_DOOR_OPENED:
		return "Uma porta foi aberta", true
	}
	if actor == "" {
		return "", false
	}
	switch e.GetKind() {
	case playv1.CombatLogKind_COMBAT_LOG_KIND_COMBATANT_JOINED:
		return actor + " entrou no combate", true
	case playv1.CombatLogKind_COMBAT_LOG_KIND_MOVED:
		return actor + " se moveu", true
	case playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK:
		return attackLine(e, actor, target, what)
	case playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST:
		return castLine(e, actor, what), true
	case playv1.CombatLogKind_COMBAT_LOG_KIND_ACTION_READIED:
		return actor + " preparou uma ação", true
	case playv1.CombatLogKind_COMBAT_LOG_KIND_ACTION:
		if what == "" {
			return actor + " agiu", true
		}
		return actor + " usou " + what, true
	}
	return "", false
}

// castLine is "Pensantus conjurou Bola de Fogo".
func castLine(e *playv1.CombatLogEntry, actor, what string) string {
	if what == "" {
		what = "uma magia"
	}
	line := actor + " conjurou " + what
	if e.GetSpell().GetFailed() {
		return line + ": a magia falhou"
	}
	return line
}

// attackLine is "Toren atacou Goblin: acertou".
func attackLine(e *playv1.CombatLogEntry, actor, target, what string) (string, bool) {
	if target == "" {
		return "", false
	}
	line := actor + " atacou " + target
	if what != "" {
		line += " com " + what
	}
	switch e.GetOutcome() {
	case playv1.AttackOutcome_ATTACK_OUTCOME_HIT:
		return line + ": acertou", true
	case playv1.AttackOutcome_ATTACK_OUTCOME_CRITICAL_HIT:
		return line + ": acerto crítico", true
	case playv1.AttackOutcome_ATTACK_OUTCOME_MISS:
		return line + ": errou", true
	}
	return line, true
}
