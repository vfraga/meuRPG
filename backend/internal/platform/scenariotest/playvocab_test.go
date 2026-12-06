package scenariotest

import (
	"slices"
	"strings"
	"testing"
)

// withExpect swaps the case's read for the given one, keeping the contrast's own.
func withExpect(read string) string {
	src := strings.Replace(playFile(goodSetup(), ``), `{"read":"result","value":"accepted"}`, read, 1)
	// The contrast keeps the read, so that no read of it is one the case lacks.
	return strings.Replace(src, `"expect":[{"read":"result","value":"refused","reason":"not_your_turn"}],"why":"w"`, `"same":true,"why":"w"`, 1)
}

// withAct swaps the case's act, and the contrast's with it, for the given one.
func withAct(act string) string {
	src := strings.Replace(playFile(goodSetup(), ``), `"act":{"end_turn":{"who":"hero"}}`, `"act":`+act, 1)
	return strings.Replace(src, `"contrast":{`, `"contrast":{"act":{"end_turn":{"who":"hero"}},`, 1)
}

func TestPlayReadsNeedTheirSelectors(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, read, want string }{
		{"hit_points without which", `{"read":"hit_points","who":"hero","value":1}`, `needs the selector "which"`},
		{"hit_points without who", `{"read":"hit_points","which":"current","value":1}`, `needs the selector "who"`},
		{"misspelled selector is not a wanted field", `{"read":"hit_points","who":"hero","whch":"current","value":1}`, `does not answer "whch"`},
		{"misspelled selector of a read that takes none", `{"read":"hit_points","who":"hero","which":"current","type":"damage-type:fire","value":1}`, `does not take the selector "type"`},
		{"damage without target", `{"read":"damage","rolled":1}`, `needs the selector "target"`},
		{"damage type misspelled", `{"read":"damage","target":"foe","type":"damage-type:fyre","rolled":1}`, "damage-type:fyre"},
		{"damage type without prefix", `{"read":"damage","target":"foe","type":"fire","rolled":1}`, `"fire" is not one of`},
		{"condition misspelled", `{"read":"condition_source","who":"foe","condition":"condition:poisonned","from":"hero"}`, "condition:poisonned"},
		{"condition missing", `{"read":"condition_source","who":"foe","from":"hero"}`, `needs the selector "condition"`},
		{"zone spell without prefix", `{"read":"zone","spell":"fireball","absent":true}`, `must start with "spell:"`},
		{"zone without spell", `{"read":"zone","absent":true}`, `needs the selector "spell"`},
		{"creature without which", `{"read":"creature","monster":"monster:azer","value":1}`, `needs the selector "which"`},
		{"creature sense without key", `{"read":"creature","monster":"monster:azer","which":"sense","value":60}`, `needs the selector "key"`},
		{"creature sense misspelled", `{"read":"creature","monster":"monster:azer","which":"sense","key":"darkvison","value":60}`, `"darkvison" is not one of`},
		{"creature speed without kind", `{"read":"creature","monster":"monster:azer","which":"speed","value":30}`, `needs the selector "kind"`},
		{"creature armor class with a key", `{"read":"creature","monster":"monster:azer","which":"armor_class","key":"darkvision","value":1}`, `does not take the selector "key"`},
		{"creature saving throw ability", `{"read":"creature","monster":"monster:azer","which":"saving_throw","ability":"luck","value":1}`, `"luck" is not one of`},
		{"creature skill without prefix", `{"read":"creature","monster":"monster:azer","which":"skill","key":"stealth","value":1}`, `"stealth" is not one of`},
		{"creature skill misspelled", `{"read":"creature","monster":"monster:azer","which":"skill","key":"skill:stelth","value":1}`, `"skill:stelth" is not one of`},
		{"count without count", `{"read":"count","who":"hero","which":"left","value":1}`, `needs the selector "count"`},
		{"count with another which", `{"read":"count","who":"hero","count":"pact_slots","which":"most","value":1}`, `"most" is not one of`},
		{"count of nothing", `{"read":"count","who":"hero","count":"gems","which":"left","value":1}`, "is none of"},
		{"count slot level ten", `{"read":"count","who":"hero","count":"spell_slots:10","which":"left","value":1}`, "spell_slots:<1 to 9>"},
		{"count pact slots with a key", `{"read":"count","who":"hero","count":"pact_slots:1","which":"left","value":1}`, "takes no key"},
		{"count hit dice of seven", `{"read":"count","who":"hero","count":"hit_dice:d7","which":"left","value":1}`, "hit_dice:d<"},
		{"count coins of iron", `{"read":"count","who":"hero","count":"coins:iron","which":"left","value":1}`, "coins:<"},
		{"count charges without key", `{"read":"count","who":"hero","count":"charges:","which":"left","value":1}`, "charges:<key>"},
		{"count resource unknown", `{"read":"count","who":"hero","count":"resource:luck","which":"left","value":1}`, "resource:<one of"},
		{"position square", `{"read":"terrain","at":[1],"wall":true}`, "is a square"},
		{"roll kind misspelled", `{"read":"roll","who":"hero","kind":"attak","faces":[1]}`, `"attak" is not one of`},
		{"roll index negative", `{"read":"roll","who":"hero","kind":"attack","index":-1,"faces":[1]}`, "whole number from 0"},
		{"who empty", `{"read":"state","who":"","value":"hurt"}`, "not empty"},
		{"change on a read with none", `{"read":"state","who":"hero","change":1}`, `does not answer "change"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := ParsePlay("rule-x", []byte(withExpect(tc.read)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q", err, tc.want)
			}
		})
	}
}

func TestPlayReadsParseWhenWhole(t *testing.T) {
	t.Parallel()
	goods := []string{
		`{"read":"hit_points","who":"hero","which":"current","change":-3}`,
		`{"read":"damage","target":"foe","type":"damage-type:fire","rolled":4,"step":"resistance","before":4,"after":2}`,
		`{"read":"creature","monster":"monster:azer","which":"sense","key":"darkvision","value":60}`,
		`{"read":"creature","monster":"monster:azer","which":"attack","name":"Claw","bonus":2,"damage":"1d4","type":"damage-type:slashing"}`,
		`{"read":"count","who":"hero","count":"spell_slots:3","which":"total","value":2}`,
		`{"read":"count","who":"hero","count":"resource:rage","which":"left","value":2}`,
		`{"read":"count","who":"hero","count":"ammunition:equipment:arrow","which":"left","value":2}`,
		`{"read":"zone","spell":"spell:fireball","owner":"hero","shape":"sphere"}`,
		`{"read":"terrain","at":[2,2],"wall":false}`,
		`{"read":"result","value":"refused","reason":"too_far"}`,
	}
	for _, g := range goods {
		if _, err := ParsePlay("rule-x", []byte(withExpect(g))); err != nil {
			t.Errorf("%s: %v", g, err)
		}
	}
}

func TestPlayReadSpecsCoverTheVocabulary(t *testing.T) {
	t.Parallel()
	for _, r := range playReads {
		if _, ok := playReadSpecs[r]; !ok {
			t.Errorf("read %s has no spec", r)
		}
	}
	if len(playReadSpecs) != len(playReads) {
		t.Errorf("%d specs for %d reads", len(playReadSpecs), len(playReads))
	}
	for r, spec := range playReadSpecs {
		for _, s := range spec.sels {
			if !slices.Contains(playSelectors, s.name) {
				t.Errorf("read %s: %s is no selector", r, s.name)
			}
		}
	}
}

func TestPlayActsRefuseInputsTheyDoNotTake(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, act, want string }{
		{"roll_mode on cast", `{"cast":{"who":"hero","spell":"spell:bless","roll_mode":"advantage"}}`, `cast does not take "roll_mode"`},
		{"weapon on stand_up", `{"stand_up":{"who":"hero","weapon":"equipment:longsword"}}`, `stand_up does not take "weapon"`},
		{"an input on undo", `{"undo":{"who":"hero"}}`, `undo does not take "who"`},
		{"an input on dawn", `{"dawn":{"seconds":1}}`, `dawn does not take "seconds"`},
		{"target on attack is fine but ally is not", `{"attack":{"who":"hero","target":"foe","weapon":"w","ally":"foe"}}`, `attack does not take "ally"`},
		{"as_ritual in a move", `{"move":{"who":"hero","to":[1,1],"as_ritual":true}}`, `move does not take "as_ritual"`},
		{"a zero is an input too", `{"end_turn":{"who":"hero","sides":0}}`, `end_turn does not take "sides"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := ParsePlay("rule-x", []byte(withAct(tc.act)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q", err, tc.want)
			}
		})
	}
}

