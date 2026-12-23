package undotest

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// EnvVar switches the watch of Handler on: its value is the file the records are appended to.
const EnvVar = "MEURPG_UNDO_WATCH"

const (
	// userHeader names the caller of a request, as the test harnesses' sessions read it.
	userHeader  = "Test-User-Id"
	undoneKind  = "action_undone"
	undoMethod  = "UndoLastAction"
	pictureTime = 30 * time.Second
)

// The results of a Record.
const (
	ResultCompared  = "compared"
	ResultRefused   = "refused"
	ResultReplayed  = "replayed"
	ResultNoPicture = "no picture"
	ResultOverlap   = "overlap"
	ResultBroken    = "broken picture"
)

// Record is what the watch saw of one call of UndoLastAction.
type Record struct {
	Test      string   `json:"test"`
	Procedure string   `json:"procedure,omitempty"` // of the call that wrote the earliest event taken back
	Kind      string   `json:"kind,omitempty"`      // of the event the undo names
	Event     string   `json:"event,omitempty"`     // the ID of that event
	Also      []string `json:"also,omitempty"`      // the kinds of the other events taken back
	Left      []string `json:"left,omitempty"`      // the kinds that call wrote and no undo took back
	Result    string   `json:"result"`
	Code      string   `json:"code,omitempty"`    // of a refusal
	Reason    string   `json:"reason,omitempty"`  // of a refusal, or of a broken picture
	Message   string   `json:"message,omitempty"` // of a refusal
	Diff      []string `json:"diff,omitempty"`    // what differs from before the action
	Between   []string `json:"between,omitempty"` // the differences something else wrote meanwhile
	Times     []string `json:"times,omitempty"`   // Diff's rule, on the exact times
}

func (r Record) line() ([]byte, error) {
	raw, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("write a record: %w", err)
	}
	return append(raw, '\n'), nil
}

// call is one writing request the watch saw, with its pictures.
type call struct {
	procedure string
	before    *picture
	after     *picture
	overlap   bool
	broken    string // why the events of the call are not known
	events    []event
}

// picture is a state of the fight. broken says why it is not whole.
type picture struct {
	Lines
	broken string
}

type event struct {
	id      string
	kind    string
	payload []byte
}

// Watch is an http.Handler that takes a picture around every writing call of next and writes a
// Record for each undo. It never fails the test.
type Watch struct {
	t     testing.TB
	test  string
	pool  *pgxpool.Pool
	next  http.Handler
	file  string
	names *Names

	mu     sync.Mutex
	active map[*call]bool
	writer map[string]*call // event ID -> the call that wrote it
	undone map[string]bool
	last   *Record

	connMu sync.Mutex
	conn   *pgx.Conn
	closed bool
}

// Handler is next, watched when the environment variable EnvVar is set.
func Handler(t testing.TB, pool *pgxpool.Pool, next http.Handler) http.Handler {
	t.Helper()
	if os.Getenv(EnvVar) == "" {
		return next
	}
	w := NewWatch(t, pool, next)
	w.file = os.Getenv(EnvVar)
	return w
}

// NewWatch watches the calls next answers, reading the rows through pool's database on a
// connection of its own. Only Handler's watch writes the file of EnvVar.
func NewWatch(t testing.TB, pool *pgxpool.Pool, next http.Handler) *Watch {
	t.Helper()
	w := &Watch{
		t: t, test: t.Name(), pool: pool, next: next, names: NewNames(),
		active: map[*call]bool{}, writer: map[string]*call{}, undone: map[string]bool{},
	}
	t.Cleanup(w.close)
	return w
}

// Last is the record of the last undo, if there was one.
func (w *Watch) Last() (Record, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.last == nil {
		return Record{}, false
	}
	return *w.last, true
}

// Picture is the state lines of a picture taken now, and why it is not whole, or "".
func (w *Watch) Picture() (state []string, broken string) {
	p := w.take(context.Background())
	return p.State, p.broken
}

// watched says whether a request is a call that may write.
func watched(method, urlPath string) bool {
	if method != http.MethodPost {
		return false
	}
	name := path.Base(urlPath)
	return !slices.ContainsFunc([]string{"Get", "List", "Preview", "Watch"}, func(p string) bool { return strings.HasPrefix(name, p) })
}

// ServeHTTP answers with next. The response of a writing call is held until its pictures are
// taken, so that the caller's next call does not overlap them.
func (w *Watch) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if !watched(r.Method, r.URL.Path) {
		w.next.ServeHTTP(rw, r)
		return
	}
	res := w.serve(r)
	for k, v := range res.Header() {
		rw.Header()[k] = v
	}
	rw.WriteHeader(res.Code)
	if _, err := io.Copy(rw, bytes.NewReader(res.Body.Bytes())); err != nil {
		w.t.Logf("undo watch: answer: %v", err)
	}
}

