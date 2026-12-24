package moving_test

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
)

// Spider Climb (SRD 5.1): the climbing speed is the walking one, or its own when that is better.
func TestClimbingAsWalk(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		body   moving.Body
		on     bool
		climbs int32
	}{
		{"off", moving.Body{WalkFt: 30}, false, 0},
		{"the walking speed", moving.Body{WalkFt: 30}, true, 30},
		{"a better climbing speed stays", moving.Body{WalkFt: 30, ClimbFt: 40}, true, 40},
		{"no walking speed", moving.Body{FlyFt: 60}, true, 0},
		{"not the flight", moving.Body{WalkFt: 5, FlyFt: 60}, true, 5},
	} {
		if got := tc.body.ClimbingAsWalk(tc.on).ClimbFt; got != tc.climbs {
			t.Errorf("%s: climb = %d, want %d", tc.name, got, tc.climbs)
		}
	}
}

// The effects count once on the climbing speed, as on any speed.
func TestClimbingAsWalkWithTheOtherEffects(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		body moving.Body
		want int
	}{
		{"Longstrider", moving.Body{WalkFt: 30, SpeedAddFt: 10}, 400},
		{"Dash", moving.Body{WalkFt: 30, Dashed: true}, 600},
		{"Haste", moving.Body{WalkFt: 30, SpeedPct: 200}, 600},
		{"slowed", moving.Body{WalkFt: 30, SpeedPct: 50}, 150},
		{"stopped", moving.Body{WalkFt: 30, Stopped: true}, 0},
	} {
		b := tc.body.ClimbingAsWalk(true)
		if got := b.At(b.ClimbFt); got != tc.want {
			t.Errorf("%s: climb now = %d, want %d", tc.name, got, tc.want)
		}
	}
}
