package scenariotest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const playDir = "../../play/testdata/scenarios"

// playFamilyName is the CamelCase name of a family folder, as the top-level test is named.
func playFamilyName(family string) string {
	var b strings.Builder
	for _, part := range strings.Split(family, "-") {
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}

// playFamilyFolders reads the family folders of the play scenarios and parses each folder that holds files.
// A folder that is not one of PlayFamilies fails.
func playFamilyFolders(t *testing.T) map[string][]PlayFile {
	t.Helper()
	entries, err := os.ReadDir(playDir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]PlayFile{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		family := e.Name()
		if !slices.Contains(PlayFamilies, family) {
			t.Errorf("%s/%s is not one of the families %v", playDir, family, PlayFamilies)
			continue
		}
		files, err := LoadPlay(filepath.Join(playDir, family))
		if err != nil {
			t.Fatalf("%s: %v", family, err)
		}
		if len(files) > 0 {
			out[family] = files
		}
	}
	return out
}

func TestPlayFilesParse(t *testing.T) {
	t.Parallel()
	for family, files := range playFamilyFolders(t) {
		for _, f := range files {
			if len(f.Scenarios) == 0 {
				t.Errorf("%s/%s: no scenario", family, f.Name)
			}
		}
	}
}

// TestPlayScenariosTieToManifest ties each family's files to the manifest rows that name its top-level test.
func TestPlayScenariosTieToManifest(t *testing.T) {
	t.Parallel()
	rows, err := ReadManifest(rulesDir + "/srd51/coverage")
	if err != nil {
		t.Fatal(err)
	}
	for family, files := range playFamilyFolders(t) {
		for _, p := range Problems(PlayRows(files), rows, "TestPlayScenarios"+playFamilyName(family)) {
			t.Errorf("%s: %s", family, p)
		}
	}
}

func TestPlayFamilyName(t *testing.T) {
	t.Parallel()
	for family, want := range map[string]string{"combat": "Combat", "outside-combat": "OutsideCombat", "map": "Map"} {
		if got := playFamilyName(family); got != want {
			t.Errorf("%s: %s, want %s", family, got, want)
		}
	}
}

const (
	hero = `{"label":"hero","classes":[{"class":"class:fighter","level":1}],"race":"race:human","at":[2,2]}`
	foe  = `{"label":"foe","basic":{"hp":40,"ac":12,"speed_ft":30,"attacks":[{"name":"Claw","bonus":2,"dice":"1d4","damage_bonus":0,"type":"damage-type:slashing","range_ft":5}]},"at":[3,2]}`
)

// playFile builds a one-scenario file around a setup, an act, dice and expects.
func playFile(setup, extra string) string {
	return `{"row":"rule:x","rule":"r","setup":` + setup + `,"act":{"end_turn":{"who":"hero"}},"dice":["d20:20"],
	"expect":[{"read":"result","value":"accepted"}],
	"contrast":{"dice":["d20:19"],"expect":[{"read":"result","value":"refused","reason":"not_your_turn"}],"why":"w"}` + extra + `}`
}

func goodSetup() string {
	return `{"combat":true,"map":"open","order":["hero","foe"],"party":[` + hero + `],"creatures":[` + foe + `]}`
}

func TestPlayParseGood(t *testing.T) {
	t.Parallel()
	f, err := ParsePlay("rule-x", []byte(playFile(goodSetup(), `,"unread":["u"],"notes":"n"`)))
	if err != nil {
		t.Fatal(err)
	}
	s := f.Scenarios[0]
	if f.Row != "rule:x" || s.Name != "rule-x" || s.Case.Setup.Map.Columns != 20 || s.Case.Setup.Map.Rows != 10 {
		t.Errorf("unexpected file %+v", f)
	}
	if s.Case.Act.Name != "end_turn" || s.Case.Act.Args.Who != "hero" || s.Case.Dice[0] != (Die{Sides: 20, Face: 20}) {
		t.Errorf("act or dice: %+v", s.Case)
	}
	if got := s.Contrast.Expect[0].Want["reason"]; string(got) != `"not_your_turn"` || s.Contrast.Act.Name != "end_turn" {
		t.Errorf("contrast: %+v", s.Contrast)
	}
	if len(s.Unread) != 1 || s.Notes != "n" {
		t.Errorf("unread %v notes %q", s.Unread, s.Notes)
	}
}

func TestPlayCasesAreNamedAndInherit(t *testing.T) {
	t.Parallel()
	one := `{"setup":` + goodSetup() + `,"act":{"end_turn":{"who":"hero"}},"expect":[{"read":"result","value":"accepted"}],
	"contrast":{"dice":["d20:19"],"expect":[{"read":"result","value":"refused"}],"why":"w"}}`
	f, err := ParsePlay("rule-x", []byte(`{"row":"rule:x","rule":"r","cases":[`+one+`,`+one+`],"notes":"n"}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Scenarios) != 2 || f.Scenarios[1].Name != "rule-x/case-2" || f.Scenarios[0].Notes != "n" || f.Scenarios[0].Rule != "r" {
		t.Errorf("cases: %+v", f.Scenarios)
	}
}

func TestPlayMerge(t *testing.T) {
	t.Parallel()
	raw := `{"row":"rule:x","rule":"r","setup":` + goodSetup() + `,"before":[{"end_turn":{"who":"foe"}}],
	"act":{"end_turn":{"who":"hero"}},"dice":["d20:20"],"expect":[{"read":"result","value":"accepted"}],
	"contrast":{"setup":{"map":null,"order":["foe","hero"],"party":[{"label":"hero","armor":null,"classes":[{"class":"class:fighter","level":1}],"race":"race:human"}],"creatures":[{"label":"foe","monster":"monster:azer"}]},
	"before":null,"dice":["d20:1"],"expect":[{"read":"result","value":"refused"}],"why":"w"}}`
	f, err := ParsePlay("rule-x", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	s := f.Scenarios[0]
	if s.Case.Setup.Map == nil || len(s.Case.Before) != 1 || s.Case.Dice[0].Face != 20 {
		t.Errorf("the case changed: %+v", s.Case)
	}
	c := s.Contrast
	if c.Setup.Map != nil || len(c.Before) != 0 || c.Dice[0].Face != 1 || c.Setup.Order[0] != "foe" || c.Setup.Creatures[0].Monster != "monster:azer" {
		t.Errorf("the contrast: %+v", c)
	}
	if c.Act.Name != "end_turn" || len(c.Setup.Party) != 1 || c.Setup.Party[0].At != nil {
		t.Errorf("what the contrast did not name must stay, and a restated entry is whole: %+v", c)
	}
}

func TestPlayRefusesBadInput(t *testing.T) {
	t.Parallel()
	partyWith := func(extra string) string {
		return `{"combat":true,"map":"open","order":["hero","foe"],"party":[` + strings.Replace(hero, `"at":[2,2]`, `"at":[2,2]`+extra, 1) + `],"creatures":[` + foe + `]}`
	}
	longName := strings.Repeat("a", 31)
	tests := []struct{ name, src, want string }{
		{"unknown field", playFile(goodSetup(), `,"surprise":1`), "unknown field surprise"},
		{"unknown setup field", playFile(strings.Replace(goodSetup(), `"combat":true`, `"combat":true,"light":1`, 1), ``), "unknown field"},
		{"unknown party field", playFile(partyWith(`,"luck":1`), ``), "unknown field"},
		{"level up", playFile(partyWith(`,"level_up_to":"x"`), ``), "level_up_to"},
		{"no combat", playFile(strings.Replace(goodSetup(), `"combat":true,`, ``, 1), ``), "combat is required"},
		{"no party", playFile(`{"combat":true,"order":[],"party":[]}`, ``), "no party"},
		{"combat false with creatures", playFile(`{"combat":false,"party":[`+strings.Replace(hero, `,"at":[2,2]`, ``, 1)+`],"creatures":[`+foe+`]}`, ``), "need combat true"},
		{"combat false with order", playFile(`{"combat":false,"order":["hero"],"party":[`+strings.Replace(hero, `,"at":[2,2]`, ``, 1)+`]}`, ``), "order is absent"},
		{"order misses one", playFile(strings.Replace(goodSetup(), `["hero","foe"]`, `["hero"]`, 1), ``), "names 1 of the 2"},
		{"order repeats one", playFile(strings.Replace(goodSetup(), `["hero","foe"]`, `["hero","hero"]`, 1), ``), "twice"},
		{"order names a stranger", playFile(strings.Replace(goodSetup(), `["hero","foe"]`, `["hero","ghost"]`, 1), ``), "no combatant"},
		{"duplicate label", playFile(strings.Replace(goodSetup(), `"label":"foe"`, `"label":"hero"`, 1), ``), "not unique"},
		{"label too long", playFile(strings.Replace(strings.Replace(goodSetup(), `"foe"`, `"`+strings.Repeat("b", 37)+`"`, 2), `"label":"foe"`, `"label":"`+strings.Repeat("b", 37)+`"`, 1), ``), "at most 36"},
		{"bestiary label too long", playFile(`{"combat":true,"map":"open","order":["hero","`+longName+`"],"party":[`+hero+`],"creatures":[{"label":"`+longName+`","monster":"monster:azer","at":[3,2]}]}`, ``), "at most 30"},
		{"numbered copy", playFile(strings.ReplaceAll(goodSetup(), `"foe"`, `"hero 2"`), ``), "and a number"},
		{"map needs at", playFile(strings.Replace(goodSetup(), `,"at":[2,2]`, ``, 1), ``), "at is required"},
		{"at without map", playFile(strings.Replace(goodSetup(), `"map":"open",`, ``, 1), ``), "forbidden without a map"},
		{"at outside the grid", playFile(strings.Replace(goodSetup(), `[2,2]`, `[20,2]`, 1), ``), "outside the 20 by 10 grid"},
		{"creature with both", playFile(strings.Replace(goodSetup(), `"at":[3,2]}`, `"at":[3,2],"monster":"monster:azer"}`, 1), ``), "exactly one of monster and basic"},
		{"creature with neither", playFile(`{"combat":true,"map":"open","order":["hero","foe"],"party":[`+hero+`],"creatures":[{"label":"foe","at":[3,2]}]}`, ``), "exactly one"},
		{"bad side", playFile(strings.Replace(goodSetup(), `"at":[3,2]}`, `"at":[3,2],"side":"ally"}`, 1), ``), "side"},
		{"hp out of range", playFile(strings.Replace(goodSetup(), `"hp":40`, `"hp":10000`, 1), ``), "hp 10000"},
		{"attack die", playFile(strings.Replace(goodSetup(), `"1d4"`, `"1d20"`, 1), ``), "1 to 20 dice of 4, 6, 8, 10 or 12"},
		{"attack field missing", playFile(strings.Replace(goodSetup(), `"damage_bonus":0,`, ``, 1), ``), "damage_bonus is required"},
		{"basic hp missing", playFile(strings.Replace(goodSetup(), `"hp":40,`, ``, 1), ``), "hp is required"},
		{"bad condition", playFile(partyWith(`,"conditions":["condition:exhaustion"]`), ``), "condition"},
		{"bad exhaustion", playFile(partyWith(`,"exhaustion":7`), ``), "exhaustion 7"},
		{"carries without map", playFile(`{"combat":false,"party":[`+strings.Replace(hero, `,"at":[2,2]`, `,"carries":"light:torch"`, 1)+`]}`, ``), "carries needs a map"},
		{"bad light", playFile(partyWith(`,"carries":"light:sun"`), ``), "carries"},
		{"bad map shorthand", playFile(strings.Replace(goodSetup(), `"open"`, `"wide"`, 1), ``), "shorthand"},
		{"map columns", playFile(strings.Replace(goodSetup(), `"map":"open"`, `"map":{"columns":3,"rows":3}`, 1), ``), "columns 3"},
		{"bad cover", playFile(strings.Replace(goodSetup(), `"map":"open"`, `"map":{"columns":20,"rows":10,"cover":[{"at":[1,1],"degree":"full"}]}`, 1), ``), "cover degree"},
		{"bad lamp", playFile(strings.Replace(goodSetup(), `"map":"open"`, `"map":{"columns":20,"rows":10,"lights":[{"at":[1,1],"bright_ft":0,"dim_ft":0}]}`, 1), ``), "has a radius"},
		{"bad table rule", playFile(strings.Replace(goodSetup(), `"combat":true`, `"combat":true,"table_rules":{"critical":"triple"}`, 1), ``), "table_rules.critical"},
		{"read names a stranger", strings.Replace(playFile(goodSetup(), ``), `"read":"result","value":"accepted"`, `"read":"hit_points","who":"ghost","which":"current","value":1`, 1), "read hit_points names"},
		{"hit die of seven sides", playFile(partyWith(`,"spent":{"hit_dice":{"d7":1}}`), ``), "hit_dice key"},
		{"unknown act", strings.Replace(playFile(goodSetup(), ``), `"end_turn"`, `"dance"`, 1), "no act of the vocabulary"},
		{"act with two keys", strings.Replace(playFile(goodSetup(), ``), `"act":{"end_turn":{"who":"hero"}}`, `"act":{"end_turn":{},"undo":{}}`, 1), "one key"},
		{"act with unknown input", strings.Replace(playFile(goodSetup(), ``), `"who":"hero"`, `"whom":"hero"`, 1), "does not take"},
		{"act names a stranger", strings.Replace(playFile(goodSetup(), ``), `"who":"hero"`, `"who":"ghost"`, 1), "no label of the setup"},
		{"no act", strings.Replace(playFile(goodSetup(), ``), `"act":{"end_turn":{"who":"hero"}},`, ``, 1), "no act"},
		{"bad die", strings.Replace(playFile(goodSetup(), ``), `"d20:20"`, `"d20:21"`, 1), "from 1 to the sides"},
		{"die form", strings.Replace(playFile(goodSetup(), ``), `"d20:20"`, `"20"`, 1), "want d<sides>:<face>"},
		{"unknown read", strings.Replace(playFile(goodSetup(), ``), `"read":"result","value":"accepted"`, `"read":"outcome","value":"accepted"`, 1), "no read of the vocabulary"},
		{"read wants nothing", strings.Replace(playFile(goodSetup(), ``), `"read":"result","value":"accepted"`, `"read":"result","who":"hero"`, 1), "wants nothing"},
		{"no contrast", `{"row":"rule:x","setup":` + goodSetup() + `,"act":{"end_turn":{"who":"hero"}},"expect":[{"read":"result","value":"accepted"}]}`, "no contrast"},
		{"no why", strings.Replace(playFile(goodSetup(), ``), `,"why":"w"`, ``, 1), "no why"},
		{"contrast changes no read", strings.Replace(playFile(goodSetup(), ``), `"value":"refused","reason":"not_your_turn"`, `"value":"accepted"`, 1), "no read differs"},
		{"contrast changes nothing", strings.Replace(playFile(goodSetup(), ``), `"dice":["d20:19"],"expect":[{"read":"result","value":"refused","reason":"not_your_turn"}],"why":"w"`, `"act":{"end_turn":{"who":"hero"}},"dice":["d20:20"],"expect":[{"read":"result","value":"accepted"}],"why":"w"`, 1), "changes nothing of the case"},
		{"contrast names no field", strings.Replace(playFile(goodSetup(), ``), `"contrast":{`, `"contrast":{"setup":{"light":null},`, 1), "no field of a setup"},
		{"cases and a scenario", `{"row":"rule:x","setup":` + goodSetup() + `,"cases":[{}]}`, "both cases"},
		{"contrast whose only new read the case lacks", strings.Replace(playFile(goodSetup(), ``), `"expect":[{"read":"result","value":"refused","reason":"not_your_turn"}]`, `"expect":[{"read":"result","value":"accepted"},{"read":"defeated","who":"foe","value":true}]`, 1), "no read differs"},
		{"two expect keys", strings.Replace(playFile(goodSetup(), ``), `"dice":["d20:20"],`, `"dice":["d20:20"],"expect":[],`, 1), "the key \"expect\" is repeated"},
		{"a key repeated in a nested object", strings.Replace(playFile(goodSetup(), ``), `"who":"hero"}}`, `"who":"hero","who":"hero"}}`, 1), "the key \"who\" is repeated"},
		{"a key repeated in an array of objects", strings.Replace(playFile(goodSetup(), ``), `"label":"foe"`, `"label":"foe","label":"foe"`, 1), "the key \"label\" is repeated"},
		{"a key repeated in another letter case", actFile(goodSetup(), `{"ready":{"who":"hero","trigger":"t","kind":"spell","spell":"spell:x","slot":{"level":1,"pact":true,"Pact":false}}}`), "is repeated"},
		{"a key repeated in the folded letter case of a long s", strings.Replace(playFile(goodSetup(), ``), `"label":"foe"`, `"label":"foe","side":"enemy","\u017fide":"enemy"`, 1), "is repeated"},
		{"two labels that differ in letter case", playFile(strings.Replace(goodSetup(), `"label":"foe"`, `"label":"Hero"`, 1), ``), "differ only in letter case"},
		{"combat false with surprised and no creatures", playFile(`{"combat":false,"surprised":["hero"],"party":[`+strings.Replace(hero, `,"at":[2,2]`, ``, 1)+`]}`, ``), "need combat true"},
		{
			"a roll contrast that adds a field only it wants",
			withExpects(`{"read":"roll","who":"hero","kind":"attack","outcome":"hit"}`, `{"read":"roll","who":"hero","kind":"attack","outcome":"hit","total":21}`), "no read differs",
		},
		{
			"a read listed twice with one field of two values",
			withExpects(`{"read":"damage","target":"foe","amount":5},{"read":"damage","target":"foe","amount":6}`, `{"read":"result","value":"refused"}`), "wants \"amount\" with two values",
		},
		{"result reason without value", withExpects(`{"read":"result","value":"accepted"}`, `{"read":"result","reason":"x"}`), "wants value"},
		{"result reason beside accepted", withExpects(`{"read":"result","value":"accepted"}`, `{"read":"result","value":"accepted","reason":"x"}`), "only beside"},
		{"same contrast with a result reason and no value", strings.Replace(withExpects(`{"read":"result","value":"accepted"}`, `{"read":"result","reason":"not_your_turn"}`), `"why":"w"`, `"same":true,"why":"w"`, 1), "wants value"},
		{
			"an unnamed index and index 0 on one side",
			withExpects(`{"read":"roll","who":"hero","kind":"attack","outcome":"hit"},{"read":"roll","who":"hero","kind":"attack","index":0,"outcome":"miss"}`, `{"read":"result","value":"refused"}`), "two values",
		},
		{"index null", withExpects(`{"read":"roll","who":"hero","kind":"attack","index":null,"outcome":"hit"}`, `{"read":"result","value":"refused"}`), "index is a whole number"},
		{"index a string", withExpects(`{"read":"roll","who":"hero","kind":"attack","index":"0","outcome":"hit"}`, `{"read":"result","value":"refused"}`), "index is a whole number"},
		{"index on an initiative roll", withExpects(`{"read":"roll","who":"hero","kind":"initiative","index":0,"modifier":1}`, `{"read":"result","value":"refused"}`), "takes no index"},
		{"a field an attack roll never answers", withExpects(`{"read":"roll","who":"hero","kind":"attack","dc":15}`, `{"read":"result","value":"refused"}`), `does not answer "dc"`},
		{"a field a saving throw never answers", withExpects(`{"read":"roll","who":"hero","kind":"saving_throw","successes":1}`, `{"read":"result","value":"refused"}`), `does not answer "successes"`},
		{"a field an ability check never answers", withExpects(`{"read":"roll","who":"hero","kind":"ability_check","outcome":"hit"}`, `{"read":"result","value":"refused"}`), `does not answer "outcome"`},
		{"a field an initiative roll never answers", withExpects(`{"read":"roll","who":"hero","kind":"initiative","total":5}`, `{"read":"result","value":"refused"}`), `does not answer "total"`},
		{"a field a death save never answers", withExpects(`{"read":"roll","who":"hero","kind":"death_save","mode":"normal"}`, `{"read":"result","value":"refused"}`), `does not answer "mode"`},
		{"an untyped damage read wanting step", withExpects(`{"read":"damage","target":"foe","step":"resistance"}`, `{"read":"result","value":"refused"}`), `does not answer "step"`},
		{"an untyped damage read wanting flat", withExpects(`{"read":"damage","target":"foe","flat":2}`, `{"read":"result","value":"refused"}`), `does not answer "flat"`},
		{"an untyped damage read wanting before", withExpects(`{"read":"damage","target":"foe","before":10}`, `{"read":"result","value":"refused"}`), `does not answer "before"`},
		{"an untyped damage read wanting after", withExpects(`{"read":"damage","target":"foe","after":5}`, `{"read":"result","value":"refused"}`), `does not answer "after"`},
		{"index a half", withExpects(`{"read":"roll","who":"hero","kind":"attack","index":0.5,"outcome":"hit"}`, `{"read":"result","value":"refused"}`), "index is a whole number"},
		{"terrain at the column past the grid", withExpects(`{"read":"terrain","at":[20,0],"wall":true},{"read":"result","value":"accepted"}`, `{"read":"result","value":"refused"}`), "outside the 20 by 10 grid"},
		{"move_cost to the row past the grid", withExpects(`{"read":"move_cost","who":"hero","to":[0,10],"cost":5},{"read":"result","value":"accepted"}`, `{"read":"result","value":"refused"}`), "outside the 20 by 10 grid"},
		{
			"a zone owner named by the contrast only",
			withExpects(`{"read":"zone","spell":"spell:x","shape":"sphere"},{"read":"result","value":"accepted"}`, `{"read":"zone","spell":"spell:x","owner":"foe","shape":"cube"},{"read":"result","value":"refused"}`), "an owner on both sides or on neither",
		},
		{
			"a zone without an owner read by the case only",
			withExpects(`{"read":"zone","spell":"spell:x","shape":"sphere"},{"read":"zone","spell":"spell:x","owner":"foe","shape":"sphere"},{"read":"result","value":"accepted"}`, `{"read":"zone","spell":"spell:x","owner":"foe","shape":"cube"},{"read":"result","value":"refused"}`), "an owner on both sides or on neither",
		},
		{"refused empty", withExpects(`{"read":"move_cost","who":"hero","to":[3,2],"refused":""}`, `{"read":"result","value":"refused"}`), "refused takes a text"},
		{"absent without a type is no damage field", withExpects(`{"read":"damage","target":"foe","absent":true}`, `{"read":"result","value":"refused"}`), `does not answer "absent"`},
		{"amount with a type", withExpects(`{"read":"damage","target":"foe","type":"damage-type:fire","amount":5}`, `{"read":"result","value":"refused"}`), `does not answer "amount"`},
		{"absent null", withExpects(`{"read":"damage","target":"foe","type":"damage-type:fire","absent":null}`, `{"read":"result","value":"refused"}`), "absent takes only true"},
		{"absent false", withExpects(`{"read":"zone","spell":"spell:x","absent":false}`, `{"read":"result","value":"refused"}`), "absent takes only true"},
		{"refused null", withExpects(`{"read":"move_cost","who":"hero","to":[3,2],"refused":null}`, `{"read":"result","value":"refused"}`), "refused takes a text"},
		{
			"a same contrast sharing a read but no field",
			strings.Replace(withExpects(`{"read":"roll","who":"hero","kind":"attack","outcome":"hit"}`, `{"read":"roll","who":"hero","kind":"attack","total":21}`), `"why":"w"`, `"same":true,"why":"w"`, 1), "shares no read",
		},
		{"no row", strings.Replace(playFile(goodSetup(), ``), `"row":"rule:x",`, ``, 1), "no row"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := ParsePlay("rule-x", []byte(tc.src))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q", err, tc.want)
			}
		})
	}
}

func TestPlaySameNeedsEqualReads(t *testing.T) {
	t.Parallel()
	same := strings.Replace(playFile(goodSetup(), ``), `"expect":[{"read":"result","value":"refused","reason":"not_your_turn"}],"why":"w"`, `"same":true,"why":"w"`, 1)
	if _, err := ParsePlay("rule-x", []byte(same)); err != nil {
		t.Errorf("a same contrast with its reads inherited: %v", err)
	}
	bad := strings.Replace(playFile(goodSetup(), ``), `"why":"w"`, `"same":true,"why":"w"`, 1)
	if _, err := ParsePlay("rule-x", []byte(bad)); err == nil || !strings.Contains(err.Error(), "same is true") {
		t.Errorf("same with other reads: %v", err)
	}
	onlyAbsent := `{"read":"damage","target":"foe","type":"damage-type:fire","absent":true}`
	shared := strings.Replace(withExpects(onlyAbsent, onlyAbsent), `"why":"w"`, `"same":true,"why":"w"`, 1)
	if _, err := ParsePlay("rule-x", []byte(shared)); err != nil {
		t.Errorf("a same contrast sharing only the absent form: %v", err)
	}
	strangers := withExpects(`{"read":"result","value":"accepted"}`, `{"read":"defeated","who":"foe","value":true}`)
	strangers = strings.Replace(strangers, `"why":"w"`, `"same":true,"why":"w"`, 1)
	if _, err := ParsePlay("rule-x", []byte(strangers)); err == nil || !strings.Contains(err.Error(), "shares no read") {
		t.Errorf("same with no read of the case's: %v", err)
	}
}

func TestPlayActInputs(t *testing.T) {
	t.Parallel()
	src := `{"row":"rule:x","setup":` + goodSetup() + `,
	"before":[{"cast":{"who":"hero","spell":"spell:magic-missile","slot":{"level":1},"targets":["foe",{"label":"foe","darts":2}]}},
	 {"attack":{"who":"hero","target":"foe","weapon":"equipment:longsword","extras":["sneak-attack",{"key":"divine-smite","slot":{"level":1}}]}},
	 {"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"until_start_of_turn_of","anchor":"hero"}}},{"undo":{}}],
	"act":{"move":{"who":"hero","to":[3,3],"jump":"high","height_dft":30}},"dice":[],
	"expect":[{"read":"damage","target":"foe","type":"damage-type:fire","absent":true},{"read":"roll","who":"hero","kind":"attack","index":1,"faces":[3]}],
	"contrast":{"act":{"stand_up":{"who":"hero"}},"expect":[{"read":"damage","target":"foe","type":"damage-type:fire","rolled":4}],"why":"w"}}`
	f, err := ParsePlay("rule-x", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	s := f.Scenarios[0]
	cast := s.Case.Before[0].Args
	if cast.Slot.Level != 1 || cast.Targets[0].Label != "foe" || cast.Targets[1].Darts != 2 {
		t.Errorf("cast: %+v", cast)
	}
	if ex := s.Case.Before[1].Args.Extras; ex[0].Key != "sneak-attack" || ex[1].Key != "divine-smite" || ex[1].Slot.Level != 1 {
		t.Errorf("extras: %+v", ex)
	}
	if e := s.Case.Expect[1]; e.Sel["kind"] != "attack" || e.Sel["index"] != float64(1) || string(e.Want["faces"]) != "[3]" {
		t.Errorf("expect: %+v", e)
	}
}

func TestPlayExpectsDiffer(t *testing.T) {
	t.Parallel()
	list := func(reads ...string) []PlayExpect {
		out := make([]PlayExpect, len(reads))
		for i, r := range reads {
			if err := json.Unmarshal([]byte(r), &out[i]); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	const (
		hit      = `{"read":"roll","who":"hero","kind":"attack","outcome":"hit"}`
		hitTotal = `{"read":"roll","who":"hero","kind":"attack","outcome":"hit","total":21}`
		amount5  = `{"read":"damage","target":"foe","amount":5}`
		rolled3  = `{"read":"damage","target":"foe","rolled":3}`
		rolled4  = `{"read":"damage","target":"foe","rolled":4}`
		rolledF  = `{"read":"damage","target":"foe","type":"damage-type:fire","rolled":4}`
		absent   = `{"read":"damage","target":"foe","type":"damage-type:fire","absent":true}`
		amount6  = `{"read":"damage","target":"foe","amount":6}`
		rollOne  = `{"read":"roll","who":"hero","kind":"attack","outcome":"hit"}`
		rollNegZ = `{"read":"roll","who":"hero","kind":"attack","index":-0,"outcome":"miss"}`
		acOne    = `{"read":"armor_class","who":"hero","which":"compared","value":12}`
		acZero   = `{"read":"armor_class","who":"hero","which":"compared","index":0,"value":13}`
		rollZero = `{"read":"roll","who":"hero","kind":"attack","index":0,"outcome":"miss"}`
		cost     = `{"read":"move_cost","who":"hero","to":[3,2],"cost":5}`
		refused  = `{"read":"move_cost","who":"hero","to":[3,2],"refused":"wall"}`
		costZero = `{"read":"move_cost","who":"hero","to":[0,2],"cost":5}`
		costNegZ = `{"read":"move_cost","who":"hero","to":[-0,2],"cost":10}`
	)
	forms := []struct {
		name       string
		base, over []PlayExpect
		want       bool
	}{
		{"a field only the contrast wants", list(hit), list(hitTotal), false},
		{"a field only the case wants", list(hitTotal), list(hit), false},
		{"a read listed twice, the second compared", list(amount5, rolled3), list(rolled4), true},
		{"a read listed twice, the first compared", list(amount5, rolled3), list(amount5), false},
		{"a read listed twice on both sides", list(amount5, rolled3), list(rolled3, amount5), false},
		{"the absent form against another", list(absent), list(rolledF), true},
		{"a read listed twice, the first differs", list(amount5, rolled3), list(amount6), true},
		{"an unnamed index against index 0", list(rollOne), list(rollZero), true},
		{"an unnamed index against index -0", list(rollOne), list(rollNegZ), true},
		{"an unnamed armor class index against index 0", list(acOne), list(acZero), true},
		{"the absent form on both", list(absent), list(absent), false},
		{"the refused form against a cost", list(cost), list(refused), true},
		{"a square of 0 against a square of -0", list(costZero), list(costNegZ), true},
	}
	for _, tc := range forms {
		if got := expectsDiffer(tc.base, tc.over); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	read := func(who, want string) PlayExpect {
		return PlayExpect{Read: "hit_points", Sel: map[string]any{"who": who}, Want: map[string]json.RawMessage{"value": json.RawMessage(want)}}
	}
	tests := []struct {
		name       string
		base, over []PlayExpect
		want       bool
	}{
		{"the same read with the same value", []PlayExpect{read("a", "1")}, []PlayExpect{read("a", "1")}, false},
		{"the same read with another value", []PlayExpect{read("a", "1")}, []PlayExpect{read("a", "2")}, true},
		{"a read the case lacks", []PlayExpect{read("a", "1")}, []PlayExpect{read("a", "1"), read("b", "1")}, false},
		{"a read the case lacks beside one that differs", []PlayExpect{read("a", "1")}, []PlayExpect{read("a", "2"), read("b", "1")}, true},
	}
	for _, tc := range tests {
		if got := expectsDiffer(tc.base, tc.over); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// actFile is a one-scenario file whose act is the given one.
func actFile(setup, act string) string {
	return strings.Replace(playFile(setup, ``), `"act":{"end_turn":{"who":"hero"}}`, `"act":`+act, 1)
}

func outsideSetup() string {
	return `{"combat":false,"party":[` + strings.Replace(hero, `,"at":[2,2]`, ``, 1) + `]}`
}

func TestPlayActInputsFollowTheCombatFlag(t *testing.T) {
	t.Parallel()
	inCombat, outside := goodSetup(), outsideSetup()
	tests := []struct {
		name, setup, act, want string // want is empty when the act parses
	}{
		{"cast with an origin in a combat", inCombat, `{"cast":{"who":"hero","spell":"spell:fireball","slot":{"level":3},"targets":["foe"],"origin":[3,2]}}`, ""},
		{"cast as a ritual in a combat", inCombat, `{"cast":{"who":"hero","spell":"spell:detect-magic","as_ritual":true}}`, `"as_ritual" in a combat`},
		{"cast with a label in a combat", inCombat, `{"cast":{"who":"hero","spell":"spell:detect-magic","label":"c"}}`, `"label" in a combat`},
		{"cast as a ritual outside", outside, `{"cast":{"who":"hero","spell":"spell:detect-magic","as_ritual":true,"label":"c"}}`, ""},
		{"cast with an origin outside", outside, `{"cast":{"who":"hero","spell":"spell:fireball","origin":[3,2]}}`, `"origin" outside a combat`},
		{"add_effect with a caster in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","caster":"hero","duration":{"kind":"rounds","rounds":3,"anchor":"hero"}}}`, ""},
		{"add_effect with seconds in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"rounds","seconds":60}}}`, "seconds count a duration of kind rounds outside"},
		{"add_effect with seconds outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"rounds","seconds":600}}}`, ""},
		{"add_effect with a caster outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","caster":"hero"}}`, `"caster" outside a combat`},
		{"add_effect with rounds outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"rounds","rounds":3}}}`, "rounds count a duration of kind rounds in a combat only"},
		{"rest in a combat", inCombat, `{"rest":{"kind":"long"}}`, "an act outside a combat"},
		{"attune in a combat", inCombat, `{"attune":{"who":"hero","item":"item:ring","attuned":true}}`, "an act outside a combat"},
		{"advance_time in a combat", inCombat, `{"advance_time":{"seconds":6}}`, "an act outside a combat"},
		{"attack outside", outside, `{"attack":{"who":"hero","target":"hero","weapon":"w"}}`, "an act of a combat"},
		{"end_turn outside", outside, `{"end_turn":{"who":"hero"}}`, "an act of a combat"},
		{"set_exhaustion in both", outside, `{"set_exhaustion":{"who":"hero","level":1}}`, ""},
		{"concentration outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"concentration"}}}`, `"concentration" does not exist outside`},
		{"until_start_of_turn_of outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"until_start_of_turn_of"}}}`, "does not exist outside"},
		{"rounds outside without seconds", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"rounds"}}}`, "needs its seconds"},
		{"long_rest outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"long_rest"}}}`, ""},
		{"concentration in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"concentration"}}}`, ""},
		{"until_end_of_turn_of without an anchor", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"until_end_of_turn_of"}}}`, "needs its anchor"},
		{"a kind that does not exist", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"forever"}}}`, `"forever" does not exist`},
		{"a duration with no kind outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"seconds":600}}}`, "needs its kind"},
		{"a duration with no kind in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"rounds":3}}}`, "needs its kind"},
		{"an empty duration in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{}}}`, "needs its kind"},
		{"until_start_of_turn_of in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"until_start_of_turn_of","anchor":"hero"}}}`, ""},
		{"until_dismissed in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"until_dismissed"}}}`, ""},
		{"long_rest in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"long_rest"}}}`, ""},
		{"end_effect outside", outside, `{"end_effect":{"key":"spell:bless","targets":["hero"]}}`, ""},
		{"adjust_vitals outside", outside, `{"adjust_vitals":{"who":"hero","hp":3}}`, ""},
		{"rounds in a combat without rounds", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"rounds"}}}`, "needs its rounds"},
		{"600 rounds in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"rounds","rounds":600}}}`, ""},
		{"601 rounds in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"rounds","rounds":601}}}`, "from 1 to 600"},
		{"negative rounds in a combat", inCombat, `{"add_effect":{"targets":["foe"],"key":"spell:bless","duration":{"kind":"rounds","rounds":-1}}}`, "from 1 to 600"},
		{"24 hours outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"rounds","seconds":86400}}}`, ""},
		{"more than 24 hours outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"rounds","seconds":86401}}}`, "24 hours"},
		{"negative seconds outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"rounds","seconds":-5}}}`, "24 hours"},
		{"add_effect with an anchor outside", outside, `{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"until_dismissed","anchor":"hero"}}}`, "an anchor belongs to"},
	}
	for _, tc := range tests {
		_, err := ParsePlay("rule-x", []byte(actFile(tc.setup, tc.act)))
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: error %v, want %q", tc.name, err, tc.want)
		}
	}
	before := strings.Replace(playFile(inCombat, ``), `"act":`, `"before":[{"cast":{"who":"hero","spell":"spell:x","as_ritual":true}}],"act":`, 1)
	if _, err := ParsePlay("rule-x", []byte(before)); err == nil || !strings.Contains(err.Error(), "before: step 1: ") {
		t.Errorf("a before step with an input of the other mode names its step: %v", err)
	}
}

func TestPlayBeforeStepErrorsNameTheirStep(t *testing.T) {
	t.Parallel()
	const first = `{"end_turn":{"who":"hero"}}`
	tests := []struct{ name, step, want string }{
		{"unknown input", `{"end_turn":{"who":"hero","bogus":1}}`, `before: step 2: end_turn does not take "bogus"`},
		{"missing input", `{"end_turn":{}}`, `before: step 2: end_turn needs "who"`},
		{"adjust_hit_points with two", `{"adjust_hit_points":{"who":"hero","damage":1,"heal":1}}`, `before: step 2: adjust_hit_points takes exactly one of damage, heal and set`},
		{"ready with a pact", `{"ready":{"who":"hero","trigger":"t","kind":"spell","spell":"spell:x","slot":{"level":1,"pact":true}}}`, `before: step 2: ready takes a slot of a level only`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := strings.Replace(playFile(goodSetup(), ``), `"act":`, `"before":[`+first+`,`+tc.step+`],"act":`, 1)
			_, err := ParsePlay("rule-x", []byte(src))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q", err, tc.want)
			}
		})
	}
}

func TestPlayActRequiresItsInputs(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, setup, act, want string }{
		{"spend_charges without an amount", outsideSetup(), `{"spend_charges":{"who":"hero","item":"item:wand"}}`, `needs "amount"`},
		{"spend_hit_die without sides", outsideSetup(), `{"spend_hit_die":{"who":"hero"}}`, `needs "sides"`},
		{"advance_time without seconds", outsideSetup(), `{"advance_time":{}}`, `needs "seconds"`},
		{"attune without attuned", outsideSetup(), `{"attune":{"who":"hero","item":"item:ring"}}`, `needs "attuned"`},
		{"set_exhaustion without a level", goodSetup(), `{"set_exhaustion":{"who":"hero"}}`, `needs "level"`},
		{"attack without a weapon", goodSetup(), `{"attack":{"who":"hero","target":"foe"}}`, `needs "weapon"`},
		{"end_effect without targets", goodSetup(), `{"end_effect":{"key":"spell:bless"}}`, `needs "targets"`},
		{"spend_charges with a null amount", outsideSetup(), `{"spend_charges":{"who":"hero","item":"item:wand","amount":null}}`, `needs "amount"`},
		{"help without an ally", goodSetup(), `{"help":{"who":"hero","kind":"attack"}}`, `needs "ally"`},
		{"an act of a null body", goodSetup(), `{"end_turn":null}`, `needs "who"`},
	}
	for _, tc := range tests {
		if _, err := ParsePlay("rule-x", []byte(actFile(tc.setup, tc.act))); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.name, err, tc.want)
		}
	}
	for _, act := range []string{`{"advance_time":{"seconds":0}}`, `{"spend_hit_die":{"who":"hero","sides":0}}`, `{"dawn":{}}`, `{"dawn":null}`} {
		if _, err := ParsePlay("rule-x", []byte(actFile(outsideSetup(), act))); err != nil {
			t.Errorf("%s names its inputs: %v", act, err)
		}
	}
}

