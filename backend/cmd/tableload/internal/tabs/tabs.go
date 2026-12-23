// Package tabs is one browser tab of the live session page, as far as the
// server can tell: it keeps the stream open and reads what the page reads, when
// the page would.
package tabs

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/platform/safego"
)

// Read is one thing the page reads.
type Read string

// The reads. Those that need an id say which.
const (
	Campaign     Read = "campaign"
	LiveSession  Read = "live session"
	LeftImages   Read = "left images"
	Encounter    Read = "encounter"
	Log          Read = "combat log"
	Scene        Read = "scene"
	Puzzles      Read = "puzzles"
	Puzzle       Read = "puzzle" // the puzzle's id
	Notes        Read = "notes"
	Conversation Read = "conversation"
	Favor        Read = "favor"
	Traps        Read = "traps"
	TrapDamages  Read = "trap damages"
	Map          Read = "map"    // the map's id
	Vision       Read = "vision" // what the fog shows: the vision and the layers
	Dark         Read = "in the dark"
	Counts       Read = "seen counts" // the master's count per character
	Image        Read = "image"       // the image's url
	Maps         Read = "maps"
	TableScreen  Read = "table screen"
	PartyInfo    Read = "party info"
	Sheet        Read = "sheet"
	Casts        Read = "casts"
	HeldRolls    Read = "held rolls"
	GroupCheck   Read = "group check"
	FreeRolls    Read = "free rolls"
	Revivify     Read = "revivify"
	OpenSessions Read = "open sessions"
	TurnOptions  Read = "turn options"
	Contest      Read = "contests"
	Effects      Read = "lasting effects"
	Surprise     Read = "surprise suggestion"
	Gear         Read = "gear"
	Open         Read = "on open"   // what the page's panels read once
	Active       Read = "on active" // what they read once when a combat begins
)

// Copy is what the page holds of what it read, as far as the hints need it.
type Copy struct {
	EncounterID        string // empty without an open combat
	Revision           int32
	Theatre            bool
	Setup, Active      bool   // the combat's status
	Own                string // the player's own combatant
	Current            string // the combatant on turn, as the person sees it
	Combatants, Tokens map[string]bool
	MapID              string // the session's current map
}

// Page reads for a tab and keeps the copy. It is safe for concurrent use.
type Page interface {
	// Do reads and returns when the answer is in; a failure is the report's to
	// show, not the tab's. It says whether a combat was read and applied to
	// the copy.
	Do(ctx context.Context, what Read, id string) bool
	Copy() Copy
	// Advance moves the combat's revision and turn: one applied in place.
	Advance(revision int32, current string)
	// FullLog makes the next read of the combat's log read all of it.
	FullLog()
}

// Stream is the server stream, as connect gives it.
type Stream interface {
	Receive() bool
	Msg() *message
	Err() error
	Close() error
}

// Config is what a tab is made of.
type Config struct {
	Master bool
	Page   Page
	Open   func(context.Context) (Stream, error)
	// Random is the backoff's jitter, from 0 to 1.
	Random func() float64
	// Delay is how long after Run the tab is opened.
	Delay time.Duration
}

// Stats is what a tab's stream did.
type Stats struct{ Hints, Reopened int }

// The page's timings (live-stream.ts, live-session-loader.ts, open-sessions.ts).
const (
	visionDebounce = 120 * time.Millisecond
	countsDebounce = 250 * time.Millisecond // fog-master-panel.ts
	deadStream     = 60 * time.Second
	backoffMax     = 30 * time.Second
	pollEvery      = 30 * time.Second
	readTimeout    = 30 * time.Second
	midJitter      = 0.5 // no jitter up or down
)

// Tab is one tab. Run it once.
type Tab struct {
	page     Page
	open     func(context.Context) (Stream, error)
	random   func() float64
	isMaster bool

	// Owned by the stream's goroutine.
	ctx      context.Context
	current  string
	familiar map[string]string
	ended    bool
	opened   bool

	seen            atomic.Int64
	catching        atomic.Bool
	visionDue       atomic.Bool
	details, active sync.Once
	favor, dark     latch
	counts          atomic.Int64
	delay           time.Duration
	ready           chan struct{}
	readyOnce       sync.Once
	wg              sync.WaitGroup
	hints, reopened atomic.Int64
}