func TestPlayActInputsCoverTheVocabulary(t *testing.T) {
	t.Parallel()
	for _, a := range append(CombatActs(), OutsideActs()...) {
		if _, ok := playActInputs[a]; !ok {
			t.Errorf("act %s has no inputs listed", a)
		}
	}
	if len(playActInputs) != len(combatActs)+len(outsideActs) {
		t.Errorf("%d acts listed for %d acts of the vocabulary", len(playActInputs), len(combatActs)+len(outsideActs))
	}
}

func TestJSONEqualIsExact(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, a, b string
		want       bool
	}{
		{"a text and a number", `"1"`, `1`, false},
		{"one text and two", `["a b"]`, `["a","b"]`, false},
		{"the same number written twice", `1`, `1.0`, true},
		{"the same list", `["a","b"]`, `[ "a" , "b" ]`, true},
		{"the same object in another order", `{"a":1,"b":2}`, `{"b":2,"a":1}`, true},
		{"true and a text", `true`, `"true"`, false},
		{"not json falls back to the bytes", `x`, `x`, true},
	}
	for _, tc := range tests {
		if got := jsonEqual([]byte(tc.a), []byte(tc.b)); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// missingRequired says what is wrong with an act that has no entry in playActRequired; undo and dawn may have none only while they take no input.
func missingRequired(act string) string {
	if _, ok := playActRequired[act]; ok {
		return ""
	}
	if act != "undo" && act != "dawn" {
		return act + " has no entry in playActRequired"
	}
	if len(playActInputs[act]) != 0 {
		return act + " takes inputs, so it needs an entry in playActRequired"
	}
	return ""
}

func TestPlayActRequiredFollowsActInputs(t *testing.T) {
	t.Parallel()
	for act, required := range playActRequired {
		for _, k := range required {
			if !slices.Contains(playActInputs[act], k) {
				t.Errorf("%s requires %q, which it does not take", act, k)
			}
		}
	}
	for act := range playActInputs {
		if msg := missingRequired(act); msg != "" {
			t.Error(msg)
		}
	}
	for act := range playActRequired {
		if _, ok := playActInputs[act]; !ok {
			t.Errorf("%s requires inputs but takes none", act)
		}
	}
}
