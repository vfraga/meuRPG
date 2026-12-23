package rules

import "testing"

// Carrying capacity by size (SRD 5.1, "Carrying Capacity" and "Size and Strength"): 15 pounds times the Strength score,
// doubled for each size above Medium, and halved for a Tiny creature. A race of the table is Tiny to Large.

// sizedRace is a race of the table of one size, with the given trait effects.
func sizedRace(size string, effects ...Effect) TableRace {
	return inventedRace(func(r *TableRace) {
		r.Size, r.Sizes, r.ChoiceBonusSets = size, nil, nil
		if len(effects) > 0 {
			r.Traits = []TableFeature{{Key: "trait:ombros-largos" + tableSuffix, NamePT: "Ombros largos", DescPT: []string{"Texto de teste."}, Effects: effects}}
		}
	})
}

// carryOf is the carrying capacity of a character of the race with the Strength score and the size pick.
func carryOf(t *testing.T, r TableRace, str int, pick string) int {
	t.Helper()
	c, err := raceWith(t, r)
	if err != nil {
		t.Fatal(err)
	}
	b := torenLevelUp()
	b.Race, b.Subrace, b.Size = r.Key, "", pick
	b.BaseScores[STR] = str
	d := Derive(b, c)
	if got := strengthScore(t, d); got != str {
		t.Fatalf("Strength = %d, want %d", got, str)
	}
	return d.CarryCapacityLb
}

func TestCarryCapacityFollowsTheSize(t *testing.T) {
	t.Parallel()
	add := Effect{Type: "modifier", Target: CarryCapacityTarget, Mode: "add", Value: "40"}
	set := Effect{Type: "modifier", Target: CarryCapacityTarget, Mode: "set", Value: "500"}
	for _, tc := range []struct {
		name string
		race TableRace
		str  int
		want int
		pick string
	}{
		{"Large doubles it", sizedRace("Large"), 15, 450, ""},
		{"a size the race does not offer is not read", sizedRace("Large"), 15, 450, "Medium"},
		{"Tiny halves it", sizedRace("Tiny"), 10, 75, ""},
		{"Tiny rounds down", sizedRace("Tiny"), 11, 82, ""},
		{"a modifier adds after Large", sizedRace("Large", add), 15, 490, ""},
		{"a modifier adds after Tiny", sizedRace("Tiny", add), 10, 115, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := carryOf(t, tc.race, tc.str, tc.pick); got != tc.want {
				t.Errorf("CarryCapacityLb = %d, want %d", got, tc.want)
			}
		})
	}
	// Guard: a modifier that sets the capacity is not doubled by the size.
	t.Run("guard: a set modifier wins over the size", func(t *testing.T) {
		t.Parallel()
		if got := carryOf(t, sizedRace("Large", set), 15, ""); got != 500 {
			t.Errorf("CarryCapacityLb = %d, want 500", got)
		}
	})
}

// Guard: Small and Medium keep 15 pounds times Strength, whether the size is the race's or the player's pick.
func TestCarryCapacityOfSmallAndMediumStaysFifteenTimesStrength(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		race TableRace
		pick string
	}{
		{"a Small race", sizedRace("Small"), ""},
		{"a Medium race", sizedRace("Medium"), ""},
		{"Small picked on the sheet", inventedRace(nil), "Small"},
		{"Medium picked on the sheet", inventedRace(nil), "Medium"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := carryOf(t, tc.race, 15, tc.pick); got != 225 {
				t.Errorf("CarryCapacityLb = %d, want 225", got)
			}
		})
	}
}
