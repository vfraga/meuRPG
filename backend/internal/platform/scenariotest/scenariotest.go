// Package scenariotest reads the scenario files of three runners and ties them to the rule-coverage manifest
// rows (internal/rules/srd51/coverage): the sheet runner (internal/rules/testdata/scenarios/sheet), the item
// runner and the play runner (internal/play/testdata/scenarios, one folder for each family in PlayFamilies).
// Only tests import it.
//
// A sheet or item scenario file has a row and either one scenario or a list of cases.
// A scenario is a character (its setup), a contrast (the same character with fields replaced or removed) and
// the reads that must differ between them. Setups are merged at the JSON level, so that a null in the
// contrast removes a field. The package knows nothing of the rules engine: the runner maps a Setup to a
// Build and the reads to a Derived.
//
// A play scenario file has the same shape, with a setup of a whole game (a party, creatures, a map), steps
// (before and act), the dice the services roll and the reads to expect after the act. The package parses it
// without the services: it checks the vocabulary of the acts and of the reads (the inputs each act takes, the
// selectors each read needs and the values each may have), the labels, the setup, and that the contrast
// changes the case and, unless it is marked same, a read. The play runner (internal/play) plays what the
// parse accepts.
package scenariotest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// Class is one class of a setup.
type Class struct {
	Class    string `json:"class"`
	Level    int    `json:"level"`
	Subclass string `json:"subclass"`
}

// Choices are the picks a setup names. A pick it does not name stays open.
type Choices struct {
	Skills         []string            `json:"skills"`
	Expertise      []string            `json:"expertise"`
	Cantrips       []string            `json:"cantrips"`
	SpellsKnown    []string            `json:"spells_known"`
	SpellsPrepared []string            `json:"spells_prepared"`
	Features       []string            `json:"features"`
	Languages      map[string][]string `json:"languages"`
	Tools          map[string][]string `json:"tools"`
	AbilityBonuses map[string]int      `json:"ability_bonuses"`
}

// WeaponMark says a listed weapon is silvered, adamantine or magical.
type WeaponMark struct {
	Weapon     string `json:"weapon"`
	Silvered   bool   `json:"silvered"`
	Adamantine bool   `json:"adamantine"`
	Magical    bool   `json:"magical"`
}

// ItemBonus is the magic bonus of a piece of gear.
type ItemBonus struct {
	Key   string `json:"key"`
	Bonus int    `json:"bonus"`
}

// MagicItem is a catalog magic item of the sheet.
type MagicItem struct {
	Key     string `json:"key"`
	Attuned bool   `json:"attuned"`
}

// Setup is a character as a scenario writes it.
type Setup struct {
	Classes     []Class        `json:"classes"`
	Race        string         `json:"race"`
	Subrace     string         `json:"subrace"`
	Scores      map[string]int `json:"scores"`
	Background  string         `json:"background"`
	Choices     Choices        `json:"choices"`
	Armor       string         `json:"armor"`
	Shield      bool           `json:"shield"`
	Weapons     []string       `json:"weapons"`
	WeaponMarks []WeaponMark   `json:"weapon_marks"`
	ItemBonuses []ItemBonus    `json:"item_bonuses"`
	MagicItems  []MagicItem    `json:"magic_items"`
	Feats       []string       `json:"feats"`
	LevelUpTo   string         `json:"level_up_to"`
}

// Expect is one read and what must hold of it: exactly one of Delta, Gained, Lost and Value.
// The other fields select what the read looks at; the runner knows which each read uses.
type Expect struct {
	Read     string `json:"read"`
	Ability  string `json:"ability"`
	Key      string `json:"key"`
	Which    string `json:"which"`
	Kind     string `json:"kind"`
	Mode     string `json:"mode"`
	Target   string `json:"target"`
	Source   string `json:"source"`
	Count    string `json:"count"`
	Code     string `json:"code"`
	Class    string `json:"class"`
	Picks    int    `json:"picks"`
	Prepared bool   `json:"prepared"`
	RangeFt  int    `json:"range_ft"`

	// Delta is case minus contrast, for numbers.
	Delta *float64 `json:"delta"`
	// Gained says the read is present in the case and absent in the contrast, Lost the reverse.
	Gained *bool `json:"gained"`
	Lost   *bool `json:"lost"`
	// Value is the case's own value: a JSON number, string or bool.
	Value json.RawMessage `json:"value"`
}

// Scenario is one case of a file with its contrast.
type Scenario struct {
	// Name is the file name without .json, and "/case-N" for the Nth case of a file with cases.
	Name     string
	Rule     string
	Setup    Setup
	Contrast Setup
	// Same says every read is equal on both sides: no entry is expected.
	Same   bool
	Why    string
	Expect []Expect
	Unread []string
	Notes  string
}

// File is one scenario file.
type File struct {
	Name      string
	Row       string
	Scenarios []Scenario
}

type rawContrast struct {
	Setup map[string]any `json:"setup"`
	Why   string         `json:"why"`
	Same  bool           `json:"same"`
}

