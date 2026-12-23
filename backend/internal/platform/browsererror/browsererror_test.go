package browsererror

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/ratelimit"
)

// canary is a text with letters outside a-f, so that it can be no part of an id.
const canary = "Zorvak4321"

type rig struct {
	t       *testing.T
	log     *bytes.Buffer
	handler http.Handler
}

func writeBuild(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"index.html":              `<!doctype html><script src="main-ABCD1234.js" type="module"></script>`,
		"main-ABCD1234.js":        "",
		"chunk-EFGH5678.js":       "",
		"styles-AB12CD34.css":     "",
		"assets/deep-AB12CD34.js": "",
	}
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func newRig(t *testing.T) *rig {
	t.Helper()
	log := &bytes.Buffer{}
	logger := logging.New(log, slog.LevelDebug)
	h, ok := New(Config{
		Logger: logger, WebDir: writeBuild(t),
		Limiter:  ratelimit.NewPolicy(1).BrowserError,
		Notifier: ratelimit.NewNotifier(logger, "browser errors by ip"),
	})
	if !ok {
		t.Fatal("the endpoint is not there with a web build")
	}
	return &rig{t: t, log: log, handler: h}
}

func valid() map[string]any {
	return map[string]any{
		"class": "TypeError", "ng_code": 201, "route": "campaigns/:id/session", "build": "main-ABCD1234.js",
		"browser": "firefox", "browser_major": 140,
		"frames": []any{map[string]any{"file": "chunk-EFGH5678.js", "line": 1, "column": 4242}},
	}
}

func encode(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// send posts body from addr as contentType.
func (r *rig) send(addr, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(r.t.Context(), http.MethodPost, Path, strings.NewReader(body))
	req.RemoteAddr = addr + ":5000"
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return rec
}

func (r *rig) post(body string) *httptest.ResponseRecorder {
	return r.send("192.0.2.1", "application/json", body)
}

// line is the last `browser error` line.
func (r *rig) line() map[string]any {
	r.t.Helper()
	var found map[string]any
	for l := range strings.SplitSeq(r.log.String(), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil && m["message"] == "browser error" {
			found = m
		}
	}
	if found == nil {
		r.t.Fatalf("no browser error line in %q", r.log.String())
	}
	return found
}

func TestAReportIsOneWarningLine(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	rec := r.send("192.0.2.1", "application/json; charset=utf-8", encode(t, valid()))
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("answer = %d %q", rec.Code, rec.Body.String())
	}
	line := r.line()
	want := map[string]any{
		"severity": "WARNING", "class": "TypeError", "ng_code": 201.0, "route": "campaigns/:id/session",
		"build": "main-ABCD1234.js", "browser": "firefox", "browser_major": 140.0,
	}
	for k, v := range want {
		if line[k] != v {
			t.Errorf("%s = %v, want %v", k, line[k], v)
		}
	}
	if got := encode(t, line["frames"]); got != `["chunk-EFGH5678.js:1:4242"]` {
		t.Errorf("frames = %s", got)
	}
	for _, k := range []string{"user_id", "campaign_id"} {
		if _, has := line[k]; has {
			t.Errorf("the line has %s", k)
		}
	}
}

func TestWithoutNgCodeAndFrames(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	body := valid()
	delete(body, "ng_code")
	body["frames"] = []any{}
	if rec := r.post(encode(t, body)); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	if _, has := r.line()["ng_code"]; has {
		t.Error("the line has an ng_code")
	}
}

func TestEveryListedValueIsTaken(t *testing.T) {
	t.Parallel()
	var lists struct {
		Classes, Routes, Browsers []string
	}
	if err := json.Unmarshal(listsJSON, &lists); err != nil {
		t.Fatal(err)
	}
	if len(lists.Classes) < 10 || len(lists.Routes) < 30 || len(lists.Browsers) != 8 {
		t.Fatalf("lists = %d classes, %d routes, %d browsers", len(lists.Classes), len(lists.Routes), len(lists.Browsers))
	}
	for field, values := range map[string][]string{"class": lists.Classes, "route": lists.Routes, "browser": lists.Browsers} {
		for _, v := range values {
			r := newRig(t)
			body := valid()
			body[field] = v
			if rec := r.post(encode(t, body)); rec.Code != http.StatusNoContent {
				t.Errorf("%s %q: status = %d", field, v, rec.Code)
			}
		}
	}
}

