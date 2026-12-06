package scenariotest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxPartyLabel   = 36
	maxMonsterLabel = 30
	maxPactSlots    = 9
	maxAttackDice   = 20
	// openMapColumns and openMapRows are the grid of the "open" map shorthand.
	openMapColumns = 20
	openMapRows    = 10
)

// PlaySetup is the situation of a play scenario.
type PlaySetup struct {
	Combat     *bool          `json:"combat"`
	Map        *PlayMap       `json:"map"`
	Order      []string       `json:"order"`
	Party      []PartyMember  `json:"party"`
	Creatures  []Creature     `json:"creatures"`
	TableRules map[string]any `json:"table_rules"`
	Surprised  []string       `json:"surprised"`
}

// PlaySpent is the counts a character has already spent.
type PlaySpent struct {
	SpellSlots map[string]int `json:"spell_slots"`
	PactSlots  *int           `json:"pact_slots"`
	HitDice    map[string]int `json:"hit_dice"`
	Resources  map[string]int `json:"resources"`
}

// PartyMember is a player's character: a sheet setup and what play adds.
type PartyMember struct {
	Setup
	Label      string     `json:"label"`
	At         *[2]int    `json:"at"`
	HP         *int       `json:"hp"`
	TempHP     *int       `json:"temp_hp"`
	Conditions []string   `json:"conditions"`
	Exhaustion int        `json:"exhaustion"`
	Spent      *PlaySpent `json:"spent"`
	Carries    string     `json:"carries"`
}

// Creature is a creature of the master: a bestiary creature (Monster) or a basic one (Basic).
type Creature struct {
	Label   string         `json:"label"`
	Monster string         `json:"monster"`
	Basic   *BasicCreature `json:"basic"`
	At      *[2]int        `json:"at"`
	Hidden  bool           `json:"hidden"`
	Side    string         `json:"side"`
}

// BasicCreature is a creature whose numbers the scenario gives.
type BasicCreature struct {
	HP              int           `json:"hp"`
	AC              int           `json:"ac"`
	SpeedFt         int           `json:"speed_ft"`
	Size            string        `json:"size"`
	InitiativeBonus int           `json:"initiative_bonus"`
	Attacks         []BasicAttack `json:"attacks"`
}

// BasicAttack is an attack of a basic creature; all six fields are required.
type BasicAttack struct {
	Name        string `json:"name"`
	Bonus       int    `json:"bonus"`
	Dice        string `json:"dice"`
	DamageBonus int    `json:"damage_bonus"`
	Type        string `json:"type"`
	RangeFt     int    `json:"range_ft"`
}

// requireKeys fails when the object lacks one of the keys.
func requireKeys(data []byte, keys ...string) error {
	m, err := rawObject(data)
	if err != nil {
		return err
	}
	for _, k := range keys {
		if _, ok := m[k]; !ok {
			return fmt.Errorf("%s is required", k)
		}
	}
	return nil
}

// UnmarshalJSON reads a basic creature, whose hit points, armor class and speed are required.
func (b *BasicCreature) UnmarshalJSON(data []byte) error {
	if err := requireKeys(data, "hp", "ac", "speed_ft"); err != nil {
		return err
	}
	type plain BasicCreature
	return decodeStrict(data, (*plain)(b))
}

// UnmarshalJSON reads a basic attack, whose six fields are all required.
func (a *BasicAttack) UnmarshalJSON(data []byte) error {
	if err := requireKeys(data, "name", "bonus", "dice", "damage_bonus", "type", "range_ft"); err != nil {
		return err
	}
	type plain BasicAttack
	return decodeStrict(data, (*plain)(a))
}

