package grid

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

// LayerOf is the layer with the squares, nil when there is none.
func LayerOf(g Grid, squares []Square) *Layer {
	if len(squares) == 0 {
		return nil
	}
	layer := NewLayer(g)
	for _, sq := range squares {
		layer.Set(sq.Col, sq.Row, true)
	}
	return layer
}
