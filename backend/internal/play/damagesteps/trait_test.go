package damagesteps

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

func TestTraitModifier(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		kind string
		want combat.Modifier
	}{
		{"", combat.Modifier{Kind: combat.StepResistance}},
		{rules.ResistanceKindImmune, combat.Modifier{Kind: combat.StepImmunity}},
		{rules.ResistanceKindVulnerable, combat.Modifier{Kind: combat.StepVulnerability}},
	} {
		got := TraitModifier(link.Resistance{Kind: tc.kind, Nonmagical: true})
		if got.Kind != tc.want.Kind || got.Qualifier != combat.QualifierNonmagical {
			t.Errorf("TraitModifier(%q) = %+v, want kind %v for nonmagical damage", tc.kind, got, tc.want.Kind)
		}
	}
}