func TestAnOlderBuildIsTakenWithoutItsFrames(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	body := valid()
	body["build"] = "main-ZZZZ9999.js"
	body["frames"] = []any{map[string]any{"file": "chunk-QQQQ1111.js", "line": 2, "column": 3}}
	if rec := r.post(encode(t, body)); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	line := r.line()
	if line["build"] != "older" || line["class"] != "TypeError" || line["route"] != "campaigns/:id/session" {
		t.Errorf("line = %v", line)
	}
	if _, has := line["frames"]; has {
		t.Errorf("frames = %v", line["frames"])
	}
	if strings.Contains(r.log.String(), "QQQQ1111") {
		t.Error("the older build's frame is in the log")
	}
}

func TestRefusedBodies(t *testing.T) {
	t.Parallel()
	frame := func(k string, v any) any {
		f := map[string]any{"file": "chunk-EFGH5678.js", "line": 1, "column": 1}
		if v == nil {
			delete(f, k)
		} else {
			f[k] = v
		}
		return []any{f}
	}
	cases := map[string]func(map[string]any){
		"unknown field":          func(b map[string]any) { b["message"] = canary },
		"unknown field name":     func(b map[string]any) { b[canary] = 1 },
		"field in another case":  func(b map[string]any) { b["Class"] = canary },
		"class not listed":       func(b map[string]any) { b["class"] = canary },
		"class wrong type":       func(b map[string]any) { b["class"] = []any{canary} },
		"class null":             func(b map[string]any) { b["class"] = nil },
		"ng_code text":           func(b map[string]any) { b["ng_code"] = canary },
		"ng_code null":           func(b map[string]any) { b["ng_code"] = nil },
		"ng_code zero":           func(b map[string]any) { b["ng_code"] = 0 },
		"ng_code too big":        func(b map[string]any) { b["ng_code"] = 100000 },
		"ng_code fraction":       func(b map[string]any) { b["ng_code"] = 1.5 },
		"route not listed":       func(b map[string]any) { b["route"] = "campaigns/" + canary },
		"build of another shape": func(b map[string]any) { b["build"] = "main-" + canary + ".js" },
		"build text":             func(b map[string]any) { b["build"] = canary },
		"browser not listed":     func(b map[string]any) { b["browser"] = canary },
		"major text":             func(b map[string]any) { b["browser_major"] = canary },
		"major too big":          func(b map[string]any) { b["browser_major"] = 1000 },
		"major negative":         func(b map[string]any) { b["browser_major"] = -1 },
		"frames not a list":      func(b map[string]any) { b["frames"] = canary },
		"frames null":            func(b map[string]any) { b["frames"] = nil },
		"frame not of the build": func(b map[string]any) { b["frames"] = frame("file", canary+".js") },
		"frame below the top":    func(b map[string]any) { b["frames"] = frame("file", "assets/deep-AB12CD34.js") },
		"frame not a script":     func(b map[string]any) { b["frames"] = frame("file", "styles-AB12CD34.css") },
		"frame unknown field":    func(b map[string]any) { b["frames"] = frame("function", canary) },
		"frame without line":     func(b map[string]any) { b["frames"] = frame("line", nil) },
		"frame line zero":        func(b map[string]any) { b["frames"] = frame("line", 0) },
		"frame column too big":   func(b map[string]any) { b["frames"] = frame("column", 10_000_001) },
		"frame column text":      func(b map[string]any) { b["frames"] = frame("column", canary) },
		"eleven frames": func(b map[string]any) {
			one := frame("line", 1).([]any)[0]
			b["frames"] = []any{one, one, one, one, one, one, one, one, one, one, one}
		},
		"older build, bad frame": func(b map[string]any) { b["build"] = "main-ZZZZ9999.js"; b["frames"] = frame("line", canary) },
	}
	for _, key := range []string{"class", "route", "build", "browser", "browser_major", "frames"} {
		cases["without "+key] = func(b map[string]any) { delete(b, key); b["ng_code"] = 5 }
	}
	bodies := map[string]string{
		"not JSON":      canary,
		"a list":        `["` + canary + `"]`,
		"null":          "null",
		"empty":         "",
		"trailing data": encode(t, valid()) + ` "` + canary + `"`,
		"two objects":   encode(t, valid()) + encode(t, valid()),
	}
	// A key written twice: the decoder would keep the last one and say nothing.
	bodies["repeated key"] = strings.Replace(encode(t, valid()), "{", `{"class":"`+canary+`",`, 1)
	bodies["repeated key, equal values"] = strings.Replace(encode(t, valid()), "{", `{"class":"TypeError",`, 1)
	bodies["repeated key in a frame"] = strings.Replace(encode(t, valid()), `"frames":[{`, `"frames":[{"line":1,`, 1)
	for name, change := range cases {
		b := valid()
		change(b)
		bodies[name] = encode(t, b)
	}
	for name, body := range bodies {
		r := newRig(t)
		rec := r.post(body)
		if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
			t.Errorf("%s: answer = %d %q, want an empty 400", name, rec.Code, rec.Body.String())
		}
		if s := r.log.String(); strings.Contains(s, canary) || strings.Contains(s, "browser error") {
			t.Errorf("%s: log = %q", name, s)
		}
	}
}