func (w *Watch) serve(r *http.Request) *httptest.ResponseRecorder {
	c := &call{procedure: r.URL.Path}
	w.enter(c)
	defer w.leave(c)
	ctx := context.WithoutCancel(r.Context())
	seen, started, err := w.look(ctx)
	if started && !w.overlapped(c) {
		c.before = w.take(ctx)
	}
	undo := path.Base(r.URL.Path) == undoMethod
	if undo {
		r = r.Clone(r.Context())
		r.Header.Del("Accept-Encoding") // the error of a refusal is read from the body
	}
	res := httptest.NewRecorder()
	w.next.ServeHTTP(res, r)

	if err == nil {
		c.events, err = w.newEvents(ctx, seen)
	}
	if err != nil {
		c.broken = "read the events: " + err.Error()
	}
	if c.before != nil && !w.overlapped(c) {
		c.after = w.take(ctx)
	}
	w.attribute(c)
	if undo {
		w.keep(w.record(ctx, c, res.Code, res.Body.Bytes()))
	}
	return res
}

func (w *Watch) enter(c *call) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for other := range w.active {
		other.overlap, c.overlap = true, true
	}
	w.active[c] = true
}

func (w *Watch) leave(c *call) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.active, c)
}

func (w *Watch) overlapped(c *call) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return c.overlap
}

func (w *Watch) attribute(c *call) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, e := range c.events {
		if _, ok := w.writer[e.id]; !ok || !c.overlap {
			w.writer[e.id] = c
		}
	}
}

func (w *Watch) close() {
	w.connMu.Lock()
	defer w.connMu.Unlock()
	w.closed = true
	if w.conn != nil {
		ctx, cancel := context.WithTimeout(context.Background(), pictureTime)
		defer cancel()
		if err := w.conn.Close(ctx); err != nil {
			w.t.Logf("undo watch: close: %v", err)
		}
	}
}

// withConn runs fn on the watch's connection, which it opens when there is none.
func (w *Watch) withConn(ctx context.Context, fn func(context.Context, *pgx.Conn) error) error {
	ctx, cancel := context.WithTimeout(ctx, pictureTime)
	defer cancel()
	w.connMu.Lock()
	defer w.connMu.Unlock()
	if w.closed {
		return errors.New("the watch is closed")
	}
	if w.conn == nil || w.conn.IsClosed() {
		cfg := w.pool.Config().ConnConfig
		cfg.Tracer = nil
		conn, err := pgx.ConnectConfig(ctx, cfg)
		if err != nil {
			return fmt.Errorf("connect: %w", err)
		}
		w.conn = conn
	}
	return fn(ctx, w.conn)
}

// look is the events there are and whether a combat was ever made.
func (w *Watch) look(ctx context.Context) (seen map[string]bool, started bool, err error) {
	seen = map[string]bool{}
	err = w.withConn(ctx, func(ctx context.Context, conn *pgx.Conn) error {
		if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM encounters)").Scan(&started); err != nil {
			return err
		}
		rows, err := conn.Query(ctx, "SELECT id::text FROM session_events")
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		for _, id := range ids {
			seen[id] = true
		}
		return err
	})
	return seen, started, err
}

func (w *Watch) newEvents(ctx context.Context, seen map[string]bool) (out []event, err error) {
	err = w.withConn(ctx, func(ctx context.Context, conn *pgx.Conn) error {
		rows, err := conn.Query(ctx, "SELECT id::text, kind, payload::text FROM session_events ORDER BY game_session_id, seq")
		if err != nil {
			return err
		}
		var e event
		_, err = pgx.ForEachRow(rows, []any{&e.id, &e.kind, &e.payload}, func() error {
			if !seen[e.id] {
				out = append(out, event{id: e.id, kind: e.kind, payload: bytes.Clone(e.payload)})
			}
			return nil
		})
		return err
	})
	return out, err
}

// table is the newest combat and the members of its campaign.
type table struct {
	encounter, campaign, current string
	members                      []member
}

type member struct{ id, name string }

// take is a picture: the rows of every table of Read and what each member reads.
func (w *Watch) take(ctx context.Context) *picture {
	p := &picture{Lines: Lines{ByID: true}}
	var at table
	err := w.withConn(ctx, func(ctx context.Context, conn *pgx.Conn) error {
		if err := w.rows(ctx, conn, &p.Lines); err != nil {
			return err
		}
		var err error
		at, err = readTable(ctx, conn)
		return err
	})
	if err != nil {
		p.broken = err.Error()
		return p
	}
	ctx, cancel := context.WithTimeout(ctx, pictureTime)
	defer cancel()
	w.reads(ctx, at, p)
	return p
}

