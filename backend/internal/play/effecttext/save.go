package effecttext

import (
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// otherSource is the name of an effect the reader of a saving throw may not read (RN-10).
const otherSource = "Outra fonte"

// SaveQuestion is what the sheet says of the saving throw an effect asks: no number, only the
// ability and what a pass or a failure does. start says it is asked at the start of the turn.
func SaveQuestion(def *rules.EffectDef, start bool, ability string, names func(string) string) string {
	lead := "Teste de resistência de " + ability + "."
	switch {
	case start && def != nil && def.StartSave != nil && def.StartSave.OnFail != "":
		return "Você começa o turno dentro do efeito. " + lead + " Se falhar, o efeito prende você: " + names(def.StartSave.OnFail) + "."
	case def != nil && def.EndSave != nil && def.EndSave.OnPass == "end":
		text := lead + " Se passar, o efeito acaba sobre você. Se falhar, ele continua."
		if note := def.EndSave.NotePT; note != "" && !start {
			text += " " + note + "."
		}
		return text
	}
	return lead
}

// SkipByRule says the effect's row gives this save a condition the app does not judge (Fear: only who
// does not see the caster repeats it), so whoever rolls it may leave it unrolled. start says it is
// asked at the start of the turn, which has no such condition.
func SkipByRule(def *rules.EffectDef, start bool) bool {
	return !start && def != nil && def.EndSave != nil && def.EndSave.NotePT != ""
}

// SetSkip says in a question whether its reader may leave the save unrolled. It comes in with
// Skippable true for the master alone. byRule is SkipByRule; owns and creature are of who saves: a
// player rolls for their own character, never for a creature, and no longer for one whose save was
// handed to the master (p.HandedToMaster), who keeps both flags.
func SetSkip(p *playv1.EffectSavePrompt, byRule, owns, creature bool) {
	p.SkipByRule = byRule && (p.Skippable || owns && !creature && !p.HandedToMaster)
	p.Skippable = p.Skippable || p.SkipByRule
}

// UnreadPrompt leaves in the question of a save only what a reader who may not read its effect gets:
// the ability and that it comes from another source. The bonus, the mode and the dice are the roll's.
func UnreadPrompt(p *playv1.EffectSavePrompt) {
	p.EffectId, p.Phase, p.Dc = "", playv1.EffectPhase_EFFECT_PHASE_UNSPECIFIED, nil
	p.SourceNamePt = otherSource
	p.Skippable, p.SkipByRule = false, false
	p.TextPt = SaveQuestion(nil, false, p.GetAbilityNamePt(), nil)
}

// UnreadResult is the answer to a save as a reader who may not read its effect gets it: the dice and
// whether it passed, with no DC and nothing of what a pass or a failure did. It is also returned
// encoded, for the event that answers a retry (KeptResult).
func UnreadResult(r *playv1.EffectSaveResult) (*playv1.EffectSaveResult, []byte, error) {
	out := proto.CloneOf(r)
	out.Dc, out.EffectEnded, out.TextPt = nil, false, ""
	kept, err := proto.Marshal(out)
	return out, kept, err
}

// KeptResult reads the answer UnreadResult encoded; false when nothing was kept.
func KeptResult(kept []byte) (*playv1.EffectSaveResult, bool) {
	out := &playv1.EffectSaveResult{}
	if len(kept) == 0 || proto.Unmarshal(kept, out) != nil {
		return nil, false
	}
	return out, true
}