func TestOnlyJSONByPostWithinTheSize(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	body := encode(t, valid())
	for i, contentType := range []string{"text/plain", "application/x-www-form-urlencoded", "", canary} {
		rec := r.send("192.0.2."+strconv.Itoa(10+i), contentType, body)
		if rec.Code != http.StatusUnsupportedMediaType || rec.Body.Len() != 0 {
			t.Errorf("%q: answer = %d %q", contentType, rec.Code, rec.Body.String())
		}
	}
	rec := r.post(body + strings.Repeat(" ", 4096))
	if rec.Code != http.StatusRequestEntityTooLarge || rec.Body.Len() != 0 {
		t.Errorf("a large body: answer = %d %q", rec.Code, rec.Body.String())
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, Path, nil)
	got := httptest.NewRecorder()
	r.handler.ServeHTTP(got, req)
	if got.Code != http.StatusMethodNotAllowed || got.Body.Len() != 0 {
		t.Errorf("GET: answer = %d %q", got.Code, got.Body.String())
	}
	if s := r.log.String(); strings.Contains(s, canary) || strings.Contains(s, "browser error") {
		t.Errorf("log = %q", s)
	}
}

func TestTheLimits(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	body := encode(t, valid())
	from := func(addr string, n int) (taken int, last *httptest.ResponseRecorder) {
		for range n {
			last = r.send(addr, "application/json", body)
			if last.Code == http.StatusNoContent {
				taken++
			}
		}
		return taken, last
	}
	taken, last := from("192.0.2.1", 12)
	if taken != 10 || last.Code != http.StatusTooManyRequests || last.Body.Len() != 0 || last.Header().Get("Retry-After") == "" {
		t.Fatalf("one address: taken %d, last %d %q", taken, last.Code, last.Body.String())
	}
	for i := 2; i <= 6; i++ {
		if taken, _ := from("192.0.2."+strconv.Itoa(i), 10); taken != 10 {
			t.Fatalf("address %d: taken %d", i, taken)
		}
	}
	if taken, last := from("192.0.2.7", 1); taken != 0 || last.Code != http.StatusTooManyRequests {
		t.Errorf("after 60 in all: status %d, want 429", last.Code)
	}
	if !strings.Contains(r.log.String(), "rate limit hit") || strings.Contains(r.log.String(), "192.0.2.") {
		t.Errorf("log = %q", r.log.String())
	}
}

func TestNoWebBuildNoEndpoint(t *testing.T) {
	t.Parallel()
	noMain := t.TempDir()
	if err := os.WriteFile(filepath.Join(noMain, "index.html"), []byte("<!doctype html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"", t.TempDir(), filepath.Join(t.TempDir(), "gone"), noMain} {
		if _, ok := New(Config{Logger: slog.New(slog.DiscardHandler), WebDir: dir, Limiter: ratelimit.NewPolicy(1).BrowserError}); ok {
			t.Errorf("%q: the endpoint is there", dir)
		}
	}
}
