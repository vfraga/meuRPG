package tvline

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// RN-23: a line never names a table entry.
func TestOfNamesNoTableContent(t *testing.T) {
	t.Parallel()
	cast := func(key, name string) *playv1.CombatLogEntry {
		return &playv1.CombatLogEntry{Kind: playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST, ActorLabel: "Pensantus", Key: key, KeyNamePt: name}
	}
	for _, c := range []struct {
		entry *playv1.CombatLogEntry
		want  string
		ok    bool
	}{
		{cast("spell:fire-bolt", "Raio de Fogo"), "Pensantus conjurou Raio de Fogo", true},
		{&playv1.CombatLogEntry{Kind: playv1.CombatLogKind_COMBAT_LOG_KIND_COMBATANT_JOINED, ActorLabel: "Brisa"}, "Brisa entrou no combate", true},
		{cast("spell:raio-de-nanquim@mesa", "Raio de Nanquim"), "Pensantus conjurou uma magia", true},
		{&playv1.CombatLogEntry{Kind: playv1.CombatLogKind_COMBAT_LOG_KIND_ACTION, ActorLabel: "Toren", Key: "feature:x@mesa:disengage", KeyNamePt: "Passo de Bruma"}, "Toren agiu", true},
		{&playv1.CombatLogEntry{Kind: playv1.CombatLogKind_COMBAT_LOG_KIND_ACTION, ActorLabel: "Garra-Torta", Key: "monster:garra-torta@mesa#claws", KeyNamePt: "Garras"}, "Garra-Torta agiu", true},
		{&playv1.CombatLogEntry{Kind: playv1.CombatLogKind_COMBAT_LOG_KIND_HIT_POINTS_ADJUSTED, TargetLabel: "Goblin"}, "", false},
		{&playv1.CombatLogEntry{Kind: playv1.CombatLogKind_COMBAT_LOG_KIND_LEGENDARY_SPENT, ActorLabel: "Dragão"}, "", false},
		{&playv1.CombatLogEntry{Kind: playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK, ActorLabel: "Toren"}, "", false},
		{&playv1.CombatLogEntry{Kind: playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST, ActorLabel: "Pensantus", KeyNamePt: "Passo Nebuloso", Spell: &playv1.CombatLogSpell{Failed: true}}, "Pensantus conjurou Passo Nebuloso: a magia falhou", true},
	} {
		got, ok := Of(c.entry)
		if got != c.want || ok != c.ok {
			t.Errorf("Of(%v) = %q, %v; want %q, %v", c.entry, got, ok, c.want, c.ok)
		}
	}
}
