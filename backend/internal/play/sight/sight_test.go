package sight

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules/vision"
)

// every is an observer with all the senses, and ordinary what it asks the map with when nothing is in the way.
var (
	every    = link.Senses{DarkvisionFt: 60, BlindsightFt: 30, TruesightFt: 40, DevilsSightFt: 50}
	ordinary = vision.Senses{DarkvisionFt: 60, BlindsightFt: 30, TruesightFt: 40, DevilsSightFt: 50}
	blind    = vision.Senses{BlindsightFt: 30}
	piercing = vision.Senses{BlindsightFt: 30, TruesightFt: 40}
)

// mapAnswer is a fake onMap: what it answers (a wall or a cloud is false) and what it was asked with.
type mapAnswer struct {
	sees  bool
	asked []vision.Senses
}

func (m *mapAnswer) onMap(s vision.Senses) bool {
	m.asked = append(m.asked, s)
	return m.sees
}

type row struct {
	name    string
	look    Look
	wall    bool // the map answers no
	want    bool
	askedBy *vision.Senses // nil: the map is not asked
}

// at is a look with every sense at a measured distance.
func at(ft int, l Look) Look {
	if l.Senses == (link.Senses{}) {
		l.Senses = every
	}
	l.DistanceSqFt, l.Measured = ft*ft, true
	return l
}

func TestLookSees(t *testing.T) {
	t.Parallel()
	tremor := link.Senses{TremorsenseFt: 20}
	hearing := link.Senses{BlindsightFt: 30, BlindsightNeedsHearing: true}
	for _, tt := range []row{
		{name: "plain sight", look: Look{}, want: true, askedBy: &vision.Senses{}},
		{name: "every sense is asked", look: at(100, Look{}), want: true, askedBy: &ordinary},
		{name: "a wall or a cloud", look: at(10, Look{}), wall: true, askedBy: &ordinary},
		{name: "blinded, blindsight at its edge", look: at(30, Look{Blinded: true}), want: true, askedBy: &blind},
		{name: "blinded, past blindsight", look: at(31, Look{Blinded: true})},
		{name: "blinded, one square foot past blindsight", look: Look{Blinded: true, Senses: every, DistanceSqFt: 30*30 + 1, Measured: true}},
		{name: "blinded, 6 columns and 2 rows away is past 30 ft", look: Look{Blinded: true, Senses: every, DistanceSqFt: 30*30 + 10*10, Measured: true}},
		{name: "blinded, no blindsight", look: at(5, Look{Blinded: true, Senses: link.Senses{TruesightFt: 60, DarkvisionFt: 60}})},
		{name: "blinded, behind a wall", look: at(10, Look{Blinded: true}), wall: true, askedBy: &blind},
		{name: "blinded, unmeasured", look: Look{Blinded: true, Senses: every, DistanceSqFt: 250_000}, want: true, askedBy: &blind},
		{name: "unnoticed, blindsight", look: at(30, Look{Unnoticed: true}), want: true, askedBy: &blind},
		{name: "unnoticed, truesight does not pass", look: at(35, Look{Unnoticed: true})},
		{name: "unnoticed and outlined", look: at(35, Look{Unnoticed: true, Outlined: true})},
		{name: "invisible, truesight at its edge", look: at(40, Look{Invisible: true}), want: true, askedBy: &piercing},
		{name: "invisible, past both", look: at(41, Look{Invisible: true})},
		{name: "invisible, blindsight alone", look: at(30, Look{Invisible: true, Senses: link.Senses{BlindsightFt: 30}}), want: true, askedBy: &blind},
		{name: "invisible, darkvision does not pass", look: at(5, Look{Invisible: true, Senses: link.Senses{DarkvisionFt: 60}})},
		{name: "invisible, behind a wall", look: at(10, Look{Invisible: true}), wall: true, askedBy: &piercing},
		{name: "invisible and outlined", look: at(100, Look{Invisible: true, Outlined: true}), want: true, askedBy: &ordinary},
		{name: "invisible, outlined, blinded", look: at(35, Look{Invisible: true, Outlined: true, Blinded: true})},
		{name: "deafened loses hearing blindsight", look: at(10, Look{Blinded: true, Deafened: true, Senses: hearing})},
		{name: "deafened, the sense is not asked", look: at(10, Look{Deafened: true, Senses: hearing}), want: true, askedBy: &vision.Senses{}},
		{name: "hearing blindsight, not deafened", look: at(10, Look{Blinded: true, Senses: hearing}), want: true, askedBy: &blind},
		{name: "deafened, plain blindsight stays", look: at(10, Look{Blinded: true, Deafened: true}), want: true, askedBy: &blind},
		{name: "tremorsense at its edge, past a wall", look: at(20, Look{Blinded: true, Unnoticed: true, Invisible: true, Senses: tremor}), wall: true, want: true},
		{name: "past tremorsense", look: at(21, Look{Blinded: true, Senses: tremor})},
		{name: "tremorsense, unmeasured", look: Look{Blinded: true, Senses: tremor}, want: true},
		{name: "tremorsense, airborne", look: at(10, Look{Blinded: true, Airborne: true, Senses: tremor})},
		{name: "airborne is still seen by the eyes", look: at(10, Look{Airborne: true, Senses: tremor}), want: true, askedBy: &vision.Senses{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkRow(t, tt)
		})
	}
}

// checkRow checks a row's answer, what the map was asked with, and the answer on a map without fog.
func checkRow(t *testing.T, tt row) {
	t.Helper()
	m := &mapAnswer{sees: !tt.wall}
	if got := tt.look.Sees(m.onMap); got != tt.want {
		t.Errorf("Sees = %v, want %v", got, tt.want)
	}
	switch {
	case tt.askedBy == nil && len(m.asked) != 0:
		t.Errorf("the map was asked with %+v, want not asked", m.asked)
	case tt.askedBy != nil && (len(m.asked) != 1 || m.asked[0] != *tt.askedBy):
		t.Errorf("the map was asked with %+v, want %+v", m.asked, *tt.askedBy)
	}
	// Without the fog, light and walls do not count.
	if got, want := tt.look.Sees(nil), tt.want || tt.askedBy != nil; got != want {
		t.Errorf("Sees without the fog = %v, want %v", got, want)
	}
}
