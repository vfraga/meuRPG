package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master reads a group check's verdict only when it is settled: closed, enough passes already, or passes plus the
// members still to answer not enough. Stealth is +2, +2, +3, the DC 12. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

func TestTheMasterReadsAGroupVerdictOnlyWhenItIsSettled(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		faces []int // Toren, Pensantus, Brisa, in the order they answer
		known []bool
		want  bool
	}{
		{"two pass", []int{10, 10}, []bool{false, true}, true},
		{"two fail", []int{2, 2}, []bool{false, true}, false},
		{"one passes and one fails", []int{10, 2}, []bool{false, false}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			asked := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.ShowDc = true })
			if asked.GetVerdictKnown() {
				t.Errorf("with nobody answering the master reads a verdict: %v", asked)
			}
			for i, face := range tc.faces {
				a.mustRollGroup(t, []*user{a.caio, a.ana, a.bia}[i], asked.GetId(), face)
				a.wantOpenVerdict(t, i+1, tc.known[i], tc.known[i] && tc.want)
			}
			closed := a.mustCloseGroup(t, asked.GetId())
			if !closed.GetVerdictKnown() {
				t.Errorf("the master reads no verdict on the closed check: %v", closed)
			}
		})
	}
}

// wantOpenVerdict checks what is read of an open check after so many answers: the master the verdict once it is known,
// Toren's player none.
func (a *armed) wantOpenVerdict(t *testing.T, answers int, known, passed bool) {
	t.Helper()
	if v := a.groupView(t, a.master); v.GetVerdictKnown() != known || v.GetGroupPassed() != passed {
		t.Errorf("after %d answers the master reads known %v, passed %v, want %v, %v", answers, v.GetVerdictKnown(), v.GetGroupPassed(), known, passed)
	}
	if p := a.groupView(t, a.caio); p.GetVerdictKnown() || p.GetGroupPassed() {
		t.Errorf("Toren's player reads a verdict before the close: %v", p)
	}
}

// With the DC hidden a player reads nothing that says the verdict is settled, settled or not.
func TestAPlayerOfAHiddenDCReadsNothingOfASettledGroupVerdict(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	asked := a.mustRequestGroup(t, nil)
	a.mustRollGroup(t, a.caio, asked.GetId(), 10)
	a.mustRollGroup(t, a.ana, asked.GetId(), 10)
	if v := a.groupView(t, a.master); !v.GetVerdictKnown() {
		t.Fatalf("two of three passed and the master reads no verdict: %v", v)
	}
	for who, u := range map[string]*user{"Toren's player": a.caio, "Brisa's player": a.bia} {
		v := a.groupView(t, u)
		if v.GetVerdictKnown() || v.GetGroupPassed() || v.GetPassedCount() != 0 || v.GetNeeded() != 0 || v.GetDc() != 0 {
			t.Errorf("%s reads of a settled verdict: %v", who, v)
		}
	}
}
