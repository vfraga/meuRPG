package play

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
)

// The self-tests of the reads each set a state up.
// Each reads it back through the runner's read code.
// Each compares it with a value that an existing test of the engine asserts.
// The comment of the self-test names that engine test.

const (
	selfHero  = `{"label":"hero","classes":[{"class":"class:fighter","level":1}],"race":"race:human"`
	selfFoe   = `{"label":"foe","basic":{"hp":40,"ac":12,"speed_ft":30,"attacks":[{"name":"Claw","bonus":2,"dice":"1d4","damage_bonus":0,"type":"damage-type:slashing","range_ft":5}]}`
	selfOrder = `"combat":true,"order":["hero","foe"]`
)

// selfSide reads a side written as the scenarios write it.
func selfSide(t *testing.T, raw string) scenariotest.PlaySide {
	t.Helper()
	var side scenariotest.PlaySide
	if err := json.Unmarshal([]byte(raw), &side); err != nil {
		t.Fatalf("the self-test's side: %v", err)
	}
	return side
}

// selfRun plays the side as selfRunReport does and fails the test with the failure it reports.
func selfRun(t *testing.T, raw string, f func(p *playRun)) {
	t.Helper()
	if err := selfRunReport(t, raw, f); err != nil {
		t.Fatal(err)
	}
}

// selfRunReport builds the side on a scenario harness, plays its before steps and gives the run to f.
// It then checks the strict dice as a scenario does, and returns the failure of the run, if any.
func selfRunReport(t *testing.T, raw string, f func(p *playRun)) error {
	t.Helper()
	content, err := testRules()
	if err != nil {
		t.Fatalf("rules.LoadSRD() error = %v", err)
	}
	p := &playRun{h: newScenarioHarness(t, content), ctx: t.Context(), side: selfSide(t, raw)}
	return guard(func() { p.prepare(); f(p); p.failOnStrictDice() })
}

// failOnStrictDice fails the run when the side rolled a die it did not list or left one of its list unrolled.
func (p *playRun) failOnStrictDice() {
	if problems := p.h.roller.strictProblems(); len(problems) > 0 {
		playFail("the dice of the side: %s", strings.Join(problems, "; "))
	}
}

// mustAct plays an act and fails when the app refuses it: a self-test never lets a refused act pass.
func (p *playRun) mustAct(a scenariotest.Act) {
	p.runAct(a)
	if p.actErr != nil {
		playFail("the act %s was refused: %v", a.Name, p.actErr)
	}
}

// endTurnOf ends the turn of the label.
func (p *playRun) endTurnOf(label string) {
	p.mustAct(scenariotest.Act{Name: "end_turn", Args: scenariotest.ActArgs{Who: label}})
}

// readOf takes a read and returns one field of it.
func (p *playRun) readOf(read string, sel map[string]any, field string) any {
	return p.observe(scenariotest.PlayExpect{Read: read, Sel: sel})[field]
}

// wantRead fails the test when the field of the read is not the value.
func wantRead(t *testing.T, p *playRun, read string, sel map[string]any, field string, want any) {
	t.Helper()
	if got := p.readOf(read, sel, field); !sameJSONValue(got, selfJSON(t, want)) {
		t.Errorf("read %s %v: %s = %v, want %v", read, sel, field, got, want)
	}
}

func selfJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// effectsRead lists the effects the read gives for the hero, as the maps of the read.
func effectsRead(p *playRun) []map[string]any {
	list, _ := p.readOf("effects", map[string]any{"who": "hero"}, "value").([]map[string]any)
	return list
}

