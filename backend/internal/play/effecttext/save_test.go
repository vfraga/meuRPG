package effecttext

import (
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestSaveQuestionSaysWhatAPassOrAFailureDoes(t *testing.T) {
	t.Parallel()
	names := func(key string) string { return "<" + key + ">" }
	web := &rules.EffectDef{StartSave: &rules.EffectSave{Ability: "dex", OnFail: "effect:x"}}
	hold := &rules.EffectDef{EndSave: &rules.EffectSave{Ability: "wis", OnPass: "end"}}
	fear := &rules.EffectDef{EndSave: &rules.EffectSave{Ability: "wis", OnPass: "end", NotePT: "Só para quem não vê a zorva"}}
	for name, tc := range map[string]struct {
		def   *rules.EffectDef
		start bool
		want  string
	}{
		"no definition":           {nil, false, "Teste de resistência de Sabedoria."},
		"a pass that ends":        {hold, false, "Teste de resistência de Sabedoria. Se passar, o efeito acaba sobre você. Se falhar, ele continua."},
		"an end save with a note": {fear, false, "Teste de resistência de Sabedoria. Se passar, o efeito acaba sobre você. Se falhar, ele continua. Só para quem não vê a zorva."},
		"no note at the start":    {fear, true, "Teste de resistência de Sabedoria. Se passar, o efeito acaba sobre você. Se falhar, ele continua."},
		"a failure that holds":    {web, true, "Você começa o turno dentro do efeito. Teste de resistência de Sabedoria. Se falhar, o efeito prende você: <effect:x>."},
		"a start save at the end": {web, false, "Teste de resistência de Sabedoria."},
	} {
		if got := SaveQuestion(tc.def, tc.start, "Sabedoria", names); got != tc.want {
			t.Errorf("%s: SaveQuestion = %q, want %q", name, got, tc.want)
		}
	}
}

func TestUnreadPromptKeepsTheAbilityAndTheRoll(t *testing.T) {
	t.Parallel()
	p := &playv1.EffectSavePrompt{
		EffectId: "id", SourceNamePt: "Zorvak4321", Ability: "wis", AbilityNamePt: "Sabedoria", Phase: playv1.EffectPhase_EFFECT_PHASE_END,
		Dc: proto.Int32(37), Modifier: 2, Mode: "advantage", TextPt: "Zorvak4321",
	}
	UnreadPrompt(p)
	want := &playv1.EffectSavePrompt{
		SourceNamePt: "Outra fonte", Ability: "wis", AbilityNamePt: "Sabedoria", Modifier: 2, Mode: "advantage", TextPt: "Teste de resistência de Sabedoria.",
	}
	if !proto.Equal(p, want) {
		t.Errorf("UnreadPrompt = %v, want %v", p, want)
	}
}

func TestUnreadResultIsKeptAsItIsRead(t *testing.T) {
	t.Parallel()
	full := &playv1.EffectSaveResult{D20: 20, D20Faces: []int32{20}, Total: 22, Saved: true, Dc: proto.Int32(37), EffectEnded: true, TextPt: "Zorvak4321 acabou."}
	got, kept, err := UnreadResult(full)
	if err != nil {
		t.Fatalf("UnreadResult() error = %v", err)
	}
	want := &playv1.EffectSaveResult{D20: 20, D20Faces: []int32{20}, Total: 22, Saved: true}
	again, ok := KeptResult(kept)
	if !ok || !proto.Equal(got, want) || !proto.Equal(again, want) {
		t.Errorf("UnreadResult = %v, kept %v, want %v twice", got, again, want)
	}
	if full.GetTextPt() == "" || full.Dc == nil {
		t.Error("UnreadResult changed the result it was given")
	}
	if _, ok := KeptResult(nil); ok {
		t.Error("KeptResult(nil) says something was kept")
	}
}
