package scenariotest

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// playActInputs lists the inputs each act takes in any mode. The parse refuses an input an act does not take.
// `cast` and `add_effect` take other inputs in a combat and outside one: playModeInputs narrows them once the setup is known.
var playActInputs = map[string][]string{
	"attack":              {"who", "target", "weapon", "as_reaction", "answers_offer", "extras", "roll_mode", "reason"},
	"cast":                {"who", "spell", "slot", "targets", "origin", "as_ritual", "label"},
	"move":                {"who", "to", "jump", "height_dft"},
	"place":               {"who", "to"},
	"stand_up":            {"who"},
	"action":              {"who", "key"},
	"hide":                {"who", "key"},
	"help":                {"who", "kind", "ally", "task", "target"},
	"ready":               {"who", "trigger", "kind", "action", "target", "spell", "slot"},
	"fire_readied":        {"who"},
	"cancel_readied":      {"who"},
	"end_turn":            {"who"},
	"death_save":          {"who"},
	"adjust_hit_points":   {"who", "damage", "heal", "set", "temp"},
	"adjust_vitals":       {"who", "hp", "temp_hp", "spent"},
	"apply_damage":        {"target", "amount"},
	"discard_damage":      {"target"},
	"set_conditions":      {"who", "conditions"},
	"set_exhaustion":      {"who", "level"},
	"add_effect":          {"targets", "key", "caster", "duration"},
	"end_effect":          {"key", "targets"},
	"set_door":            {"at", "state"},
	"set_hidden":          {"who", "hidden"},
	"set_cover":           {"who", "degree"},
	"offer_opportunity":   {"mover", "reactor"},
	"decline_opportunity": {"mover", "reactor"},
	"skip_opportunity":    {"mover", "reactor"},
	"reveal_hider":        {"who"},
	"confirm_death":       {"who"},
	"set_side":            {"who", "side"},
	"undo":                {},
	"confirm_cast":        {"cast"},
	"rest":                {"kind", "hit_dice", "without_food", "restore_dawn"},
	"spend_hit_die":       {"who", "sides"},
	"arcane_recovery":     {"who", "slots"},
	"natural_recovery":    {"who", "slots"},
	"dawn":                {},
	"spend_charges":       {"who", "item", "amount"},
	"roll_last_charge":    {"who", "item"},
	"use_consumable":      {"who", "item", "target"},
	"inspire":             {"who", "target"},
	"advance_time":        {"seconds"},
	"attune":              {"who", "item", "attuned"},
}

// playActRequired lists the inputs an act cannot go without; the parse refuses an act that leaves one out.
// An input that is optional, or that only some uses of the act need (a cantrip's slot, a high jump's square), is not here.
var playActRequired = map[string][]string{
	"attack": {"who", "target", "weapon"}, "cast": {"who", "spell"}, "move": {"who"}, "place": {"who", "to"},
	"stand_up": {"who"}, "action": {"who", "key"}, "hide": {"who"}, "help": {"who", "kind", "ally"},
	"ready": {"who", "trigger", "kind"}, "fire_readied": {"who"}, "cancel_readied": {"who"}, "end_turn": {"who"},
	"death_save": {"who"}, "adjust_hit_points": {"who"}, "adjust_vitals": {"who"}, "apply_damage": {"target"},
	"discard_damage": {"target"}, "set_conditions": {"who", "conditions"}, "set_exhaustion": {"who", "level"},
	"add_effect": {"targets", "key"}, "end_effect": {"key", "targets"}, "set_door": {"at", "state"},
	"set_hidden": {"who", "hidden"}, "set_cover": {"who", "degree"}, "offer_opportunity": {"mover", "reactor"},
	"decline_opportunity": {"mover", "reactor"}, "skip_opportunity": {"mover", "reactor"}, "reveal_hider": {"who"},
	"confirm_death": {"who"}, "set_side": {"who", "side"}, "confirm_cast": {"cast"}, "rest": {"kind"},
	"spend_hit_die": {"who", "sides"}, "arcane_recovery": {"who", "slots"}, "natural_recovery": {"who", "slots"},
	"spend_charges": {"who", "item", "amount"}, "roll_last_charge": {"who", "item"}, "use_consumable": {"who", "item"},
	"inspire": {"who", "target"}, "advance_time": {"seconds"}, "attune": {"who", "item", "attuned"},
}