// TestPlayReadEffectsMatchesLastingEffectsTest sets the effect up as the engine's lasting effects tests do.
// TestAnEffectWithARoundsDurationCountsDownAndEndsAtTheStartOfTheNamedTurn has 2 rounds left.
// TestTheSameSpellOnATargetReplacesTheFirst has one effect with 9 rounds left.
func TestPlayReadEffectsMatchesLastingEffectsTest(t *testing.T) {
	t.Parallel()
	side := `{"setup":{` + selfOrder + `,"party":[` + selfHero + `}],"creatures":[` + selfFoe + `}]},
	"before":[{"add_effect":{"targets":["hero"],"key":"spell:bless","duration":{"kind":"rounds","rounds":2,"anchor":"hero"}}}]}`
	selfRun(t, side, func(p *playRun) {
		got := effectsRead(p)
		if len(got) != 1 || got[0]["source"] != "spell:bless" || got[0]["rounds_left"] != 2 || got[0]["duration"] != "rounds" {
			t.Errorf("the effects = %v, want one bless of 2 rounds left", got)
		}
		p.mustAct(scenariotest.Act{Name: "add_effect", Args: scenariotest.ActArgs{
			Targets: []scenariotest.CastTarget{{Label: "hero"}}, Key: "spell:bless", Duration: &scenariotest.EffectDuration{Kind: "rounds", Rounds: 9, Anchor: "hero"},
		}})
		if got := effectsRead(p); len(got) != 1 || got[0]["rounds_left"] != 9 {
			t.Errorf("after the second add the effects = %v, want one with 9 rounds left", got)
		}
	})
}

// TestPlayReadTerrainAndMoveCostMatchTheCrawlOverRubbleTest follows TestCrawlingAddsToTheOtherExtras.
// That test has Toren crawl 10 ft over rubble and asserts 100+100+100 dft used.
// The read sees the move to (8, 7) as 200 of path (the line and the rubble) and 100 of crawl.
// The read sees the square off the rubble as 50 of path and 50 of crawl.
func TestPlayReadTerrainAndMoveCostMatchTheCrawlOverRubbleTest(t *testing.T) {
	t.Parallel()
	side := `{"setup":{` + selfOrder + `,"map":{"columns":20,"rows":10,"difficult":[[7,7],[8,7]]},
	"party":[` + selfHero + `,"at":[6,7],"conditions":["condition:prone"]}],"creatures":[` + selfFoe + `,"at":[15,2]}]}}`
	selfRun(t, side, func(p *playRun) {
		rubble, floor := map[string]any{"at": []any{7.0, 7.0}}, map[string]any{"at": []any{6.0, 7.0}}
		wantRead(t, p, "terrain", rubble, "difficult", true)
		wantRead(t, p, "terrain", floor, "difficult", false)
		for _, at := range []map[string]any{rubble, floor} {
			wantRead(t, p, "terrain", at, "wall", false)
			wantRead(t, p, "terrain", at, "no_pass", false)
			wantRead(t, p, "terrain", at, "cover", "none")
			wantRead(t, p, "terrain", at, "surface", "floor")
			wantRead(t, p, "terrain", at, "door", "none")
		}
		over := map[string]any{"who": "hero", "to": []any{8.0, 7.0}}
		wantRead(t, p, "move_cost", over, "cost", 300)
		wantRead(t, p, "move_cost", over, "path", 200)
		wantRead(t, p, "move_cost", over, "crawl", 100)
		wantRead(t, p, "move_cost", over, "left_after", 0)
		off := map[string]any{"who": "hero", "to": []any{5.0, 7.0}}
		wantRead(t, p, "move_cost", off, "cost", 100)
		wantRead(t, p, "move_cost", off, "path", 50)
		wantRead(t, p, "move_cost", off, "crawl", 50)
		wantRead(t, p, "move_cost", off, "left_after", 200)
	})
}

// selfCast casts a spell as the caster's player, with a point for an area, and fails when the app refuses.
func selfCast(p *playRun, caster, spell string, level int32, origin *playv1.SpellOrigin, targets ...string) {
	req := &playv1.CastSpellRequest{
		CampaignId: p.camp, EncounterId: p.encID, CasterId: p.id(caster), SpellKey: spell, Slot: &playv1.SpellSlot{Level: level}, IdempotencyKey: newKey(),
	}
	if origin != nil {
		req.Area = &playv1.CastSpellRequest_Origin{Origin: origin}
	}
	for _, label := range targets {
		req.Targets = append(req.Targets, &playv1.SpellTarget{CombatantId: p.id(label)})
	}
	playCall(p, p.players[caster].combat.CastSpell, req)
}

// zoneHolds says whether the squares of a zone read hold the square.
func zoneHolds(squares any, col, row int) bool {
	list, _ := squares.([][]int)
	return slices.ContainsFunc(list, func(s []int) bool { return s[0] == col && s[1] == row })
}

