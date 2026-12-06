package scenariotest

import (
	"fmt"
	"strings"
	"testing"
)

// itemsSetup is a combat with two characters, only the first holding an item, and a creature.
func itemsSetup() string {
	sage := strings.Replace(strings.Replace(hero, `"hero"`, `"sage"`, 1), `[2,2]`, `[2,3]`, 1)
	h := strings.Replace(hero, `"race":"race:human"`, `"race":"race:human","magic_items":[{"key":"item:wand"}]`, 1)
	return `{"combat":true,"map":"open","order":["hero","sage","foe"],"party":[` + h + `,` + sage + `],"creatures":[` + foe + `]}`
}

func TestPlayItemCountKeysNameAnItemOfTheCharacter(t *testing.T) {
	t.Parallel()
	count := func(who, c string) string {
		return `{"read":"count","who":"` + who + `","count":"` + c + `","which":"left","value":1}`
	}
	tests := []struct{ name, read, want string }{
		{"quantity of a key the setup named", count("hero", "quantity:item:wand"), ""},
		{"charges of a key the setup named", count("hero", "charges:item:wand"), ""},
		{"quantity misspelled", count("hero", "quantity:item:wnad"), `"item:wnad" is not among the magic_items of "hero"`},
		{"charges misspelled", count("hero", "charges:item:wnad"), "is not among the magic_items"},
		{"quantity of a key given to another member", count("sage", "quantity:item:wand"), `of "sage"`},
		{"quantity of a creature", count("foe", "quantity:item:wand"), "only a character has magic items"},
		{"charges of a creature", count("foe", "charges:item:wand"), "only a character has magic items"},
	}
	for _, tc := range tests {
		src := strings.Replace(withExpect(tc.read), goodSetup(), itemsSetup(), 1)
		_, err := ParsePlay("rule-x", []byte(src))
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: error %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestPlaySkillKeysAreOfTheClosedList(t *testing.T) {
	t.Parallel()
	read := func(key string) string {
		return `{"read":"creature","monster":"monster:azer","which":"skill","key":"` + key + `","value":1}`
	}
	if _, err := ParsePlay("rule-x", []byte(withExpect(read("skill:sleight-of-hand")))); err != nil {
		t.Errorf("a skill of the list: %v", err)
	}
	if _, err := ParsePlay("rule-x", []byte(withExpect(read("skill:stelth")))); err == nil {
		t.Error("a misspelled skill parsed")
	}
	if len(PlaySkills()) != 18 {
		t.Errorf("want 18 skills, got %d", len(PlaySkills()))
	}
}

// contrastFile is a file whose case and contrast both carry the given act and setup; the contrast is the text after
// `"contrast":{`.
func contrastFile(setup, act, contrast string) string {
	return `{"row":"rule:x","rule":"r","setup":` + setup + `,"act":` + act + `,"dice":["d20:20"],
	"expect":[{"read":"result","value":"accepted"}],"contrast":{` + contrast + `}}`
}

func TestPlayContrastThatPlaysTheCaseIsRefused(t *testing.T) {
	t.Parallel()
	attack := `{"attack":{"who":"hero","target":"foe","weapon":"item:sword"}}`
	diff := `"expect":[{"read":"result","value":"refused"}],"why":"w"`
	noAttackFoe := `{"label":"foe","basic":{"hp":40,"ac":12,"speed_ft":30},"at":[3,2]}`
	rest := func(dice string) string { return `{"rest":{"kind":"short","hit_dice":` + dice + `}}` }
	tests := []struct{ name, setup, act, contrast string }{
		{"only the reads differ", goodSetup(), attack, diff},
		{"only the reads differ, same", goodSetup(), attack, `"expect":[{"read":"result","value":"refused"}],"same":true,"why":"w"`},
		{"same reads, same", goodSetup(), attack, `"same":true,"why":"w"`},
		{
			"an empty list restated in a party entry", goodSetup(), attack,
			`"setup":{"party":[` + strings.Replace(hero, `"at"`, `"conditions":[],"at"`, 1) + `]},` + diff,
		},
		{
			"an empty list restated in a step", goodSetup(), attack,
			`"act":{"attack":{"who":"hero","target":"foe","weapon":"item:sword","extras":[]}},` + diff,
		},
		{
			"an input at its zero value", goodSetup(), attack,
			`"act":{"attack":{"who":"hero","target":"foe","weapon":"item:sword","as_reaction":false}},` + diff,
		},
		{"an empty before", goodSetup(), attack, `"before":[],` + diff},
		{"a map restated with no walls", goodSetup(), attack, `"setup":{"map":{"columns":20,"rows":10,"walls":[]}},` + diff},
		{
			"a basic creature restated with no attacks", strings.Replace(goodSetup(), foe, noAttackFoe, 1), attack,
			`"setup":{"creatures":[` + strings.Replace(noAttackFoe, `"speed_ft":30`, `"speed_ft":30,"attacks":[]`, 1) + `]},` + diff,
		},
		{
			"a rest with an empty entry of hit_dice", outsideSetup(), rest(`{"hero":{"d8":1}}`),
			`"act":` + rest(`{"hero":{"d8":1},"sage":{}}`) + `,` + diff,
		},
		{
			"an empty list under a key of a map", strings.Replace(goodSetup(), `"at":[2,2]`, `"choices":{"languages":{"fixed":[]}},"at":[2,2]`, 1), attack,
			`"setup":{"party":[` + strings.Replace(hero, `"at"`, `"choices":{"languages":{"fixed":null}},"at"`, 1) + `]},` + diff,
		},
		{
			"a cast target restated with darts at zero", goodSetup(), `{"cast":{"who":"hero","spell":"spell:x","targets":["foe"]}}`,
			`"act":{"cast":{"who":"hero","spell":"spell:x","targets":[{"label":"foe","darts":0}]}},` + diff,
		},
		{"an empty spent", outsideSetup(), `{"adjust_vitals":{"who":"hero","hp":3}}`, `"act":{"adjust_vitals":{"who":"hero","hp":3,"spent":{}}},` + diff},
	}
	for _, tc := range tests {
		_, err := ParsePlay("rule-x", []byte(contrastFile(tc.setup, tc.act, tc.contrast)))
		if err == nil || !strings.Contains(err.Error(), "changes nothing of the case") {
			t.Errorf("%s: error %v", tc.name, err)
		}
	}
	// A contrast that changes one thing played still parses.
	_, err := ParsePlay("rule-x", []byte(contrastFile(goodSetup(), attack, `"dice":["d20:19"],`+diff)))
	if err != nil {
		t.Errorf("a contrast with other dice: %v", err)
	}
	_, err = ParsePlay("rule-x", []byte(contrastFile(goodSetup(), attack, `"act":{"attack":{"who":"hero","target":"foe","weapon":"item:sword","as_reaction":true}},`+diff)))
	if err != nil {
		t.Errorf("a contrast with another input: %v", err)
	}
	_, err = ParsePlay("rule-x", []byte(contrastFile(outsideSetup(), rest(`{"hero":{"d8":1}}`), `"act":`+rest(`{"hero":{"d8":1},"sage":{"d6":1}}`)+`,`+diff)))
	if err != nil {
		t.Errorf("a contrast with a non-empty entry added to a map: %v", err)
	}
}

func TestPlayActsRefuseWhatTheyCannotSend(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, setup, act, want string }{
		{"adjust_hit_points with two", goodSetup(), `{"adjust_hit_points":{"who":"hero","damage":3,"heal":2}}`, "exactly one of damage, heal and set"},
		{"adjust_hit_points with damage and set", goodSetup(), `{"adjust_hit_points":{"who":"hero","damage":3,"set":2}}`, "exactly one"},
		{"adjust_hit_points with none", goodSetup(), `{"adjust_hit_points":{"who":"hero","temp":2}}`, "exactly one"},
		{"adjust_hit_points with one", goodSetup(), `{"adjust_hit_points":{"who":"hero","heal":2}}`, ""},
		{"adjust_hit_points with a zero damage", goodSetup(), `{"adjust_hit_points":{"who":"hero","damage":0}}`, ""},
		{"ready with a pact slot", goodSetup(), `{"ready":{"who":"hero","trigger":"t","kind":"spell","spell":"spell:x","slot":{"level":1,"pact":true}}}`, "no pact"},
		{"ready with a Pact slot", goodSetup(), `{"ready":{"who":"hero","trigger":"t","kind":"spell","spell":"spell:x","slot":{"level":1,"Pact":true}}}`, "no pact"},
		{"ready with a pact slot at false", goodSetup(), `{"ready":{"who":"hero","trigger":"t","kind":"spell","spell":"spell:x","slot":{"level":1,"pact":false}}}`, ""},
		{"ready with a slot level", goodSetup(), `{"ready":{"who":"hero","trigger":"t","kind":"spell","spell":"spell:x","slot":{"level":1}}}`, ""},
		{"cast outside with darts", outsideSetup(), `{"cast":{"who":"hero","spell":"spell:x","targets":[{"label":"hero","darts":2}]}}`, "no darts"},
		{"cast outside with darts at zero", outsideSetup(), `{"cast":{"who":"hero","spell":"spell:x","targets":[{"label":"hero","darts":0}]}}`, "no darts"},
		{"cast outside with a label", outsideSetup(), `{"cast":{"who":"hero","spell":"spell:x","targets":["hero"]}}`, ""},
		{"cast in a combat with darts", goodSetup(), `{"cast":{"who":"hero","spell":"spell:x","targets":[{"label":"foe","darts":2}]}}`, ""},
	}
	for _, tc := range tests {
		_, err := ParsePlay("rule-x", []byte(actFile(tc.setup, tc.act)))
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: error %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestPlayDurationFieldsBelongToTheirKind(t *testing.T) {
	t.Parallel()
	add := func(d string) string {
		return `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":` + d + `}}`
	}
	tests := []struct{ name, setup, act, want string }{
		{"rounds on until_dismissed in a combat", goodSetup(), add(`{"kind":"until_dismissed","rounds":3}`), "rounds count a duration of kind rounds"},
		{"rounds on concentration in a combat", goodSetup(), add(`{"kind":"concentration","rounds":3}`), "rounds count"},
		{"anchor on until_dismissed in a combat", goodSetup(), add(`{"kind":"until_dismissed","anchor":"hero"}`), "an anchor belongs to"},
		{"anchor on concentration in a combat", goodSetup(), add(`{"kind":"concentration","anchor":"hero"}`), "an anchor belongs to"},
		{"anchor on until_end_of_turn_of in a combat", goodSetup(), add(`{"kind":"until_end_of_turn_of","anchor":"foe"}`), ""},
		{"seconds on until_dismissed outside", outsideSetup(), add(`{"kind":"until_dismissed","seconds":60}`), "seconds count a duration of kind rounds"},
		{"seconds on long_rest outside", outsideSetup(), add(`{"kind":"long_rest","seconds":60}`), "seconds count"},
		{"seconds on rounds outside", outsideSetup(), add(`{"kind":"rounds","seconds":60}`), ""},
		{"rounds on rounds in a combat", goodSetup(), add(`{"kind":"rounds","rounds":3}`), ""},
	}
	for _, tc := range tests {
		_, err := ParsePlay("rule-x", []byte(actFile(tc.setup, tc.act)))
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: error %v, want %q", tc.name, err, tc.want)
		}
	}
}

// readSelector is a value the selector of a read accepts.
func readSelector(s selSpec) string {
	switch {
	case len(s.set) > 0:
		return `"` + s.set[0] + `"`
	case s.prefix != "":
		return `"` + s.prefix + `x"`
	case s.name == "at" || s.name == "to":
		return `[1,1]`
	case s.name == "monster":
		return `"monster:azer"`
	case s.name == "count":
		return `"pact_slots"`
	}
	return `"hero"`
}

func TestPlayChangeBelongsToTheReadsOfANumberTheActCanChange(t *testing.T) {
	t.Parallel()
	accepts := map[string]bool{
		"hit_points": true, "attacks_left": true, "movement": true, "exhaustion": true, "speed": true, "count": true,
		"death_saves": true,
	}
	for name, spec := range playReadSpecs {
		read := `{"read":"` + name + `"`
		for _, s := range spec.sels {
			if !s.opt {
				read += `,"` + s.name + `":` + readSelector(s)
			}
		}
		_, err := ParsePlay("rule-x", []byte(withExpect(read+`,"change":1}`)))
		switch {
		case accepts[name] && err != nil:
			t.Errorf("change on %s: %v", name, err)
		case !accepts[name] && (err == nil || !strings.Contains(err.Error(), `does not answer "change"`)):
			t.Errorf("change on %s: error %v", name, err)
		}
	}
	for name := range accepts {
		if _, ok := playReadSpecs[name]; !ok {
			t.Errorf("%s is no read", name)
		}
	}
}

func TestPlayBeforeStepsNameTheirStep(t *testing.T) {
	t.Parallel()
	const dawn = `{"dawn":{}}`
	tests := []struct{ name, setup, act, bad, good, reason string }{
		{
			"darts outside a combat", outsideSetup(), dawn, `{"cast":{"who":"hero","spell":"spell:x","targets":[{"label":"hero","darts":2}]}}`, dawn,
			"darts",
		},
		{
			"concentration with rounds in a combat", goodSetup(), "", `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"concentration","rounds":3}}}`,
			`{"end_turn":{"who":"hero"}}`, "rounds",
		},
		{"rest in a combat", goodSetup(), "", `{"rest":{"kind":"long"}}`, `{"end_turn":{"who":"hero"}}`, "rest"},
		{"a label not in the setup", goodSetup(), "", `{"end_turn":{"who":"ghost"}}`, `{"end_turn":{"who":"hero"}}`, `names "ghost", which is no label of the setup`},
	}
	for _, tc := range tests {
		for step, steps := range []string{tc.bad + `,` + tc.good, tc.good + `,` + tc.bad} {
			src := playFile(tc.setup, ``)
			if tc.act != "" {
				src = actFile(tc.setup, tc.act)
			}
			src = strings.Replace(src, `"act":`, `"before":[`+steps+`],"act":`, 1)
			_, err := ParsePlay("rule-x", []byte(src))
			prefix := fmt.Sprintf("before: step %d: ", step+1)
			if err == nil || !strings.Contains(err.Error(), prefix) || !strings.Contains(err.Error(), tc.reason) {
				t.Errorf("%s: error %v, want %q and %q", tc.name, err, prefix, tc.reason)
			}
		}
	}
}
