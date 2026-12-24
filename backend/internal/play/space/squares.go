package space

import "github.com/PuraFome/meuRPG/backend/internal/rules/grid"

// Faces says whether a square of an area touches a square outside it that is seen. The fog never counts a square of an
// area that blocks sight as seen, since nothing past the edge of the cloud or the wall shows, but the edge itself does.
func Faces(sq grid.Square, has, seen func(grid.Square) bool) bool {
	if !has(sq) {
		return false
	}
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if near := (grid.Square{Col: sq.Col + dc, Row: sq.Row + dr}); near != sq && !has(near) && seen(near) {
				return true
			}
		}
	}
	return false
}