// clericSide is a cleric of the seventh level at (5, 7), as zoneCave has Toren.
// The cleric prepared Spirit Guardians and Bless.
const clericSide = `{"setup":{` + selfOrder + `,"map":"open","party":[{"label":"hero","classes":[{"class":"class:cleric","level":7}],"race":"race:human",
"choices":{"spells_prepared":["spell:spirit-guardians","spell:bless"]},"at":[5,7]}],"creatures":[` + selfFoe + `,"at":[15,2]}]}}`

// TestPlayReadZoneMatchesTheSpiritGuardiansTests follows two engine tests.
// TestSpiritGuardiansLeavesAZoneAroundTheCasterAndHitsNobodyAtCast asserts a sphere of 15 feet around the caster at (5,7).
// Its squares hold (5,7) and (8,7) and not (9,7).
// TestSpiritGuardiansEndsWithTheConcentration asserts no zone once another concentration spell was cast.
func TestPlayReadZoneMatchesTheSpiritGuardiansTests(t *testing.T) {
	t.Parallel()
	selfRun(t, clericSide, func(p *playRun) {
		zone := map[string]any{"spell": "spell:spirit-guardians", "owner": "hero"}
		wantRead(t, p, "zone", zone, "absent", true)
		selfCast(p, "hero", "spell:spirit-guardians", 3, &playv1.SpellOrigin{Col: 5, Row: 7})
		wantRead(t, p, "zone", zone, "shape", "sphere")
		wantRead(t, p, "zone", zone, "size_ft", 15)
		squares := p.readOf("zone", zone, "squares")
		if !zoneHolds(squares, 5, 7) || !zoneHolds(squares, 8, 7) || zoneHolds(squares, 9, 7) {
			t.Errorf("the squares of the zone = %v, want the radius of 3 squares around (5,7)", squares)
		}
		p.endTurnOf("hero")
		p.endTurnOf("foe")
		selfCast(p, "hero", "spell:bless", 1, nil, "hero")
		wantRead(t, p, "zone", zone, "absent", true)
	})
}

// TestPlayReadDeathSavesMatchTheHealingSpellTest follows TestHealingSpellRevivesAndResetsDeathSaves.
// That test has Toren at 0 hit points and down, then a death save of 5 gives 1 failure and 0 successes.
// The hero went down on its own turn, so its save is rolled at its next turn.
// Both turns end first.
func TestPlayReadDeathSavesMatchTheHealingSpellTest(t *testing.T) {
	t.Parallel()
	side := `{"setup":{` + selfOrder + `,"party":[` + selfHero + `}],"creatures":[` + selfFoe + `}]},
	"before":[{"adjust_vitals":{"who":"hero","hp":0}}],"act":{"death_save":{"who":"hero"}},"dice":["d20:5"]}`
	selfRun(t, side, func(p *playRun) {
		hero := map[string]any{"who": "hero"}
		wantRead(t, p, "state", hero, "value", "down")
		p.endTurnOf("hero")
		p.endTurnOf("foe")
		p.mustAct(p.side.Act)
		wantRead(t, p, "death_saves", map[string]any{"who": "hero", "which": "failures"}, "value", 1)
		wantRead(t, p, "death_saves", map[string]any{"who": "hero", "which": "successes"}, "value", 0)
		wantRead(t, p, "roll", map[string]any{"who": "hero", "kind": "death_save"}, "outcome", "failure")
		wantRead(t, p, "state", hero, "value", "down")
	})
}

// TestPlayReadDoorMatchesTheMoveThroughAClosedDoorTest follows TestMR010_AMoveOpensAClosedDoor.
// That test has the door closed, then open after Toren moves through it from (6, 7) to (10, 7).
// Toren has then used 200 dft.
func TestPlayReadDoorMatchesTheMoveThroughAClosedDoorTest(t *testing.T) {
	t.Parallel()
	side := `{"setup":{` + selfOrder + `,"map":"open","party":[` + selfHero + `,"at":[6,7]}],"creatures":[` + selfFoe + `,"at":[15,2]}]},
	"before":[{"set_door":{"at":[8,7],"state":"closed"}}]}`
	selfRun(t, side, func(p *playRun) {
		door := map[string]any{"at": []any{8.0, 7.0}}
		wantRead(t, p, "door", door, "value", "closed")
		playCall(p, p.players["hero"].combat.MoveCombatant, &playv1.MoveCombatantRequest{
			CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id("hero"), IdempotencyKey: newKey(), Col: 10, Row: 7,
		})
		wantRead(t, p, "door", door, "value", "open")
		wantRead(t, p, "position", map[string]any{"who": "hero"}, "value", []int{10, 7})
		wantRead(t, p, "movement", map[string]any{"who": "hero", "which": "used"}, "value", 200)
	})
}

