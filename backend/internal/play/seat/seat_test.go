package seat

import (
	"slices"
	"testing"
)

func same(m Member) Member { return m }

var (
	owner   = Member{ID: "owner", Owner: "pens", Player: true, Idle: true}
	cannon  = Member{ID: "cannon", Owner: "pens", Commanded: true, Idle: true}
	second  = Member{ID: "second", Owner: "pens", Commanded: true, Idle: true}
	other   = Member{ID: "other", Owner: "toren", Player: true, Idle: true}
	goblin  = Member{ID: "goblin", Idle: true}
	ordered = []Member{owner, cannon, second, other, goblin}
)

func ids(ms []Member) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.ID)
	}
	return out
}

func TestAfterOwners(t *testing.T) {
	t.Parallel()
	got := ids(AfterOwners([]Member{cannon, goblin, owner, other, second}, same))
	if want := []string{"goblin", "owner", "cannon", "second", "other"}; !slices.Equal(got, want) {
		t.Errorf("AfterOwners() = %v, want %v", got, want)
	}
	if got := ids(AfterOwners([]Member{goblin, cannon}, same)); !slices.Equal(got, []string{"goblin", "cannon"}) {
		t.Errorf("AfterOwners() with no owner = %v, want it where it was", got)
	}
}

// A creature that joins while its owner's part runs is in the turn at once; on another's turn it waits.
func TestJoiners(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		part func(*Member)
		want []string
	}{
		"its owner acts":        {func(o *Member) { o.Idle, o.Acting = false, true }, []string{"cannon"}},
		"its owner's part ends": {func(o *Member) { o.Idle = false }, nil},
		"another's turn":        {func(*Member) {}, nil},
	} {
		o := owner
		tc.part(&o)
		if got := Joiners([]Member{o, cannon, goblin}, same); !slices.Equal(got, tc.want) {
			t.Errorf("%s: Joiners() = %v, want %v", name, got, tc.want)
		}
	}
}

func TestFollowers(t *testing.T) {
	t.Parallel()
	if got := Followers(ordered, same, []string{"owner", "goblin"}); !slices.Equal(got, []string{"cannon", "second"}) {
		t.Errorf("Followers() = %v", got)
	}
	if got := Followers(ordered, same, []string{"other"}); got != nil {
		t.Errorf("Followers() of another = %v, want none", got)
	}
}

func TestPassed(t *testing.T) {
	t.Parallel()
	dead := owner
	dead.Down = true
	runs := [][]Member{{dead, cannon}, {other}, {goblin}}
	for name, tc := range map[string]struct {
		current, next string
		want          []Passing
	}{
		"the order passes the place": {"goblin", "other", []Passing{{ID: "cannon", Wrapped: true}}},
		"not passed":                 {"other", "goblin", nil},
		"at the start":               {"", "other", []Passing{{ID: "cannon"}}},
	} {
		if got := Passed(runs, same, tc.current, tc.next); !slices.Equal(got, tc.want) {
			t.Errorf("%s: Passed() = %v, want %v", name, got, tc.want)
		}
	}
	if got := Passed([][]Member{{owner, cannon}, {goblin}}, same, "goblin", "owner"); got != nil {
		t.Errorf("Passed() with the owner in the fight = %v, want none", got)
	}
}
