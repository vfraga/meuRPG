package main

import (
	"bufio"
	"cmp"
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
	"github.com/PuraFome/meuRPG/backend/internal/maps"
	"github.com/PuraFome/meuRPG/backend/internal/platform/browsererror"
	"github.com/PuraFome/meuRPG/backend/internal/platform/config"
	"github.com/PuraFome/meuRPG/backend/internal/platform/httpserver"
	"github.com/PuraFome/meuRPG/backend/internal/platform/ratelimit"
	"github.com/PuraFome/meuRPG/backend/internal/platform/reqlimit"
	"github.com/PuraFome/meuRPG/backend/internal/platform/safego"
	"github.com/PuraFome/meuRPG/backend/internal/platform/slowclient"
)

// These tests run the server's whole chain over the in-memory network, inside
// testing/synctest: the real deadlines pass in no time.

const (
	// slowProcedure is a unary RPC whose handler works for longer than every body deadline.
	slowProcedure = "/meurpg.test.v1.TestService/Work"
	slowWork      = 2 * slowclient.BodyTimeout
	// reportDeadline is how long a report's body has to arrive (platform/browsererror).
	reportDeadline = 5 * time.Second
	// watchProcedure is a server stream whose handler is silent for longer than every body deadline.
	watchProcedure = "/meurpg.test.v1.TestService/Watch"
	// plainPath is a route that reads its body and sets no time of its own.
	plainPath = "/test/read"
	// patientPath is a route that gives its body patientDeadline.
	patientPath     = "/test/read-slowly"
	patientDeadline = 3 * slowclient.BodyTimeout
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
	// canceled gets the context error of the slow RPC or of the stream, once its work is over.
	canceled chan error
}

func newWholeChain(t *testing.T) *wholeChain {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	srv := httpserver.New(httpserver.Config{Logger: logger})
	must(t, mountWeb(t.Context(), logger, srv, config.Config{WebDir: tinyWebBuild(t)}, ratelimit.NewPolicy(1)))
	canceled := make(chan error, 1)
	mountSlowRPCs(srv, logger, canceled)
	mountReaders(srv)
	server := httptest.NewTestServer(t, srv.Handler())
	// HTTP/1.1 and HTTP/2 without TLS. The client speaks HTTP/1.1 unless told otherwise.
	srv.Configure(server.Config)
	return &wholeChain{t: t, server: server, canceled: canceled}
}

// mountSlowRPCs mounts a unary RPC and a server stream that both outlast the body deadlines.
func mountSlowRPCs(srv *httpserver.Server, logger *slog.Logger, canceled chan<- error) {
	srv.Handle(slowProcedure, connect.NewUnaryHandler(slowProcedure,
		func(ctx context.Context, _ *connect.Request[campaignsv1.GetCampaignRequest]) (*connect.Response[campaignsv1.GetCampaignRequest], error) {
			time.Sleep(slowWork)
			canceled <- ctx.Err()
			return connect.NewResponse(&campaignsv1.GetCampaignRequest{}), nil
		}, connectOptions(logger, nil)...))
	srv.Handle(watchProcedure, connect.NewServerStreamHandler(watchProcedure,
		func(ctx context.Context, req *connect.Request[campaignsv1.GetCampaignRequest], stream *connect.ServerStream[campaignsv1.GetCampaignRequest]) error {
			time.Sleep(slowWork)
			canceled <- ctx.Err()
			return stream.Send(req.Msg)
		}, connectOptions(logger, nil)...))
}

// mountReaders mounts plain routes that read the whole body, one with the time
// of the middleware and one with its own.
func mountReaders(srv *httpserver.Server) {
	read := func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			w.WriteHeader(http.StatusRequestTimeout)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
	readWithin := func(d time.Duration) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			slowclient.ReadBody(w, r, d)
			read(w, r)
		}
	}
	srv.Handle(plainPath, http.HandlerFunc(read))
	srv.Handle(patientPath, readWithin(patientDeadline))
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

// head is the start of an HTTP/1.1 request that says its body has length bytes, followed by sent.
func head(method, path, contentType, extraHeader string, length int, sent string) string {
	return fmt.Sprintf("%s %s HTTP/1.1\r\nHost: example.com\r\nContent-Type: %s\r\nConnect-Protocol-Version: 1\r\n%sContent-Length: %d\r\n\r\n%s",
		method, path, contentType, extraHeader, length, sent)
}

// request is a JSON POST that says its body has length bytes, followed by sent.
func request(path, extraHeader string, length int, sent string) string {
	return head(http.MethodPost, path, "application/json", extraHeader, length, sent)
}

// openString is the first n bytes of a JSON string that is still open: the body is read for as long as it goes.
func openString(n int) string { return `"` + strings.Repeat("a", n-1) }

// openMessage is the start of an enveloped message of 100 bytes (Connect streams, gRPC and gRPC-Web).
const openMessage = "\x00\x00\x00\x00\x64ab"

// refused is refused by the cross-origin protection, before its body is read.
const refused = "Sec-Fetch-Site: cross-site\r\n"