// TestPlayReadHiddenMatchesTheRevealHiderTest follows TestRevealHiderEndsTheHidingForEveryoneAndTheMasterCanUndoIt.
// That test has a d20 of 19 hide the combatant.
// It reads him as hidden: GetHiddenIds of GetContestState holds him, and the self-test reads that too.
func TestPlayReadHiddenMatchesTheRevealHiderTest(t *testing.T) {
	t.Parallel()
	side := `{"setup":{` + selfOrder + `,"map":"open","party":[` + selfHero + `,"at":[2,2]}],"creatures":[` + selfFoe + `,"at":[12,2]}]},
	"act":{"hide":{"who":"hero"}},"dice":["d20:19"]}`
	selfRun(t, side, func(p *playRun) {
		wantRead(t, p, "hidden", map[string]any{"who": "hero"}, "value", false)
		p.mustAct(p.side.Act)
		wantRead(t, p, "hidden", map[string]any{"who": "hero"}, "value", true)
		held := playCall(p, p.players["hero"].contests.GetContestState, &playv1.GetContestStateRequest{CampaignId: p.camp, EncounterId: p.encID})
		if got := held.GetHiddenIds(); !slices.Equal(got, []string{p.id("hero")}) {
			t.Errorf("GetContestState hidden ids = %v, want the hider", got)
		}
		wantRead(t, p, "roll", map[string]any{"who": "hero", "kind": "ability_check"}, "faces", []int{19})
	})
}

// smiteSide is a paladin of the third level next to a bestiary creature, as smiteTable has it.
// The paladin attacks with a Divine Smite of a first-level slot.
// The dice are the attack, the rapier, the smite's two dice and the extra die.
// The extra die is rolled against every target.
func smiteSide(creature string) string {
	return `{"setup":{` + selfOrder + `,"map":"open","party":[{"label":"hero","classes":[{"class":"class:paladin","level":3}],"race":"race:human","weapons":["equipment:rapier"],"at":[3,3]}],
	"creatures":[{"label":"foe","monster":"` + creature + `","at":[4,3]}]},
	"act":{"attack":{"who":"hero","target":"foe","weapon":"equipment:rapier","extras":[{"key":"divine-smite","slot":{"level":1}}]}},
	"dice":["d20:15","d8:4","d8:5","d8:6","d8:3"]}`
}

// TestPlayReadDamageMatchesTheSmiteExtraDieTest follows TestTheRerollRollsTheSmiteDieAgainEveryTargetAndTheTotalCountsItForTheUndeadOnly.
// That test asserts that the extra die counts against the skeleton and not against the bandit.
// The read sees that as the two amounts differing by that die.
// The die is 3 here.
func TestPlayReadDamageMatchesTheSmiteExtraDieTest(t *testing.T) {
	t.Parallel()
	amounts := map[string]int{}
	for creature, label := range map[string]string{"monster:skeleton": "undead", "monster:bandit": "living"} {
		selfRun(t, smiteSide(creature), func(p *playRun) {
			p.mustAct(p.side.Act)
			amounts[label], _ = p.readOf("damage", map[string]any{"target": "foe"}, "amount").(int)
		})
	}
	if amounts["undead"]-amounts["living"] != 3 {
		t.Errorf("the damage to the undead is %d and to the living %d, want the extra die of 3 more", amounts["undead"], amounts["living"])
	}
}

