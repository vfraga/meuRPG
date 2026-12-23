package castrow

import (
	"slices"
	"testing"
)

func TestAtCast(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		scene Scene
		want  []string // nil is none kept
	}{
		{"no scene open", Scene{Players: []string{"a"}}, nil},
		{"no scene open, marked open to all", Scene{Everyone: true}, nil},
		{"open to some", Scene{Open: true, Players: []string{"b", "a"}}, []string{"a", "b"}},
		{"open to some with nobody in", Scene{Open: true}, []string{}},
		{"open to all", Scene{Open: true, Everyone: true}, nil},
	} {
		if got := AtCast(tc.scene); (got == nil) != (tc.want == nil) || !slices.Equal(got, tc.want) {
			t.Errorf("%s: AtCast() = %#v, want %#v", tc.name, got, tc.want)
		}
	}
}

func TestAtFinish(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		kept  []string
		scene Scene
		want  []string // nil is none kept
	}{
		{"no scene open", []string{"a"}, Scene{Players: []string{"b"}}, []string{"a"}},
		{"no scene open, marked open to all", []string{"a"}, Scene{Everyone: true}, []string{"a"}},
		{"no scene open, nobody kept", []string{}, Scene{}, []string{}},
		{"no scene open, none kept", nil, Scene{}, nil},
		{"open to some", []string{"b"}, Scene{Open: true, Players: []string{"b", "a"}}, []string{"a", "b"}},
		{"open to some, nobody kept", []string{}, Scene{Open: true}, []string{}},
		{"open to some, none kept", nil, Scene{Open: true, Players: []string{"a"}}, nil},
		{"open to all", []string{"a"}, Scene{Open: true, Everyone: true}, nil},
		{"open to all, none kept", nil, Scene{Open: true, Everyone: true}, nil},
	} {
		if got := AtFinish(tc.kept, tc.scene); (got == nil) != (tc.want == nil) || !slices.Equal(got, tc.want) {
			t.Errorf("%s: AtFinish() = %#v, want %#v", tc.name, got, tc.want)
		}
	}
}

func TestOutside(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name            string
		kept            []string
		outsideNow, out bool
	}{
		{"in the list", []string{"a"}, true, false},
		{"not in the list", []string{"b"}, false, true},
		{"an empty list is nobody", []string{}, false, true},
		{"none kept, out now", nil, true, true},
		{"none kept, in now", nil, false, false},
	} {
		if got := Outside(tc.kept, "a", tc.outsideNow); got != tc.out {
			t.Errorf("%s: Outside() = %t, want %t", tc.name, got, tc.out)
		}
	}
}

func TestReaders(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		kept     []string
		sceneAll bool
		inScene  []string
		caster   string
		all      bool
		want     []string
	}{
		{name: "none kept, scene open to all", sceneAll: true, caster: "a", all: true},
		{name: "none kept, the scene now", inScene: []string{"b"}, caster: "a", want: []string{"a", "b"}},
		{name: "the kept audience, not the scene", kept: []string{"c"}, sceneAll: true, want: []string{"c"}},
		{name: "an empty audience and an NPC caster", kept: []string{}, sceneAll: true},
	} {
		all, got := Readers(tc.kept, tc.sceneAll, tc.inScene, tc.caster)
		if all != tc.all || !slices.Equal(got, tc.want) {
			t.Errorf("%s: Readers() = %t %v, want %t %v", tc.name, all, got, tc.all, tc.want)
		}
	}
}
