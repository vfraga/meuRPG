package script_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/script"
)

func turns(seed int64, n int) []script.Turn {
	s := script.New(seed)
	var out []script.Turn
	for range n {
		out = append(out, s.Next())
	}
	return out
}

func TestSameSeedSameScript(t *testing.T) {
	if !reflect.DeepEqual(turns(3, 40), turns(3, 40)) {
		t.Fatal("one seed gave two scripts")
	}
	if reflect.DeepEqual(turns(3, 40), turns(4, 40)) {
		t.Fatal("two seeds gave one script")
	}
}

func TestATurnTakesTwentyToFortySeconds(t *testing.T) {
	outOfTurn := 0
	for _, turn := range turns(1, 200) {
		total := turn.Think + turn.Move + turn.Act
		if total < 20*time.Second || total > 40*time.Second {
			t.Fatalf("a turn takes %s", total)
		}
		if turn.OutOfTurn {
			outOfTurn++
		}
	}
	if outOfTurn == 0 || outOfTurn > 60 {
		t.Errorf("out of turn %d times in 200", outOfTurn)
	}
}

func TestTabsOpenWithinAHeartbeat(t *testing.T) {
	a, b := script.Opens(1, 14), script.Opens(1, 14)
	if !reflect.DeepEqual(a, b) || len(a) != 14 {
		t.Fatalf("one seed gave two openings: %v %v", a, b)
	}
	distinct := map[time.Duration]bool{}
	for _, d := range a {
		if d < 0 || d >= 25*time.Second {
			t.Errorf("opens at %s", d)
		}
		distinct[d] = true
	}
	if len(distinct) < 12 {
		t.Errorf("tabs open together: %v", a)
	}
}
