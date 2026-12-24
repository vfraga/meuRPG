package damagesteps

import (
	"reflect"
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
	fire := []string{"damage-type:fire"}
	got := TraitModifier(link.Resistance{Source: "race:x", DamageTypes: fire})
	if want := (combat.Modifier{Kind: combat.StepResistance, Source: "race:x", DamageTypes: fire}); !reflect.DeepEqual(got, want) {
		t.Errorf("TraitModifier() of a trait with its source and types = %+v, want %+v", got, want)
	}
}