func (w *Watch) rows(ctx context.Context, conn *pgx.Conn, l *Lines) error {
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			w.t.Logf("undo watch: rollback: %v", err)
		}
	}()
	for _, name := range Read {
		if err := RowLines(ctx, tx, w.names, name, l); err != nil {
			return err
		}
	}
	return nil
}

func readTable(ctx context.Context, conn *pgx.Conn) (table, error) {
	var at table
	err := conn.QueryRow(ctx, `SELECT e.id::text, s.campaign_id::text, COALESCE(e.current_combatant_id::text, '')
		FROM encounters e JOIN game_sessions s ON s.id = e.game_session_id ORDER BY e.created_at DESC, e.id DESC LIMIT 1`).
		Scan(&at.encounter, &at.campaign, &at.current)
	if errors.Is(err, pgx.ErrNoRows) {
		return table{}, nil
	}
	if err != nil {
		return table{}, fmt.Errorf("read the combat: %w", err)
	}
	rows, err := conn.Query(ctx, `SELECT user_id::text, role FROM campaign_members
		WHERE campaign_id = $1 AND status = 'active' ORDER BY joined_at, user_id`, at.campaign)
	if err != nil {
		return table{}, fmt.Errorf("read the members: %w", err)
	}
	var id, role string
	players := 0
	_, err = pgx.ForEachRow(rows, []any{&id, &role}, func() error {
		name := role
		if role != "master" {
			players++
			name = fmt.Sprintf("player%d", players)
		}
		at.members = append(at.members, member{id: id, name: name})
		return nil
	})
	return at, err
}

// reads adds what each member reads of the combat.
func (w *Watch) reads(ctx context.Context, at table, l *picture) {
	const combat = "/meurpg.play.v1.CombatService/"
	campaign := map[string]string{"campaignId": at.campaign}
	encounter := map[string]string{"campaignId": at.campaign, "encounterId": at.encounter}
	for _, m := range at.members {
		w.read(ctx, l, m.id, m.name+"/combat", combat+"GetEncounter", campaign)
		w.read(ctx, l, m.id, m.name+"/log", combat+"ListCombatLog", encounter)
		w.read(ctx, l, m.id, m.name+"/live", "/meurpg.play.v1.PlayService/GetLiveSession", campaign)
		if m.name == "master" && at.current != "" {
			turn := map[string]string{"campaignId": at.campaign, "encounterId": at.encounter, "combatantId": at.current}
			w.read(ctx, l, m.id, m.name+"/turn", combat+"GetTurnOptions", turn)
		}
	}
}

// read calls one procedure as the user and adds the answer to the picture under section; a refusal
// is one line. A refusal that no rule gives, and an answer that is no JSON, break the picture.
func (w *Watch) read(ctx context.Context, l *picture, user, section, procedure string, msg map[string]string) {
	raw, err := json.Marshal(msg)
	if err != nil {
		l.broken = section + ": " + err.Error()
		return
	}
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, procedure, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set(userHeader, user)
	res := httptest.NewRecorder()
	w.next.ServeHTTP(res, req)
	var v any
	if res.Code != http.StatusOK {
		code := readError(res.Code, res.Body.Bytes()).Code
		l.State = append(l.State, section+"=error "+code)
		if !slices.Contains(ruleCodes, code) {
			l.broken = section + ": " + code
		}
		return
	}
	if err := json.Unmarshal(res.Body.Bytes(), &v); err != nil {
		l.broken = section + ": " + err.Error()
		return
	}
	l.Flatten(w.names.Mask, section, v)
}

// ruleCodes are the codes of a refusal that says something of the fight: it ended, or the member
// may not read it.
var ruleCodes = []string{"not_found", "failed_precondition", "permission_denied"}

// connectError is the body of a refused unary call.
type connectError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details []struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	} `json:"details"`
}

func readError(status int, body []byte) connectError {
	var e connectError
	if err := json.Unmarshal(body, &e); err != nil || e.Code == "" {
		return connectError{Code: fmt.Sprintf("http %d", status)}
	}
	return e
}

// reason is the reason a detail of the refusal carries. A detail it cannot decode is written as it
// came.
func (e connectError) reason() string {
	var raw []string
	for _, d := range e.Details {
		if reason, ok := detailReason(d.Type, d.Value); ok {
			if reason != "" {
				return reason
			}
			continue
		}
		raw = append(raw, d.Type+" "+d.Value)
	}
	return strings.Join(raw, "; ")
}

func detailReason(name, value string) (string, bool) {
	kind, err := protoregistry.GlobalTypes.FindMessageByName(protoreflect.FullName(name))
	if err != nil {
		return "", false
	}
	data, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(value, "="))
	if err != nil {
		return "", false
	}
	msg := kind.New().Interface()
	if err := proto.Unmarshal(data, msg); err != nil {
		return "", false
	}
	text, err := protojson.Marshal(msg)
	if err != nil {
		return "", false
	}
	var v struct {
		Reason any `json:"reason"`
	}
	if err := json.Unmarshal(text, &v); err != nil || v.Reason == nil {
		return "", err == nil
	}
	return fmt.Sprint(v.Reason), true
}

