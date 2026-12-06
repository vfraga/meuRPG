package scenariotest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const rulesDir = "../../rules"

func TestParseSingleAndCases(t *testing.T) {
	t.Parallel()
	single := `{"row":"feature:x","rule":"r","setup":{"race":"race:elf","choices":{"features":["a"],"languages":{"o":["l"]}}},
	 "contrast":{"setup":{"race":null,"choices":{"features":null}},"why":"w"},
	 "expect":[{"read":"speed","kind":"walk","delta":10},{"read":"language","key":"k","gained":true}],"unread":["u"],"notes":"n"}`
	f, err := Parse("feature-x", []byte(single))
	if err != nil {
		t.Fatal(err)
	}
	s := f.Scenarios[0]
	if f.Row != "feature:x" || len(f.Scenarios) != 1 || s.Name != "feature-x" {
		t.Fatalf("unexpected file %+v", f)
	}
	if s.Setup.Race != "race:elf" || s.Contrast.Race != "" {
		t.Errorf("race: case %q contrast %q", s.Setup.Race, s.Contrast.Race)
	}
	if len(s.Setup.Choices.Features) != 1 || len(s.Contrast.Choices.Features) != 0 || len(s.Contrast.Choices.Languages) != 1 {
		t.Errorf("choices merge: %+v / %+v", s.Setup.Choices, s.Contrast.Choices)
	}
	if s.Expect[0].ModeName() != "delta" || *s.Expect[0].Delta != 10 || s.Expect[1].ModeName() != "gained" {
		t.Errorf("expects: %+v", s.Expect)
	}
	cases := `{"row":"feature:y","cases":[{"setup":{"race":"a"},"contrast":{"setup":{"race":"d"},"same":true}},
	 {"setup":{"race":"b"},"contrast":{"setup":{"race":"c"}},"expect":[{"read":"x","value":""}]}]}`
	f, err = Parse("feature-y", []byte(cases))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Scenarios) != 2 || f.Scenarios[1].Name != "feature-y/case-2" || !f.Scenarios[0].Same || f.Scenarios[1].Contrast.Race != "c" {
		t.Errorf("cases: %+v", f.Scenarios)
	}
}

func TestParseRefusals(t *testing.T) {
	t.Parallel()
	const head = `{"row":"r","setup":{"race":"a"},`
	const diff = `"contrast":{"setup":{"race":"b"}},`
	const exp = `"expect":[{"read":"x","delta":1}]}`
	bad := map[string]string{
		"unknown top-level field":                head + diff + `"expect":[{"read":"x","delta":1}],"typo":1}`,
		"unknown setup field":                    `{"row":"r","setup":{"race":"a","typo":1},` + diff + exp,
		"unknown contrast key":                   head + `"contrast":{"setup":{"racce":"b"}},` + exp,
		"null of an unknown key":                 head + `"contrast":{"setup":{"racce":null}},` + exp,
		"unknown choices key":                    head + `"contrast":{"setup":{"choices":{"feature":["a"]}}},` + exp,
		"null of an unknown choice":              head + `"contrast":{"setup":{"choices":{"feature":null}}},` + exp,
		"contrast equals setup":                  head + `"contrast":{"setup":{}},` + exp,
		"empty list against an absent field":     head + `"contrast":{"setup":{"weapons":[]}},` + exp,
		"empty map against an absent field":      head + `"contrast":{"setup":{"choices":{"languages":{}}}},` + exp,
		"bad scores of the setup kept by a null": `{"row":"r","setup":{"race":"a","scores":{"strength":10}},"contrast":{"setup":{"scores":null}},` + exp,
		"same contrast equals":                   head + `"contrast":{"setup":{"race":"a"},"same":true}}`,
		"null of an absent field":                head + `"contrast":{"setup":{"armor":null}},` + exp,
		"unknown expect field":                   head + diff + `"expect":[{"read":"x","delta":1,"selector":"a"}]}`,
		"two modes":                              head + diff + `"expect":[{"read":"x","delta":1,"gained":true}]}`,
		"no mode":                                head + diff + `"expect":[{"read":"x"}]}`,
		"false gained":                           head + diff + `"expect":[{"read":"x","gained":false}]}`,
		"no expect, not same":                    head + diff[:len(diff)-1] + `}`,
		"same with expect":                       head + `"contrast":{"setup":{"race":"b"},"same":true},"expect":[{"read":"x","delta":1}]}`,
		"no row":                                 `{"setup":{},` + diff + exp,
		"cases and own scenario":                 `{"row":"r","setup":{},"cases":[{"setup":{},"contrast":{"setup":{"race":"b"},"same":true}}]}`,
		"score of no ability":                    `{"row":"r","setup":{"scores":{"str":1,"dex":1,"con":1,"int":1,"wis":1,"luck":1}},` + diff + exp,
		"scores missing one":                     `{"row":"r","setup":{"scores":{"str":1,"dex":1,"con":1,"int":1,"wis":1}},` + diff + exp,
		"contrast scores partial":                head + `"contrast":{"setup":{"scores":{"str":1}}},` + exp,
		"bonus of no ability":                    `{"row":"r","setup":{"choices":{"ability_bonuses":{"luck":1}}},` + diff + exp,
	}
	for name, src := range bad {
		if _, err := Parse("f", []byte(src)); err == nil {
			t.Errorf("%s: parsed without error", name)
		}
	}
	const good = `{"row":"r","setup":{"scores":{"str":1,"dex":1,"con":1,"int":1,"wis":1,"cha":1},"choices":{"ability_bonuses":{"str":1}}},` + diff + exp
	if _, err := Parse("f", []byte(good)); err != nil {
		t.Errorf("a valid scores map: %v", err)
	}
}

