package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/identity"
	"github.com/PuraFome/meuRPG/backend/internal/platform/config"
	"github.com/PuraFome/meuRPG/backend/internal/platform/httpserver"
	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/ratelimit"
)

// The route as the process wires it: the per-address limit and cross-origin protection.
func TestBrowserErrorsRoute(t *testing.T) {
	t.Parallel()
	log := &bytes.Buffer{}
	logger := logging.New(log, slog.LevelDebug)
	policy := ratelimit.NewPolicy(1)
	srv := httpserver.New(httpserver.Config{
		Logger: logger,
		Limit:  ratelimit.Middleware(policy.IP, 0, ratelimit.NewNotifier(logger, "api requests by ip")),
	})
	if err := mountWeb(t.Context(), logger, srv, config.Config{WebDir: tinyWebBuild(t)}, policy); err != nil {
		t.Fatal(err)
	}
	const body = `{"class":"Error","route":"/","build":"main-ABCD1234.js","browser":"chrome","browser_major":150,"frames":[]}`
	send := func(addr, site string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/browser-errors", strings.NewReader(body))
		req.RemoteAddr = addr + ":5000"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Sec-Fetch-Site", site)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		return rec.Code
	}

	if got := send("192.0.2.1", "cross-site"); got != http.StatusForbidden {
		t.Errorf("another origin: status = %d, want 403", got)
	}
	if strings.Contains(log.String(), "browser error\"") {
		t.Error("a cross-origin report was logged")
	}
	if got := send("192.0.2.1", "same-origin"); got != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", got)
	}
	for range 9 {
		send("192.0.2.1", "same-origin")
	}
	if got := send("192.0.2.1", "same-origin"); got != http.StatusTooManyRequests {
		t.Errorf("an eleventh report: status = %d, want 429", got)
	}
	if got := send("192.0.2.2", "same-origin"); got != http.StatusNoContent {
		t.Errorf("another address: status = %d, want 204", got)
	}
}

// The report of somebody who is signed in names no account: neither of its two lines, with the cookie that
// gives their other calls a user_id.
func TestTheReportOfSomebodySignedInNamesNoAccount(t *testing.T) {
	s := newSignedIn(t, "browsererror")
	must(t, mountWeb(t.Context(), s.logger, s.srv, config.Config{WebDir: tinyWebBuild(t)}, ratelimit.NewPolicy(1)))

	s.logs.Reset()
	s.getCampaign(t)
	if call := logLine(t, s.logs, "http request"); call["user_id"] != s.userID {
		t.Fatalf("the call's line has user_id %v, want %s", call["user_id"], s.userID)
	}

	s.logs.Reset()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/browser-errors", strings.NewReader(
		`{"class":"Error","route":"/","build":"main-ABCD1234.js","browser":"chrome","browser_major":150,"frames":[]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", identity.SessionCookieName+"="+s.token)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	rec := httptest.NewRecorder()
	s.srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	for _, message := range []string{"browser error", "http request"} {
		line := logLine(t, s.logs, message)
		for _, key := range []string{"user_id", "campaign_id"} {
			if v, has := line[key]; has {
				t.Errorf("the %q line has %s %v", message, key, v)
			}
		}
	}
	if strings.Contains(s.logs.String(), s.token) {
		t.Errorf("a line has the token: %s", s.logs.String())
	}
}

// logLine is the first line of logs with that message.
func logLine(t *testing.T, logs *bytes.Buffer, message string) map[string]any {
	t.Helper()
	for text := range strings.SplitSeq(logs.String(), "\n") {
		var line map[string]any
		if json.Unmarshal([]byte(text), &line) == nil && line["message"] == message {
			return line
		}
	}
	t.Fatalf("no %q line in %q", message, logs.String())
	return nil
}