// withExpects swaps the case's reads and the contrast's for the given lists of reads.
func withExpects(caseReads, contrastReads string) string {
	src := strings.Replace(playFile(goodSetup(), ``), `"expect":[{"read":"result","value":"refused","reason":"not_your_turn"}]`, `"expect":[`+contrastReads+`]`, 1)
	return strings.Replace(src, `"expect":[{"read":"result","value":"accepted"}]`, `"expect":[`+caseReads+`]`, 1)
}

// TestPlayRollKindsAnswerTheirFieldsOnly checks every kind of roll against every field a roll read can want: the
// fields rollAnswers lists for the kind parse, every other field is refused.
func TestPlayRollKindsAnswerTheirFieldsOnly(t *testing.T) {
	t.Parallel()
	kinds := []string{"attack", "saving_throw", "ability_check", "initiative", "death_save"}
	fields := []string{"faces", "modifier", "total", "mode", "outcome", "dc", "successes", "failures"}
	if !slices.Equal(fields, rollFields) {
		t.Fatalf("the test tries %v, a roll read takes %v", fields, rollFields)
	}
	if len(rollAnswers) != len(kinds) {
		t.Fatalf("rollAnswers has %d kinds, the test %d", len(rollAnswers), len(kinds))
	}
	for _, kind := range kinds {
		for _, f := range fields {
			checkRollPair(t, kind, f, slices.Contains(rollAnswers[kind], f))
		}
		for _, f := range rollAnswers[kind] {
			if !slices.Contains(fields, f) {
				t.Errorf("%s answers %s, which the test does not try", kind, f)
			}
		}
	}
}

func checkRollPair(t *testing.T, kind, field string, listed bool) {
	t.Helper()
	var e PlayExpect
	err := json.Unmarshal([]byte(`{"read":"roll","who":"hero","kind":"`+kind+`","`+field+`":1}`), &e)
	switch {
	case listed && err != nil:
		t.Errorf("%s %s: %v, want it parsed", kind, field, err)
	case !listed && (err == nil || !strings.Contains(err.Error(), "does not answer")):
		t.Errorf("%s %s: %v, want it refused", kind, field, err)
	}
}
