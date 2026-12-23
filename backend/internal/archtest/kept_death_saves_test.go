package archtest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// hitPointWriters are the queries that write character_vitals.hit_points_current, each with
// whether it may leave the death save counts alone. A kept count holds only while the character
// is at 0 hit points, so every query that changes the hit points of a stored row sets both.
var hitPointWriters = map[string]bool{
	"CarryHitPoints":      false,
	"SetVitalsExhaustion": false,
	"SetVitalsMaxBonus":   false,
	// It writes the hit points only when it creates the row, whose counts are 0 by default.
	"TouchVitals":  true,
	"UpsertVitals": false,
}

var (
	sqlComment  = regexp.MustCompile(`(?m)--.*$`)
	writesVital = regexp.MustCompile(`(?i)\b(INSERT\s+INTO|UPDATE|UPSERT\s+INTO)\s+character_vitals\b`)
)

// TestHitPointWritesEndKeptDeathSaves: a query that writes character_vitals.hit_points_current
// is named in hitPointWriters, and sets death_successes and death_failures.
func TestHitPointWritesEndKeptDeathSaves(t *testing.T) {
	t.Parallel()
	found := hitPointWritingQueries(t)
	for name, body := range found {
		insertOnly, listed := hitPointWriters[name]
		if !listed {
			t.Errorf("%s writes hit_points_current and is not in hitPointWriters", name)
			continue
		}
		for _, column := range []string{"death_successes", "death_failures"} {
			if !insertOnly && !regexp.MustCompile(`\b`+column+`\s*=`).MatchString(body) {
				t.Errorf("%s writes hit_points_current and does not set %s", name, column)
			}
		}
	}
	for name := range hitPointWriters {
		if _, ok := found[name]; !ok {
			t.Errorf("hitPointWriters names %s, which writes no hit points", name)
		}
	}
}

// hitPointWritingQueries are the queries of the modules that write the current hit points of
// character_vitals, by name, with their text less the comments.
func hitPointWritingQueries(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(backendRoot, "internal", "*", "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("find the query files: %d files, error = %v", len(files), err)
	}
	found := map[string]string{}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		// The first piece is what comes before the first query.
		for _, query := range strings.Split("\n"+string(text), "\n-- name: ")[1:] {
			name, rest, _ := strings.Cut(query, " ")
			body := sqlComment.ReplaceAllString(rest, "")
			// What a WHERE clause reads is not written.
			written, _, _ := strings.Cut(body, "\nWHERE ")
			if writesVital.MatchString(written) && strings.Contains(written, "hit_points_current") {
				found[name] = body
			}
		}
	}
	return found
}