// playModeInputs lists the inputs of the acts whose table differs in a combat (true) and outside one (false).
var playModeInputs = map[string]map[bool][]string{
	"cast": {
		true:  {"who", "spell", "slot", "targets", "origin"},
		false: {"who", "spell", "slot", "targets", "as_ritual", "label"},
	},
	"add_effect": {
		true:  {"targets", "key", "caster", "duration"},
		false: {"targets", "key", "duration"},
	},
}

// checkActInputs fails when the raw inputs of an act name one the act does not take or leave out one it requires.
// It returns the inputs the act names.
func checkActInputs(act string, raw json.RawMessage) ([]string, error) {
	m := map[string]json.RawMessage{}
	if !isNull(raw) {
		var err error
		if m, err = rawObject(raw); err != nil {
			return nil, fmt.Errorf("%s: %w", act, err)
		}
	}
	given := sortedKeys(m)
	for _, k := range given {
		if !slices.Contains(playActInputs[act], k) {
			return nil, fmt.Errorf("%s does not take %q (it takes %s)", act, k, takes(playActInputs[act]))
		}
	}
	for _, k := range playActRequired[act] {
		if v, ok := m[k]; !ok || isNull(v) {
			return nil, fmt.Errorf("%s needs %q", act, k)
		}
	}
	return given, checkActShape(act, m)
}

// checkActShape fails on inputs the act cannot send whole: adjust_hit_points takes exactly one of damage, heal and set,
// and a ready's slot is a level with no pact.
func checkActShape(act string, m map[string]json.RawMessage) error {
	switch act {
	case "adjust_hit_points":
		n := 0
		for _, k := range []string{"damage", "heal", "set"} {
			if v, ok := m[k]; ok && !isNull(v) {
				n++
			}
		}
		if n != 1 {
			return fmt.Errorf("adjust_hit_points takes exactly one of damage, heal and set, got %d", n)
		}
	case "ready":
		return checkReadySlot(m["slot"])
	}
	return nil
}

func checkReadySlot(slot json.RawMessage) error {
	if slot == nil || isNull(slot) {
		return nil
	}
	if sm, err := rawObject(slot); err == nil {
		if _, pact := sm["pact"]; pact {
			return errors.New("ready takes a slot of a level only: it takes no pact")
		}
	}
	return nil
}

// playSharedActs are the acts both tables list: the master's steps that work in a combat and outside one.
var playSharedActs = []string{"cast", "add_effect", "end_effect", "set_exhaustion", "adjust_vitals"}

// playDurationKinds lists the duration kinds an effect takes in a combat (true) and outside one (false).
var playDurationKinds = map[bool][]string{
	true:  {"rounds", "until_start_of_turn_of", "until_end_of_turn_of", "concentration", "until_dismissed", "long_rest"},
	false: {"rounds", "until_dismissed", "long_rest"},
}

func modeName(combat bool) string {
	if combat {
		return "in a combat"
	}
	return "outside a combat"
}

// checkActTable fails when the act is not in the table of the setup's combat flag.
func checkActTable(name string, combat bool) error {
	if slices.Contains(playSharedActs, name) {
		return nil
	}
	if combat && slices.Contains(outsideActs, name) {
		return fmt.Errorf("%s is an act outside a combat, and the setup has a combat", name)
	}
	if !combat && slices.Contains(combatActs, name) {
		return fmt.Errorf("%s is an act of a combat, and the setup has none", name)
	}
	return nil
}

// checkActDuration fails when the duration of an effect is not one the mode's table gives.
func checkActDuration(name string, d *EffectDuration, combat bool) error {
	if d == nil {
		return nil
	}
	if d.Kind == "" {
		return fmt.Errorf("%s: a duration needs its kind (name no duration for the default)", name)
	}
	if !slices.Contains(playDurationKinds[combat], d.Kind) {
		return fmt.Errorf("%s: a duration of kind %q does not exist %s (the kinds are %s)", name, d.Kind, modeName(combat), takes(playDurationKinds[combat]))
	}
	if err := checkDurationFields(name, d, combat); err != nil {
		return err
	}
	return checkDurationRange(name, d, combat)
}

