package archtest

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A row of removed_rows is the copy of who left a running fight, the master's hidden creatures among them: it is for the
// undo of that removal alone. So one query of the code reads it, TakeRemovedRows, which takes the copy away, and only the
// undo calls that query. An insert that returns the new id and a plain delete read nothing.

const (
	removedReader = "TakeRemovedRows"
	removedCaller = "play/combat_undo_removal.go"
)

var (
	removedWrite     = regexp.MustCompile(`(?i)\b(insert\s+into|delete\s+from)\s+removed_rows\b`)
	removedNamed     = regexp.MustCompile(`(?i)\bremoved_rows\b`)
	removedReturning = regexp.MustCompile(`(?i)\breturning\s+([^;)]+)`)
	removedInGo      = regexp.MustCompile(`(?i)\b(from|join|update|into|using)\s+removed_rows\b`)
	removedCall      = regexp.MustCompile(`\.` + removedReader + `\(`)
)

// readsRemovedRows says whether the statement reads the table: names it other than as the table it inserts into or deletes
// from, or returns more than the id of the rows it writes.
func readsRemovedRows(statement string) bool {
	if !removedNamed.MatchString(statement) {
		return false
	}
	if removedNamed.MatchString(removedWrite.ReplaceAllString(statement, "")) {
		return true
	}
	return slices.ContainsFunc(removedReturning.FindAllStringSubmatch(statement, -1), func(m []string) bool {
		return !strings.EqualFold(strings.TrimSpace(m[1]), "id")
	})
}

// removedReaders are the names of the queries of a sqlc file that read the table, comments aside.
func removedReaders(sql string) []string {
	var out []string
	for _, query := range strings.Split(sql, "-- name: ")[1:] {
		name, body, _ := strings.Cut(query, " ")
		_, body, _ = strings.Cut(body, "\n")
		if readsRemovedRows(removedComment.ReplaceAllString(body, "")) {
			out = append(out, name)
		}
	}
	return out
}

var removedComment = regexp.MustCompile(`--[^\n]*`)

// eachSource gives see every .sql file and every Go file written by hand under internal, tests aside.
func eachSource(t *testing.T, see func(path, src string)) {
	t.Helper()
	fsys := os.DirFS(backendRoot + "/internal")
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !removedSource(path) {
			return err
		}
		src, err := fs.ReadFile(fsys, path)
		see(path, string(src))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func removedSource(path string) bool {
	if strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, ".sql.go") {
		return false
	}
	return strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".sql")
}

func TestOnlyTheUndoOfARemovalReadsRemovedRows(t *testing.T) {
	var readers, callers, byHand []string
	eachSource(t, func(path, src string) {
		switch {
		case strings.HasSuffix(path, ".sql"):
			readers = append(readers, removedReaders(src)...)
		case removedInGo.MatchString(src):
			byHand = append(byHand, path)
		}
		if removedCall.MatchString(src) {
			callers = append(callers, path)
		}
	})
	if !slices.Equal(readers, []string{removedReader}) {
		t.Errorf("queries that read removed_rows = %v, want %s alone", readers, removedReader)
	}
	if !slices.Equal(callers, []string{removedCaller}) {
		t.Errorf("files that call %s = %v, want %s alone", removedReader, callers, removedCaller)
	}
	if len(byHand) != 0 {
		t.Errorf("SQL on removed_rows written in Go: %v, want a sqlc query", byHand)
	}
}

func TestTheCheckOfRemovedRowsFindsASecondReader(t *testing.T) {
	sql := "-- name: Put :one\nINSERT INTO removed_rows (encounter_id) VALUES ($1)\nRETURNING id;\n" +
		"-- name: Drop :exec\n-- removed_rows of the fight\nDELETE FROM removed_rows WHERE encounter_id = $1;\n" +
		"-- name: Peek :many\nSELECT kept FROM removed_rows;\n" +
		"-- name: Joined :many\nSELECT e.id FROM encounters e\n  JOIN removed_rows r ON r.encounter_id = e.id;\n" +
		"-- name: Returned :one\nDELETE FROM removed_rows WHERE id = $1 RETURNING kept, home;\n" +
		"-- name: Echoed :one\nINSERT INTO removed_rows (kept) VALUES ($1) RETURNING *;\n"
	want := []string{"Peek", "Joined", "Returned", "Echoed"}
	if got := removedReaders(sql); !slices.Equal(got, want) {
		t.Errorf("readers = %v, want %v", got, want)
	}
}
