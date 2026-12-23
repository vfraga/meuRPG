package report_test

import (
	"strings"
	"testing"
	"time"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/report"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/wire"
)

// Nearest rank: the value at position ceil(p/100 * n), counting from 1.
func TestPercentileIsNearestRank(t *testing.T) {
	v := []float64{15, 20, 35, 40, 50}
	for p, want := range map[int]float64{1: 15, 30: 20, 40: 20, 50: 35, 95: 50, 100: 50} {
		if got := report.Percentile(v, p); got != want {
			t.Errorf("p%d = %v, want %v", p, got, want)
		}
	}
	if got := report.Percentile[float64](nil, 50); got != 0 {
		t.Errorf("p50 of nothing = %v", got)
	}
}

const log = `not json
{"message":"rpc","request_id":"a"}
{"message":"http request","request_id":"a","duration_ms":10,"db_ms":4,"db_queries":3,"tx_retries":1,"new_field":true}
{"message":"http request","request_id":"b","duration_ms":30,"status":429,"code":"resource_exhausted","reason":"RATE_LIMITED"}
{"message":"http request","duration_ms":1}
`

func TestReadLogToleratesMissingAndUnknownFields(t *testing.T) {
	lines, err := report.ReadLog(strings.NewReader(log))
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines["a"].DBQueries != 3 || lines["a"].TxRetries != 1 || lines["b"].HasDB || lines["b"].Reason != "RATE_LIMITED" {
		t.Errorf("lines = %+v", lines)
	}
}

func TestSummaryJoinsByRequestID(t *testing.T) {
	lines, err := report.ReadLog(strings.NewReader(log))
	if err != nil {
		t.Fatal(err)
	}
	calls := []wire.Call{
		{Procedure: "S/M", Duration: 12 * time.Millisecond, Outcome: "ok", RequestID: "a"},
		{Procedure: "S/M", Duration: 40 * time.Millisecond, Outcome: "http 429", RequestID: "b"},
		{Procedure: "S/M", Duration: 5 * time.Millisecond, Outcome: "ok", RequestID: "gone"},
		{Procedure: "A/B", Duration: time.Millisecond, Outcome: "transport error"},
	}
	s := report.Summarize(calls, lines)
	if len(s.Rows) != 2 || s.Rows[0].Procedure != "A/B" {
		t.Fatalf("rows = %+v", s.Rows)
	}
	r := s.Rows[1]
	if r.Calls != 3 || r.Refused != 1 || r.ServerP50 != 10 || r.ServerP95 != 30 || r.ClientP50 != 12 || r.ClientP95 != 40 {
		t.Errorf("row = %+v", r)
	}
	// Only line "a" says anything of the database.
	if r.DBShare != 0.4 || r.QueriesPerCall != 3 || r.TxRetries != 1 {
		t.Errorf("database of the row = %+v", r)
	}
}

func TestSummaryCountsRefusalsAndMissingLines(t *testing.T) {
	lines, err := report.ReadLog(strings.NewReader(log))
	if err != nil {
		t.Fatal(err)
	}
	s := report.Summarize([]wire.Call{
		{Procedure: "S/M", Outcome: "http 429", RequestID: "b"},
		{Procedure: "S/M", Outcome: "ok", RequestID: "gone"},
		{Procedure: "A/B", Outcome: "transport error"},
	}, lines)
	if s.NoLine["S/M"] != 1 || s.NoLine["A/B"] != 1 {
		t.Errorf("no line = %v", s.NoLine)
	}
	if s.Refusals[report.Refusal{Procedure: "S/M", Code: "resource_exhausted", Reason: "RATE_LIMITED"}] != 1 {
		t.Errorf("refusals = %v", s.Refusals)
	}
}

func TestMemory(t *testing.T) {
	const mib = 1 << 20
	m := report.SummarizeMemory([]report.Sample{
		{At: time.Second, RSS: 300 * mib},
		{At: 2 * time.Second, RSS: 1100 * mib},
		{At: 3 * time.Second, RSS: 500 * mib},
	})
	if m.Samples != 3 || m.Peak != 1100*mib || m.Median != 500*mib || m.OverAt != 2*time.Second || !m.Over {
		t.Errorf("memory = %+v", m)
	}
	if report.SummarizeMemory(nil).Over {
		t.Error("no samples passed the limit")
	}
}

func TestText(t *testing.T) {
	lines, err := report.ReadLog(strings.NewReader(log))
	if err != nil {
		t.Fatal(err)
	}
	calls := []wire.Call{
		{Procedure: "S/M", Duration: 12 * time.Millisecond, Outcome: "ok", RequestID: "a"},
		{Procedure: "S/M", Duration: 40 * time.Millisecond, Outcome: "http 429", RequestID: "b"},
		{Procedure: "A/B", Duration: time.Millisecond, Outcome: "transport error"},
	}
	text := report.Text(report.Input{
		Seed:    3,
		Took:    2 * time.Second,
		Summary: report.Summarize(calls, lines),
		Memory:  report.SummarizeMemory([]report.Sample{{At: time.Second, RSS: 1100 << 20}}),
		Wire:    wire.Stats{Slots: 50, PeakSlots: 4, Waited: 2, TotalWait: 3 * time.Millisecond, MaxWait: 2 * time.Millisecond, PeakStreams: 6},
	})
	for _, want := range []string{
		"seed 3", "nearest rank", "S/M", "40%", "resource_exhausted", "RATE_LIMITED",
		"peak 1100 MiB", "passed 1 GiB", "Streams open, peak: 6", "Slots (50): peak 4 (0 streams, 4 calls), waits 2 (0 given up)",
		"Calls with no log line: 1", "A/B 1",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q:\n%s", want, text)
		}
	}
}

// The client's columns leave out the wait for a slot, and the report says so under its title.
func TestTextSaysWhatAClientTimeHolds(t *testing.T) {
	text := report.Text(report.Input{})
	want := "A client time starts when the call has its slot: the wait for a slot is in no column, it is on the Slots line."
	if second := strings.Split(text, "\n")[1]; !strings.HasSuffix(second, want) {
		t.Errorf("the second line lacks %q: %q", want, second)
	}
}

// A line that says zero is a number; only a missing line prints "-".
func TestAZeroIsNotAMissingLine(t *testing.T) {
	calls := []wire.Call{{Procedure: "S/M", RequestID: "a", Outcome: "ok"}, {Procedure: "S/N", RequestID: "b", Outcome: "ok"}}
	lines := map[string]report.Line{"a": {HasDB: true}}
	text := report.Text(report.Input{Summary: report.Summarize(calls, lines)})
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) == 10 && f[0] == "S/M" && (f[3] != "0.0" || f[7] != "0%" || f[8] != "0.0"):
			t.Errorf("zeros: %q", line)
		case len(f) == 10 && f[0] == "S/N" && (f[3] != "-" || f[7] != "-" || f[8] != "-"):
			t.Errorf("no line: %q", line)
		}
	}
}