// checkDurationFields fails when the fields of a duration are not the ones its kind and the mode count with:
// rounds only on kind rounds in a combat, seconds only on kind rounds outside one, an anchor only on kind rounds
// and the two until_* kinds in a combat.
func checkDurationFields(name string, d *EffectDuration, combat bool) error {
	switch {
	case d.Rounds != 0 && (!combat || d.Kind != "rounds"):
		return fmt.Errorf("%s: rounds count a duration of kind rounds in a combat only", name)
	case d.Seconds != 0 && (combat || d.Kind != "rounds"):
		return fmt.Errorf("%s: seconds count a duration of kind rounds outside a combat only", name)
	case d.Anchor != "" && (!combat || !slices.Contains(anchoredKinds, d.Kind)):
		return fmt.Errorf("%s: an anchor belongs to a duration of kind rounds or until_*_of in a combat only", name)
	}
	return checkDurationNeeds(name, d, combat)
}

// checkDurationNeeds fails when a duration lacks the field its kind counts with.
func checkDurationNeeds(name string, d *EffectDuration, combat bool) error {
	switch {
	case combat && d.Kind == "rounds" && d.Rounds == 0:
		return fmt.Errorf("%s: a duration of rounds needs its rounds in a combat", name)
	case !combat && d.Kind == "rounds" && d.Seconds == 0:
		return fmt.Errorf("%s: a duration of rounds needs its seconds outside a combat", name)
	case combat && strings.HasPrefix(d.Kind, "until_") && strings.HasSuffix(d.Kind, "_of") && d.Anchor == "":
		return fmt.Errorf("%s: a duration of kind %q needs its anchor", name, d.Kind)
	}
	return nil
}

var anchoredKinds = []string{"rounds", "until_start_of_turn_of", "until_end_of_turn_of"}

// Limits of a duration: 1 to 600 rounds in a combat, 1 second to 24 hours outside one.
const (
	maxDurationRounds  = 600
	maxDurationSeconds = 24 * 60 * 60
)

// checkDurationRange fails when the rounds (in a combat) or the seconds (outside) of a duration are out of range.
func checkDurationRange(name string, d *EffectDuration, combat bool) error {
	if combat && d.Kind == "rounds" && (d.Rounds < 1 || d.Rounds > maxDurationRounds) {
		return fmt.Errorf("%s: the rounds of a duration go from 1 to %d, not %d", name, maxDurationRounds, d.Rounds)
	}
	if !combat && d.Kind == "rounds" && (d.Seconds < 1 || d.Seconds > maxDurationSeconds) {
		return fmt.Errorf("%s: the seconds of a duration go from 1 to %d (24 hours), not %d", name, maxDurationSeconds, d.Seconds)
	}
	return nil
}

// checkActMode fails when an act is not in its table, or names an input or a duration its table does not have.
func checkActMode(a Act, combat bool) error {
	if err := checkActTable(a.Name, combat); err != nil {
		return err
	}
	if allowed, ok := playModeInputs[a.Name]; ok {
		for _, k := range a.Given {
			if !slices.Contains(allowed[combat], k) {
				return fmt.Errorf("%s does not take %q %s (it takes %s)", a.Name, k, modeName(combat), takes(allowed[combat]))
			}
		}
	}
	if !combat && a.Name == "cast" {
		for _, t := range a.Args.Targets {
			if t.DartsGiven || t.Darts != 0 {
				return fmt.Errorf("cast outside a combat takes no darts: a target is a label (%q)", t.Label)
			}
		}
	}
	return checkActDuration(a.Name, a.Args.Duration, combat)
}

// checkActModes checks each act against the table of the setup's combat flag.
func checkActModes(acts []Act, combat bool) error {
	for _, a := range acts {
		if err := checkActMode(a, combat); err != nil {
			return err
		}
	}
	return nil
}

func takes(inputs []string) string {
	if len(inputs) == 0 {
		return "no input"
	}
	return strings.Join(inputs, ", ")
}
