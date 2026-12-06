package scenariotest

// The play scenarios share this format.
// It is pure, like the sheet format: it knows nothing of the engine.
// A file holds one scenario or a list of cases.
// Each scenario is a case with its contrast.
// The contrast is merged over the case at the JSON level: a null removes a field and an unknown field fails.

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// PlayFamilies are the family folders of the play scenarios, one folder and one top-level test each.
var PlayFamilies = []string{"combat", "spells", "rules", "creatures", "map", "outside-combat"}

// PlayFile is one play scenario file.
type PlayFile struct {
	Name      string
	Row       string
	Scenarios []PlayScenario
}

// PlayScenario is one case of a file with its contrast.
type PlayScenario struct {
	// Name is the file name without .json, and "/case-N" for the Nth case of a file with cases.
	Name     string
	Rule     string
	Case     PlaySide
	Contrast PlaySide
	// Same says the reads are equal on both sides.
	Same   bool
	Why    string
	Unread []string
	Notes  string
}

// PlaySide is one side of a scenario: the case or the contrast with its changes merged in.
type PlaySide struct {
	Setup  PlaySetup    `json:"setup"`
	Before []Act        `json:"before"`
	Act    Act          `json:"act"`
	Dice   []Die        `json:"dice"`
	Expect []PlayExpect `json:"expect"`
}

var (
	playSideKeys     = []string{"setup", "before", "act", "dice", "expect"}
	playContrastKeys = []string{"setup", "before", "act", "dice", "expect", "why", "same"}
	playCaseKeys     = []string{"rule", "setup", "before", "act", "dice", "expect", "contrast", "unread", "notes"}
	playFileKeys     = append([]string{"row", "cases"}, playCaseKeys...)
)

// rawObject splits one JSON object into its raw members.
func rawObject(raw []byte) (map[string]json.RawMessage, error) {
	var m map[string]json.RawMessage
	if err := decodeStrict(raw, &m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("want a JSON object")
	}
	return m, nil
}

// repeatedKeyFree splits the file's top object, after refusing a key repeated in any object of it.
func repeatedKeyFree(raw []byte) (map[string]json.RawMessage, error) {
	if err := refuseRepeatedKeys(raw); err != nil {
		return nil, err
	}
	return rawObject(raw)
}

