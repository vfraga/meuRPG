package campaignpackage

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/platform/httpserver"
	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpcerr"
)

// The plain routes answer a JSON body, so their writer records the code and the reason on the request line. A reason
// outside the closed list is not recorded.
func TestPlainRouteErrorSaysWhyOnTheRequestLine(t *testing.T) {
	t.Parallel()
	s := &Service{logger: slog.New(slog.DiscardHandler)}
	tests := []struct {
		name, reason string
		want         any
	}{
		{"listed", "WRONG_LENGTH", "WRONG_LENGTH"},
		{"not listed", "NOT_IN_THE_LIST", nil},
		{"none", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			logs := &bytes.Buffer{}
			srv := httpserver.New(httpserver.Config{Logger: logging.New(logs, slog.LevelInfo)})
			srv.Handle("/plain", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				s.writeError(w, r, &httpError{status: http.StatusBadRequest, code: connect.CodeFailedPrecondition, reason: rpcerr.Reason(tt.reason), message: "no"})
			}))
			srv.Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/plain", nil))

			var line map[string]any
			if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
				t.Fatalf("log line %q: %v", logs.String(), err)
			}
			if line["code"] != "failed_precondition" || line["reason"] != tt.want {
				t.Errorf("line = %v, want code failed_precondition and reason %v", line, tt.want)
			}
		})
	}
}