func TestMergeDoesNotChangeItsArguments(t *testing.T) {
	t.Parallel()
	setup := map[string]any{"race": "a", "choices": map[string]any{"features": []any{"f"}, "cantrips": []any{"c"}}}
	contrast := map[string]any{"race": nil, "choices": map[string]any{"features": nil}}
	got, err := Merge(setup, contrast)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["race"]; ok {
		t.Error("null did not remove race")
	}
	ch := got["choices"].(map[string]any)
	if _, ok := ch["features"]; ok || ch["cantrips"] == nil {
		t.Errorf("choices merge: %v", ch)
	}
	if setup["race"] != "a" || len(setup["choices"].(map[string]any)) != 2 {
		t.Errorf("setup changed: %v", setup)
	}
}

func TestMergeRefusesWhatIsNoField(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]map[string]any{
		"key": {"racce": "a"}, "null key": {"racce": nil},
		"choices key": {"choices": map[string]any{"feature": []any{"a"}}}, "null choices key": {"choices": map[string]any{"feature": nil}},
	} {
		if _, err := Merge(map[string]any{"race": "a"}, c); err == nil {
			t.Errorf("%s: merged without error", name)
		}
	}
}

func TestSheetFilesParse(t *testing.T) {
	t.Parallel()
	files, err := Load(rulesDir + "/testdata/scenarios/sheet")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if len(f.Scenarios) == 0 {
			t.Errorf("%s: no scenario", f.Name)
		}
	}
}

// TestScenariosTieToManifest checks, for both runners (the sheet scenarios and the item scenarios), that every
// scenario names a row of the manifest and that every row that runs with the runner as its proof has a
// scenario file.
func TestScenariosTieToManifest(t *testing.T) {
	t.Parallel()
	files, err := Load(rulesDir + "/testdata/scenarios/sheet")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ReadManifest(rulesDir + "/srd51/coverage")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range Problems(files, rows, "TestSheetScenarios") {
		t.Error(p)
	}
	items, err := LoadRows(rulesDir + "/testdata/scenarios/items")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range Problems(items, rows, "TestItemScenarios") {
		t.Error(p)
	}
}

func TestRepeatedKeyIsRefusedWhereAFileIsRead(t *testing.T) {
	t.Parallel()
	const dup = `{"row":"r","row":"s","setup":{"race":"a"},"contrast":{"setup":{"race":"b"}},"expect":[{"read":"x","delta":1}]}`
	if _, err := Parse("f", []byte(dup)); err == nil || !strings.Contains(err.Error(), "is repeated") {
		t.Errorf("Parse: %v", err)
	}
	if err := RefuseRepeatedKeys([]byte(dup)); err == nil {
		t.Error("RefuseRepeatedKeys let a repeated key by")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.json"), []byte(dup), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRows(dir); err == nil || !strings.Contains(err.Error(), "is repeated") {
		t.Errorf("LoadRows: %v", err)
	}
}

func TestLoadRowsReadsOnlyTheRow(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.json", `{"row":"item:a","setup":{"character":"x"},"expect_inactive":[]}`)
	files, err := LoadRows(dir)
	if err != nil || len(files) != 1 || files[0].Row != "item:a" || files[0].Name != "a" {
		t.Fatalf("files %+v, err %v", files, err)
	}
	write("b.json", `{"setup":{}}`)
	if _, err := LoadRows(dir); err == nil {
		t.Error("a file with no row loaded")
	}
}

func TestProblemsIgnoresRowsThatAreNotRuns(t *testing.T) {
	t.Parallel()
	rows := []ManifestRow{
		{Key: "feature:p", Status: "part", Proof: []string{"TestSheetScenarios"}},
		{Key: "feature:q", Status: "runs", Proof: []string{"TestSheetScenarios"}},
	}
	files := []File{{Name: "q", Row: "feature:q"}}
	if got := Problems(files, rows, "TestSheetScenarios"); len(got) != 0 {
		t.Errorf("a part row without a file: %v", got)
	}
}

func TestProblemsFindsBothGaps(t *testing.T) {
	t.Parallel()
	files := []File{{Name: "a", Row: "feature:a"}, {Name: "b", Row: "feature:nope"}}
	rows := []ManifestRow{
		{Key: "feature:a", Status: "runs", Proof: []string{"TestSheetScenarios"}},
		{Key: "feature:c", Status: "runs", Proof: []string{"TestOther", "TestSheetScenarios"}},
		{Key: "feature:d", Status: "claimed"},
		{Key: "feature:e", Status: "runs", Proof: []string{"TestOther"}},
	}
	got := strings.Join(Problems(files, rows, "TestSheetScenarios"), "\n")
	if !strings.Contains(got, "feature:nope is no row") || !strings.Contains(got, "feature:c is runs") || strings.Count(got, "\n") != 1 {
		t.Errorf("problems: %q", got)
	}
}

func TestProblemsNeedsARowThatNamesTheProofTest(t *testing.T) {
	t.Parallel()
	rows := []ManifestRow{
		{Key: "feature:a", Status: "runs", Proof: []string{"TestSheetScenarios"}},
		{Key: "feature:b", Status: "part", Proof: []string{"TestSheetScenario"}},
	}
	files := []File{{Name: "a", Row: "feature:a"}}
	if got := Problems(files, rows, "TestSheetScenarios"); len(got) != 0 {
		t.Errorf("the right name: %v", got)
	}
	got := strings.Join(Problems(files, rows, "TestSheetScenario"), "\n")
	if !strings.Contains(got, "no runs row names TestSheetScenario") {
		t.Errorf("a misspelled name: %q", got)
	}
}
