package floors

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Reliable Talent and the table's minimums compete for the floor of a roll: the highest wins, a tie keeps Reliable Talent, a minimum of another kind or limited to a damage type is not a floor of the roll.
func TestTheFloorOfARollIsTheHighestApplicableMinimum(t *testing.T) {
	t.Parallel()
	traits := link.Traits{RollMinimums: []link.RollMinimum{
		{Applies: []string{rules.RollAppliesAttack}, Value: 8, Source: "feat:eight"},
		{Applies: []string{rules.RollAppliesAttack, rules.RollAppliesSave}, Value: 12, Source: "feat:twelve"},
		{Applies: []string{rules.RollAppliesCheck}, Value: 10, Source: "feat:ten"},
		{Applies: []string{rules.RollAppliesSave}, Value: 18, Source: "feat:fire", DamageType: "damage-type:fire"},
		{Applies: []string{rules.RollAppliesSave}, Value: 12, Source: "feat:twelve-again"},
	}}
	belowTalent := link.Traits{RollMinimums: []link.RollMinimum{{Applies: []string{rules.RollAppliesCheck}, Value: 4, Source: "feat:four"}}}
	for _, tc := range []struct {
		name     string
		traits   link.Traits
		kind     string
		reliable bool
		want     Floor
	}{
		{"no minimum, no talent", link.Traits{}, rules.RollAppliesAttack, false, Floor{}},
		{"talent alone", link.Traits{}, rules.RollAppliesCheck, true, Floor{Value: 10, Source: ReliableTalentSource}},
		{"the highest of the kind", traits, rules.RollAppliesAttack, false, Floor{Value: 12, Source: "feat:twelve"}},
		{"a tie between minimums keeps the first", traits, rules.RollAppliesSave, false, Floor{Value: 12, Source: "feat:twelve"}},
		{"a minimum above the talent wins", traits, rules.RollAppliesAttack, true, Floor{Value: 12, Source: "feat:twelve"}},
		{"a tie keeps the talent", traits, rules.RollAppliesCheck, true, Floor{Value: 10, Source: ReliableTalentSource}},
		{"a minimum below the talent loses", belowTalent, rules.RollAppliesCheck, true, Floor{Value: 10, Source: ReliableTalentSource}},
		{"a damage type limits the minimum to the damage", link.Traits{RollMinimums: traits.RollMinimums[3:4]}, rules.RollAppliesSave, false, Floor{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := For(tc.traits, tc.kind, tc.reliable); got != tc.want {
				t.Errorf("For() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