var (
	playSizes       = []string{"tiny", "small", "medium", "large", "huge", "gargantuan"}
	playDamageTypes = []string{
		"damage-type:acid", "damage-type:bludgeoning", "damage-type:cold", "damage-type:fire", "damage-type:force",
		"damage-type:lightning", "damage-type:necrotic", "damage-type:piercing", "damage-type:poison",
		"damage-type:psychic", "damage-type:radiant", "damage-type:slashing", "damage-type:thunder",
	}
	playConditions = []string{
		"condition:blinded", "condition:charmed", "condition:deafened", "condition:frightened", "condition:grappled",
		"condition:incapacitated", "condition:invisible", "condition:paralyzed", "condition:petrified",
		"condition:poisoned", "condition:prone", "condition:restrained", "condition:stunned", "condition:unconscious",
	}
	playLights = []string{
		"light:candle", "light:torch", "light:lamp", "light:hooded-lantern", "light:light-spell",
		"light:continual-flame", "light:daylight",
	}
	playTableRules = map[string][]string{
		"critical":         {"doubled_dice", "max_plus_roll"},
		"death_saves":      {"visible_to_all", "owner_and_master"},
		"enemy_reactions":  {"only_when_possible", "always"},
		"hidden_area_hits": {"reveal", "keep_hidden", "ask"},
	}
	playBoolRules = []string{"feats_allowed", "show_save_dc"}
	hitDice       = []string{"d6", "d8", "d10", "d12"}
	diceForm      = regexp.MustCompile(`^([0-9]+)d([0-9]+)$`)
)

func inRange(what string, v, lo, hi int) error {
	if v < lo || v > hi {
		return fmt.Errorf("%s %d is outside %d to %d", what, v, lo, hi)
	}
	return nil
}

func oneOf(what, v string, set []string) error {
	if !slices.Contains(set, v) {
		return fmt.Errorf("%s %q is not one of %s", what, v, strings.Join(set, ", "))
	}
	return nil
}

// validatePlaySide checks one side: its act, its setup and the labels its acts name.
func validatePlaySide(s PlaySide) error {
	if s.Act.Name == "" {
		return errors.New("no act")
	}
	if err := validatePlaySetup(s.Setup); err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	known := map[string]bool{}
	for _, l := range playLabels(s.Setup) {
		known[l] = true
	}
	if err := checkActLabels(s.Before, known); err != nil {
		return fmt.Errorf("before: %w", err)
	}
	if err := checkActLabel(s.Act, known); err != nil {
		return fmt.Errorf("act: %w", err)
	}
	combat := *s.Setup.Combat
	if err := checkActModes(s.Before, combat); err != nil {
		return fmt.Errorf("before: %w", err)
	}
	if err := checkActMode(s.Act, combat); err != nil {
		return fmt.Errorf("act: %w", err)
	}
	if err := checkExpectLabels(s.Expect, known); err != nil {
		return fmt.Errorf("expect: %w", err)
	}
	if err := checkExpectSquares(s.Expect, s.Setup.Map); err != nil {
		return fmt.Errorf("expect: %w", err)
	}
	if err := checkCountItems(s.Expect, s.Setup); err != nil {
		return fmt.Errorf("expect: %w", err)
	}
	if _, err := mergeExpects(s.Expect); err != nil {
		return fmt.Errorf("expect: %w", err)
	}
	return nil
}

func playLabels(s PlaySetup) []string {
	var out []string
	for _, m := range s.Party {
		out = append(out, m.Label)
	}
	for _, c := range s.Creatures {
		out = append(out, c.Label)
	}
	return out
}

func validatePlaySetup(s PlaySetup) error {
	if err := checkCombatFlag(s); err != nil {
		return err
	}
	if err := checkLabels(s); err != nil {
		return err
	}
	if err := checkOrder(s); err != nil {
		return err
	}
	if err := checkMapAndParty(s); err != nil {
		return err
	}
	for _, c := range s.Creatures {
		if err := checkCreature(c, s.Map); err != nil {
			return fmt.Errorf("creature %q: %w", c.Label, err)
		}
	}
	return checkTableRules(s.TableRules)
}

func checkCombatFlag(s PlaySetup) error {
	switch {
	case s.Combat == nil:
		return errors.New("combat is required")
	case len(s.Party) == 0:
		return errors.New("no party: at least one character is required")
	case *s.Combat:
		return nil
	case len(s.Creatures) > 0, len(s.Surprised) > 0:
		return errors.New("creatures and surprised need combat true")
	case len(s.Order) > 0:
		return errors.New("order is absent when combat is false")
	case s.Map != nil:
		return errors.New("a map needs combat true")
	}
	return nil
}