// onlyKeys fails on a key outside the allowed ones.
func onlyKeys(m map[string]json.RawMessage, allowed []string) error {
	var bad []string
	for k := range m {
		if !slices.Contains(allowed, k) {
			bad = append(bad, k)
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		return fmt.Errorf("unknown field %s", strings.Join(bad, ", "))
	}
	return nil
}

// readKey decodes the member key into dst when the object has it.
func readKey[T any](m map[string]json.RawMessage, key string, dst *T) error {
	raw, ok := m[key]
	if !ok {
		return nil
	}
	if err := decodeStrict(raw, dst); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return nil
}

// ParsePlay reads the bytes of a play scenario file named name (without .json).
func ParsePlay(name string, raw []byte) (PlayFile, error) {
	f := PlayFile{Name: name}
	top, err := repeatedKeyFree(raw)
	if err == nil {
		err = onlyKeys(top, playFileKeys)
	}
	if err == nil {
		err = readKey(top, "row", &f.Row)
	}
	if err == nil && f.Row == "" {
		err = errors.New("no row")
	}
	if err == nil {
		f.Scenarios, err = playScenarios(name, top)
	}
	if err != nil {
		return f, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

func playScenarios(name string, top map[string]json.RawMessage) ([]PlayScenario, error) {
	raws, names, err := playCases(name, top)
	if err != nil {
		return nil, err
	}
	out := make([]PlayScenario, 0, len(raws))
	for i, m := range raws {
		s, err := buildPlay(names[i], m)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", names[i], err)
		}
		out = append(out, s)
	}
	return out, nil
}

// playCases returns the objects of the scenarios of a file, with the names of its cases.
func playCases(name string, top map[string]json.RawMessage) ([]map[string]json.RawMessage, []string, error) {
	rawCases, ok := top["cases"]
	if !ok {
		return []map[string]json.RawMessage{top}, []string{name}, nil
	}
	for _, k := range append([]string{"contrast"}, playSideKeys...) {
		if _, has := top[k]; has {
			return nil, nil, errors.New("both cases and a scenario of its own")
		}
	}
	var list []json.RawMessage
	if err := decodeStrict(rawCases, &list); err != nil {
		return nil, nil, fmt.Errorf("cases: %w", err)
	}
	if len(list) == 0 {
		return nil, nil, errors.New("cases: no case")
	}
	out := make([]map[string]json.RawMessage, len(list))
	names := caseNames(name, len(list))
	for i, c := range list {
		m, err := rawObject(c)
		if err == nil {
			err = onlyKeys(m, playCaseKeys)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", names[i], err)
		}
		inherit(m, top)
		out[i] = m
	}
	return out, names, nil
}

// inherit gives a case the row's rule, unread and notes it does not state itself.
func inherit(m, top map[string]json.RawMessage) {
	for _, k := range []string{"rule", "unread", "notes"} {
		if v, ok := top[k]; ok && m[k] == nil {
			m[k] = v
		}
	}
}

// buildPlay decodes one scenario: its case, its contrast merged over it and the checks of both.
func buildPlay(name string, m map[string]json.RawMessage) (PlayScenario, error) {
	s := PlayScenario{Name: name}
	var err error
	for _, r := range []error{readKey(m, "rule", &s.Rule), readKey(m, "unread", &s.Unread), readKey(m, "notes", &s.Notes)} {
		err = errors.Join(err, r)
	}
	if err != nil {
		return s, err
	}
	cm, err := readContrast(m, &s)
	if err != nil {
		return s, fmt.Errorf("contrast: %w", err)
	}
	if s.Case, err = decodeSide(m); err != nil {
		return s, fmt.Errorf("case: %w", err)
	}
	merged, err := mergePlay(m, cm)
	if err != nil {
		return s, fmt.Errorf("contrast: %w", err)
	}
	if s.Contrast, err = decodeSide(merged); err != nil {
		return s, fmt.Errorf("contrast: %w", err)
	}
	return s, checkPlayScenario(s)
}

func readContrast(m map[string]json.RawMessage, s *PlayScenario) (map[string]json.RawMessage, error) {
	raw, ok := m["contrast"]
	if !ok {
		return nil, errors.New("no contrast")
	}
	cm, err := rawObject(raw)
	if err == nil {
		err = onlyKeys(cm, playContrastKeys)
	}
	if err != nil {
		return nil, err
	}
	err = errors.Join(readKey(cm, "why", &s.Why), readKey(cm, "same", &s.Same))
	if err == nil && s.Why == "" {
		err = errors.New("no why")
	}
	return cm, err
}

func isNull(raw json.RawMessage) bool { return strings.TrimSpace(string(raw)) == "null" }

// mergePlay returns the side of the case with the contrast over it: a top-level field the contrast names
// replaces the case's whole; inside setup each named key replaces that key's whole value; null removes.
func mergePlay(base, over map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	for _, k := range playSideKeys {
		if v, ok := base[k]; ok {
			out[k] = v
		}
	}
	for _, k := range playSideKeys {
		v, ok := over[k]
		switch {
		case !ok:
		case isNull(v):
			delete(out, k)
		case k == "setup":
			merged, err := mergePlaySetup(out[k], v)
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

func mergePlaySetup(base, over json.RawMessage) (json.RawMessage, error) {
	o, err := rawObject(over)
	if err != nil {
		return nil, fmt.Errorf("setup: %w", err)
	}
	out := map[string]json.RawMessage{}
	if base != nil {
		if out, err = rawObject(base); err != nil {
			return nil, fmt.Errorf("setup: %w", err)
		}
	}
	fields := jsonFields(reflect.TypeOf(PlaySetup{}))
	for k, v := range o {
		if !slices.Contains(fields, k) {
			return nil, fmt.Errorf("the contrast names %q, which is no field of a setup", k)
		}
		if isNull(v) {
			delete(out, k)
		} else {
			out[k] = v
		}
	}
	return json.Marshal(out)
}

func decodeSide(m map[string]json.RawMessage) (PlaySide, error) {
	var side PlaySide
	sub := map[string]json.RawMessage{}
	for _, k := range playSideKeys {
		if v, ok := m[k]; ok {
			sub[k] = v
		}
	}
	before, err := decodeBefore(sub["before"])
	if err != nil {
		return side, fmt.Errorf("before: %w", err)
	}
	delete(sub, "before")
	raw, err := json.Marshal(sub)
	if err != nil {
		return side, err
	}
	err = decodeStrict(raw, &side)
	side.Before = before
	return side, err
}

// decodeBefore reads the list of before steps one by one, so that an error names its step, counted from 1.
func decodeBefore(raw json.RawMessage) ([]Act, error) {
	if raw == nil {
		return nil, nil
	}
	var items []json.RawMessage
	if err := decodeStrict(raw, &items); err != nil {
		return nil, err
	}
	var acts []Act
	for i, item := range items {
		var a Act
		if err := decodeStrict(item, &a); err != nil {
			return nil, fmt.Errorf("step %d: %w", i+1, err)
		}
		acts = append(acts, a)
	}
	return acts, nil
}

func checkPlayScenario(s PlayScenario) error {
	if err := validatePlaySide(s.Case); err != nil {
		return fmt.Errorf("case: %w", err)
	}
	if err := validatePlaySide(s.Contrast); err != nil {
		return fmt.Errorf("contrast: %w", err)
	}
	if playedEqual(s.Case, s.Contrast) {
		return errors.New("contrast: the contrast changes nothing of the case's setup, before, act and dice: it plays the case again")
	}
	if err := checkZoneOwners(s.Case.Expect, s.Contrast.Expect); err != nil {
		return fmt.Errorf("contrast: %w", err)
	}
	differ := expectsDiffer(s.Case.Expect, s.Contrast.Expect)
	switch {
	case s.Same && differ:
		return errors.New("contrast: same is true but its reads differ")
	case s.Same && !expectsShare(s.Case.Expect, s.Contrast.Expect):
		return errors.New("contrast: same is true but it shares no read with the case's")
	case !s.Same && !differ:
		return errors.New("contrast: no read differs from the case's and the contrast is not same")
	}
	return nil
}

// zoneOwnerNaming lists, for each spell a zone read names, whether the reads of it name an owner.
func zoneOwnerNaming(list []PlayExpect) map[string]map[bool]bool {
	out := map[string]map[bool]bool{}
	for _, e := range list {
		if e.Read != "zone" {
			continue
		}
		spell, _ := e.Sel["spell"].(string)
		_, named := e.Sel["owner"]
		if out[spell] == nil {
			out[spell] = map[bool]bool{}
		}
		out[spell][named] = true
	}
	return out
}

// checkZoneOwners fails when the zone reads of one spell name an owner on one side and not on the other (a side
// reading the spell with and without an owner needs both kinds on the other side too): an
// unnamed owner reads the one zone of the spell, so the two reads would never be compared. Two named owners are
// two zones and stay allowed.
func checkZoneOwners(caseReads, contrastReads []PlayExpect) error {
	c, k := zoneOwnerNaming(caseReads), zoneOwnerNaming(contrastReads)
	for _, spell := range sortedKeys(c) {
		if other, ok := k[spell]; ok && !maps.Equal(c[spell], other) {
			return fmt.Errorf("the zone reads of %s name an owner on both sides or on neither", spell)
		}
	}
	return nil
}

// PlayRows turns play files into the files the manifest tie takes.
func PlayRows(files []PlayFile) []File {
	out := make([]File, len(files))
	for i, f := range files {
		out[i] = File{Name: f.Name, Row: f.Row}
	}
	return out
}

// LoadPlay reads every *.json file of one family folder, sorted by name.
func LoadPlay(dir string) ([]PlayFile, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no scenario file in %s", dir)
	}
	sort.Strings(paths)
	files := make([]PlayFile, 0, len(paths))
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		f, err := ParsePlay(strings.TrimSuffix(filepath.Base(p), ".json"), raw)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

// played is the part of a side the runner plays: what its reads are taken from.
type played struct {
	Setup  PlaySetup
	Before []Act
	Act    Act
	Dice   []Die
}

// playedEqual says whether two sides play the same: their setup, before, act and dice are equal, with an empty
// list or map the same as an absent one at every depth and the inputs an act names (Given) and the darts key of a cast target (DartsGiven) left out.
func playedEqual(a, b PlaySide) bool {
	return sameValue(reflect.ValueOf(played{a.Setup, a.Before, a.Act, a.Dice}), reflect.ValueOf(played{b.Setup, b.Before, b.Act, b.Dice}))
}

func sameValue(a, b reflect.Value) bool {
	if a.Type() != b.Type() {
		return false
	}
	switch a.Kind() {
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return isEmpty(a) && isEmpty(b)
		}
		return sameValue(a.Elem(), b.Elem())
	case reflect.Slice, reflect.Array:
		return sameElems(a, b)
	case reflect.Map:
		return sameMap(a, b)
	case reflect.Struct:
		return sameFields(a, b)
	}
	return reflect.DeepEqual(a.Interface(), b.Interface())
}

func sameElems(a, b reflect.Value) bool {
	if a.Len() != b.Len() {
		return false
	}
	for i := range a.Len() {
		if !sameValue(a.Index(i), b.Index(i)) {
			return false
		}
	}
	return true
}

// sameMap compares two maps over the union of their keys: a missing key and an entry whose value is empty are the same.
func sameMap(a, b reflect.Value) bool {
	for _, k := range a.MapKeys() {
		if !sameEntry(a.MapIndex(k), b.MapIndex(k)) {
			return false
		}
	}
	for _, k := range b.MapKeys() {
		if !a.MapIndex(k).IsValid() && !isEmpty(b.MapIndex(k)) {
			return false
		}
	}
	return true
}

// sameEntry compares the entries of two maps under one key; an invalid value is a missing entry.
func sameEntry(av, bv reflect.Value) bool {
	if !bv.IsValid() {
		return isEmpty(av)
	}
	return sameValue(av, bv)
}

// isEmpty says whether a value holds nothing a scenario could have written: a nil pointer, an empty list, a map
// whose entries are all empty, or a struct or pointer holding only empty things. A number, a string or a bool is
// never empty, and neither is an array (a square).
func isEmpty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		return v.IsNil() || isEmpty(v.Elem())
	case reflect.Slice:
		return v.Len() == 0
	case reflect.Map:
		return !slices.ContainsFunc(v.MapKeys(), func(k reflect.Value) bool { return !isEmpty(v.MapIndex(k)) })
	case reflect.Struct:
		for i := range v.NumField() {
			if !isEmpty(v.Field(i)) {
				return false
			}
		}
		return true
	}
	return false
}

// sameFields compares the fields of two structs, leaving out the Given of an act and the DartsGiven of a cast target.
func sameFields(a, b reflect.Value) bool {
	isAct := a.Type() == reflect.TypeOf(Act{})
	isTarget := a.Type() == reflect.TypeOf(CastTarget{})
	for i := range a.NumField() {
		name := a.Type().Field(i).Name
		if isAct && name == "Given" || isTarget && name == "DartsGiven" {
			continue
		}
		if !sameValue(a.Field(i), b.Field(i)) {
			return false
		}
	}
	return true
}
