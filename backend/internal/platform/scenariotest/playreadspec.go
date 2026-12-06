package scenariotest

// The reads of the play vocabulary: the selectors each takes, which of them it needs, the values a selector
// may have and the fields a read answers. The parse refuses a read that breaks them, so that a selector that
// is missing or misspelled never becomes a default answer or a wanted field.

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// selSpec is one selector of a read. A set, when given, lists the values it may have; a prefix is what a
// value must start with.
type selSpec struct {
	name   string
	opt    bool
	set    []string
	prefix string
}

// readSpec is the selectors a read takes and the fields it answers.
type readSpec struct {
	sels    []selSpec
	answers []string
}

var (
	playSenses    = []string{"darkvision", "blindsight", "tremorsense", "truesight"}
	playAbilities = []string{"str", "dex", "con", "int", "wis", "cha"}
	playResources = []string{
		"action_surge", "arcane_recovery", "bardic_inspiration", "breath_weapon", "channel_divinity",
		"cleansing_touch", "dark_ones_own_luck", "divine_sense", "hurl_through_hell", "indomitable",
		"infernal_legacy", "ki", "lay_on_hands", "natural_recovery", "rage", "relentless_endurance", "second_wind",
		"sorcery_points", "stroke_of_luck", "wholeness_of_body", "wild_shape",
	}
	playCoins = []string{"copper", "silver", "electrum", "gold", "platinum"}
	// playSkills are the 18 skills of a creature read's skill key; a test of the play package pins them to the engine's.
	playSkills = []string{
		"skill:acrobatics", "skill:animal-handling", "skill:arcana", "skill:athletics", "skill:deception",
		"skill:history", "skill:insight", "skill:intimidation", "skill:investigation", "skill:medicine",
		"skill:nature", "skill:perception", "skill:performance", "skill:persuasion", "skill:religion",
		"skill:sleight-of-hand", "skill:stealth", "skill:survival",
	}
)

func sel(name string) selSpec                   { return selSpec{name: name} }
func optSel(name string) selSpec                { return selSpec{name: name, opt: true} }
func setSel(name string, set ...string) selSpec { return selSpec{name: name, set: set} }

var (
	valueOnly = []string{"value"}
	// valueChange is the answer of a read of a number the act can change: hit_points, attacks_left, movement,
	// exhaustion, speed, count and death_saves take `change`. The others (a creature's stat block, a compared
	// armor class) do not.
	valueChange = []string{"value", "change"}
	rollFields  = []string{"faces", "modifier", "total", "mode", "outcome", "dc", "successes", "failures"}
)

// rollAnswers are the fields a roll read of each kind answers, as the runner reads them: an initiative roll
// answers its modifier only, and an ability check has no outcome.
var rollAnswers = map[string][]string{
	"attack":        {"faces", "modifier", "total", "mode", "outcome"},
	"saving_throw":  {"faces", "modifier", "total", "mode", "outcome", "dc"},
	"ability_check": {"faces", "modifier", "total", "mode"},
	"initiative":    {"modifier"},
	"death_save":    {"faces", "modifier", "total", "outcome", "successes", "failures"},
}

