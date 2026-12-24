package effecttext

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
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

func TestSetSkip(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		master, handed, owns, creature        bool
		wantSkippable, wantSkipByRule, byRule bool
	}{
		{name: "the master, a handed save", master: true, handed: true, byRule: true, wantSkippable: true, wantSkipByRule: true},
		{name: "the master, no condition", master: true, wantSkippable: true},
		{name: "who rolls", owns: true, byRule: true, wantSkippable: true, wantSkipByRule: true},
		{name: "who handed the save to the master", handed: true, owns: true, byRule: true},
		{name: "who plays a creature", owns: true, creature: true, byRule: true},
		{name: "another player", byRule: true},
	} {
		p := &playv1.EffectSavePrompt{Skippable: tc.master, HandedToMaster: tc.handed}
		SetSkip(p, tc.byRule, tc.owns, tc.creature)
		if p.GetSkippable() != tc.wantSkippable || p.GetSkipByRule() != tc.wantSkipByRule {
			t.Errorf("%s: skippable, skip_by_rule = %v, %v; want %v, %v", tc.name, p.GetSkippable(), p.GetSkipByRule(), tc.wantSkippable, tc.wantSkipByRule)
		}
	}
}
