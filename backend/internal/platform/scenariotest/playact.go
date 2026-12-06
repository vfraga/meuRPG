package scenariotest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
)

var combatActs = []string{
	"attack", "cast", "move", "place", "stand_up", "action", "hide", "help", "ready", "fire_readied",
	"cancel_readied", "end_turn", "death_save", "adjust_hit_points", "adjust_vitals", "apply_damage",
	"discard_damage", "set_conditions", "set_exhaustion", "add_effect", "end_effect", "set_door", "set_hidden",
	"set_cover", "offer_opportunity", "decline_opportunity", "skip_opportunity", "reveal_hider", "confirm_death",
	"set_side", "undo",
}

var outsideActs = []string{
	"confirm_cast", "rest", "spend_hit_die", "arcane_recovery", "natural_recovery", "dawn", "spend_charges",
	"roll_last_charge", "use_consumable", "inspire", "advance_time", "attune",
}

// CombatActs lists the acts a scenario can make in a combat.
func CombatActs() []string { return slices.Clone(combatActs) }

// OutsideActs lists the acts a scenario can make only outside a combat.
func OutsideActs() []string { return slices.Clone(outsideActs) }

// IsPlayAct says whether name is an act of the play vocabulary.
func IsPlayAct(name string) bool {
	return slices.Contains(combatActs, name) || slices.Contains(outsideActs, name)
}

// Slot is a spell slot an act spends.
type Slot struct {
	Level int  `json:"level"`
	Pact  bool `json:"pact"`
}

// Extra is a damage extra an attack marks: a key, with a slot for a divine smite.
type Extra struct {
	Key  string `json:"key"`
	Slot *Slot  `json:"slot"`
}

// UnmarshalJSON reads an extra written as a key or as an object.
func (e *Extra) UnmarshalJSON(data []byte) error {
	var key string
	if json.Unmarshal(data, &key) == nil {
		*e = Extra{Key: key}
		return nil
	}
	type plain Extra
	return decodeStrict(data, (*plain)(e))
}

// CastTarget is a target of a cast: a label, or a label with the darts or rays it gets.
type CastTarget struct {
	Label string `json:"label"`
	Darts int    `json:"darts"`
	// DartsGiven says the scenario wrote the darts key, at any value.
	DartsGiven bool `json:"-"`
}

// UnmarshalJSON reads a target written as a label or as an object.
func (t *CastTarget) UnmarshalJSON(data []byte) error {
	var label string
	if json.Unmarshal(data, &label) == nil {
		*t = CastTarget{Label: label}
		return nil
	}
	type plain CastTarget
	if err := decodeStrict(data, (*plain)(t)); err != nil {
		return err
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}
	_, t.DartsGiven = keys["darts"]
	return nil
}

// EffectDuration is the duration of a lasting effect an act adds.
type EffectDuration struct {
	Kind    string `json:"kind"`
	Rounds  int    `json:"rounds"`
	Seconds int    `json:"seconds"`
	Anchor  string `json:"anchor"`
}

