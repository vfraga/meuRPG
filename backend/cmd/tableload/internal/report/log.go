// Package report joins the calls the load test made to the server's request
// lines and writes what it found as plain text.
package report

import (
	"bufio"
	"encoding/json"
	"io"
)

// maxLogLine is the longest server log line read.
const maxLogLine = 1 << 20

// Line is what an `http request` line of the server says of one request.
type Line struct {
	DurationMS, DBMS     float64
	DBQueries, TxRetries int
	HasDB                bool // the line had the database fields
	Code, Reason         string
}

// ReadLog returns the `http request` lines of a server log by request id.
// Other lines and lines that are not JSON are skipped, a missing field is its
// zero, and an unknown one is ignored.
func ReadLog(r io.Reader) (map[string]Line, error) {
	lines := map[string]Line{}
	s := bufio.NewScanner(r)
	s.Buffer(nil, maxLogLine)
	for s.Scan() {
		var raw struct {
			Message   string   `json:"message"`
			RequestID string   `json:"request_id"`
			Duration  float64  `json:"duration_ms"`
			DBMS      *float64 `json:"db_ms"`
			DBQueries int      `json:"db_queries"`
			TxRetries int      `json:"tx_retries"`
			Code      string   `json:"code"`
			Reason    string   `json:"reason"`
		}
		if json.Unmarshal(s.Bytes(), &raw) != nil || raw.Message != "http request" || raw.RequestID == "" {
			continue
		}
		line := Line{DurationMS: raw.Duration, DBQueries: raw.DBQueries, TxRetries: raw.TxRetries, Code: raw.Code, Reason: raw.Reason}
		if raw.DBMS != nil {
			line.DBMS, line.HasDB = *raw.DBMS, true
		}
		lines[raw.RequestID] = line
	}
	return lines, s.Err()
}