func checkLabels(s PlaySetup) error {
	seen := map[string]string{}
	var err error
	for _, l := range playLabels(s) {
		switch first, ok := seen[foldKey(l)]; {
		case ok && first == l:
			err = errors.Join(err, fmt.Errorf("label %q is not unique", l))
		case ok:
			err = errors.Join(err, fmt.Errorf("labels %q and %q differ only in letter case", first, l))
		default:
			seen[foldKey(l)] = l
		}
	}
	for _, m := range s.Party {
		err = errors.Join(err, checkLabelLength(m.Label, maxPartyLabel))
	}
	for _, c := range s.Creatures {
		limit := maxPartyLabel
		if c.Monster != "" {
			limit = maxMonsterLabel
		}
		err = errors.Join(err, checkLabelLength(c.Label, limit))
	}
	return errors.Join(err, checkNumberedCopies(playLabels(s)))
}

func checkLabelLength(label string, limit int) error {
	if label == "" {
		return errors.New("a label is empty")
	}
	if n := utf8.RuneCountInString(label); n > limit {
		return fmt.Errorf("label %q has %d characters, at most %d", label, n, limit)
	}
	return nil
}

// checkNumberedCopies refuses a label that is another label followed by a space and a number.
func checkNumberedCopies(labels []string) error {
	for _, l := range labels {
		for _, o := range labels {
			rest, ok := strings.CutPrefix(l, o+" ")
			if _, err := strconv.Atoi(rest); ok && err == nil && rest[0] != '+' && rest[0] != '-' {
				return fmt.Errorf("label %q is label %q and a number: the app numbers such a label itself", l, o)
			}
		}
	}
	return nil
}

func checkOrder(s PlaySetup) error {
	if !*s.Combat {
		return nil
	}
	labels := playLabels(s)
	seen := map[string]bool{}
	for _, l := range s.Order {
		switch {
		case !slices.Contains(labels, l):
			return fmt.Errorf("order names %q, which is no combatant", l)
		case seen[l]:
			return fmt.Errorf("order names %q twice", l)
		}
		seen[l] = true
	}
	if len(seen) != len(labels) {
		return fmt.Errorf("order names %d of the %d combatants: it names every one", len(seen), len(labels))
	}
	for _, l := range s.Surprised {
		if !slices.Contains(labels, l) {
			return fmt.Errorf("surprised names %q, which is no combatant", l)
		}
	}
	return nil
}

func checkMapAndParty(s PlaySetup) error {
	if s.Map != nil {
		if err := s.Map.validate(); err != nil {
			return fmt.Errorf("map: %w", err)
		}
	}
	for _, m := range s.Party {
		if err := checkMember(m, s.Map); err != nil {
			return fmt.Errorf("party %q: %w", m.Label, err)
		}
	}
	return nil
}

// checkAt requires a square on a map, inside it, and forbids one without a map.
func checkAt(at *[2]int, m *PlayMap) error {
	switch {
	case m == nil && at != nil:
		return errors.New("at is forbidden without a map")
	case m == nil:
		return nil
	case at == nil:
		return errors.New("at is required on a map")
	}
	return m.inGrid("at", *at)
}

func checkMember(m PartyMember, pm *PlayMap) error {
	if m.LevelUpTo != "" {
		return errors.New("level_up_to is an error: a character is built at its level")
	}
	if len(m.Classes) == 0 {
		return errors.New("no classes")
	}
	if m.Carries != "" && pm == nil {
		return errors.New("carries needs a map")
	}
	return errors.Join(checkAt(m.At, pm), checkScores(m.Setup), checkVitals(m))
}

func checkVitals(m PartyMember) error {
	err := inRange("exhaustion", m.Exhaustion, 0, 6)
	if m.TempHP != nil {
		err = errors.Join(err, inRange("temp_hp", *m.TempHP, 0, 999))
	}
	if m.HP != nil {
		err = errors.Join(err, inRange("hp", *m.HP, 0, 9999))
	}
	for _, c := range m.Conditions {
		err = errors.Join(err, oneOf("condition", c, playConditions))
	}
	if m.Carries != "" {
		err = errors.Join(err, oneOf("carries", m.Carries, playLights))
	}
	return errors.Join(err, checkSpent(m.Spent))
}

