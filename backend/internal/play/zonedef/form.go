package zonedef

import (
	"encoding/json"

	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// SquaresOfJSON reads the squares a row keeps, [[col,row],...].
func SquaresOfJSON(raw []byte) []grid.Square {
	var pairs [][2]int
	_ = json.Unmarshal(raw, &pairs) // a value SquaresToJSON wrote
	out := make([]grid.Square, len(pairs))
	for i, p := range pairs {
		out[i] = grid.Square{Col: p[0], Row: p[1]}
	}
	return out
}

// SquaresToJSON is the form a row keeps squares in.
func SquaresToJSON(sq []grid.Square) []byte {
	pairs := make([][2]int, len(sq))
	for i, s := range sq {
		pairs[i] = [2]int{s.Col, s.Row}
	}
	body, _ := json.Marshal(pairs) // ints cannot fail to encode
	return body
}

// RoundsLeft are the rounds a zone that ends on ends still has at the round: 0 for one with no round count.
func RoundsLeft(ends *int32, round int32) int32 {
	if ends == nil {
		return 0
	}
	return max(*ends-round, 0)
}
