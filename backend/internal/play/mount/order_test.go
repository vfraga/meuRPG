package mount

import (
	"slices"
	"testing"
)

func TestAfterRiders_PutsAControlledMountRightAfterItsRider(t *testing.T) {
	t.Parallel()
	seats := []Seat{{ID: "horse", Controlled: true}, {ID: "goblin"}, {ID: "rider", MountedOn: "horse"}, {ID: "wolf"}}
	var got []string
	for _, s := range AfterRiders(seats, func(s Seat) Seat { return s }) {
		got = append(got, s.ID)
	}
	if want := []string{"goblin", "rider", "horse", "wolf"}; !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}
