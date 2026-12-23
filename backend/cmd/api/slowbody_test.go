package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"connectrpc.com/connect"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/browsererror"
	"github.com/PuraFome/meuRPG/backend/internal/platform/config"
	"github.com/PuraFome/meuRPG/backend/internal/platform/httpserver"
	"github.com/PuraFome/meuRPG/backend/internal/platform/ratelimit"
	"github.com/PuraFome/meuRPG/backend/internal/platform/reqlimit"
	"github.com/PuraFome/meuRPG/backend/internal/platform/slowclient"
)

// These tests run the server's whole chain over the in-memory network, inside
// testing/synctest: the real deadlines pass in no time.

const (
	// slowProcedure is a unary RPC whose handler works for longer than every body deadline.
	slowProcedure = "/meurpg.test.v1.TestService/Work"
	slowWork      = 2 * slowclient.UnaryBodyTimeout
	// reportDeadline is how long a report's body has to arrive (platform/browsererror).
	reportDeadline = 5 * time.Second
	// patience is how long the client waits, so that a test reports instead of blocking.
	patience = 10 * time.Minute
)

// tinyWebBuild is a web build with what the server needs to serve it and take its errors.
func tinyWebBuild(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"index.html":       `<script src="main-ABCD1234.js" type="module"></script>`,
		"main-ABCD1234.js": "",
	} {
		must(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
	return dir
}

type wholeChain struct {
	t      *testing.T
	server *httptest.Server
	// canceled gets the context error of the slow RPC, once its work is over.
	canceled chan error
}

func newWholeChain(t *testing.T) *wholeChain {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	srv := httpserver.New(httpserver.Config{Logger: logger})
	must(t, mountWeb(t.Context(), logger, srv, config.Config{WebDir: tinyWebBuild(t)}, ratelimit.NewPolicy(1)))
	canceled := make(chan error, 1)
	srv.Handle(slowProcedure, connect.NewUnaryHandler(slowProcedure,
		func(ctx context.Context, _ *connect.Request[campaignsv1.GetCampaignRequest]) (*connect.Response[campaignsv1.GetCampaignRequest], error) {
			time.Sleep(slowWork)
			canceled <- ctx.Err()
			return connect.NewResponse(&campaignsv1.GetCampaignRequest{}), nil
		}, connectOptions(logger, nil)...))
	return &wholeChain{t: t, server: httptest.NewTestServer(t, srv.Handler()), canceled: canceled}
}

// dial opens a raw connection to the server.
func (c *wholeChain) dial() net.Conn {
	c.t.Helper()
	transport, ok := c.server.Client().Transport.(*http.Transport)
	if !ok {
		c.t.Fatal("the test client has no http.Transport")
	}
	conn, err := transport.DialContext(c.t.Context(), "tcp", "example.com:80")
	must(c.t, err)
	c.t.Cleanup(func() { _ = conn.Close() })
	must(c.t, conn.SetDeadline(time.Now().Add(patience)))
	return conn
}

// request is a POST that says its body has length bytes, followed by sent.
func request(path, extraHeader string, length int, sent string) string {
	return fmt.Sprintf("POST %s HTTP/1.1\r\nHost: example.com\r\nContent-Type: application/json\r\nConnect-Protocol-Version: 1\r\n%sContent-Length: %d\r\n\r\n%s",
		path, extraHeader, length, sent)
}

func TestABodyThatStopsArrivingEndsWithinItsDeadline(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		path         string
		length, sent int
		deadline     time.Duration
	}{
		"browser error, half a body":    {browsererror.Path, 200, 100, reportDeadline},
		"browser error, past the limit": {browsererror.Path, 100 << 10, 8 << 10, reportDeadline},
		"unary RPC, half a body":        {slowProcedure, 200, 100, slowclient.UnaryBodyTimeout},
		"unary RPC, past the limit":     {slowProcedure, 2 * reqlimit.DefaultReadLimit, reqlimit.DefaultReadLimit + 8<<10, slowclient.UnaryBodyTimeout},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				conn := newWholeChain(t).dial()
				start := time.Now()
				// A JSON string that is still open: the body is read for as long as it goes.
				sent := `"` + strings.Repeat("a", tc.sent-1)
				_, err := io.WriteString(conn, request(tc.path, "", tc.length, sent))
				must(t, err)

				answer, err := io.ReadAll(conn)
				if elapsed := time.Since(start); err != nil || elapsed > tc.deadline+2*time.Second {
					t.Errorf("after %v: read error = %v, want the server to close within %v", elapsed, err, tc.deadline)
				}
				if len(answer) > 0 && !strings.HasPrefix(string(answer), "HTTP/1.1 ") {
					t.Errorf("answer = %q", answer)
				}
			})
		})
	}
}

// exchange writes req on conn and reads one whole response.
func exchange(t *testing.T, conn net.Conn, r *bufio.Reader, req string) int {
	t.Helper()
	_, err := io.WriteString(conn, req)
	must(t, err)
	res, err := http.ReadResponse(r, nil)
	must(t, err)
	_, err = io.Copy(io.Discard, res.Body)
	must(t, err)
	must(t, res.Body.Close())
	return res.StatusCode
}

func TestAKeptConnectionCarriesNoBodyDeadlineIntoItsNextRequest(t *testing.T) {
	t.Parallel()
	const (
		report = `{"class":"Error","route":"/","build":"main-ABCD1234.js","browser":"chrome","browser_major":150,"frames":[]}`
		call   = `{}`
		// refused is refused by the cross-origin protection, before its body is read.
		refused = "Sec-Fetch-Site: cross-site\r\n"
	)
	for name, tc := range map[string]struct {
		first  string
		status int
	}{
		"after a report":         {request(browsererror.Path, "", len(report), report), http.StatusNoContent},
		"after a refused report": {request(browsererror.Path, refused, len(report), report), http.StatusForbidden},
		"after a refused call":   {request(slowProcedure, refused, len(call), call), http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				chain := newWholeChain(t)
				conn := chain.dial()
				r := bufio.NewReader(conn)
				if got := exchange(t, conn, r, tc.first); got != tc.status {
					t.Fatalf("first request: status = %d, want %d", got, tc.status)
				}
				if got := exchange(t, conn, r, request(slowProcedure, "", len(call), call)); got != http.StatusOK {
					t.Errorf("second request: status = %d, want 200", got)
				}
				if err := <-chain.canceled; err != nil {
					t.Errorf("second request: context error = %v, want nil", err)
				}
			})
		})
	}
}
