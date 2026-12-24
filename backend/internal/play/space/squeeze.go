package space

import "github.com/PuraFome/meuRPG/backend/internal/rules/grid"

// The bits of a packed value: what the space does not hold, then its side, the rider's veil and its square.
const (
	offBits                                  = 16
	sideShift, veilShift, colShift, rowShift = 16, 19, 20, 36
	sideMask, coordMask                      = 0x7, 0xffff
)

// Pack is the value a combatant's row keeps for the space s it squeezes into: what s does not hold, with its square and
// its side. nil is a whole space. veiled marks a rider whose mount the master hides.
func Pack(s grid.Space, veiled bool) *int64 {
	if s.Off() == 0 {
		return nil
	}
	v := int64(s.Off()) | int64(s.Side&sideMask)<<sideShift | int64(s.At.Col&coordMask)<<colShift | int64(s.At.Row&coordMask)<<rowShift
	if veiled {
		v |= 1 << veilShift
	}
	return &v
}

// Apply is s without what v leaves out, when v was worked out for the square and the side of s; else s as it is.
func Apply(s grid.Space, v *int64) grid.Space {
	if !Squeezed(v, s.At) || int(*v>>sideShift&sideMask) != s.Side {
		return s
	}
	var off uint16
	for i := range offBits {
		if *v&(1<<i) != 0 {
			off |= 1 << i
		}
	}
	return s.WithOff(off)
}

// Squeezed says whether v is of a squeezed space whose stored square is at.
func Squeezed(v *int64, at grid.Square) bool {
	return v != nil && int(*v>>colShift&coordMask) == at.Col && int(*v>>rowShift&coordMask) == at.Row
}

// Veiled says whether v is of a squeezed rider whose mount the master hides.
func Veiled(v *int64) bool { return v != nil && *v>>veilShift&1 == 1 }

// VeiledFor says whether v is Veiled, or the rider's mount is one of unseen, the combatants the reader does not see.
func VeiledFor(v *int64, mount *string, unseen map[string]bool) bool {
	return Veiled(v) || mount != nil && unseen[*mount]
}

// Stored is the value for a creature of the size standing on at (grid.Terrain.Stand).
func Stored(t grid.Terrain, size grid.Size, at grid.Square, veiled bool) *int64 {
	s, room := t.Stand(grid.SpaceOf(at, size))
	if room != grid.RoomSqueezed {
		return nil
	}
	return Pack(s, veiled)
}
