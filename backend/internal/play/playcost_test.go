package play

import (
	"sync"
	"testing"
	"time"
)

// The timer of a measuring branch: how long a test takes to build its world.
// "PLAYCOST world <test> <ms>" is one outermost builder, so a test's lines add up and nested builders count once.
// "PLAYCOST fight <test> <ms>" is the time from the first builder's start to the first combat start's return.

type playCost struct {
	start  time.Time
	depth  int
	fought bool
}

var (
	playCostMu sync.Mutex
	playCosts  = map[testing.TB]*playCost{}
)

func costBuild(t testing.TB) func() {
	t.Helper()
	playCostMu.Lock()
	defer playCostMu.Unlock()
	c := playCosts[t]
	if c == nil {
		c = &playCost{start: time.Now()}
		playCosts[t] = c
		t.Cleanup(func() {
			playCostMu.Lock()
			defer playCostMu.Unlock()
			delete(playCosts, t)
		})
	}
	c.depth++
	outermost := c.depth == 1
	began := time.Now()
	return func() {
		playCostMu.Lock()
		defer playCostMu.Unlock()
		c.depth--
		if outermost {
			t.Logf("PLAYCOST world %s %d", t.Name(), time.Since(began).Milliseconds())
		}
	}
}

func costFight(t testing.TB) {
	t.Helper()
	playCostMu.Lock()
	defer playCostMu.Unlock()
	c := playCosts[t]
	if c == nil || c.fought {
		return
	}
	c.fought = true
	t.Logf("PLAYCOST fight %s %d", t.Name(), time.Since(c.start).Milliseconds())
}
