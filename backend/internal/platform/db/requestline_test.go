package db

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/cockroachdb/cockroach-go/v2/crdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	progressionv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/progression/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/httpserver"
	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpclog"
)

// The `http request` line says how much of a request was the database. These tests run the real HTTP server, the real
// pool and fakePG, and read the line.

// lineRig is the API's server with a pool on fakePG and the log in a buffer, at the production level.
type lineRig struct {
	srv  *httpserver.Server
	logs *bytes.Buffer
	pool *pgxpool.Pool
}

func newLineRig(t *testing.T) *lineRig {
	t.Helper()
	pool, err := NewPool(t.Context(), newFakePG(t).URL())
	if err != nil {
		t.Fatalf("NewPool() error = %v", err)
	}
	t.Cleanup(pool.Close)
	logs := &bytes.Buffer{}
	logger := logging.New(logs, slog.LevelInfo, logging.WithVersion("v-test"))
	return &lineRig{srv: httpserver.New(httpserver.Config{Logger: logger, TraceProject: "proj"}), logs: logs, pool: pool}
}

// unary mounts a unary procedure that runs fn, with the logging interceptor as cmd/api mounts it.
func (r *lineRig) unary(procedure string, fn func(context.Context) error) {
	opts := connect.WithInterceptors(rpclog.Interceptor(slog.New(slog.DiscardHandler)))
	r.srv.Handle(procedure, connect.NewUnaryHandler(procedure,
		func(ctx context.Context, _ *connect.Request[campaignsv1.GetCampaignRequest]) (*connect.Response[campaignsv1.GetCampaignRequest], error) {
			return connect.NewResponse(&campaignsv1.GetCampaignRequest{}), fn(ctx)
		}, opts))
}

func (r *lineRig) post(t *testing.T, path string) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("X-Cloud-Trace-Context", "105445aa7843bc8bf206b12000100000/1;o=1")
	r.srv.Handler().ServeHTTP(httptest.NewRecorder(), req)
}

// line is the one `http request` line of path.
func (r *lineRig) line(t *testing.T, path string) map[string]any {
	t.Helper()
	var found []map[string]any
	for raw := range bytes.SplitSeq(bytes.TrimSpace(r.logs.Bytes()), []byte("\n")) {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("bad line %q: %v", raw, err)
		}
		if m["message"] == "http request" && m["path"] == path {
			found = append(found, m)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d http request lines for %s, want 1:\n%s", len(found), path, r.logs.String())
	}
	return found[0]
}

func wantNumber(t *testing.T, line map[string]any, key string, want float64) {
	t.Helper()
	if got, ok := line[key].(float64); !ok || got != want {
		t.Errorf("%s = %v, want %v in %v", key, line[key], want, line)
	}
}

func (r *lineRig) query(ctx context.Context) error {
	var n int
	return r.pool.QueryRow(ctx, "SELECT 1").Scan(&n)
}

func queryTx(ctx context.Context, tx pgx.Tx) error {
	var n int
	return tx.QueryRow(ctx, "SELECT 1").Scan(&n)
}

// A copy that fails at the description of its statement never ends its trace, so a copy is not traced: nothing in
// the app copies.
func TestTracerDoesNotTraceACopy(t *testing.T) {
	t.Parallel()
	if _, ok := any(tracer{}).(pgx.CopyFromTracer); ok {
		t.Error("the tracer is a pgx.CopyFromTracer")
	}
}

func TestRequestLineCountsTheDatabase(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	r.unary("/test.Svc/Read", r.query)
	r.post(t, "/test.Svc/Read")

	line := r.line(t, "/test.Svc/Read")
	wantNumber(t, line, "db_queries", 1)
	for _, key := range []string{"code", "tx_retries"} {
		if v, has := line[key]; has {
			t.Errorf("a call that went well with no retry has %s = %v", key, v)
		}
	}
	if ms, ok := line["db_ms"].(float64); !ok || ms <= 0 || ms > line["duration_ms"].(float64) {
		t.Errorf("db_ms = %v, want above 0 and no more than duration_ms %v", line["db_ms"], line["duration_ms"])
	}
	if line["severity"] != "INFO" {
		t.Errorf("line = %v, want INFO", line)
	}
}