// record says what an undo left.
func (w *Watch) record(ctx context.Context, c *call, status int, body []byte) Record {
	rec := Record{Test: w.test}
	if status != http.StatusOK {
		e := readError(status, body)
		rec.Result, rec.Code, rec.Message, rec.Reason = ResultRefused, e.Code, e.Message, e.reason()
		return rec
	}
	if c.broken != "" {
		rec.Result, rec.Reason = ResultBroken, c.broken
		return rec
	}
	undone, also, ok := undoneBy(c.events)
	if !ok {
		rec.Result = ResultReplayed
		return rec
	}
	earliest, err := w.describe(ctx, &rec, undone, also)
	if err != nil {
		rec.Result, rec.Reason = ResultBroken, "read the events taken back: "+err.Error()
		return rec
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.undone[undone] = true
	for _, id := range also {
		w.undone[id] = true
	}
	src := w.writer[earliest]
	if src == nil {
		rec.Result = ResultNoPicture
		return rec
	}
	rec.Procedure = src.procedure
	for _, e := range src.events {
		if !w.undone[e.id] && e.kind != undoneKind {
			rec.Left = append(rec.Left, e.kind)
		}
	}
	judge(&rec, src, c)
	return rec
}

// judge compares the undo with its action when both have their pictures and nothing else wrote meanwhile.
func judge(rec *Record, action, undo *call) {
	switch {
	case action.overlap || undo.overlap:
		rec.Result = ResultOverlap
	case action.before == nil || action.after == nil || undo.before == nil || undo.after == nil:
		rec.Result = ResultNoPicture
	default:
		compare(rec, action, undo)
	}
}

// compare writes what the undo's call left of the action's.
func compare(rec *Record, action, undo *call) {
	for _, p := range []*picture{action.before, action.after, undo.before, undo.after} {
		if p.broken != "" {
			rec.Result, rec.Reason = ResultBroken, p.broken
			return
		}
	}
	rec.Result = ResultCompared
	rec.Diff, rec.Between = split(Difference(action.before.State, undo.after.State), Difference(action.after.State, undo.before.State))
	rec.Times, _ = split(Difference(action.before.Times, undo.after.Times), Difference(action.after.Times, undo.before.Times))
}

// split takes out of diff the lines whose path is also in moved, which something wrote between the
// action and its undo.
func split(diff, moved []string) (kept, between []string) {
	paths := map[string]bool{}
	for _, l := range moved {
		paths[PathOf(l)] = true
	}
	for _, l := range diff {
		if paths[PathOf(l)] {
			between = append(between, l)
		} else {
			kept = append(kept, l)
		}
	}
	return kept, between
}

// undoneBy is what the event of an undo, among events, says it took back.
func undoneBy(events []event) (undone string, also []string, ok bool) {
	for _, e := range events {
		if e.kind != undoneKind {
			continue
		}
		var p struct {
			Undone string   `json:"undone_id"`
			Also   []string `json:"undone_also"`
		}
		if err := json.Unmarshal(e.payload, &p); err == nil {
			return p.Undone, p.Also, true
		}
	}
	return "", nil, false
}

// describe writes the events an undo took back into rec and returns the earliest of them.
func (w *Watch) describe(ctx context.Context, rec *Record, undone string, also []string) (earliest string, err error) {
	rec.Event = undone
	err = w.withConn(ctx, func(ctx context.Context, conn *pgx.Conn) error {
		rows, err := conn.Query(ctx, "SELECT id::text, kind FROM session_events WHERE id::text = ANY($1) ORDER BY seq",
			append([]string{undone}, also...))
		if err != nil {
			return err
		}
		var id, kind string
		_, err = pgx.ForEachRow(rows, []any{&id, &kind}, func() error {
			if earliest == "" {
				earliest = id
			}
			if id == undone {
				rec.Kind = kind
			} else {
				rec.Also = append(rec.Also, kind)
			}
			return nil
		})
		return err
	})
	return earliest, err
}

var fileMu sync.Mutex

// keep remembers the record and appends it to the watch's file.
func (w *Watch) keep(rec Record) {
	w.mu.Lock()
	w.last = &rec
	w.mu.Unlock()
	if w.file == "" {
		return
	}
	if err := appendRecord(w.file, rec); err != nil {
		w.t.Logf("undo watch: %v", err)
	}
}

func appendRecord(file string, rec Record) (err error) {
	line, err := rec.line()
	if err != nil {
		return err
	}
	fileMu.Lock()
	defer fileMu.Unlock()
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open the records: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	_, err = f.Write(line)
	return err
}
