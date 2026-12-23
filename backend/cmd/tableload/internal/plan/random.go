package plan

import "math"

// source is a splitmix64 generator: the plan needs the same numbers from the
// same seed, not secrecy.
type source struct{ state uint64 }

func (s *source) next() uint64 {
	s.state += 0x9e3779b97f4a7c15
	z := s.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// intn returns a number from 0 to n-1, for n above 0.
func (s *source) intn(n int) int {
	v := s.next() >> 33
	if v > math.MaxInt32 {
		return 0
	}
	return int(v) % n
}

// inside picks a coordinate from which a wall stays off the border of a side.
func inside(r *source, side int) int {
	return border + r.intn(side-minWall-wallSpread-border)
}

// walls draws straight wall segments, away from the border.
func walls(r *source, taken map[Square]bool) []Square {
	var out []Square
	for range wallSegments {
		at := Square{Col: inside(r, Columns), Row: inside(r, Rows)}
		across := r.intn(2) == 0
		for range minWall + r.intn(wallSpread) {
			if !taken[at] {
				taken[at] = true
				out = append(out, at)
			}
			if across {
				at.Col++
			} else {
				at.Row++
			}
		}
	}
	return out
}

// starts picks n free squares in the half of the grid that begins at fromCol.
func starts(r *source, taken map[Square]bool, n, fromCol int) []Square {
	out := make([]Square, 0, n)
	for len(out) < n {
		at := Square{Col: fromCol + r.intn(Columns/2), Row: r.intn(Rows)}
		if !taken[at] {
			taken[at] = true
			out = append(out, at)
		}
	}
	return out
}