// playReadSpecs holds every read of playReads.
var playReadSpecs = map[string]readSpec{
	"result":           {nil, []string{"value", "reason"}},
	"attacks_left":     {[]selSpec{sel("who")}, valueChange},
	"economy":          {[]selSpec{sel("who"), setSel("which", "action", "bonus_action", "reaction", "object_interaction")}, valueOnly},
	"conditions":       {[]selSpec{sel("who")}, valueOnly},
	"movement":         {[]selSpec{sel("who"), setSel("which", "used", "left", "speed")}, valueChange},
	"roll":             {[]selSpec{sel("who"), setSel("kind", "attack", "saving_throw", "ability_check", "initiative", "death_save"), optSel("index")}, rollFields},
	"damage":           {[]selSpec{sel("target"), {name: "type", opt: true, set: playDamageTypes}}, []string{"rolled", "amount", "flat", "step", "before", "after", "absent"}},
	"hit_points":       {[]selSpec{sel("who"), setSel("which", "current", "max", "temporary")}, valueChange},
	"defeated":         {[]selSpec{sel("who")}, valueOnly},
	"condition_source": {[]selSpec{sel("who"), {name: "condition", set: playConditions}}, []string{"from", "ends", "of", "absent"}},
	"exhaustion":       {[]selSpec{sel("who")}, valueChange},
	"effects":          {[]selSpec{sel("who")}, valueOnly},
	"concentration":    {[]selSpec{sel("who")}, valueOnly},
	"position":         {[]selSpec{sel("who")}, valueOnly},
	"speed":            {[]selSpec{sel("who"), setSel("kind", "walk", "fly", "swim", "climb", "burrow")}, valueChange},
	"terrain":          {[]selSpec{sel("at")}, []string{"difficult", "wall", "no_pass", "cover", "surface", "door"}},
	"move_cost":        {[]selSpec{sel("who"), sel("to")}, []string{"cost", "path", "swim", "climb", "crawl", "left_after", "refused"}},
	"sees":             {[]selSpec{sel("who"), sel("target")}, valueOnly},
	"zone":             {[]selSpec{{name: "spell", prefix: "spell:"}, optSel("owner")}, []string{"shape", "size_ft", "squares", "occupants", "absent"}},
	"creature":         {[]selSpec{sel("monster"), setSel("which", creatureWhich...), optSel("kind"), optSel("key"), optSel("ability"), optSel("name")}, []string{"value", "bonus", "damage", "type"}},
	"count":            {[]selSpec{sel("who"), sel("count"), setSel("which", "left", "total")}, valueChange},
	"state":            {[]selSpec{sel("who")}, valueOnly},
	"death_saves":      {[]selSpec{sel("who"), setSel("which", "successes", "failures")}, valueChange},
	"door":             {[]selSpec{sel("at")}, valueOnly},
	"hidden":           {[]selSpec{sel("who")}, valueOnly},
	"armor_class":      {[]selSpec{sel("who"), setSel("which", "compared"), optSel("index")}, valueOnly},
	"hit_die":          {[]selSpec{sel("who")}, []string{"face", "constitution_modifier", "healed", "song_of_rest_sides", "song_of_rest_face"}},
}

var creatureWhich = []string{
	"armor_class", "hit_points", "speed", "sense", "saving_throw", "skill", "resistances", "immunities",
	"vulnerabilities", "condition_immunities", "attack",
}

// creatureNeeds is the one extra selector a creature read needs for some of its `which`, with the values it may have.
var creatureNeeds = map[string]selSpec{
	"speed":        {name: "kind", set: []string{"walk", "fly", "swim", "climb", "burrow"}},
	"sense":        {name: "key", set: playSenses},
	"saving_throw": {name: "ability", set: playAbilities},
	"skill":        {name: "key", set: playSkills},
	"attack":       {name: "name"},
}

// checkReadSpec fails on a read that names a selector it does not take, lacks one it needs, gives one a value
// outside its set, or wants a field the read does not answer.
func checkReadSpec(e PlayExpect) error {
	spec, ok := playReadSpecs[e.Read]
	if !ok {
		return fmt.Errorf("%q is no read of the vocabulary", e.Read)
	}
	for _, k := range sortedKeys(e.Want) {
		if !slices.Contains(spec.answers, k) {
			return fmt.Errorf("read %s does not answer %q (it answers %s)", e.Read, k, strings.Join(spec.answers, ", "))
		}
	}
	if err := checkWantedForms(e); err != nil {
		return err
	}
	sels := spec.sels
	if e.Read == "creature" {
		sels = creatureSelectors(e, sels)
	}
	for _, k := range sortedKeys(e.Sel) {
		if !slices.ContainsFunc(sels, func(s selSpec) bool { return s.name == k }) {
			return fmt.Errorf("read %s does not take the selector %q", e.Read, k)
		}
	}
	for _, s := range sels {
		if err := checkSelector(e, s); err != nil {
			return err
		}
	}
	return nil
}