// ActArgs holds every input any act takes; an act uses the ones it names.
type ActArgs struct {
	Who          string                    `json:"who"`
	Target       string                    `json:"target"`
	Weapon       string                    `json:"weapon"`
	AsReaction   bool                      `json:"as_reaction"`
	AnswersOffer string                    `json:"answers_offer"`
	Extras       []Extra                   `json:"extras"`
	RollMode     string                    `json:"roll_mode"`
	Reason       string                    `json:"reason"`
	Spell        string                    `json:"spell"`
	Slot         *Slot                     `json:"slot"`
	Targets      []CastTarget              `json:"targets"`
	Origin       *[2]int                   `json:"origin"`
	To           *[2]int                   `json:"to"`
	Jump         string                    `json:"jump"`
	HeightDft    int                       `json:"height_dft"`
	Key          string                    `json:"key"`
	Kind         string                    `json:"kind"`
	Ally         string                    `json:"ally"`
	Task         string                    `json:"task"`
	Trigger      string                    `json:"trigger"`
	Action       string                    `json:"action"`
	Damage       *int                      `json:"damage"`
	Heal         *int                      `json:"heal"`
	Set          *int                      `json:"set"`
	Temp         *int                      `json:"temp"`
	HP           *int                      `json:"hp"`
	TempHP       *int                      `json:"temp_hp"`
	Spent        *PlaySpent                `json:"spent"`
	Amount       *int                      `json:"amount"`
	Conditions   []string                  `json:"conditions"`
	Level        *int                      `json:"level"`
	Caster       string                    `json:"caster"`
	Duration     *EffectDuration           `json:"duration"`
	At           *[2]int                   `json:"at"`
	State        string                    `json:"state"`
	Hidden       *bool                     `json:"hidden"`
	Degree       string                    `json:"degree"`
	Mover        string                    `json:"mover"`
	Reactor      string                    `json:"reactor"`
	Side         string                    `json:"side"`
	Cast         string                    `json:"cast"`
	Label        string                    `json:"label"`
	AsRitual     bool                      `json:"as_ritual"`
	HitDice      map[string]map[string]int `json:"hit_dice"`
	WithoutFood  bool                      `json:"without_food"`
	RestoreDawn  bool                      `json:"restore_dawn"`
	Sides        int                       `json:"sides"`
	Slots        map[string]int            `json:"slots"`
	Item         string                    `json:"item"`
	Attuned      *bool                     `json:"attuned"`
	Seconds      int                       `json:"seconds"`
}

// labels lists every label an act names.
func (a ActArgs) labels() []string {
	var out []string
	for _, s := range []string{a.Who, a.Target, a.AnswersOffer, a.Ally, a.Caster, a.Mover, a.Reactor} {
		if s != "" {
			out = append(out, s)
		}
	}
	for _, t := range a.Targets {
		out = append(out, t.Label)
	}
	if a.Duration != nil && a.Duration.Anchor != "" {
		out = append(out, a.Duration.Anchor)
	}
	return out
}

// Act is one act: its name and its inputs, written as a one-key object.
type Act struct {
	Name  string
	Args  ActArgs
	Given []string // the inputs the scenario names, sorted: an input left out is not one set to its zero
}

// UnmarshalJSON reads {"<act>": {...}}.
func (a *Act) UnmarshalJSON(data []byte) error {
	if isNull(data) {
		return nil
	}
	m, err := rawObject(data)
	if err != nil {
		return err
	}
	if len(m) != 1 {
		return fmt.Errorf("an act is an object of one key, got %d", len(m))
	}
	for name, raw := range m {
		if !IsPlayAct(name) {
			return fmt.Errorf("%q is no act of the vocabulary", name)
		}
		a.Name = name
		given, err := checkActInputs(name, raw)
		if err != nil {
			return err
		}
		a.Given = given
		if err := decodeStrict(raw, &a.Args); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if name == "ready" && a.Args.Slot != nil && a.Args.Slot.Pact {
			return errors.New("ready takes a slot of a level only: it takes no pact")
		}
	}
	return nil
}

// Die is one die of the strict list: its sides and the face it rolls, written "d20:20".
type Die struct {
	Sides int
	Face  int
}

var dieForm = regexp.MustCompile(`^d([0-9]+):([0-9]+)$`)

// UnmarshalJSON reads "d<sides>:<face>", with the face from 1 to the sides.
func (d *Die) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("a die is a string such as \"d20:20\": %w", err)
	}
	m := dieForm.FindStringSubmatch(s)
	if m == nil {
		return fmt.Errorf("die %q: want d<sides>:<face>", s)
	}
	sides, _ := strconv.Atoi(m[1])
	face, _ := strconv.Atoi(m[2])
	if sides < 1 || face < 1 || face > sides {
		return fmt.Errorf("die %q: the face runs from 1 to the sides", s)
	}
	*d = Die{Sides: sides, Face: face}
	return nil
}

