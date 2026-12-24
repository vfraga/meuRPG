package landing

import "testing"

func TestJudge(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		facts   Facts
		refused bool
		why     Why
	}{
		{"free", Facts{}, false, ""},
		{"too far", Facts{Far: true}, true, Far},
		{"out of sight", Facts{Unseen: true, Wall: true}, true, Unavailable},
		{"a known wall", Facts{Wall: true, KnownWall: true}, true, Unavailable},
		{"a creature in view", Facts{Taken: true, SeenTaken: true}, true, Unavailable},
		{"a wall not known", Facts{Wall: true}, false, Wall},
		{"a creature not in view", Facts{Taken: true}, false, Creature},
		{"master, a wall", Facts{Master: true, Wall: true, KnownWall: true}, true, Wall},
		{"master, a creature", Facts{Master: true, Taken: true, SeenTaken: true}, true, Creature},
		{"master, no sight", Facts{Master: true, Unseen: true}, false, ""},
		{"past the edge", Facts{OffMap: true, Taken: true}, true, Unavailable},
		{"master, past the edge", Facts{Master: true, OffMap: true}, true, Unavailable},
		{"accepted, past the edge", Facts{Accepted: true, OffMap: true}, false, Unavailable},
		{"accepted, too far", Facts{Accepted: true, Far: true}, false, Far},
		{"accepted, out of sight", Facts{Accepted: true, Unseen: true}, false, Unseen},
		{"accepted, a known wall", Facts{Accepted: true, Wall: true, KnownWall: true}, false, Wall},
		{"accepted by the master, a creature", Facts{Accepted: true, Master: true, Taken: true}, false, Creature},
	} {
		if refused, why := Judge(tc.facts); refused != tc.refused || why != tc.why {
			t.Errorf("%s: Judge() = %v %q, want %v %q", tc.name, refused, why, tc.refused, tc.why)
		}
	}
}

func TestMissRead(t *testing.T) {
	t.Parallel()
	o := MissOf(Wall)
	if failed, why := o.Read(false); !failed || why != "" {
		t.Errorf("Read(false) = %v %q, want the failure and no cause", failed, why)
	}
	if failed, why := o.Read(true); !failed || why == "" {
		t.Errorf("Read(true) = %v %q, want the failure and its cause", failed, why)
	}
	if MissOf("").Failed {
		t.Error("no cause is no failure")
	}
}
