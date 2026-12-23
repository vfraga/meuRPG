package httpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	progressionv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/progression/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/httpserver"
	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/ratelimit"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpclog"
)

// requestLine serves one POST through srv and returns its `http request` line.
func requestLine(t *testing.T, srv *httpserver.Server, logs *bytes.Buffer, path string) map[string]any {
	t.Helper()
	logs.Reset()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	srv.Handler().ServeHTTP(httptest.NewRecorder(), req)
	for raw := range bytes.SplitSeq(bytes.TrimSpace(logs.Bytes()), []byte("\n")) {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("bad line %q: %v", raw, err)
		}
		if m["message"] == "http request" {
			return m
		}
	}
	t.Fatalf("no http request line: %s", logs.String())
	return nil
}

// At the production level the line of a refused call says why, without the DEBUG `rpc` line.
func TestRefusedCallSaysWhyOnTheRequestLine(t *testing.T) {
	t.Parallel()
	logs := &bytes.Buffer{}
	logger := logging.New(logs, slog.LevelInfo)
	srv := httpserver.New(httpserver.Config{Logger: logger})
	const procedure = "/test.Svc/Unary"
	failure := connect.NewError(connect.CodeFailedPrecondition, errors.New("there is no award to undo"))
	detail, err := connect.NewErrorDetail(&progressionv1.XPBlocked{Reason: progressionv1.XPBlockedReason_XP_BLOCKED_REASON_NOTHING_TO_UNDO})
	if err != nil {
		t.Fatal(err)
	}
	failure.AddDetail(detail)
	srv.Handle(procedure, connect.NewUnaryHandler(procedure,
		func(context.Context, *connect.Request[campaignsv1.GetCampaignRequest]) (*connect.Response[campaignsv1.GetCampaignRequest], error) {
			return nil, failure
		}, connect.WithInterceptors(rpclog.Interceptor(logger))))

	line := requestLine(t, srv, logs, procedure)
	if line["severity"] != "INFO" || line["code"] != "failed_precondition" || line["reason"] != "XP_BLOCKED_REASON_NOTHING_TO_UNDO" {
		t.Errorf("line = %v, want code and reason at INFO", line)
	}
	if strings.Contains(logs.String(), "award to undo") {
		t.Errorf("the message of the error reached a line at INFO: %s", logs.String())
	}
}

func TestAcceptedCallHasNoCodeOnTheRequestLine(t *testing.T) {
	t.Parallel()
	logs := &bytes.Buffer{}
	logger := logging.New(logs, slog.LevelInfo)
	srv := httpserver.New(httpserver.Config{Logger: logger})
	const procedure = "/test.Svc/Fine"
	srv.Handle(procedure, connect.NewUnaryHandler(procedure,
		func(context.Context, *connect.Request[campaignsv1.GetCampaignRequest]) (*connect.Response[campaignsv1.GetCampaignRequest], error) {
			return connect.NewResponse(&campaignsv1.GetCampaignRequest{}), nil
		}, connect.WithInterceptors(rpclog.Interceptor(logger))))

	line := requestLine(t, srv, logs, procedure)
	for _, key := range []string{"code", "reason", "tx_retries"} {
		if v, has := line[key]; has {
			t.Errorf("an accepted call has %s = %v", key, v)
		}
	}
}

func TestRateLimitedRequestSaysWhyOnTheRequestLine(t *testing.T) {
	t.Parallel()
	logs := &bytes.Buffer{}
	limiter := ratelimit.New(ratelimit.Config{
		PerClient:  ratelimit.Rate{Burst: 1, Every: time.Hour},
		Global:     ratelimit.Rate{Burst: 100, Every: time.Millisecond},
		MaxClients: 10,
	})
	srv := httpserver.New(httpserver.Config{Logger: logging.New(logs, slog.LevelInfo), Limit: ratelimit.Middleware(limiter, 0, ratelimit.NewNotifier(slog.New(slog.DiscardHandler), "api"))})

	requestLine(t, srv, logs, "/meurpg.test.v1.Svc/Call")
	line := requestLine(t, srv, logs, "/meurpg.test.v1.Svc/Call")
	if line["status"] != float64(http.StatusTooManyRequests) || line["code"] != "resource_exhausted" || line["reason"] != "RATE_LIMITED" {
		t.Errorf("line = %v, want 429 with resource_exhausted and RATE_LIMITED", line)
	}
}
