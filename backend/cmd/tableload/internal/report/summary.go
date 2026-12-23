package report

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/wire"
)

// Percentile is the nearest-rank percentile of values sorted from small to
// large: the value at position ceil(p/100 * n), counting from 1; 0 of none.
func Percentile[T cmp.Ordered](sorted []T, p int) T {
	var zero T
	if len(sorted) == 0 {
		return zero
	}
	rank := (p*len(sorted) + 99) / 100
	return sorted[min(max(rank, 1), len(sorted))-1]
}

// Row is one procedure of the report. The durations are in milliseconds.
type Row struct {
	Procedure            string
	Calls, Refused       int
	ServerP50, ServerP95 float64
	ClientP50, ClientP95 float64
	Joined, HasDB        bool    // some call had a line; some line had database fields
	DBShare              float64 // sum of db_ms over sum of duration_ms
	QueriesPerCall       float64
	TxRetries            int
}

// Refusal is one way a procedure was refused.
type Refusal struct{ Procedure, Code, Reason string }

// Summary is the calls of a run, joined to the server's lines.
type Summary struct {
	Rows     []Row // by procedure
	Refusals map[Refusal]int
	NoLine   map[string]int // calls with no log line, by procedure
}

// tally gathers one procedure's numbers.
type tally struct {
	row                     Row
	server, client          []float64
	dbMS, dbDurationMS      float64
	dbQueries, dbLinesCount int
}

func (t *tally) add(c wire.Call, line Line, joined bool) {
	t.row.Calls++
	t.client = append(t.client, float64(c.Duration)/float64(time.Millisecond))
	if !joined {
		return
	}
	t.server = append(t.server, line.DurationMS)
	t.row.TxRetries += line.TxRetries
	if line.HasDB {
		t.dbMS += line.DBMS
		t.dbDurationMS += line.DurationMS
		t.dbQueries += line.DBQueries
		t.dbLinesCount++
	}
}

func (t *tally) finish() Row {
	slices.Sort(t.server)
	slices.Sort(t.client)
	r := t.row
	r.Joined, r.HasDB = len(t.server) > 0, t.dbLinesCount > 0
	r.ServerP50, r.ServerP95 = Percentile(t.server, 50), Percentile(t.server, 95)
	r.ClientP50, r.ClientP95 = Percentile(t.client, 50), Percentile(t.client, 95)
	if t.dbDurationMS > 0 {
		r.DBShare = t.dbMS / t.dbDurationMS
	}
	if t.dbLinesCount > 0 {
		r.QueriesPerCall = float64(t.dbQueries) / float64(t.dbLinesCount)
	}
	return r
}

// Summarize joins each call to its line by request id.
func Summarize(calls []wire.Call, lines map[string]Line) Summary {
	s := Summary{Refusals: map[Refusal]int{}, NoLine: map[string]int{}}
	tallies := map[string]*tally{}
	for _, c := range calls {
		t := tallies[c.Procedure]
		if t == nil {
			t = &tally{row: Row{Procedure: c.Procedure}}
			tallies[c.Procedure] = t
		}
		line, joined := lines[c.RequestID]
		t.add(c, line, joined)
		if !joined {
			s.NoLine[c.Procedure]++
		}
		if refusal, refused := refusalOf(c, line); refused {
			t.row.Refused++
			s.Refusals[refusal]++
		}
	}
	for _, name := range slices.Sorted(maps.Keys(tallies)) {
		s.Rows = append(s.Rows, tallies[name].finish())
	}
	return s
}

// refusalOf says whether a call was refused or failed, by the server's line
// when it says so and by what the client saw otherwise.
func refusalOf(c wire.Call, line Line) (Refusal, bool) {
	switch {
	case line.Code != "":
		return Refusal{Procedure: c.Procedure, Code: line.Code, Reason: line.Reason}, true
	case c.Outcome != "ok":
		return Refusal{Procedure: c.Procedure, Code: c.Outcome}, true
	}
	return Refusal{}, false
}