// New returns a tab.
func New(cfg Config) *Tab {
	random := cfg.Random
	if random == nil {
		random = func() float64 { return midJitter }
	}
	return &Tab{
		page: cfg.Page, open: cfg.Open, random: random, isMaster: cfg.Master, familiar: map[string]string{},
		delay: cfg.Delay, ready: make(chan struct{}),
	}
}

// Ready is closed when the tab's stream first says it is ready.
func (t *Tab) Ready() <-chan struct{} { return t.ready }

// Stats returns what the stream did so far.
func (t *Tab) Stats() Stats {
	return Stats{Hints: int(t.hints.Load()), Reopened: int(t.reopened.Load())}
}

// Run keeps the tab open until ctx ends or the session does. It returns when
// the stream is closed and the reads in the air are answered.
func (t *Tab) Run(ctx context.Context) {
	t.ctx = ctx
	defer t.wg.Wait()
	select {
	case <-ctx.Done():
		return
	case <-time.After(t.delay):
	}
	polling, stop := context.WithCancel(ctx)
	defer stop()
	t.spawn("poll the open sessions", func() { t.poll(polling) })
	t.read(Campaign)
	for attempt := 0; ctx.Err() == nil && !t.ended; attempt++ {
		ready, err := t.follow(ctx)
		if t.ended || ctx.Err() != nil || final(err) {
			return
		}
		if ready {
			attempt = 0
		}
		select {
		case <-ctx.Done():
		case <-time.After(t.backoff(attempt)):
		}
	}
}

// follow reads one stream to its end and says whether it got to ready.
func (t *Tab) follow(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	dead := time.AfterFunc(deadStream, cancel)
	defer dead.Stop()
	stream, err := t.open(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = stream.Close() }()
	if t.opened {
		t.reopened.Add(1)
	}
	t.opened = true
	ready := false
	for !t.ended && stream.Receive() {
		dead.Reset(deadStream)
		m := stream.Msg()
		t.hints.Add(1)
		if m.GetReady() != nil {
			ready = true
			t.readyOnce.Do(func() { close(t.ready) })
		}
		t.apply(m)
	}
	return ready, stream.Err()
}

func (t *Tab) apply(m *message) {
	field := m.ProtoReflect().WhichOneof(m.ProtoReflect().Descriptor().Oneofs().ByName("event"))
	if field == nil {
		return
	}
	if hint, ok := Hints[field.Name()]; ok {
		hint.apply(t, m)
	}
}

// final reports whether the server will never give this stream.
func final(err error) bool {
	switch connect.CodeOf(err) {
	case connect.CodeNotFound, connect.CodeUnauthenticated, connect.CodePermissionDenied, connect.CodeFailedPrecondition:
		return true
	default:
		return false
	}
}

// backoff is live-stream.ts's backoffDelay: 1 s doubling to 30 s, ±20 %.
func (t *Tab) backoff(attempt int) time.Duration {
	base := min(backoffMax, time.Second<<min(attempt, 5))
	return min(backoffMax, time.Duration(float64(base)*(0.8+0.4*t.random())))
}

func (t *Tab) spawn(name string, f func()) {
	t.wg.Add(1)
	safego.Go(nil, name, func() { defer t.wg.Done(); f() }, func() {})
}

// do reads once. A read already sent is not cut off when the tab closes.
func (t *Tab) do(what Read, id string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.ctx), readTimeout)
	defer cancel()
	if t.page.Do(ctx, what, id) && what == Encounter {
		t.combatChanged(true)
	}
}

func (t *Tab) read(what ...Read) {
	for _, r := range what {
		t.readID(r, "")
	}
}

func (t *Tab) readID(what Read, id string) {
	t.spawn(string(what), func() { t.do(what, id) })
}

func (t *Tab) master(what Read) {
	if t.isMaster {
		t.read(what)
	}
}

// latch folds a burst of asks into one read in the air and one more.
type latch struct {
	mu             sync.Mutex
	running, again bool
}

