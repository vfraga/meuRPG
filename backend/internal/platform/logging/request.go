package logging

import (
	"context"
	"log/slog"
	"time"
)

// What a request cost and how it ended. It goes on the `http request` line alone, written by the outermost layer: the
// layers deeper in the call record it on the request's fields, and CloseRequest reads it. See
// docs/architecture/logs.md#logs.

// outcome is guarded by fields.mu.
type outcome struct {
	code, reason string
	unary        bool
	stream       bool
	closed       bool

	// open is how many waits on the database are in flight, since is when the first of them began, and waited is the
	// time in which at least one was open, up to the last time none was.
	open    int
	since   time.Time
	waited  time.Duration
	queries int
	retries int
}

// update runs change on the request's outcome, unless ctx has no request or its line was written.
func update(ctx context.Context, change func(*outcome)) *fields {
	f := fieldsFrom(ctx)
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return nil
	}
	change(&f.outcome)
	return f
}

// MarkUnary says the request is a unary RPC: its line has the database numbers even when they are zero.
func MarkUnary(ctx context.Context) { update(ctx, func(o *outcome) { o.unary = true }) }

// MarkStream says the request is a live stream: its line has no database numbers.
func MarkStream(ctx context.Context) { update(ctx, func(o *outcome) { o.stream = true }) }

// SetOutcome records the code a refused or failed call ended with and the reason it was refused for, or "". Both are words of closed
// lists, never text a person or a client wrote.
func SetOutcome(ctx context.Context, code, reason string) {
	update(ctx, func(o *outcome) { o.code, o.reason = code, reason })
}

// AddTxRetry counts one more run of a transaction after its first.
func AddTxRetry(ctx context.Context) { update(ctx, func(o *outcome) { o.retries++ }) }

// StartDBWait records that the request waits on the database and that it sent queries statements, and returns the
// function that ends the wait; only its first call counts. It returns nil when the wait counts nowhere. Waits that
// overlap are timed once.
func StartDBWait(ctx context.Context, queries int) (end func()) {
	f := update(ctx, func(o *outcome) {
		o.queries += queries
		if o.open == 0 {
			o.since = time.Now()
		}
		o.open++
	})
	if f == nil {
		return nil
	}
	ended := false // guarded by f.mu
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.closed || ended {
			return
		}
		ended = true
		if f.open--; f.open == 0 {
			f.waited += time.Since(f.since)
		}
	}
}

// CloseRequest returns the outcome of the request as the attributes of its line, and ends the counting: what a
// goroutine that outlives the request records afterwards is dropped. `db_ms` and `db_queries` are there for a unary
// RPC and for a route that sent a statement, and `tx_retries` with them when it is not zero. A stream has none.
func CloseRequest(ctx context.Context) []slog.Attr {
	f := fieldsFrom(ctx)
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	if f.open > 0 {
		f.waited += time.Since(f.since)
		f.open = 0
	}
	var attrs []slog.Attr
	if f.code != "" {
		attrs = append(attrs, slog.String("code", f.code))
	}
	if f.reason != "" {
		attrs = append(attrs, slog.String("reason", f.reason))
	}
	if !f.stream && (f.unary || f.queries > 0) {
		attrs = append(attrs,
			slog.Float64("db_ms", float64(f.waited.Microseconds())/1000),
			slog.Int("db_queries", f.queries))
		if f.retries > 0 {
			attrs = append(attrs, slog.Int("tx_retries", f.retries))
		}
	}
	return attrs
}
