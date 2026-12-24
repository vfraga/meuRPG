package lucky

import "testing"

// The text log lines add "Sortudo: 1 → 14." for the d20 Lucky rolled again, and nothing otherwise.
func TestNote(t *testing.T) {
	t.Parallel()
	if got := Note(&Reroll{Index: 0, From: 1, To: 14}); got != " Sortudo: 1 → 14." {
		t.Errorf("Note = %q, want %q", got, " Sortudo: 1 → 14.")
	}
	if got := Note(nil); got != "" {
		t.Errorf("Note(nil) = %q, want empty", got)
	}
}
