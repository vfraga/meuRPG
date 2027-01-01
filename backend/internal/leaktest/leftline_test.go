package leaktest

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// takeOutLeft takes the line that says a combatant left the fight (#1662, RN-22) out of a person's log. The log holds exactly
// one, of that name, that names nothing else of who left; a round it leaves with no line goes with it.
func takeOutLeft(t *testing.T, who string, log *playv1.ListCombatLogResponse, name string, master bool) *playv1.ListCombatLogResponse {
	t.Helper()
	var names []string
	for _, r := range log.GetRounds() {
		r.Entries = slices.DeleteFunc(r.Entries, func(e *playv1.CombatLogEntry) bool {
			if e.GetKind() != playv1.CombatLogKind_COMBAT_LOG_KIND_COMBATANT_LEFT {
				return false
			}
			alone := &playv1.CombatLogEntry{Id: e.GetId(), Kind: e.GetKind(), At: e.GetAt(), Round: e.GetRound(), ActorLabel: e.GetActorLabel(), Seq: e.GetSeq()} // Seq: the master's copy numbers its lines
			alone.Undoable = e.GetUndoable() && master                                                                                                            // "Desfazer" takes the removal back (#2087), for the master alone
			if !proto.Equal(e, alone) {
				t.Errorf("%s: the line of who left says more than the name: %v", who, e)
			}
			names = append(names, e.GetActorLabel())
			return true
		})
	}
	if !slices.Equal(names, []string{name}) {
		t.Errorf("%s reads the lines of who left %q, want one of %q", who, names, name)
	}
	log.Rounds = slices.DeleteFunc(log.Rounds, func(r *playv1.CombatLogRound) bool { return len(r.GetEntries()) == 0 })
	return log
}

// takeOutLinesOf takes the lines a combatant made, or was the target of, out of a person's log, which holds one at least.
func takeOutLinesOf(t *testing.T, who string, log *playv1.ListCombatLogResponse, id string) {
	t.Helper()
	n := 0
	for _, r := range log.GetRounds() {
		r.Entries = slices.DeleteFunc(r.Entries, func(e *playv1.CombatLogEntry) bool {
			its := e.GetActorId() == id || e.GetTargetId() == id
			if its {
				n++
			}
			return its
		})
	}
	if n == 0 {
		t.Errorf("%s reads no line of who left", who)
	}
	log.Rounds = slices.DeleteFunc(log.Rounds, func(r *playv1.CombatLogRound) bool { return len(r.GetEntries()) == 0 })
}

// linesOf are the lines of a log as the reader has them. The numbers of the log are set aside, and the mark of the one line the
// master can undo, which goes with the last event and not with the line.
func linesOf(t *testing.T, log *playv1.ListCombatLogResponse) string {
	t.Helper()
	lines := proto.Clone(&playv1.ListCombatLogResponse{Rounds: log.GetRounds()}).(*playv1.ListCombatLogResponse)
	for _, r := range lines.GetRounds() {
		for _, e := range r.GetEntries() {
			e.Undoable = false
		}
	}
	return plain(t, lines)
}

// wantSameLines holds #1909: who the master takes out of the fight stays on the lines written before, so a reader's lines right
// after the removal are the ones they read right before it, to the letter. The line of the removal is taken out first.
func wantSameLines(t *testing.T, who, before, after string) {
	t.Helper()
	if after != before {
		t.Errorf("%s reads after the removal:\n%s\nwant what they read before it:\n%s", who, after, before)
	}
}

// labelOfFighter is the label the master reads for a combatant, taken before it leaves.
func (rt *rollsTable) labelOfFighter(t *testing.T, id string) string {
	t.Helper()
	for _, c := range rt.encounterOf(rt.master).GetCombatants() {
		if c.GetId() == id {
			return c.GetLabel()
		}
	}
	t.Fatalf("no combatant %s in the fight", id)
	return ""
}
