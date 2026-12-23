package undotest

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	sqlComment = regexp.MustCompile(`--.*`)
	sqlWrite   = regexp.MustCompile(`(?i)\b(?:INSERT\s+INTO|DELETE\s+FROM)\s+([a-z_][a-z0-9_]*)|\bUPDATE\s+([a-z_][a-z0-9_]*)(?:\s+(?:AS\s+)?[a-z_][a-z0-9_]*)?\s+SET\b`)
	sqlCreate  = regexp.MustCompile(`(?i)\bCREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-z_][a-z0-9_]*)`)
)

// writtenTables are the tables the statements of a SQL text write.
func writtenTables(sql string) []string {
	found := map[string]bool{}
	for _, m := range sqlWrite.FindAllStringSubmatch(sqlComment.ReplaceAllString(sql, ""), -1) {
		found[strings.ToLower(m[1]+m[2])] = true
	}
	return slices.Sorted(maps.Keys(found))
}

// sqlText is the content of the files that match pattern, at least one.
func sqlText(t *testing.T, pattern string) string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		t.Fatalf("Glob(%s) = %v, %v: no file", pattern, files, err)
	}
	var b strings.Builder
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		b.Write(raw)
		b.WriteString("\n")
	}
	return b.String()
}

func TestEveryWrittenTableIsOnOneList(t *testing.T) {
	t.Parallel()
	play := sqlText(t, "../../play/*.sql")
	characters := sqlText(t, "../../characters/*.sql")
	ofMaps := sqlText(t, "../../maps/*.sql")
	queries := play + characters + ofMaps
	for _, table := range writtenTables(queries) {
		_, out := LeftOut[table]
		if !out && !slices.Contains(Read, table) {
			t.Errorf("a query writes %s, which is on no list: add it to Read, or to LeftOut with its reason", table)
		}
	}
	for table, reason := range LeftOut {
		if slices.Contains(Read, table) {
			t.Errorf("%s is in Read and in LeftOut", table)
		}
		if reason == "" {
			t.Errorf("%s is left out with no reason", table)
		}
	}
	created := map[string]bool{}
	for _, m := range sqlCreate.FindAllStringSubmatch(sqlComment.ReplaceAllString(sqlText(t, "../../../migrations/*.sql"), ""), -1) {
		created[m[1]] = true
	}
	for _, table := range append(slices.Collect(maps.Keys(LeftOut)), Read...) {
		if !created[table] {
			t.Errorf("%s is listed and no migration creates it", table)
		}
	}
}

func TestWrittenTables(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		sql  string
		want []string
	}{
		"insert":           {"INSERT INTO a (x) VALUES ($1);", []string{"a"}},
		"update":           {"UPDATE b SET x = 1;", []string{"b"}},
		"update aliased":   {"UPDATE b AS t\nSET x = 1; UPDATE c u SET x = 1;", []string{"b", "c"}},
		"delete":           {"DELETE FROM c\nWHERE x = 1;", []string{"c"}},
		"upsert":           {"INSERT INTO d (x) VALUES (1) ON CONFLICT (x) DO UPDATE SET x = 2;", []string{"d"}},
		"lock":             {"SELECT * FROM e AS t FOR UPDATE OF t; SELECT * FROM f FOR UPDATE SKIP LOCKED;", nil},
		"comments":         {"-- UPDATE g SET x = 1\nSELECT 1; -- DELETE FROM h", nil},
		"a write in a CTE": {"WITH x AS (DELETE FROM i RETURNING *) SELECT * FROM x;", []string{"i"}},
	} {
		if got := writtenTables(tc.sql); !slices.Equal(got, tc.want) {
			t.Errorf("%s: writtenTables() = %v, want %v", name, got, tc.want)
		}
	}
}
