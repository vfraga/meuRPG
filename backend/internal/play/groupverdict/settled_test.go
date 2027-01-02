package groupverdict

import "testing"

// A group check's verdict is settled when no answer still to come can change it (SRD 5.1, "Group Checks").
func TestSettled(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                   string
		passed, missing, asked int
		want                   bool
	}{
		{"nobody answered", 0, 3, 3, false},
		{"one passed, two to answer", 1, 2, 3, false},
		{"enough passed already", 2, 1, 3, true},
		{"one failed, two can still pass", 0, 2, 3, false},
		{"two failed, one cannot be enough", 0, 1, 3, true},
		{"all answered and failed", 1, 0, 3, true},
		{"half of four passed", 2, 2, 4, true},
		{"one of four with one to answer is still open", 1, 1, 4, false},
		{"nobody of four can pass enough", 0, 1, 4, true},
	} {
		if got := Settled(tc.passed, tc.missing, tc.asked); got != tc.want {
			t.Errorf("%s: Settled(%d, %d, %d) = %v, want %v", tc.name, tc.passed, tc.missing, tc.asked, got, tc.want)
		}
	}
}
