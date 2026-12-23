package effecttext

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestSkipByRule(t *testing.T) {
	noted := &rules.EffectSave{Ability: "wis", OnPass: "end", NotePT: "Só repete o teste quem não vê quem conjurou"}
	plain := &rules.EffectSave{Ability: "wis", OnPass: "end"}
	for _, tc := range []struct {
		name  string
		def   *rules.EffectDef
		start bool
		want  bool
	}{
		{"the row gives the save a condition", &rules.EffectDef{EndSave: noted}, false, true},
		{"the save of the start of the turn has none", &rules.EffectDef{EndSave: noted, StartSave: plain}, true, false},
		{"a save with no note", &rules.EffectDef{EndSave: plain}, false, false},
		{"an effect with no save", &rules.EffectDef{}, false, false},
		{"no definition", nil, false, false},
	} {
		if got := SkipByRule(tc.def, tc.start); got != tc.want {
			t.Errorf("%s: SkipByRule() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
