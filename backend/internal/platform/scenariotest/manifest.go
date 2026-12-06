package scenariotest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ManifestRow is the part of a rule-coverage row the scenarios care about.
type ManifestRow struct {
	File   string
	Key    string
	Status string
	// Proof is the proof= list, empty when the row has none.
	Proof []string
}

// ReadManifest reads every *.tsv row file of the directory: key, TAB, status, then name=value fields.
// It reads what it needs; the format itself is checked by TestRuleCoverageManifest.
func ReadManifest(dir string) ([]ManifestRow, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.tsv"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no row file in %s", dir)
	}
	sort.Strings(paths)
	var rows []ManifestRow
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		for i, line := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
			row, err := parseRow(filepath.Base(p), line)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", filepath.Base(p), i+1, err)
			}
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func parseRow(file, line string) (ManifestRow, error) {
	parts := strings.Split(line, "\t")
	if len(parts) < 2 || parts[0] == "" {
		return ManifestRow{}, fmt.Errorf("want key, TAB, status, got %q", line)
	}
	row := ManifestRow{File: file, Key: parts[0], Status: parts[1]}
	for _, f := range parts[2:] {
		if v, ok := strings.CutPrefix(f, "proof="); ok {
			row.Proof = strings.Split(v, ",")
		}
	}
	return row, nil
}

// Problems checks the scenario files against the manifest rows and returns what is wrong:
// a scenario whose row is no row of the manifest, a row that is `runs` with the proof test and has
// no scenario file, and a proof test that no `runs` row names (a misspelled name checks nothing).
func Problems(files []File, rows []ManifestRow, proofTest string) []string {
	known := map[string]bool{}
	named := false
	for _, r := range rows {
		known[r.Key] = true
		named = named || r.Status == "runs" && hasString(r.Proof, proofTest)
	}
	have := map[string]string{}
	var out []string
	if !named {
		out = append(out, fmt.Sprintf("no runs row names %s as its proof", proofTest))
	}
	for _, f := range files {
		if !known[f.Row] {
			out = append(out, fmt.Sprintf("%s: row %s is no row of the manifest", f.Name, f.Row))
		}
		have[f.Row] = f.Name
	}
	for _, r := range rows {
		if r.Status == "runs" && hasString(r.Proof, proofTest) && have[r.Key] == "" {
			out = append(out, fmt.Sprintf("%s:%s is runs with proof=%s and has no scenario file", r.File, r.Key, proofTest))
		}
	}
	return out
}

func hasString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// LoadRows reads the row of every *.json file of the directory and nothing else. It is for the scenario
// files of another runner, whose other fields have a format of their own.
func LoadRows(dir string) ([]File, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no scenario file in %s", dir)
	}
	sort.Strings(paths)
	files := make([]File, 0, len(paths))
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var head struct {
			Row string `json:"row"`
		}
		name := strings.TrimSuffix(filepath.Base(p), ".json")
		if err := refuseRepeatedKeys(raw); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if err := json.Unmarshal(raw, &head); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if head.Row == "" {
			return nil, fmt.Errorf("%s: no row", name)
		}
		files = append(files, File{Name: name, Row: head.Row})
	}
	return files, nil
}