// TestPlayHeldRollOfHideAndDeathSaveIsDeclinedAndRead plays a halfling's 1 on the Stealth check and on the death save.
// Lucky holds each 1 with a question, the runner declines it and reads the roll from the answer's result.
// It needs the database.
func TestPlayHeldRollOfHideAndDeathSaveIsDeclinedAndRead(t *testing.T) {
	t.Parallel()
	halfling := strings.Replace(selfHero, "race:human", "race:halfling", 1)
	hide := `{"setup":{` + selfOrder + `,"map":"open","party":[` + halfling + `,"at":[2,2]}],"creatures":[` + selfFoe + `,"at":[12,2]}]},
	"act":{"hide":{"who":"hero"}},"dice":["d20:1"]}`
	selfRun(t, hide, func(p *playRun) {
		p.mustAct(p.side.Act)
		wantHeldDeclined(t, p)
		wantRead(t, p, "roll", map[string]any{"who": "hero", "kind": "ability_check"}, "faces", []int{1})
	})
	save := `{"setup":{` + selfOrder + `,"party":[` + halfling + `}],"creatures":[` + selfFoe + `}]},
	"before":[{"adjust_vitals":{"who":"hero","hp":0}}],"act":{"death_save":{"who":"hero"}},"dice":["d20:1"]}`
	selfRun(t, save, func(p *playRun) {
		p.endTurnOf("hero")
		p.endTurnOf("foe")
		p.mustAct(p.side.Act)
		wantHeldDeclined(t, p)
		wantRead(t, p, "roll", map[string]any{"who": "hero", "kind": "death_save"}, "faces", []int{1})
	})
}

// wantHeldDeclined fails the test when the runner did not decline exactly one held roll question: the halfling's 1 opens it.
func wantHeldDeclined(t *testing.T, p *playRun) {
	t.Helper()
	if p.held != 1 {
		t.Errorf("the runner declined %d held roll questions, want the one the halfling's 1 opens", p.held)
	}
}

// TestPlaySelfRunReportsAnExtraDie has a side list a die nothing rolls: selfRun reports the failure of the strict dice.
// It needs the database.
func TestPlaySelfRunReportsAnExtraDie(t *testing.T) {
	t.Parallel()
	side := `{"setup":{` + selfOrder + `,"party":[` + selfHero + `}],"creatures":[` + selfFoe + `}]},"dice":["d20:5"]}`
	err := selfRunReport(t, side, func(*playRun) {})
	if err == nil || !strings.Contains(err.Error(), "left over") {
		t.Errorf("a die the side lists and nothing rolls: error = %v, want the dice left over", err)
	}
	clean := strings.Replace(side, `,"dice":["d20:5"]`, ``, 1)
	if err := selfRunReport(t, clean, func(*playRun) {}); err != nil {
		t.Errorf("a side with no die to roll failed: %v", err)
	}
}

// offerSide has the creature walk out of the hero's reach on its turn: the move opens an opportunity offer to the hero.
func offerSide(before, dice string) string {
	return `{"setup":{"combat":true,"order":["foe","hero"],"map":"open",
	"party":[` + selfHero + `,"weapons":["equipment:longsword"],"at":[2,2]}],"creatures":[` + selfFoe + `,"at":[3,2]}]},
	"before":[{"move":{"who":"foe","to":[6,2]}},` + before + `],"dice":[` + dice + `]}`
}

// TestPlayMoveKeepsTheOfferALaterStepAnswers has a before move open an offer and a later step answer it.
// The move must leave the offer open (p.later names the step) or the answer finds no offer and the side fails.
// It needs the database.
func TestPlayMoveKeepsTheOfferALaterStepAnswers(t *testing.T) {
	t.Parallel()
	answers := map[string]string{
		"decline_opportunity": offerSide(`{"decline_opportunity":{"mover":"foe","reactor":"hero"}}`, ``),
		"attack":              offerSide(`{"attack":{"who":"hero","target":"foe","weapon":"equipment:longsword","answers_offer":"foe"}}`, `"d20:15","d10:4"`),
	}
	for name, side := range answers {
		selfRun(t, side, func(p *playRun) {
			if offers := p.encounter().GetOpportunityOffers(); len(offers) != 0 {
				t.Errorf("%s: the offers still open after the answer: %v", name, offers)
			}
		})
	}
}

// TestPlayMoveDeclinesTheOfferNoStepAnswers has the same move with no step to answer: the move declines the offer itself.
// It needs the database.
func TestPlayMoveDeclinesTheOfferNoStepAnswers(t *testing.T) {
	t.Parallel()
	selfRun(t, offerSide(`{"end_turn":{"who":"foe"}}`, ``), func(p *playRun) {
		if offers := p.encounter().GetOpportunityOffers(); len(offers) != 0 {
			t.Errorf("the offers still open: %v", offers)
		}
	})
}