// A transaction is its BEGIN, its statements and its COMMIT.
func TestRequestLineCountsBeginAndCommit(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	r.unary("/test.Svc/Tx", func(ctx context.Context) error {
		return InTx(ctx, r.pool, func(tx pgx.Tx) error { return queryTx(ctx, tx) })
	})
	r.post(t, "/test.Svc/Tx")
	wantNumber(t, r.line(t, "/test.Svc/Tx"), "db_queries", 3)
}

func TestRequestLineCountsEachStatementOfABatch(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	r.unary("/test.Svc/Batch", func(ctx context.Context) error {
		b := &pgx.Batch{}
		for range 3 {
			b.Queue("SELECT 1")
		}
		return r.pool.SendBatch(ctx, b).Close()
	})
	r.post(t, "/test.Svc/Batch")
	wantNumber(t, r.line(t, "/test.Svc/Batch"), "db_queries", 3)
}

func TestRequestLineCountsTransactionRetries(t *testing.T) {
	t.Parallel()
	conflict := &pgconn.PgError{Code: "40001", Message: "restart transaction"}
	noWait := &crdb.LimitBackoffRetryPolicy{RetryLimit: 2}
	// Each transaction runs fail+1 times.
	twice := func(run func(func(pgx.Tx) error) error, fail int) error {
		attempts := 0
		return run(func(pgx.Tx) error {
			if attempts++; attempts <= fail {
				return fmt.Errorf("write: %w", conflict)
			}
			return nil
		})
	}
	tests := []struct {
		name    string
		call    func(ctx context.Context, r *lineRig) error
		retries float64
	}{
		{"one retry", func(ctx context.Context, r *lineRig) error {
			return twice(func(fn func(pgx.Tx) error) error { return InTx(ctx, r.pool, fn) }, 1)
		}, 1},
		{"summed over a write and a read", func(ctx context.Context, r *lineRig) error {
			return errors.Join(
				twice(func(fn func(pgx.Tx) error) error { return InTx(ctx, r.pool, fn) }, 2),
				twice(func(fn func(pgx.Tx) error) error { return ReadTx(ctx, r.pool, fn) }, 1),
			)
		}, 3},
		{"the conflict given up on is no run", func(ctx context.Context, r *lineRig) error {
			return twice(func(fn func(pgx.Tx) error) error { return inTx(ctx, r.pool, noWait, fn) }, 10)
		}, 2},
		{"a wait cut by a cancel is no run", func(ctx context.Context, r *lineRig) error {
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			slow := &crdb.ExpBackoffRetryPolicy{RetryLimit: 2, BaseDelay: time.Hour, MaxDelay: time.Hour}
			return inTx(ctx, r.pool, slow, func(pgx.Tx) error {
				cancel()
				return conflict
			})
		}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newLineRig(t)
			r.unary("/test.Svc/Retry", func(ctx context.Context) error {
				_ = tt.call(ctx, r)
				return nil
			})
			r.post(t, "/test.Svc/Retry")
			line := r.line(t, "/test.Svc/Retry")
			if tt.retries > 0 {
				wantNumber(t, line, "tx_retries", tt.retries)
			} else if v, has := line["tx_retries"]; has {
				t.Errorf("tx_retries = %v with no retry", v)
			}
		})
	}
}

