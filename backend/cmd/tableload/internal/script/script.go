// Package script decides, from a seed alone, how the load test's fight is
// played: how long each person thinks and what they pick.
package script

import (
	"math"
	"strconv"
	"time"
)

const (
	minTurn   = 20 * time.Second
	turnRange = 20 * time.Second
	// One turn in outOfTurnOdds, somebody tries to act out of turn.
	outOfTurnOdds = 9
	// One opportunity offer in opportunityOdds is taken.
	opportunityOdds = 4
	// openWithin is a heartbeat of the stream: the tabs' beats have each their
	// own phase (docs/architecture/play/live-session.md).
	openWithin = 25 * time.Second
)

// Turn is what is decided for one turn before anyone looks at the table.
type Turn struct {
	// The pauses before reading the options, before acting and before ending.
	Think, Move, Act time.Duration
	// Picks choose among what the server offers, taken modulo how many there are.
	Square, Choice, Target int
	Cast                   bool // a caster casts, when it may
	OutOfTurn              bool
	TakeOpportunity        bool // an opportunity offer is taken, else declined
	Reroll                 bool // a held 1 is rolled again, else kept
}

// Script is the turns of one seed, in order. It is a splitmix64 generator: it
// needs the same numbers from the same seed, not secrecy.
type Script struct{ state uint64 }

// New returns the script of a seed.
func New(seed int64) *Script {
	s := &Script{}
	for _, b := range strconv.FormatInt(seed, 10) {
		s.state = s.next() + uint64(max(b, 0))
	}
	return s
}

func (s *Script) next() uint64 {
	s.state += 0x9e3779b97f4a7c15
	z := s.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// intn returns a number from 0 to n-1, for n above 0.
func (s *Script) intn(n int) int {
	v := s.next() >> 33
	if v > math.MaxInt32 {
		return 0
	}
	return int(v) % n
}

// Next returns the next turn.
func (s *Script) Next() Turn {
	total := minTurn + time.Duration(s.intn(int(turnRange/time.Millisecond)))*time.Millisecond
	think := total * time.Duration(3+s.intn(3)) / 10
	move := total * time.Duration(2+s.intn(2)) / 10
	return Turn{
		Think: think, Move: move, Act: total - think - move,
		Square: s.intn(1 << 20), Choice: s.intn(1 << 20), Target: s.intn(1 << 20),
		Cast: s.intn(3) > 0, OutOfTurn: s.intn(outOfTurnOdds) == 0,
		TakeOpportunity: s.intn(opportunityOdds) == 0,
		Reroll:          s.Coin(),
	}
}

// Coin returns yes or no, as likely.
func (s *Script) Coin() bool { return s.intn(2) == 0 }

// Pause returns how long somebody takes to do one thing, from shortest to
// longest.
func (s *Script) Pause(shortest, longest time.Duration) time.Duration {
	return shortest + time.Duration(s.intn(int((longest-shortest)/time.Millisecond)))*time.Millisecond
}

// Opens returns when each of n tabs is opened, within one heartbeat: a table's
// people do not all open the page in the same instant.
func Opens(seed int64, n int) []time.Duration {
	s := New(seed)
	out := make([]time.Duration, n)
	for i := range out {
		out[i] = s.Pause(0, openWithin)
	}
	return out
}