// checkWantedForms fails on a wanted field the read's form never answers or gives a value the field cannot
// have: a result read wants `value` and takes `reason` only beside "refused"; a damage read takes `amount`
// only without a type and the step fields only with one; a roll read wants only the fields its kind answers
// and an initiative roll takes no index; `absent` takes only true, and `refused` of move_cost a text that is not
// empty.
func checkWantedForms(e PlayExpect) error {
	if err := checkResultForm(e); err != nil {
		return err
	}
	if err := checkDamageForm(e); err != nil {
		return err
	}
	if err := checkRollForm(e); err != nil {
		return err
	}
	if v, ok := e.Want["absent"]; ok && !jsonEqual(v, []byte("true")) {
		return fmt.Errorf("read %s: absent takes only true", e.Read)
	}
	if v, ok := e.Want["refused"]; ok && e.Read == "move_cost" {
		var s string
		if json.Unmarshal(v, &s) != nil || s == "" {
			return errors.New("read move_cost: refused takes a text that is not empty")
		}
	}
	return nil
}

// checkDamageForm fails on a damage read that wants `amount` with a type or a step field without one.
func checkDamageForm(e PlayExpect) error {
	if e.Read != "damage" {
		return nil
	}
	_, typed := e.Sel["type"]
	for _, f := range []string{"amount", "flat", "step", "before", "after", "absent"} {
		if _, ok := e.Want[f]; ok && typed != (f != "amount") {
			return fmt.Errorf("read damage %s a type: it does not answer %q", map[bool]string{true: "with", false: "without"}[typed], f)
		}
	}
	return nil
}

// checkRollForm fails on a roll read of an initiative roll that names an index, and on a wanted field the kind of
// roll never answers (rollAnswers).
func checkRollForm(e PlayExpect) error {
	if e.Read != "roll" {
		return nil
	}
	kind, _ := e.Sel["kind"].(string)
	answers, ok := rollAnswers[kind]
	if !ok {
		return nil
	}
	if _, has := e.Sel["index"]; has && kind == "initiative" {
		return errors.New("read roll of kind initiative takes no index")
	}
	for _, k := range sortedKeys(e.Want) {
		if !slices.Contains(answers, k) {
			return fmt.Errorf("read roll of kind %s does not answer %q (it answers %s)", kind, k, strings.Join(answers, ", "))
		}
	}
	return nil
}

func checkResultForm(e PlayExpect) error {
	if e.Read != "result" {
		return nil
	}
	v, ok := e.Want["value"]
	if !ok {
		return errors.New("read result wants value: reason only comes beside it")
	}
	if _, has := e.Want["reason"]; has && !jsonEqual(v, []byte(`"refused"`)) {
		return errors.New(`read result takes reason only beside "value": "refused"`)
	}
	return nil
}

// creatureSelectors narrows a creature read's selectors to the ones its `which` takes.
func creatureSelectors(e PlayExpect, sels []selSpec) []selSpec {
	out := slices.Clone(sels[:2])
	if need, ok := creatureNeeds[fmt.Sprint(e.Sel["which"])]; ok {
		out = append(out, need)
	}
	return out
}

func checkSelector(e PlayExpect, s selSpec) error {
	v, has := e.Sel[s.name]
	if !has {
		if s.opt {
			return nil
		}
		return fmt.Errorf("read %s needs the selector %q", e.Read, s.name)
	}
	if err := checkSelectorShape(s.name, v); err != nil {
		return fmt.Errorf("read %s: %w", e.Read, err)
	}
	str, _ := v.(string)
	switch {
	case s.set != nil && !slices.Contains(s.set, str):
		return fmt.Errorf("read %s: %s %q is not one of %s", e.Read, s.name, str, strings.Join(s.set, ", "))
	case s.prefix != "" && !strings.HasPrefix(str, s.prefix):
		return fmt.Errorf("read %s: %s %q must start with %q", e.Read, s.name, str, s.prefix)
	}
	if s.name == "count" {
		return checkCountShape(str)
	}
	return nil
}

