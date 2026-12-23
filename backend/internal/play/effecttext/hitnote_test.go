package effecttext

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The words of a hit effect are built from its modifier: the trigger when it says something, the save and the
// conditions with their length, and a short sentence when there is no save.
func TestHitNote(t *testing.T) {
	t.Parallel()
	names := func(k string) string {
		return map[string]string{
			"condition:blinded": "Cego", "condition:frightened": "Amedrontado", "condition:prone": "Caído",
		}[k]
	}
	hit := func(trigger, save, duration string, conds ...string) rules.EffectModifier {
		return rules.EffectModifier{Trigger: trigger, Save: save, ConditionDuration: duration, OnFailConditions: conds}
	}
	cases := []struct {
		name string
		mod  rules.EffectModifier
		want string
	}{
		{
			"next melee hit with a save and a condition", hit(rules.HitTriggerNextMeleeHit, "con", "", "condition:blinded"),
			"O efeito acaba com este golpe. Depois do dano, o alvo faz um teste de resistência de Constituição; se falhar, fica Cego até o fim do próximo turno dele.",
		},
		{"next hit, dice alone", hit(rules.HitTriggerNextHit, "", ""), "O efeito acaba com este golpe."},
		{
			"each hit lasting as the spell does", hit(rules.HitTriggerEachHit, "wis", rules.ConditionDurationSpellEnd, "condition:frightened"),
			"O efeito vale em cada golpe enquanto durar. Depois do dano, o alvo faz um teste de resistência de Sabedoria; se falhar, fica Amedrontado enquanto a magia durar.",
		},
		{
			"marked target and two conditions", hit(rules.HitTriggerMarkedTarget, "con", "", "condition:blinded", "condition:prone"),
			"O efeito vale nos golpes contra o alvo marcado. Depois do dano, o alvo faz um teste de resistência de Constituição; se falhar, fica Cego e Caído até o fim do próximo turno dele.",
		},
		{"a save with no condition", hit(rules.HitTriggerNextHit, "wis", ""), "O efeito acaba com este golpe. Depois do dano, o alvo faz um teste de resistência de Sabedoria."},
		{"conditions with no save are never given", hit(rules.HitTriggerEachHit, "", "", "condition:blinded"), "O efeito vale em cada golpe enquanto durar."},
		{"an unreadable condition is dropped", hit(rules.HitTriggerNextHit, "con", "", "condition:unknown", "condition:blinded"), "O efeito acaba com este golpe. Depois do dano, o alvo faz um teste de resistência de Constituição; se falhar, fica Cego até o fim do próximo turno dele."},
		{"no readable condition leaves the save alone", hit(rules.HitTriggerNextHit, "con", "", "condition:unknown"), "O efeito acaba com este golpe. Depois do dano, o alvo faz um teste de resistência de Constituição."},
		{"an unreadable ability leaves the trigger alone", hit(rules.HitTriggerNextHit, "xyz", "", "condition:blinded"), "O efeito acaba com este golpe."},
		{
			"three conditions", hit(rules.HitTriggerNextHit, "con", "", "condition:blinded", "condition:prone", "condition:frightened"),
			"O efeito acaba com este golpe. Depois do dano, o alvo faz um teste de resistência de Constituição; se falhar, fica Cego, Caído e Amedrontado até o fim do próximo turno dele.",
		},
	}
	for _, tc := range cases {
		if got := HitNote(tc.mod, names); got != tc.want {
			t.Errorf("%s: note = %q, want %q", tc.name, got, tc.want)
		}
	}
}
