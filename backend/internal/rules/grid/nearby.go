package grid

// FreeSquaresAround are the squares within reach squares of at, at itself left out, that a creature can stand on and
// none holds.
func (t Terrain) FreeSquaresAround(occ OccupantMap, at Square, reach int) []Square {
	var out []Square
	for dc := -reach; dc <= reach; dc++ {
		for dr := -reach; dr <= reach; dr++ {
			sq := Square{Col: at.Col + dc, Row: at.Row + dr}
			if _, taken := occ.At(sq); sq != at && !taken && t.Standable(sq) {
				out = append(out, sq)
			}
		}
	}
	return out
}

// NearerTo orders squares by their distance to at, then by row, then by column.
func NearerTo(at Square) func(a, b Square) int {
	dist := func(sq Square) int { return (sq.Col-at.Col)*(sq.Col-at.Col) + (sq.Row-at.Row)*(sq.Row-at.Row) }
	return func(a, b Square) int {
		switch {
		case dist(a) != dist(b):
			return dist(a) - dist(b)
		case a.Row != b.Row:
			return a.Row - b.Row
		}
		return a.Col - b.Col
	}
}
