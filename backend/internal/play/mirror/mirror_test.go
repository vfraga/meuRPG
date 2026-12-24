package mirror

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestNeededByTheDuplicatesLeft(t *testing.T) {
	t.Parallel()
	for left, want := range map[int]int{0: 0, 1: 11, 2: 8, 3: 6} {
		if got := Needed(left); got != want {
			t.Errorf("Needed(%d) = %d, want %d", left, got, want)
		}
	}
}

func TestSettle(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                string
		face, left, natural int
		total               int
		stroke              bool
		struck, destroyed   bool
		wantLeft            int
	}{
		{"below the number needed", 5, 3, 20, 26, false, false, false, 3},
		{"a total of the armor class", 6, 3, 6, 12, false, true, true, 2},
		{"a total below it", 6, 3, 5, 11, false, true, false, 3},
		{"a natural 20 with a total below it", 8, 2, 20, 9, false, true, true, 1},
		{"a natural 1 with a total above it", 11, 1, 1, 30, false, true, false, 1},
		{"the last one", 11, 1, 10, 16, false, true, true, 0},
		{"Stroke of Luck on a miss", 6, 3, 2, 8, true, true, true, 2},
	} {
		r := Roll{Face: tc.face, Needed: Needed(tc.left), Left: tc.left, ArmorClass: ArmorClass(2)}
		r.Settle(tc.natural, tc.total, tc.stroke)
		if r.Struck != tc.struck || r.Destroyed != tc.destroyed || r.Left != tc.wantLeft {
			t.Errorf("%s: struck %v, destroyed %v, left %d; want %v, %v, %d", tc.name, r.Struck, r.Destroyed, r.Left, tc.struck, tc.destroyed, tc.wantLeft)
		}
	}
}

func TestLabelFollowsTheDuplicatesLeft(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]string{0: "x", 1: "1 reflexo", 3: "3 reflexos"} {
		mods := []rules.EffectModifier{{Kind: rules.ModifierDuplicates, Value: n}}
		if got := Label("x", mods); got != want {
			t.Errorf("Label(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestViewGivesTheFaceToWhoMayReadIt(t *testing.T) {
	t.Parallel()
	r := &Roll{Face: 14, Needed: 6, Struck: true, Left: 2, Readers: []string{"ana", "caio"}}
	if got := r.View(false, "ana", false); got.GetFace() != 0 || got.GetNeeded() != 0 || !got.GetStruck() || got.GetLeft() != 2 {
		t.Errorf("another reader reads %v", got)
	}
	if got := r.View(false, "caio", true); got.GetFace() != 14 || got.GetNeeded() != 6 {
		t.Errorf("the attacker's player reads %v", got)
	}
	if r.View(false, "bia", false) != nil || r.View(false, "bia", true) != nil {
		t.Error("a player who is not a reader reads nothing")
	}
	r.Readers = append(r.Readers, "")
	if r.View(false, "", false) != nil {
		t.Error("a viewer with no user reads nothing")
	}
	r.Readers = nil
	if r.View(false, "ana", false) != nil || r.View(true, "m", true).GetFace() != 14 {
		t.Error("with no reader the roll is the master's alone")
	}
}

func TestThePinKeepsOneListOfReadersForEachFace(t *testing.T) {
	t.Parallel()
	pin := Pin(&Roll{Face: 14, Readers: []string{"ana"}})
	if got := Pinned(pin, 0); got != 14 {
		t.Errorf("Pinned = %d, want 14", got)
	}
	if got := PinnedReaders(pin, 0); !slices.Equal(got.GetUserIds(), []string{"ana"}) || got.GetEveryone() {
		t.Errorf("PinnedReaders = %v, want ana", got)
	}
	if PinnedReaders(pin, 1) != nil || PinnedReaders(pin, -1) != nil || PinnedReaders(nil, 0) != nil {
		t.Error("an attack roll the pin does not hold has no reader")
	}
}

func TestARollReadByEveryone(t *testing.T) {
	t.Parallel()
	r := &Roll{Face: 14, Needed: 6, Struck: true, Left: 2, Everyone: true}
	for _, user := range []string{"duda", ""} {
		if got := r.View(false, user, false); !got.GetStruck() || got.GetLeft() != 2 || got.GetFace() != 0 {
			t.Errorf("viewer %q reads %v", user, got)
		}
	}
	if got := PinnedReaders(Pin(r), 0); !got.GetEveryone() {
		t.Errorf("PinnedReaders = %v, want everyone", got)
	}
}