// checkSelectorShape checks the JSON type of a selector: a square, an index, or a text that is not empty.
func checkSelectorShape(name string, v any) error {
	switch name {
	case "at", "to":
		sq, ok := v.([]any)
		if !ok || len(sq) != 2 || !isWhole(sq[0]) || !isWhole(sq[1]) {
			return fmt.Errorf("%s is a square [column, row]", name)
		}
	case "index":
		if f, ok := v.(float64); !ok || !isWhole(v) || f < 0 {
			return fmt.Errorf("index is a whole number from 0")
		}
	default:
		if s, ok := v.(string); !ok || s == "" {
			return fmt.Errorf("%s is a text that is not empty", name)
		}
	}
	return nil
}

func isWhole(v any) bool {
	f, ok := v.(float64)
	return ok && f == float64(int(f))
}

var (
	slotCount = regexp.MustCompile(`^spell_slots:[1-9]$`)
	diceCount = regexp.MustCompile(`^hit_dice:d(6|8|10|12)$`)
)

// checkCountShape checks the `count` selector of a count read: a name, and for most the key it counts.
func checkCountShape(c string) error {
	name, arg, has := strings.Cut(c, ":")
	switch name {
	case "pact_slots", "legendary_actions", "legendary_resistance":
		if has {
			return fmt.Errorf("count %q takes no key", c)
		}
		return nil
	case "spell_slots":
		return shapeIf(slotCount.MatchString(c), c, "spell_slots:<1 to 9>")
	case "hit_dice":
		return shapeIf(diceCount.MatchString(c), c, "hit_dice:d<6, 8, 10 or 12>")
	case "resource":
		return shapeIf(slices.Contains(playResources, arg), c, "resource:<one of "+strings.Join(playResources, ", ")+">")
	case "coins":
		return shapeIf(slices.Contains(playCoins, arg), c, "coins:<copper, silver, electrum, gold or platinum>")
	case "charges", "quantity", "ammunition":
		return shapeIf(has && arg != "", c, name+":<key>")
	}
	names := []string{"spell_slots", "pact_slots", "resource", "hit_dice", "legendary_actions", "legendary_resistance", "charges", "quantity", "ammunition", "coins"}
	sort.Strings(names)
	return fmt.Errorf("count %q is none of %s", c, strings.Join(names, ", "))
}

func shapeIf(ok bool, c, want string) error {
	if !ok {
		return fmt.Errorf("count %q: want %s", c, want)
	}
	return nil
}

// PlaySkills lists the skill keys a creature read's skill selector may have.
func PlaySkills() []string { return slices.Clone(playSkills) }

// checkCountItems fails on a quantity: or charges: count whose key is not among the magic_items keys the read's
// `who` has in the setup (a creature has none).
func checkCountItems(expects []PlayExpect, setup PlaySetup) error {
	for _, e := range expects {
		if e.Read != "count" {
			continue
		}
		c, _ := e.Sel["count"].(string)
		name, key, _ := strings.Cut(c, ":")
		if name != "quantity" && name != "charges" {
			continue
		}
		who, _ := e.Sel["who"].(string)
		if err := checkItemKey(setup, who, c, key); err != nil {
			return fmt.Errorf("read count: %w", err)
		}
	}
	return nil
}

func checkItemKey(setup PlaySetup, who, count, key string) error {
	for _, m := range setup.Party {
		if m.Label != who {
			continue
		}
		for _, it := range m.MagicItems {
			if it.Key == key {
				return nil
			}
		}
		return fmt.Errorf("%s: %q is not among the magic_items of %q in the setup", count, key, who)
	}
	return fmt.Errorf("%s: %q is no character of the party, and only a character has magic items", count, who)
}
