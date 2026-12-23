// Package wire is the one HTTP transport every person of the load test calls
// the API through. It lets at most a fixed number of requests in at once, as
// the deployed instance's concurrency does, and records each call.
package wire

import (
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Call is one finished request.
type Call struct {
	Procedure string
	// Duration runs from the request leaving its slot's queue to the response
	// body being closed; for a stream, its whole life. The wait for the slot is
	// not in it: Stats counts it.
	Duration  time.Duration
	Outcome   string // "ok", "http <status>" or "transport error"
	RequestID string // the response's X-Request-Id
	Stream    bool
}

// Stats is what the slots and the streams reached.
type Stats struct {
	Slots, PeakSlots, Waited int
	TotalWait, MaxWait       time.Duration
	AtLimit                  time.Duration // how long every slot was taken, in all
	PeakStreams              int
	PeakSlotStreams          int // of the slots at the peak, how many held a stream
	Abandoned                int // canceled while waiting for a slot; counted in Waited too
}

// Transport is an http.RoundTripper with slots. It is safe for concurrent use.
type Transport struct {
	base  http.RoundTripper
	slots chan struct{}

	mu             sync.Mutex
	stats          Stats
	inUse, streams int
	calls          []Call
	full           time.Time // since when every slot is taken
}

// NewTransport returns a Transport over base with that many slots.
func NewTransport(base http.RoundTripper, slots int) *Transport {
	return &Transport{base: base, slots: make(chan struct{}, slots), stats: Stats{Slots: slots}}
}

// Procedure names a request path for the report: the RPC without its proto
// package, or the pattern of a plain route.
func Procedure(path string) string {
	switch {
	case strings.HasPrefix(path, "/images/maps/"):
		return "/images/maps/{map}/tiles"
	case strings.HasPrefix(path, "/images/"):
		return "/images/{id}"
	case strings.Contains(path, ".v1."):
		return path[strings.LastIndex(path, ".")+1:]
	}
	return path
}

// Stats returns what the slots and the streams reached so far.
func (t *Transport) Stats() Stats {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.stats
}

// Calls returns the finished calls.
func (t *Transport) Calls() []Call {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.calls)
}

// RoundTrip waits for a slot and sends the request. The slot is held until the
// response body is closed, so an open stream holds one.
func (t *Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	call := Call{Procedure: Procedure(r.URL.Path), Stream: strings.HasPrefix(r.Header.Get("Content-Type"), "application/connect+")}
	if err := t.acquire(r, call.Stream); err != nil {
		return nil, err
	}
	start := time.Now()
	resp, err := t.base.RoundTrip(r)
	if err != nil {
		call.Outcome = "transport error"
		t.finish(call, start)
		return nil, err
	}
	call.RequestID = resp.Header.Get("X-Request-Id")
	call.Outcome = "ok"
	if resp.StatusCode >= http.StatusBadRequest {
		call.Outcome = "http " + strconv.Itoa(resp.StatusCode)
	}
	resp.Body = &body{ReadCloser: resp.Body, done: sync.OnceFunc(func() { t.finish(call, start) })}
	return resp, nil
}

func (t *Transport) acquire(r *http.Request, stream bool) error {
	var waited time.Duration
	select {
	case t.slots <- struct{}{}:
	default:
		start := time.Now()
		select {
		case t.slots <- struct{}{}:
			waited = time.Since(start)
		case <-r.Context().Done():
			t.abandon(time.Since(start))
			if r.Body != nil {
				_ = r.Body.Close()
			}
			return r.Context().Err()
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.inUse++
	if t.inUse == t.stats.Slots {
		t.full = time.Now()
	}
	if stream {
		t.streams++
		t.stats.PeakStreams = max(t.stats.PeakStreams, t.streams)
	}
	if t.inUse > t.stats.PeakSlots {
		t.stats.PeakSlots, t.stats.PeakSlotStreams = t.inUse, t.streams
	}
	if waited > 0 {
		t.wait(waited)
	}
	return nil
}

func (t *Transport) abandon(waited time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stats.Abandoned++
	t.wait(waited)
}

// wait counts a wait for a slot; t.mu is held.
func (t *Transport) wait(waited time.Duration) {
	t.stats.Waited++
	t.stats.TotalWait += waited
	t.stats.MaxWait = max(t.stats.MaxWait, waited)
}

func (t *Transport) finish(call Call, start time.Time) {
	call.Duration = time.Since(start)
	t.mu.Lock()
	t.calls = append(t.calls, call)
	if t.inUse == t.stats.Slots {
		t.stats.AtLimit += time.Since(t.full)
	}
	t.inUse--
	if call.Stream {
		t.streams--
	}
	t.mu.Unlock()
	<-t.slots
}

// body frees the slot when the response body is closed.
type body struct {
	io.ReadCloser
	done func()
}

// Close closes the body and records the call.
func (b *body) Close() error {
	err := b.ReadCloser.Close()
	b.done()
	return err
}
