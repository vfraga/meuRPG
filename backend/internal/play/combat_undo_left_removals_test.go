package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Of who the master took out of the fight more than once, the last removal that no undo took back says how it left
// (#2087): each player's log reads as in a fight where the earlier removals never happened.
func TestTheLastRemovalThatNoUndoTookBackCounts(t *testing.T) {
	t.Parallel()
	type line struct {
		kind          playv1.CombatLogKind
		actor, target string
	}
	read := func(t *testing.T, first, last, earlier bool) map[string][]line {
		t.Helper()
		a := newArmed(t)
		e := a.closeFight(t)
		a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(1))
		a.markHidden(t, "Goblin", first)
		if earlier {
			a.mustRemove(t, e, "Goblin")
			a.undoLast(t, e)
		}
		a.markHidden(t, "Goblin", last)
		a.mustRemove(t, e, "Goblin")
		out := map[string][]line{}
		for name, u := range map[string]*user{"Caio": a.caio, "Ana": a.ana, "Bia": a.bia} {
			for _, en := range a.entriesOf(t, u, e) {
				out[name] = append(out[name], line{en.GetKind(), en.GetActorLabel(), en.GetTargetLabel()})
			}
		}
		return out
	}
	for name, row := range map[string]struct{ first, last bool }{"one order": {true, false}, "the other order": {false, true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, want := read(t, row.first, row.last, true), read(t, row.first, row.last, false)
			for who := range map[string]bool{"Caio": true, "Ana": true, "Bia": true} {
				if !slices.Equal(got[who], want[who]) {
					t.Errorf("%s reads %v, want %v", who, got[who], want[who])
				}
			}
		})
	}
}
