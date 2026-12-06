package play

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The play scenarios (testdata/scenarios, one folder for each family) are played on the real services.
// Each scenario plays its case and then its contrast, each in a fresh campaign of one harness.
// Every read the scenario lists is compared with the app's answer.
// The dice are strict: the scenario lists every die.

const (
	playScenarioDir = "testdata/scenarios"
	playManifestDir = "../rules/srd51/coverage"
)

// playFamilyTests is the top-level test of each family folder.
var playFamilyTests = map[string]string{
	"combat":    "TestPlayScenariosCombat",
	"creatures": "TestPlayScenariosCreatures",
	"map":       "TestPlayScenariosMap",
}

// playExcluded names the scenarios that are printed and not run, by "<family>/<scenario>", with the reason.
var playExcluded = map[string]string{}

func TestPlayScenariosCombat(t *testing.T)    { runPlayFamily(t, "combat") }
func TestPlayScenariosCreatures(t *testing.T) { runPlayFamily(t, "creatures") }
func TestPlayScenariosMap(t *testing.T)       { runPlayFamily(t, "map") }

func runPlayFamily(t *testing.T, family string) {
	t.Helper()
	t.Parallel()
	files, err := scenariotest.LoadPlay(filepath.Join(playScenarioDir, family))
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range unknownExclusions(family, files, playExcluded) {
		t.Error(problem)
	}
	rows, err := scenariotest.ReadManifest(playManifestDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range excludedButRun(family, files, playExcluded, rows) {
		t.Error(problem)
	}
	content, err := testRules()
	if err != nil {
		t.Fatalf("rules.LoadSRD() error = %v", err)
	}
	for _, f := range files {
		t.Run(f.Name, func(t *testing.T) {
			t.Parallel()
			runPlayFile(t, content, family, f)
		})
	}
}

// unknownExclusions lists the excluded keys of the family that name no scenario of its files.
func unknownExclusions(family string, files []scenariotest.PlayFile, excluded map[string]string) []string {
	known := map[string]bool{}
	for _, f := range files {
		for _, sc := range f.Scenarios {
			known[family+"/"+sc.Name] = true
		}
	}
	var out []string
	for _, key := range slices.Sorted(maps.Keys(excluded)) {
		if strings.HasPrefix(key, family+"/") && !known[key] {
			out = append(out, "playExcluded names "+key+", which is no scenario of the family")
		}
	}
	return out
}

// excludedButRun lists the excluded scenarios of the family whose row is `runs` with the family's test as its proof:
// a row the manifest says this test proves cannot rest on a scenario that is printed and not run.
func excludedButRun(family string, files []scenariotest.PlayFile, excluded map[string]string, rows []scenariotest.ManifestRow) []string {
	var out []string
	for _, f := range files {
		for _, sc := range f.Scenarios {
			if _, ok := excluded[family+"/"+sc.Name]; !ok {
				continue
			}
			for _, r := range rows {
				if r.Key == f.Row && r.Status == "runs" && slices.Contains(r.Proof, playFamilyTests[family]) {
					out = append(out, "playExcluded names "+family+"/"+sc.Name+", whose row "+r.Key+" is runs with proof "+playFamilyTests[family])
				}
			}
		}
	}
	return out
}

// runPlayFile plays the scenarios of a file in parallel, then the file's proof.
func runPlayFile(t *testing.T, content *rules.Content, family string, f scenariotest.PlayFile) {
	t.Helper()
	t.Run("scenarios", func(t *testing.T) {
		for _, sc := range f.Scenarios {
			if reason, ok := playExcluded[family+"/"+sc.Name]; ok {
				t.Logf("excluded %s/%s: %s", family, sc.Name, reason)
				continue
			}
			t.Run(sc.Name, func(t *testing.T) {
				t.Parallel()
				runPlayScenario(t, content, sc)
			})
		}
	})
	t.Run("proof", func(t *testing.T) {
		t.Logf("row %s: %s", f.Row, proofText(playProof(t, content, family, f)))
	})
}

// runPlayScenario plays the case and then the contrast on one harness.
func runPlayScenario(t *testing.T, content *rules.Content, sc scenariotest.PlayScenario) {
	t.Helper()
	h := newScenarioHarness(t, content)
	for _, side := range []struct {
		name string
		play scenariotest.PlaySide
	}{{"case", sc.Case}, {"contrast", sc.Contrast}} {
		problems, err := playSide(t, h, side.play)
		if err != nil {
			t.Errorf("%s: %v", side.name, err)
		}
		for _, p := range problems {
			t.Errorf("%s: %s", side.name, p.text)
		}
	}
}

// playSide plays one side in a fresh campaign and returns what did not hold.
func playSide(t *testing.T, h *harness, side scenariotest.PlaySide) (problems []playProblem, err error) {
	t.Helper()
	p := &playRun{h: h, ctx: t.Context(), side: side}
	err = guard(func() { problems = p.run() })
	return problems, err
}

// prepare builds the side and plays its before steps, which must all be accepted.
func (p *playRun) prepare() {
	p.build()
	p.checkSetupDice()
	p.h.roller.queueDice(scriptedDice(p.side.Dice)...)
	for i, step := range p.side.Before {
		p.later = append(slices.Clone(p.side.Before[i+1:]), p.side.Act)
		p.runAct(step)
		if p.actErr != nil {
			playFail("the step %s of before was refused: %v", step.Name, p.actErr)
		}
	}
	p.later = nil
	p.forgetRolls()
	p.markLog()
}

func (p *playRun) run() []playProblem {
	p.prepare()
	before := p.readsBefore(p.side.Expect)
	p.runAct(p.side.Act)
	problems := p.compare(p.side.Expect, before)
	for _, s := range p.h.roller.strictProblems() {
		problems = append(problems, playProblem{"dice", "dice: " + s})
	}
	return problems
}

func scriptedDice(dice []scenariotest.Die) []scriptedDie {
	out := make([]scriptedDie, len(dice))
	for i, d := range dice {
		out[i] = scriptedDie{sides: d.Sides, face: d.Face}
	}
	return out
}

// playProof plays each case of the file on the content without the row's effects and lists the reads that moved.
// The removal always runs: a row whose content has nothing to remove moves nothing and is proved by its contrast alone.
// It is nil when nothing moved.
func playProof(t *testing.T, content *rules.Content, family string, f scenariotest.PlayFile) []string {
	t.Helper()
	h := newScenarioHarness(t, content.WithoutEffectsOf(f.Row))
	moved := map[string]bool{}
	for _, sc := range f.Scenarios {
		if _, ok := playExcluded[family+"/"+sc.Name]; ok {
			continue
		}
		for _, name := range movedReads(t, h, sc.Case) {
			moved[name] = true
		}
	}
	return slices.Sorted(maps.Keys(moved))
}

// movedReads plays a side and names the reads whose wanted fields failed, "dice" when the dice did not hold,
// or "run (<text>)" when the run itself failed.
func movedReads(t *testing.T, h *harness, side scenariotest.PlaySide) []string {
	t.Helper()
	return movedFrom(playSide(t, h, side))
}

// movedFrom names what moved in the outcome of a play: a run that failed has the name runFailure gives it.
func movedFrom(problems []playProblem, err error) []string {
	if err != nil {
		return []string{runFailure(err)}
	}
	var out []string
	for _, p := range problems {
		out = append(out, p.read)
	}
	return out
}

// runFailure is the name a run that failed has among the moved reads: "run" and the text of its error.
func runFailure(err error) string {
	return "run (" + err.Error() + ")"
}

func proofText(moved []string) string {
	if len(moved) == 0 {
		return "proof: contrast alone"
	}
	return "proof: removal (moved: " + strings.Join(moved, ", ") + ")"
}

var testFunc = regexp.MustCompile(`(?m)^func (Test\w+)\(`)

// TestPlayScenarioFoldersHaveTests needs no database: a folder of scenarios is a family and has its top-level test.
func TestPlayScenarioFoldersHaveTests(t *testing.T) {
	t.Parallel()
	declared := declaredTests(t)
	for family, name := range playFamilyTests {
		if !slices.Contains(scenariotest.PlayFamilies, family) || !declared[name] {
			t.Errorf("family %s: %s is not a family or its test is not declared", family, name)
		}
	}
	dirs, err := os.ReadDir(playScenarioDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		if !slices.Contains(scenariotest.PlayFamilies, d.Name()) {
			t.Errorf("%s/%s is not one of the families %v", playScenarioDir, d.Name(), scenariotest.PlayFamilies)
		} else if name, ok := playFamilyTests[d.Name()]; !ok || !declared[name] {
			t.Errorf("family %s has scenarios and no top-level test", d.Name())
		}
	}
}

// declaredTests are the names of the top-level tests of this package's test files.
func declaredTests(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range testFunc.FindAllSubmatch(src, -1) {
			out[string(m[1])] = true
		}
	}
	return out
}
