package space

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A packed space answers for its own square and side alone.
func TestSqueezePackAndApply(t *testing.T) {
	t.Parallel()
	at := grid.Square{Col: 3, Row: 7}
	whole := grid.SpaceOf(at, grid.SizeLarge)
	held := whole.WithOff(0b1010)
	v := Pack(held, false)
	if v == nil || Pack(whole, false) != nil || Pack(whole, true) != nil {
		t.Fatalf("Pack = %v, of a whole space %v", v, Pack(whole, false))
	}
	for name, tc := range map[string]struct {
		s    grid.Space
		want grid.Space
	}{
		"the same place":  {whole, held},
		"another square":  {grid.SpaceOf(grid.Square{Col: 4, Row: 7}, grid.SizeLarge), grid.SpaceOf(grid.Square{Col: 4, Row: 7}, grid.SizeLarge)},
		"another side":    {grid.SpaceOf(at, grid.SizeHuge), grid.SpaceOf(at, grid.SizeHuge)},
		"one square side": {grid.SpaceOf(at, grid.SizeMedium), grid.SpaceOf(at, grid.SizeMedium)},
	} {
		if got := Apply(tc.s, v); got != tc.want {
			t.Errorf("%s: Apply = %+v, want %+v", name, got, tc.want)
		}
	}
	if !Squeezed(v, at) || Squeezed(v, grid.Square{Col: 3, Row: 8}) || Squeezed(nil, at) {
		t.Error("Squeezed answers for another square, or for no value")
	}
	if Veiled(v) || !Veiled(Pack(held, true)) || Apply(whole, Pack(held, true)) != held {
		t.Error("the veil is wrong, or it changes what is held")
	}
}

// Only terrain makes a creature squeeze: a Large one in a corridor one square wide holds the two squares it stands on.
func TestSqueezeStored(t *testing.T) {
	t.Parallel()
	terrain := terrainWith(grid.Square{Col: 3, Row: 1}, grid.Square{Col: 4, Row: 1})
	at := grid.Square{Col: 3, Row: 0}
	got := Apply(grid.SpaceOf(at, grid.SizeLarge), Stored(terrain, grid.SizeLarge, at, false))
	want := []grid.Square{{Col: 3, Row: 0}, {Col: 4, Row: 0}}
	if sq := got.Squares(); len(sq) != 2 || sq[0] != want[0] || sq[1] != want[1] {
		t.Errorf("squares = %v, want %v", sq, want)
	}
	if v := Stored(terrain, grid.SizeLarge, grid.Square{Col: 6, Row: 6}, false); v != nil {
		t.Errorf("Stored on open floor = %d, want none", *v)
	}
}