type rawScenario struct {
	Rule     string         `json:"rule"`
	Setup    map[string]any `json:"setup"`
	Contrast rawContrast    `json:"contrast"`
	Expect   []Expect       `json:"expect"`
	Unread   []string       `json:"unread"`
	Notes    string         `json:"notes"`
}

type rawFile struct {
	Row string `json:"row"`
	rawScenario
	Cases []rawScenario `json:"cases"`
}

// decodeStrict decodes one JSON value and fails on a field the type does not have.
func decodeStrict(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("data after the JSON value")
	}
	return nil
}

// jsonFrame is an open object or array of the walk of refuseRepeatedKeys: keys is nil for an array.
type jsonFrame struct {
	keys      map[string]bool
	expectKey bool
}

// RefuseRepeatedKeys is refuseRepeatedKeys for a test that decodes a scenario file by itself.
func RefuseRepeatedKeys(raw []byte) error { return refuseRepeatedKeys(raw) }

// refuseRepeatedKeys fails when a JSON object of raw, at any depth and in an array too, repeats a key. A decode into
// a map or a struct keeps the last value of a repeated key, so the scenario would not say what it reads.
func refuseRepeatedKeys(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	var stack []*jsonFrame
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if stack, err = stepJSON(stack, tok); err != nil {
			return err
		}
	}
}

// foldKey folds letter case the way the decoder matches a key, so that "ſ" and "s" are one letter.
func foldKey(s string) string { return strings.ToLower(strings.ToUpper(s)) }

// stepJSON takes one token of the walk: it opens or closes a frame, or notes a key or a value.
func stepJSON(stack []*jsonFrame, tok json.Token) ([]*jsonFrame, error) {
	var top *jsonFrame
	if len(stack) > 0 {
		top = stack[len(stack)-1]
	}
	if d, ok := tok.(json.Delim); ok && (d == '}' || d == ']') {
		return stack[:len(stack)-1], nil
	}
	if s, ok := tok.(string); ok && top != nil && top.keys != nil && top.expectKey {
		folded := foldKey(s)
		if top.keys[folded] {
			return stack, fmt.Errorf("the key %q is repeated in an object (a key matches without its letter case)", s)
		}
		top.keys[folded] = true
		top.expectKey = false
		return stack, nil
	}
	if top != nil && top.keys != nil {
		top.expectKey = true
	}
	if d, ok := tok.(json.Delim); ok {
		f := &jsonFrame{}
		if d == '{' {
			f = &jsonFrame{keys: map[string]bool{}, expectKey: true}
		}
		stack = append(stack, f)
	}
	return stack, nil
}

// decodeSetup turns a setup map into a Setup, failing on an unknown field.
func decodeSetup(m map[string]any) (Setup, error) {
	var s Setup
	raw, err := json.Marshal(m)
	if err != nil {
		return s, err
	}
	err = decodeStrict(raw, &s)
	return s, err
}