func TestABodyThatStopsArrivingEndsWithinItsDeadline(t *testing.T) {
	t.Parallel()
	const limit = slowclient.BodyTimeout
	post := func(path, contentType, sent string) string {
		return head(http.MethodPost, path, contentType, "", 200, sent)
	}
	for name, tc := range map[string]struct {
		req      string
		deadline time.Duration
		// status is the start of the answer, when the test says which it is.
		status string
	}{
		"browser error, half a body":    {request(browsererror.Path, "", 200, openString(100)), reportDeadline, ""},
		"browser error, past the limit": {request(browsererror.Path, "", 100<<10, openString(8<<10)), reportDeadline, ""},
		"unary RPC, half a body":        {request(slowProcedure, "", 200, openString(100)), limit, ""},
		"unary RPC, past the limit": {
			request(slowProcedure, "", 2*reqlimit.DefaultReadLimit, openString(reqlimit.DefaultReadLimit+8<<10)), limit, "",
		},
		"a stream's first message, proto": {post(watchProcedure, "application/connect+proto", openMessage), limit, ""},
		"a stream's first message, JSON":  {post(watchProcedure, "application/connect+json", openMessage), limit, ""},
		"a gRPC-Web call":                 {post(slowProcedure, "application/grpc-web+proto", openMessage), limit, ""},
		"another content type":            {post(plainPath, "text/plain", "ab"), limit, ""},
		"no content type":                 {post(plainPath, "", "ab"), limit, ""},
		"another method":                  {head(http.MethodPut, plainPath, "application/json", "", 200, "ab"), limit, ""},
		"OPTIONS *":                       {head(http.MethodOptions, "*", "text/plain", "", 200, "ab"), limit, ""},
		"an upload refused before its handler": {
			head(http.MethodPost, maps.UploadPath, "multipart/form-data; boundary=b", refused, 200, "--b\r\n"), limit, "HTTP/1.1 403 ",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				conn := newWholeChain(t).dial()
				start := time.Now()
				_, err := io.WriteString(conn, tc.req)
				must(t, err)

				answer, err := io.ReadAll(conn)
				if elapsed := time.Since(start); err != nil || elapsed > tc.deadline+2*time.Second {
					t.Errorf("after %v: read error = %v, want the server to close within %v", elapsed, err, tc.deadline)
				}
				want := cmp.Or(tc.status, "HTTP/1.1 ")
				if (len(answer) > 0 || tc.status != "") && !strings.HasPrefix(string(answer), want) {
					t.Errorf("answer = %q, want it to start with %q", answer, want)
				}
			})
		})
	}
}

// h2cClient is the chain's client speaking HTTP/2 without TLS, which gRPC needs.
func (c *wholeChain) h2cClient() *http.Client {
	c.t.Helper()
	client := c.server.Client()
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		c.t.Fatal("the test client has no http.Transport")
	}
	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)
	transport.Protocols = &protocols
	return client
}

func TestAGRPCBodyThatStopsArrivingEndsWithinItsDeadline(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		client := newWholeChain(t).h2cClient()
		body, send := io.Pipe()
		t.Cleanup(func() { _ = send.Close() })
		safego.Go(nil, "grpc body", func() { _, _ = io.WriteString(send, openMessage) })
		ctx, cancel := context.WithTimeout(t.Context(), patience)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://example.com"+slowProcedure, body)
		must(t, err)
		req.Header.Set("Content-Type", "application/grpc+proto")
		req.Header.Set("Te", "trailers")

		start := time.Now()
		res, err := client.Do(req)
		must(t, err)
		_, err = io.Copy(io.Discard, res.Body)
		must(t, err)
		must(t, res.Body.Close())
		if elapsed := time.Since(start); elapsed > slowclient.BodyTimeout+2*time.Second {
			t.Errorf("answered after %v, want within %v", elapsed, slowclient.BodyTimeout)
		}
		status := cmp.Or(res.Trailer.Get("Grpc-Status"), res.Header.Get("Grpc-Status"))
		if res.ProtoMajor != 2 || status == "" || status == "0" {
			t.Errorf("HTTP/%d, grpc-status = %q, want HTTP/2 and an error", res.ProtoMajor, status)
		}
	})
}

// A stream's request has been read to its end when the handler starts, so the
// body deadline does not bound the stream.
func TestAServerStreamOutlivesTheBodyDeadline(t *testing.T) {
	t.Parallel()
	for name, clientOf := range map[string]func(*wholeChain) *http.Client{
		"HTTP/1.1": func(c *wholeChain) *http.Client { return c.server.Client() },
		"h2c":      (*wholeChain).h2cClient,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				chain := newWholeChain(t)
				client := connect.NewClient[campaignsv1.GetCampaignRequest, campaignsv1.GetCampaignRequest](clientOf(chain), "http://example.com"+watchProcedure)
				stream, err := client.CallServerStream(t.Context(), connect.NewRequest(&campaignsv1.GetCampaignRequest{CampaignId: "c1"}))
				must(t, err)
				if !stream.Receive() || stream.Msg().GetCampaignId() != "c1" {
					t.Fatalf("no message after %v: %v", slowWork, stream.Err())
				}
				if stream.Receive() {
					t.Error("a second message, want the end of the stream")
				}
				must(t, stream.Err())
				must(t, stream.Close())
				if err := <-chain.canceled; err != nil {
					t.Errorf("stream context error = %v, want nil", err)
				}
			})
		})
	}
}

func TestARoutesOwnBodyDeadlineWins(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		conn := newWholeChain(t).dial()
		_, err := io.WriteString(conn, head(http.MethodPost, patientPath, "text/plain", "", 4, "ab"))
		must(t, err)
		time.Sleep(patientDeadline - slowclient.BodyTimeout/2)
		if got := exchange(t, conn, bufio.NewReader(conn), "cd"); got != http.StatusNoContent {
			t.Errorf("status = %d, want 204", got)
		}
	})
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
