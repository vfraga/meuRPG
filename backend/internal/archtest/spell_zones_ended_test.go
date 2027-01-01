package archtest

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A row of spell_zones with ended_at set is an area that is gone for everybody: it stays only for the master's undo of
// the end of its concentration. So every read and write of the live areas says `ended_at IS NULL` in its own SQL.
// SetEncounterState (queries.sql) renames the marks of a turn in the ended areas too, for that undo.

// endedZoneQueries are the queries of spell_zones that do not, each because of what it is for.
var endedZoneQueries = map[string]string{
	"InsertSpellZone":                "puts a new area, which is live",
	"DeleteSpellZone":                "takes one away by the id of a live area the caller has just read",
	"DeleteSpellZonesOfCast":         "the undo of the cast takes its area away, ended or not",
	"RestoreConcentrationZones":      "the undo of an end: it reads the ended ones",
	"DeleteUnansweredZoneMoveWindow": "a query of reaction_windows, not of spell_zones: the window a move of an area opened",
}

// wholeZoneFiles are the SQL files that take the ended areas with the live ones, each because of what it is for.
var wholeZoneFiles = map[string]string{
	"combat_removal.sql": "the copy of who leaves a fight takes its areas whole, ended ones too, for the undo to write back",
}

const liveZonesFilter = "ended_at IS NULL"

func TestEveryQueryOfTheLiveSpellZonesLeavesOutTheEndedOnes(t *testing.T) {
	src, err := os.ReadFile(backendRoot + "/internal/play/queries_zones.sql")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, query := range strings.Split(string(src), "-- name: ")[1:] {
		name, body, _ := strings.Cut(query, " ")
		seen[name] = true
		if endedZoneQueries[name] == "" && !strings.Contains(body, liveZonesFilter) {
			t.Errorf("%s of queries_zones.sql does not say %q: an ended area is read and changed by nobody (or name it in endedZoneQueries, with why)", name, liveZonesFilter)
		}
	}
	for name := range endedZoneQueries {
		if !seen[name] {
			t.Errorf("endedZoneQueries names %s, which queries_zones.sql no longer has", name)
		}
	}
}

// The SQL written by hand (mapseam.go) and the queries of the other files are held to the same.
func TestNoOtherSQLReadsSpellZonesWithTheEndedOnes(t *testing.T) {
	fsys := os.DirFS(backendRoot + "/internal")
	var readers []string
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !mayHoldSQL(path) {
			return err
		}
		src, err := fs.ReadFile(fsys, path)
		uses := len(zonesInSQL.FindAll(src, -1))
		if err != nil || uses == 0 || wholeZoneFiles[d.Name()] != "" {
			return err
		}
		readers = append(readers, d.Name())
		if says := strings.Count(string(src), liveZonesFilter); says < uses {
			t.Errorf("%s has %d uses of spell_zones in SQL and says %q %d times: each says it", path, uses, liveZonesFilter, says)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(readers, "mapseam.go") {
		t.Errorf("the SQL of mapseam.go on spell_zones was not found (found %v): the test proves nothing", readers)
	}
}

// mayHoldSQL says whether the file is one to look into: the SQL and the Go written by hand, save the file of the queries of
// spell_zones (the test above reads it) and the migrations.
func mayHoldSQL(path string) bool {
	if strings.Contains(path, "migrations") || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, ".sql.go") {
		return false
	}
	return strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".sql") && !strings.HasSuffix(path, "queries_zones.sql")
}

// zonesInSQL is a use of the table in SQL, in any case and across lines.
var zonesInSQL = regexp.MustCompile(`(?i)\b(from|join|update)\s+spell_zones\b`)
