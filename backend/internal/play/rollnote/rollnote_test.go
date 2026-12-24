package rollnote

import (
	"encoding/json"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/damagesteps"
)

// The notes of a roll follow the hiding rule (RN-10): a hidden note, and a note stored with no judgement of its source, reads "Outra fonte" to a reader but the master, keeps its
// advantage or disadvantage and, for a bonus, its value; the master reads it in full. The judgement is stored with the note, so a roll
// read after it was written follows the rule too.
func TestRollNotesFollowTheHidingRule(t *testing.T) {
	t.Parallel()
	poisoned := Note{Kind: Poisoned, Label: LabelPoisoned}
	effect := Note{Kind: "effect", Label: "Efeito ativo", Adv: true}
	bonus := Note{Kind: EffectBonus, Label: "Marca", Value: 3}
	die := Note{Kind: EffectBonus, Label: "Marca", Die: DieText(-1, 4, 2)}
	hide := func(n Note) Note { return n.Judged(true) }
	show := func(n Note) Note { return n.Judged(false) }
	cases := []struct {
		name   string
		note   Note
		master *playv1.RollNote
		reader *playv1.RollNote
	}{
		{"a shown circumstance", show(poisoned), &playv1.RollNote{Kind: Poisoned, LabelPt: LabelPoisoned}, &playv1.RollNote{Kind: Poisoned, LabelPt: LabelPoisoned}},
		{"a hidden disadvantage", hide(poisoned), &playv1.RollNote{Kind: Poisoned, LabelPt: LabelPoisoned}, &playv1.RollNote{Kind: "other", LabelPt: damagesteps.OtherSource}},
		{"a hidden advantage", hide(effect), &playv1.RollNote{Kind: "effect", LabelPt: "Efeito ativo", Advantage: true}, &playv1.RollNote{Kind: "other", LabelPt: damagesteps.OtherSource, Advantage: true}},
		{"a shown bonus", show(bonus), &playv1.RollNote{Kind: EffectBonus, LabelPt: "Marca +3"}, &playv1.RollNote{Kind: EffectBonus, LabelPt: "Marca +3"}},
		// A note stored with no judgement reads as hidden to the reader, with its advantage and its bonus's value, and in full to the master.
		{"a circumstance with no judgement stored", poisoned, &playv1.RollNote{Kind: Poisoned, LabelPt: LabelPoisoned}, &playv1.RollNote{Kind: "other", LabelPt: damagesteps.OtherSource}},
		{"an advantage with no judgement stored", effect, &playv1.RollNote{Kind: "effect", LabelPt: "Efeito ativo", Advantage: true}, &playv1.RollNote{Kind: "other", LabelPt: damagesteps.OtherSource, Advantage: true}},
		{"a bonus with no judgement stored", bonus, &playv1.RollNote{Kind: EffectBonus, LabelPt: "Marca +3"}, &playv1.RollNote{Kind: EffectBonus, LabelPt: damagesteps.OtherSource + " +3"}},
		{"the roller's own Inspiração with no judgement stored", Note{Kind: Favor, Label: LabelFavor, Adv: true}, &playv1.RollNote{Kind: Favor, LabelPt: LabelFavor, Advantage: true}, &playv1.RollNote{Kind: Favor, LabelPt: LabelFavor, Advantage: true}},
		{"a hidden die", hide(die), &playv1.RollNote{Kind: EffectBonus, LabelPt: "Marca -1d4: 2"}, &playv1.RollNote{Kind: EffectBonus, LabelPt: damagesteps.OtherSource + " -1d4: 2"}},
		{"a hidden bonus", hide(bonus), &playv1.RollNote{Kind: EffectBonus, LabelPt: "Marca +3"}, &playv1.RollNote{Kind: EffectBonus, LabelPt: damagesteps.OtherSource + " +3"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			stored, err := json.Marshal(c.note)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			var back Note
			if err := json.Unmarshal(stored, &back); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			for _, r := range []struct {
				who    string
				master bool
				want   *playv1.RollNote
			}{{"the master", true, c.master}, {"the reader", false, c.reader}} {
				if got := back.Proto(r.master); got.GetKind() != r.want.GetKind() || got.GetLabelPt() != r.want.GetLabelPt() || got.GetAdvantage() != r.want.GetAdvantage() {
					t.Errorf("%s reads %v from the stored note %s, want %v", r.who, got, stored, r.want)
				}
			}
		})
	}
}