func (t *Tab) coalesced(l *latch, what Read) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.running {
		l.again = true
		return
	}
	l.running = true
	t.spawn(string(what), func() {
		for {
			t.do(what, "")
			if !l.next() {
				return
			}
		}
	})
}

// next says whether somebody asked while the read was in the air.
func (l *latch) next() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	again := l.again
	l.running, l.again = again, false
	return again
}

// scheduleVision makes one vision read of a burst of hints.
func (t *Tab) scheduleVision() {
	if !t.visionDue.CompareAndSwap(false, true) {
		return
	}
	ctx := t.ctx
	t.spawn("vision", func() {
		select {
		case <-ctx.Done():
		case <-time.After(visionDebounce):
			t.visionDue.Store(false)
			if t.isMaster {
				t.coalesced(&t.dark, Dark)
				t.scheduleCounts()
			}
			t.do(Vision, "")
		}
	})
}

// scheduleCounts reads what each character sees, once the asks stop coming
// (the master's fog panel).
func (t *Tab) scheduleCounts() {
	ctx, ask := t.ctx, t.counts.Add(1)
	t.spawn("seen counts", func() {
		select {
		case <-ctx.Done():
		case <-time.After(countsDebounce):
			if t.counts.Load() == ask {
				t.do(Counts, "")
			}
		}
	})
}

// touchLog is what reads again when the combat's log moves: the log, and the
// master's panel of lasting effects.
func (t *Tab) touchLog() {
	t.read(Log)
	if t.isMaster && t.page.Copy().Active {
		t.read(Effects)
	}
}

// combatChanged is what the page's effects read when its copy of the combat
// changes, read or patched in place. gear says whether the player's own
// combatant changed: their gear is read, and the turn's options once more.
func (t *Tab) combatChanged(gear bool) {
	c := t.page.Copy()
	if c.EncounterID == "" {
		return
	}
	if c.Setup && t.isMaster {
		t.read(Surprise)
	}
	if c.Active {
		t.active.Do(func() { t.read(Active) })
		t.touchLog()
		t.read(Contest)
		if t.isMaster || c.Own != "" {
			t.read(TurnOptions)
		}
	}
	if gear && !t.isMaster && c.Own != "" {
		t.spawn("gear", func() {
			t.do(Gear, "")
			if c.Active {
				t.do(TurnOptions, "")
			}
		})
	}
}

// readAll is what a ready reads, and a heartbeat that is ahead (readSnapshot
// and readAll of the page): the snapshot first, then the rest at once. done,
// when not nil, is called after the snapshot. What the panels only read when
// opened (casts, the group check) is not in it.
func (t *Tab) readAll(done func()) {
	t.read(Conversation, Traps)
	t.coalesced(&t.favor, Favor)
	t.spawn("snapshot", func() {
		t.do(LiveSession, "")
		t.scheduleVision()
		if t.page.Copy().EncounterID != "" {
			t.touchLog()
		}
		rest := []Read{LeftImages, Encounter, Scene, Puzzles, FreeRolls, Map}
		if t.isMaster {
			rest = append(rest, Maps, TableScreen, Revivify)
		} else {
			rest = append(rest, Notes, HeldRolls)
		}
		t.details.Do(func() {
			if t.isMaster {
				rest = append(rest, PartyInfo, Open)
			} else {
				rest = append(rest, Sheet, Open)
			}
		})
		t.read(rest...)
		if done != nil {
			done()
		}
	})
}

// heartbeat reads again, once, when the session's number is ahead.
func (t *Tab) heartbeat(seq int64) {
	if seq <= t.seen.Load() || !t.catching.CompareAndSwap(false, true) {
		return
	}
	t.readAll(func() {
		t.seen.Store(seq)
		t.catching.Store(false)
	})
}

// poll is open-sessions.ts's: now, and 30 s after each answer.
func (t *Tab) poll(ctx context.Context) {
	for ctx.Err() == nil {
		t.do(OpenSessions, "")
		select {
		case <-ctx.Done():
		case <-time.After(pollEvery):
		}
	}
}