// Two calls in flight at once keep their own numbers, and the time of waits that overlap is counted once.
func TestRequestLineKeepsTheNumbersOfEachCall(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	var both sync.WaitGroup
	both.Add(2)
	call := func(queries int) func(context.Context) error {
		return func(ctx context.Context) error {
			both.Done()
			both.Wait()
			var wg sync.WaitGroup
			for range queries {
				wg.Go(func() {
					if err := r.query(ctx); err != nil {
						t.Errorf("query: %v", err)
					}
				})
			}
			wg.Wait()
			return nil
		}
	}
	r.unary("/test.Svc/One", call(1))
	r.unary("/test.Svc/Eight", call(8))

	// The log buffer is safe for both: slog's handler writes one line at a time.
	var wg sync.WaitGroup
	wg.Go(func() { r.post(t, "/test.Svc/One") })
	wg.Go(func() { r.post(t, "/test.Svc/Eight") })
	wg.Wait()

	one, eight := r.line(t, "/test.Svc/One"), r.line(t, "/test.Svc/Eight")
	wantNumber(t, one, "db_queries", 1)
	wantNumber(t, eight, "db_queries", 8)
	for _, line := range []map[string]any{one, eight} {
		if ms, ok := line["db_ms"].(float64); !ok || ms > line["duration_ms"].(float64) {
			t.Errorf("db_ms = %v, want no more than duration_ms %v", line["db_ms"], line["duration_ms"])
		}
	}
}

// A query outside any request counts nowhere, even one that runs while a request is in flight.
func TestRequestLineCountsOnlyItsOwnQueries(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	// A job that belongs to no request.
	start, background := make(chan struct{}), make(chan error)
	go func() {
		<-start
		background <- r.query(context.Background())
	}()
	r.unary("/test.Svc/Quiet", func(context.Context) error {
		close(start)
		return <-background
	})
	r.post(t, "/test.Svc/Quiet")
	line := r.line(t, "/test.Svc/Quiet")
	wantNumber(t, line, "db_queries", 0)
	wantNumber(t, line, "db_ms", 0)
}

// A plain route has the database fields only when it made a query.
func TestRequestLineOfAPlainRoute(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	r.srv.Handle("/plain/query", http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
		if err := r.query(req.Context()); err != nil {
			t.Errorf("query: %v", err)
		}
	}))
	r.srv.Handle("/plain/none", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	r.post(t, "/plain/query")
	r.post(t, "/plain/none")

	wantNumber(t, r.line(t, "/plain/query"), "db_queries", 1)
	for _, key := range []string{"code", "reason", "db_ms", "db_queries", "tx_retries"} {
		if v, has := r.line(t, "/plain/none")[key]; has {
			t.Errorf("a route with no query has %s = %v", key, v)
		}
	}
}

