package grid

// SqueezedAt says whether a mover that squeezes stands squeezed with its stored square on at (Held).
func (t Terrain) SqueezedAt(at Square, m Mover) bool {
	return m.maySqueeze() && t.Held(m.space(at)).off != 0
}