func checkSpent(s *PlaySpent) error {
	if s == nil {
		return nil
	}
	var err error
	if s.PactSlots != nil {
		err = inRange("pact_slots", *s.PactSlots, 0, maxPactSlots)
	}
	for k, n := range s.SpellSlots {
		if l, e := strconv.Atoi(k); e != nil || l < 1 || l > 9 {
			err = errors.Join(err, fmt.Errorf("spell_slots key %q is a level from 1 to 9", k))
		}
		err = errors.Join(err, inRange("spell_slots "+k, n, 0, 99))
	}
	for k := range s.Resources {
		if !strings.HasPrefix(k, "resource:") {
			err = errors.Join(err, fmt.Errorf("resources key %q lacks the prefix %q", k, "resource:"))
		}
	}
	for k := range s.HitDice {
		if !slices.Contains(hitDice, k) {
			err = errors.Join(err, fmt.Errorf("hit_dice key %q is one of %s", k, strings.Join(hitDice, ", ")))
		}
	}
	return err
}

func checkCreature(c Creature, m *PlayMap) error {
	if (c.Monster == "") == (c.Basic == nil) {
		return errors.New("exactly one of monster and basic")
	}
	if c.Monster != "" && !strings.HasPrefix(c.Monster, "monster:") {
		return fmt.Errorf("monster %q lacks the prefix %q", c.Monster, "monster:")
	}
	err := checkAt(c.At, m)
	if c.Side != "" {
		err = errors.Join(err, oneOf("side", c.Side, []string{"enemy", "party"}))
	}
	if c.Basic != nil {
		err = errors.Join(err, c.Basic.validate())
	}
	return err
}

func (b BasicCreature) validate() error {
	err := errors.Join(
		inRange("hp", b.HP, 1, 9999), inRange("ac", b.AC, 1, 40), inRange("speed_ft", b.SpeedFt, 0, 300),
		inRange("initiative_bonus", b.InitiativeBonus, -10, 20), inRange("attacks", len(b.Attacks), 0, 3),
	)
	if b.Size != "" {
		err = errors.Join(err, oneOf("size", b.Size, playSizes))
	}
	for i, a := range b.Attacks {
		if e := a.validate(); e != nil {
			err = errors.Join(err, fmt.Errorf("attack %d: %w", i, e))
		}
	}
	return err
}

func (a BasicAttack) validate() error {
	err := errors.Join(
		inRange("bonus", a.Bonus, -10, 20), inRange("damage_bonus", a.DamageBonus, -20, 40),
		inRange("range_ft", a.RangeFt, 0, 600), oneOf("type", a.Type, playDamageTypes), checkDice(a.Dice),
	)
	if a.Name == "" {
		err = errors.Join(err, errors.New("no name"))
	}
	return err
}

// checkDice accepts 1 to 20 dice of 4, 6, 8, 10 or 12 sides.
func checkDice(s string) error {
	m := diceForm.FindStringSubmatch(s)
	if m == nil {
		return fmt.Errorf("dice %q: want such as 1d8", s)
	}
	n, _ := strconv.Atoi(m[1])
	sides, _ := strconv.Atoi(m[2])
	if n < 1 || n > maxAttackDice || !slices.Contains([]int{4, 6, 8, 10, 12}, sides) {
		return fmt.Errorf("dice %q: 1 to 20 dice of 4, 6, 8, 10 or 12 sides", s)
	}
	return nil
}

func checkTableRules(r map[string]any) error {
	var err error
	for _, k := range sortedKeys(r) {
		members, isEnum := playTableRules[k]
		switch v, isString := r[k].(string); {
		case isEnum && isString:
			err = errors.Join(err, oneOf("table_rules."+k, v, members))
		case slices.Contains(playBoolRules, k):
			if _, ok := r[k].(bool); !ok {
				err = errors.Join(err, fmt.Errorf("table_rules.%s is true or false", k))
			}
		default:
			err = errors.Join(err, fmt.Errorf("table_rules.%s is no rule of the table, or has no such member", k))
		}
	}
	return err
}

// UnmarshalJSON reads a map written "open" or as an object.
func (m *PlayMap) UnmarshalJSON(data []byte) error {
	var s string
	if json.Unmarshal(data, &s) == nil {
		if s != "open" {
			return fmt.Errorf("map %q: the shorthand is \"open\"", s)
		}
		*m = PlayMap{Columns: openMapColumns, Rows: openMapRows}
		return nil
	}
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return errors.New("map is \"open\" or an object")
	}
	type plain PlayMap
	return decodeStrict(data, (*plain)(m))
}