// A stream holds no database numbers: they would be those of its whole life.
func TestRequestLineOfAStream(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	const procedure = "/test.Svc/Watch"
	opts := connect.WithInterceptors(rpclog.Interceptor(slog.New(slog.DiscardHandler)))
	r.srv.Handle(procedure, connect.NewServerStreamHandler(procedure,
		func(ctx context.Context, _ *connect.Request[playv1.WatchGameSessionRequest], _ *connect.ServerStream[playv1.WatchGameSessionResponse]) error {
			if err := r.query(ctx); err != nil {
				return err
			}
			return connect.NewError(connect.CodeNotFound, errors.New("no such table"))
		}, opts))
	server := httptest.NewServer(r.srv.Handler())
	t.Cleanup(server.Close)
	c := connect.NewClient[playv1.WatchGameSessionRequest, playv1.WatchGameSessionResponse](server.Client(), server.URL+procedure)
	stream, err := c.CallServerStream(t.Context(), connect.NewRequest(&playv1.WatchGameSessionRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	for stream.Receive() {
	}
	_ = stream.Close()
	server.Close() // waits for the handler, so the line is written

	line := r.line(t, procedure)
	if line["code"] != "not_found" {
		t.Errorf("code = %v, want not_found in %v", line["code"], line)
	}
	for _, key := range []string{"db_ms", "db_queries", "tx_retries"} {
		if v, has := line[key]; has {
			t.Errorf("a stream has %s = %v", key, v)
		}
	}
}

// Every field of the line is documented and every documented field is on a line that has them all.
func TestRequestLineFieldsAreTheDocumentedOnes(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	const procedure = "/test.Svc/All"
	r.unary(procedure, func(ctx context.Context) error {
		logging.SetUserID(ctx, "99999999-9999-9999-9999-999999999999")
		logging.SetCampaignID(ctx, "3f2b8c1e-5d4a-4e6b-9c7d-1a2b3c4d5e6f")
		attempts := 0
		if err := InTx(ctx, r.pool, func(tx pgx.Tx) error {
			if attempts++; attempts == 1 {
				return &pgconn.PgError{Code: "40001", Message: "restart transaction"}
			}
			return queryTx(ctx, tx)
		}); err != nil {
			return err
		}
		failure := connect.NewError(connect.CodeFailedPrecondition, errors.New("there is no award to undo"))
		detail, err := connect.NewErrorDetail(&progressionv1.XPBlocked{Reason: progressionv1.XPBlockedReason_XP_BLOCKED_REASON_NOTHING_TO_UNDO})
		if err != nil {
			return err
		}
		failure.AddDetail(detail)
		return failure
	})
	r.post(t, procedure)

	onTheLine := slices.Sorted(maps.Keys(r.line(t, procedure)))
	documented := documentedRequestFields(t)
	if !slices.Equal(onTheLine, documented) {
		t.Errorf("the line and docs/architecture/logs.md differ:\nline: %v\ndoc:  %v", onTheLine, documented)
	}
	for _, key := range []string{"code", "reason", "db_ms", "db_queries", "tx_retries"} {
		if !slices.Contains(onTheLine, key) {
			t.Errorf("the line has no %s", key)
		}
	}
}

// The table of "The request line" names the fields that say how a call ended and what it cost, and no other.
func TestRequestLineTableIsTheOneOfTheLine(t *testing.T) {
	t.Parallel()
	var want []string
	for _, a := range allOutcomeAttrs(t) {
		want = append(want, a.Key)
	}
	slices.Sort(want)
	if got := documentedFields(t, "## The request line", 1, ""); !slices.Equal(got, want) {
		t.Errorf("the table of The request line has %v, the line has %v", got, want)
	}
}

// allOutcomeAttrs are the attributes of a call that was refused and ran a transaction twice.
func allOutcomeAttrs(t *testing.T) []slog.Attr {
	t.Helper()
	ctx := logging.WithRequest(t.Context(), "id", "")
	logging.MarkUnary(ctx)
	logging.SetOutcome(ctx, "failed_precondition", "REASON")
	logging.AddTxRetry(ctx)
	return logging.CloseRequest(ctx)
}

// documentedRequestFields is the common fields of the doc's "Fields" table plus the ones of its `http request` row,
// sorted.
func documentedRequestFields(t *testing.T) []string {
	t.Helper()
	out := append(documentedFields(t, "## Fields", 1, ""), documentedFields(t, "## Lines", 3, "`http request`")...)
	slices.Sort(out)
	return slices.Compact(out)
}

// documentedFields is the words in backticks of one column of the table under a heading of docs/architecture/logs.md,
// sorted. With a row, only the row whose first cell is it counts.
func documentedFields(t *testing.T, heading string, column int, row string) []string {
	t.Helper()
	doc, err := os.ReadFile("../../../../docs/architecture/logs.md")
	if err != nil {
		t.Fatal(err)
	}
	field := regexp.MustCompile("`([a-z][a-z0-9_./]*)`")
	var out []string
	section := ""
	for line := range strings.SplitSeq(string(doc), "\n") {
		if strings.HasPrefix(line, "## ") {
			section = line
		}
		cells := strings.Split(line, "|")
		if section != heading || len(cells) <= column+1 || (row != "" && strings.TrimSpace(cells[1]) != row) {
			continue
		}
		for _, m := range field.FindAllStringSubmatch(cells[column], -1) {
			out = append(out, m[1])
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
