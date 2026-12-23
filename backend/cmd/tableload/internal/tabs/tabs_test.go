package tabs_test

import (
	"context"
	"io"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/tabs"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/safego"
)

type msg = playv1.WatchGameSessionResponse

// page records the reads. A read in slow takes that long to answer.
type page struct {
	mu    sync.Mutex
	reads []tabs.Read
	copy  tabs.Copy
	slow  map[tabs.Read]time.Duration
	full  int // whole-log reads asked for
}

func (p *page) Do(_ context.Context, r tabs.Read, _ string) bool {
	p.mu.Lock()
	p.reads = append(p.reads, r)
	d := p.slow[r]
	p.mu.Unlock()
	time.Sleep(d)
	return r == tabs.Encounter
}

func (p *page) FullLog() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.full++
}

func (p *page) Copy() tabs.Copy {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.copy
}

func (p *page) Advance(revision int32, current string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.copy.Revision, p.copy.Current = revision, current
}

func (p *page) count(r tabs.Read) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(slices.DeleteFunc(slices.Clone(p.reads), func(x tabs.Read) bool { return x != r }))
}

func (p *page) forget() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.reads = nil
}

// stream is fed by the test; closing msgs ends it.
type stream struct {
	ctx  context.Context
	msgs chan *msg
	now  *msg
	err  error
}

func (s *stream) Receive() bool {
	select {
	case m, ok := <-s.msgs:
		s.now = m
		if !ok {
			s.err = io.ErrUnexpectedEOF
		}
		return ok
	case <-s.ctx.Done():
		s.err = s.ctx.Err()
		return false
	}
}
func (s *stream) Msg() *msg    { return s.now }
func (s *stream) Err() error   { return s.err }
func (s *stream) Close() error { return nil }

type server struct {
	mu      sync.Mutex
	streams []*stream
	refuse  error
}

func (s *server) open(ctx context.Context) (tabs.Stream, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refuse != nil {
		return nil, s.refuse
	}
	st := &stream{ctx: ctx, msgs: make(chan *msg)}
	s.streams = append(s.streams, st)
	return st, nil
}

func (s *server) last() *stream {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.streams[len(s.streams)-1]
}

func (s *server) opened() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.streams)
}

func ready(seq int64) *msg {
	return &msg{Event: &playv1.WatchGameSessionResponse_Ready_{Ready: &playv1.WatchGameSessionResponse_Ready{SessionSeq: seq}}}
}

func beat(seq int64) *msg {
	return &msg{Event: &playv1.WatchGameSessionResponse_Heartbeat_{Heartbeat: &playv1.WatchGameSessionResponse_Heartbeat{SessionSeq: seq}}}
}

func changed(revision int32) *msg {
	return &msg{Event: &playv1.WatchGameSessionResponse_EncounterChanged_{EncounterChanged: &playv1.WatchGameSessionResponse_EncounterChanged{EncounterId: "e", Revision: revision}}}
}

func start(t *testing.T, p *page) (*server, *tabs.Tab, func()) {
	t.Helper()
	return startWith(t, tabs.Config{Page: p})
}

func startWith(t *testing.T, cfg tabs.Config) (*server, *tabs.Tab, func()) {
	t.Helper()
	s := &server{}
	cfg.Open, cfg.Random = s.open, func() float64 { return 0.5 }
	tab := tabs.New(cfg)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	safego.Go(nil, "tab", func() { defer close(done); tab.Run(ctx) }, func() {})
	synctest.Wait()
	return s, tab, func() { cancel(); <-done }
}

func send(s *server, m *msg) {
	s.last().msgs <- m
	synctest.Wait()
}

func TestEveryHintHasARow(t *testing.T) {
	fields := (&msg{}).ProtoReflect().Descriptor().Oneofs().ByName("event").Fields()
	for i := range fields.Len() {
		if _, ok := tabs.Hints[fields.Get(i).Name()]; !ok {
			t.Errorf("hint %s has no row in tabs.Hints", fields.Get(i).Name())
		}
	}
	if len(tabs.Hints) != fields.Len() {
		t.Errorf("rows = %d, hints = %d", len(tabs.Hints), fields.Len())
	}
}

func TestVisionIsReadOncePerBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{}
		s, _, stop := start(t, p)
		defer stop()
		for range 5 {
			send(s, changed(0))
		}
		time.Sleep(119 * time.Millisecond)
		if n := p.count(tabs.Vision); n != 0 {
			t.Errorf("read before the debounce: %d", n)
		}
		time.Sleep(2 * time.Millisecond)
		synctest.Wait()
		if n := p.count(tabs.Vision); n != 1 {
			t.Errorf("vision reads = %d, want 1", n)
		}
	})
}

func TestTheCombatIsReadOnlyWhenAhead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{copy: tabs.Copy{EncounterID: "e", Revision: 7}}
		s, _, stop := start(t, p)
		defer stop()
		for _, c := range []struct {
			revision int32
			reads    int
		}{{6, 0}, {7, 0}, {8, 1}, {0, 1}} {
			p.forget()
			send(s, changed(c.revision))
			if n := p.count(tabs.Encounter); n != c.reads {
				t.Errorf("revision %d: %d combat reads, want %d", c.revision, n, c.reads)
			}
		}
	})
}

func TestAHeartbeatAheadReadsOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// The snapshot takes a while, so the second heartbeat arrives while the
		// first one's read is still out.
		p := &page{slow: map[tabs.Read]time.Duration{tabs.LiveSession: time.Second}}
		s, _, stop := start(t, p)
		defer stop()
		send(s, ready(3))
		time.Sleep(2 * time.Second)
		p.forget()
		send(s, beat(3))
		if n := p.count(tabs.LiveSession); n != 0 {
			t.Errorf("equal number read %d times", n)
		}
		send(s, beat(4))
		send(s, beat(4))
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if n := p.count(tabs.LiveSession); n != 1 {
			t.Errorf("reads = %d, want 1", n)
		}
	})
}

func TestAStreamThatEndsIsOpenedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, tab, stop := start(t, &page{})
		defer stop()
		send(s, ready(1))
		close(s.last().msgs)
		time.Sleep(time.Second + time.Millisecond)
		synctest.Wait()
		if s.opened() != 2 || tab.Stats().Reopened != 1 || tab.Stats().Hints != 1 {
			t.Errorf("streams = %d, stats = %+v", s.opened(), tab.Stats())
		}
		// Silence for a minute is a dead stream.
		time.Sleep(63 * time.Second)
		synctest.Wait()
		if s.opened() < 3 {
			t.Errorf("a silent stream was kept: %d", s.opened())
		}
	})
}

func TestAClosedTabStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{}
		s, _, stop := start(t, p)
		send(s, changed(0))
		stop() // before the debounce is over
		if n := p.count(tabs.Vision); n != 0 {
			t.Errorf("a closed tab read %d times", n)
		}
		if s.opened() != 1 {
			t.Errorf("streams = %d", s.opened())
		}
	})
}

func TestARefusalForGoodEndsTheStream(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &server{refuse: connect.NewError(connect.CodeNotFound, io.EOF)}
		tab := tabs.New(tabs.Config{Page: &page{}, Open: s.open})
		tab.Run(t.Context()) // returns by itself
		if tab.Stats().Reopened != 0 {
			t.Errorf("stats = %+v", tab.Stats())
		}
	})
}