// playReads are the reads of the vocabulary.
var playReads = []string{
	"hit_points", "defeated", "conditions", "condition_source", "exhaustion", "effects", "concentration", "roll",
	"damage", "result", "position", "movement", "speed", "terrain", "move_cost", "sees", "zone", "creature",
	"count", "state", "death_saves", "door", "hidden", "armor_class", "economy", "attacks_left", "hit_die",
}

// playSelectors are the keys of a read that select what it looks at; every other key is what it wants.
// The `type` of a creature's attack is the one exception: there it is a field the read answers.
var playSelectors = []string{
	"who", "which", "target", "kind", "index", "type", "condition", "at", "to", "spell", "owner", "monster", "key",
	"ability", "name", "count",
}

// PlayExpect is one read taken after the act, with the values it must have.
type PlayExpect struct {
	Read string
	Sel  map[string]any
	Want map[string]json.RawMessage
}

// UnmarshalJSON splits an expect into its read, its selectors and the values it wants.
func (e *PlayExpect) UnmarshalJSON(data []byte) error {
	m, err := rawObject(data)
	if err != nil {
		return err
	}
	*e = PlayExpect{Sel: map[string]any{}, Want: map[string]json.RawMessage{}}
	if err := readKey(m, "read", &e.Read); err != nil {
		return err
	}
	if !slices.Contains(playReads, e.Read) {
		return fmt.Errorf("%q is no read of the vocabulary", e.Read)
	}
	for k, v := range m {
		if k == "read" {
			continue
		}
		if !slices.Contains(playSelectors, k) || (e.Read == "creature" && k == "type") {
			e.Want[k] = v
			continue
		}
		var x any
		if err := json.Unmarshal(v, &x); err != nil {
			return fmt.Errorf("%s of read %s: %w", k, e.Read, err)
		}
		e.Sel[k] = x
	}
	if len(e.Want) == 0 {
		return fmt.Errorf("read %s wants nothing", e.Read)
	}
	return checkReadSpec(*e)
}

// key identifies the read and its selectors, to match an expect of the contrast with the case's.
// A read the runner reads with an unnamed index as 0 (roll and armor_class) has the same key with "index": 0, and
// every number of a selector (an index, the columns and rows of a square) is written as the whole number it
// stands for, so that -0, 0 and 0.0 are one read.
func (e PlayExpect) key() string {
	sels := maps.Clone(e.Sel)
	if sels == nil {
		sels = map[string]any{}
	}
	if _, has := sels["index"]; !has && (e.Read == "armor_class" || e.Read == "roll") {
		sels["index"] = float64(0)
	}
	for k, v := range sels {
		sels[k] = wholeNumbers(v)
	}
	sel, _ := json.Marshal(sels)
	return e.Read + string(sel)
}

// wholeNumbers writes every number of a selector value, or of a list of them, as the whole number it stands for.
func wholeNumbers(v any) any {
	switch x := v.(type) {
	case float64:
		return float64(int(x))
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = wholeNumbers(e)
		}
		return out
	}
	return v
}

// jsonEqual says whether two JSON values decode to the same value: a string is not a number and a list of one
// text is not a list of two.
func jsonEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return bytes.Equal(a, b)
	}
	return reflect.DeepEqual(x, y)
}

// mergedRead is the wanted fields of every read of one key (the read and its selectors) on one side.
type mergedRead struct {
	read string
	want map[string]json.RawMessage
}

// mergeExpects merges the wanted fields of the reads that share a key. One read cannot want a field with two
// values, so a key whose reads do is an error.
func mergeExpects(list []PlayExpect) (map[string]mergedRead, error) {
	out := map[string]mergedRead{}
	for _, e := range list {
		m, ok := out[e.key()]
		if !ok {
			m = mergedRead{read: e.Read, want: map[string]json.RawMessage{}}
			out[e.key()] = m
		}
		for f, v := range e.Want {
			if old, dup := m.want[f]; dup && !jsonEqual(old, v) {
				return nil, fmt.Errorf("read %s wants %q with two values", e.key(), f)
			}
			m.want[f] = v
		}
	}
	return out, nil
}

