// Package browsererror takes the errors the web app reports about itself and writes them to the log, as
// values of closed lists, bounded numbers and file names of the served build (docs/architecture/logs.md#browser-errors).
// It reads no session and no cookie.
package browsererror

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"time"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/platform/ratelimit"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpcerr"
	"github.com/PuraFome/meuRPG/backend/internal/platform/slowclient"
)

// Path is where the web app sends its errors.
const Path = "/browser-errors"

const (
	maxBodyBytes = 4 << 10
	// A report is a few hundred bytes; no reason to wait on a trickle.
	readTimeout = 5 * time.Second
)

// Config is what the endpoint needs.
type Config struct {
	Logger *slog.Logger
	// WebDir is the directory of the web build the server serves.
	WebDir string
	// Limiter is the endpoint's own limit, after the per-address one of the API.
	Limiter          *ratelimit.Limiter
	Notifier         *ratelimit.Notifier
	TrustedProxyHops int
}

type handler struct {
	Config
	lists closedLists
	build webBuild
}

// New returns the endpoint; ok is false when WebDir has no web build.
func New(cfg Config) (h http.Handler, ok bool) {
	build, ok := readBuild(cfg.WebDir)
	if !ok {
		return nil, false
	}
	return &handler{Config: cfg, lists: loadLists(), build: build}, true
}

// ServeHTTP answers 204 to a report that was taken, and a status with no body to anything else.
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Armed before any refusal, so a body this route does not read does not hold the connection.
	slowclient.ReadBody(w, r, readTimeout)
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if ok, wait := h.Limiter.Allow(ratelimit.ClientKey(r, h.TrustedProxyHops)); !ok {
		h.Notifier.Hit(r.Context())
		rpcerr.RecordBody(r.Context(), connect.CodeResourceExhausted, rpcerr.ReasonRateLimited)
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(wait)))
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	rep, status := h.read(w, r)
	if status == http.StatusNoContent {
		h.log(r.Context(), rep)
	}
	w.WriteHeader(status)
}

// read returns the report of the request, and the status it answers with.
func (h *handler) read(w http.ResponseWriter, r *http.Request) (report, int) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return report{}, http.StatusUnsupportedMediaType
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			return report{}, http.StatusRequestEntityTooLarge
		}
		return report{}, http.StatusBadRequest
	}
	rep, err := readReport(body, h.lists, h.build)
	if err != nil {
		return report{}, http.StatusBadRequest
	}
	return rep, http.StatusNoContent
}

func (h *handler) log(ctx context.Context, r report) {
	attrs := []slog.Attr{slog.String("class", r.class)}
	if r.ngCode != nil {
		attrs = append(attrs, slog.Int("ng_code", *r.ngCode))
	}
	attrs = append(attrs, slog.String("route", r.route), slog.String("build", r.build),
		slog.String("browser", r.browser), slog.Int("browser_major", r.major))
	if len(r.frames) > 0 {
		attrs = append(attrs, slog.Any("frames", r.frames))
	}
	h.Logger.LogAttrs(ctx, slog.LevelWarn, "browser error", attrs...)
}