// Parse reads the bytes of a scenario file named name (without .json).
func Parse(name string, raw []byte) (File, error) {
	var rf rawFile
	if err := refuseRepeatedKeys(raw); err != nil {
		return File{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := decodeStrict(raw, &rf); err != nil {
		return File{}, fmt.Errorf("%s: %w", name, err)
	}
	if rf.Row == "" {
		return File{}, fmt.Errorf("%s: no row", name)
	}
	f := File{Name: name, Row: rf.Row}
	raws, names := []rawScenario{rf.rawScenario}, []string{name}
	if len(rf.Cases) > 0 {
		if rf.Setup != nil || rf.Expect != nil {
			return f, fmt.Errorf("%s: both cases and a scenario of its own", name)
		}
		raws, names = rf.Cases, caseNames(name, len(rf.Cases))
	}
	for i, r := range raws {
		s, err := buildScenario(names[i], r)
		if err != nil {
			return f, fmt.Errorf("%s: %w", names[i], err)
		}
		f.Scenarios = append(f.Scenarios, s)
	}
	return f, nil
}

func caseNames(name string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%s/case-%d", name, i+1)
	}
	return out
}

// buildScenario decodes the setup, merges the contrast over it and checks the expects.
func buildScenario(name string, r rawScenario) (Scenario, error) {
	s := Scenario{Name: name, Rule: r.Rule, Same: r.Contrast.Same, Why: r.Contrast.Why, Expect: r.Expect, Unread: r.Unread, Notes: r.Notes}
	if r.Setup == nil {
		return s, errors.New("no setup")
	}
	var err error
	if s.Setup, err = decodeSetup(r.Setup); err != nil {
		return s, fmt.Errorf("setup: %w", err)
	}
	merged, err := Merge(r.Setup, r.Contrast.Setup)
	if err != nil {
		return s, fmt.Errorf("contrast: %w", err)
	}
	if s.Contrast, err = decodeSetup(merged); err != nil {
		return s, fmt.Errorf("contrast: %w", err)
	}
	if reflect.DeepEqual(emptyToNil(s.Setup), emptyToNil(s.Contrast)) {
		return s, errors.New("contrast: the contrast changes nothing of the setup")
	}
	if err := checkScores(s.Setup); err != nil {
		return s, fmt.Errorf("setup: %w", err)
	}
	if err := checkScores(s.Contrast); err != nil {
		return s, fmt.Errorf("contrast: %w", err)
	}
	return s, checkExpects(s)
}

// emptyToNil returns a copy of v in which every empty slice and map is nil, so that an empty list and an
// absent field compare equal.
func emptyToNil[T any](v T) T {
	rv := reflect.ValueOf(&v).Elem()
	clearEmpty(rv)
	return v
}

func clearEmpty(v reflect.Value) {
	switch v.Kind() {
	case reflect.Slice, reflect.Map:
		if v.Len() == 0 {
			v.Set(reflect.Zero(v.Type()))
		}
	case reflect.Struct:
		for i := range v.NumField() {
			clearEmpty(v.Field(i))
		}
	}
}

// abilities are the six keys of scores and ability bonuses.
var abilities = []string{"str", "dex", "con", "int", "wis", "cha"}

// checkScores refuses a score or ability bonus outside the six abilities, and a scores map that leaves one out.
func checkScores(s Setup) error {
	for k := range s.Scores {
		if !slices.Contains(abilities, k) {
			return fmt.Errorf("scores: %q is no ability", k)
		}
	}
	if s.Scores != nil && len(s.Scores) != len(abilities) {
		return fmt.Errorf("scores: want all of %s, got %d", strings.Join(abilities, ", "), len(s.Scores))
	}
	for k := range s.Choices.AbilityBonuses {
		if !slices.Contains(abilities, k) {
			return fmt.Errorf("ability_bonuses: %q is no ability", k)
		}
	}
	return nil
}

// jsonFields lists the JSON names of the fields of a struct type.
func jsonFields(t reflect.Type) []string {
	var out []string
	for i := range t.NumField() {
		if name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// Merge returns the setup with the contrast over it: a field the contrast names replaces the setup's whole,
// except choices, which are replaced key by key; null removes a field. A key that is no field of a setup (or
// of its choices) is an error, null or not. Neither argument is changed.
func Merge(setup, contrast map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(setup))
	for k, v := range setup {
		out[k] = v
	}
	fields := jsonFields(reflect.TypeOf(Setup{}))
	for k, v := range contrast {
		if !slices.Contains(fields, k) {
			return nil, fmt.Errorf("the contrast names %q, which is no field of a setup", k)
		}
		switch {
		case v == nil:
			delete(out, k)
		case k == "choices":
			merged, err := mergeChoices(out[k], v)
			if err != nil {
				return nil, err
			}
			out[k] = merged
		default:
			out[k] = v
		}
	}
	return out, nil
}

func mergeChoices(base, over any) (any, error) {
	b, _ := base.(map[string]any)
	o, ok := over.(map[string]any)
	if !ok {
		return over, nil
	}
	out := make(map[string]any, len(b))
	for k, v := range b {
		out[k] = v
	}
	fields := jsonFields(reflect.TypeOf(Choices{}))
	for k, v := range o {
		if !slices.Contains(fields, k) {
			return nil, fmt.Errorf("the contrast names choices.%s, which is no field of the choices", k)
		}
		if v == nil {
			delete(out, k)
		} else {
			out[k] = v
		}
	}
	return out, nil
}

// ModeName returns the mode of an entry; it is the only one when the entry is valid.
func (e Expect) ModeName() string {
	switch {
	case e.Delta != nil:
		return "delta"
	case e.Gained != nil:
		return "gained"
	case e.Lost != nil:
		return "lost"
	}
	return "value"
}

func (e Expect) modeCount() int {
	n := 0
	for _, set := range []bool{e.Delta != nil, e.Gained != nil, e.Lost != nil, e.Value != nil} {
		if set {
			n++
		}
	}
	return n
}

func checkExpects(s Scenario) error {
	if s.Same && len(s.Expect) > 0 {
		return errors.New("same is true and there are expects")
	}
	if !s.Same && len(s.Expect) == 0 {
		return errors.New("no expect and the contrast is not same")
	}
	for i, e := range s.Expect {
		if e.Read == "" {
			return fmt.Errorf("expect %d: no read", i)
		}
		if n := e.modeCount(); n != 1 {
			return fmt.Errorf("expect %d (%s): want exactly one of delta, gained, lost, value; got %d", i, e.Read, n)
		}
		if (e.Gained != nil && !*e.Gained) || (e.Lost != nil && !*e.Lost) {
			return fmt.Errorf("expect %d (%s): gained and lost are true or left out", i, e.Read)
		}
	}
	return nil
}

// Load reads every *.json file of the directory, sorted by name.
func Load(dir string) ([]File, error) {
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
		f, err := Parse(strings.TrimSuffix(filepath.Base(p), ".json"), raw)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}