// otherForms names, for the reads that have one, the field that asks for the read's other form: the read of a
// thing that is not there (absent) or of a move that is refused.
var otherForms = map[string]string{"damage": "absent", "zone": "absent", "condition_source": "absent", "move_cost": "refused"}

func wantsForm(want map[string]json.RawMessage, field string) bool {
	v, ok := want[field]
	return ok && !jsonEqual(v, []byte("false"))
}

// readsDiffer says whether two merged reads of one key differ: a field both want has another value, or exactly
// one of them wants the read's other form. A field only one side wants is no difference.
func readsDiffer(read string, a, b map[string]json.RawMessage) bool {
	for f, va := range a {
		if vb, ok := b[f]; ok && !jsonEqual(va, vb) {
			return true
		}
	}
	f, ok := otherForms[read]
	return ok && wantsForm(a, f) != wantsForm(b, f)
}

// expectsDiffer says whether a read both sides list differs between them, after the reads of one key are merged
// on each side. A read only one side lists is checked when that side plays, and is no difference. A side that
// wants one field with two values is refused by validatePlaySide before this runs.
func expectsDiffer(base, over []PlayExpect) bool {
	mb, _ := mergeExpects(base)
	mo, _ := mergeExpects(over)
	for k, o := range mo {
		if b, ok := mb[k]; ok && readsDiffer(o.read, b.want, o.want) {
			return true
		}
	}
	return false
}

// expectsShare says whether the two sides list a read of the same key on which both want a common field, or
// both want the read's other form.
func expectsShare(base, over []PlayExpect) bool {
	mb, _ := mergeExpects(base)
	mo, _ := mergeExpects(over)
	for k, o := range mo {
		if b, ok := mb[k]; ok && readsOverlap(b.want, o.want) {
			return true
		}
	}
	return false
}

// readsOverlap says whether two merged reads of one key want a common field. The other form of a read (absent,
// refused) is a field too, so two reads that both want it share it.
func readsOverlap(a, b map[string]json.RawMessage) bool {
	for f := range a {
		if _, ok := b[f]; ok {
			return true
		}
	}
	return false
}

// checkActLabels fails on a step that has no act or names a label the setup does not have; the error names the step from 1.
func checkActLabels(acts []Act, known map[string]bool) error {
	for i, a := range acts {
		if err := checkActLabel(a, known); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
	}
	return nil
}

// checkActLabel fails on an act that has no name or names a label the setup does not have.
func checkActLabel(a Act, known map[string]bool) error {
	if a.Name == "" {
		return errors.New("no act")
	}
	for _, l := range a.Args.labels() {
		if !known[l] {
			return fmt.Errorf("%s names %q, which is no label of the setup", a.Name, l)
		}
	}
	return nil
}

// labelSelectors are the selectors of a read that name a combatant.
var labelSelectors = []string{"who", "target", "mover", "owner"}

// checkExpectLabels fails on a read that names a label the setup does not have.
func checkExpectLabels(expects []PlayExpect, known map[string]bool) error {
	for _, e := range expects {
		for _, k := range labelSelectors {
			if l, ok := e.Sel[k].(string); ok && !known[l] {
				return fmt.Errorf("read %s names %q, which is no label of the setup", e.Read, l)
			}
		}
	}
	return nil
}

// checkExpectSquares fails on a read whose at or to square lies outside the map of the side. A side with no map
// has no grid to check against, and the runner fails a square read there.
func checkExpectSquares(expects []PlayExpect, m *PlayMap) error {
	if m == nil {
		return nil
	}
	for _, e := range expects {
		for _, k := range []string{"at", "to"} {
			sq, ok := e.Sel[k].([]any)
			if !ok || len(sq) != 2 {
				continue
			}
			col, _ := sq[0].(float64)
			row, _ := sq[1].(float64)
			if err := m.inGrid("read "+e.Read+" "+k, [2]int{int(col), int(row)}); err != nil {
				return err
			}
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
