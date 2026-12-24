package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The target's sheet is read only when its senses can change the answer: a turn's options ask it for every target.
func TestAPairReadsTheTargetsSheetOnlyWhenItsSensesMatter(t *testing.T) {
	t.Parallel()
	target := playdb.Combatant{ID: "t"}
	for _, tt := range []struct {
		name       string
		conditions []string
		senses     link.Senses
		reads      int
		perceived  bool
	}{
		{name: "an attacker in plain sight", perceived: true},
		{name: "an invisible attacker", conditions: []string{"condition:invisible"}, reads: 1},
		{name: "an invisible attacker and a target with blindsight", conditions: []string{"condition:invisible"}, senses: link.Senses{BlindsightFt: 60}, reads: 1, perceived: true},
	} {
		reads := 0
		seen, err := eyes{theatre: true}.pair(playdb.Combatant{ID: "a", Conditions: tt.conditions}, target, link.Senses{}, func() (link.Sheet, error) {
			reads++
			return link.Sheet{Senses: tt.senses}, nil
		})
		if err != nil || reads != tt.reads || seen.AttackerPerceived != tt.perceived || !seen.TargetPerceived {
			t.Errorf("%s: %d reads, %+v, %v, want %d reads and the attacker perceived %v", tt.name, reads, seen, err, tt.reads, tt.perceived)
		}
	}
}
