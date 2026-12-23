package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// #1252: on a map the master's creatures are held to reach, with the warning, whoever the master acts for. These
// tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	orcKey       = "monster:orc"
	goblinKey    = "monster:goblin"
	plesiosaurus = "monster:plesiosaurus" // its bite reaches 10 ft
	orcName      = "Orc"
	archerName   = "Arqueiro"
	longNeckName = "Plesiossauro"
	looseOrcName = "Orc Solto"
	firstLine    = sword // the scimitar, greataxe or bite of the block
	secondLine   = "basic:1"
	creatureCol  = 1
)

// reachPlan is a creature of a stat block and the fighter toCol-1 squares east of it.
type reachPlan struct {
	creature, name     string
	cols, toCol        int32
	theatre, heroFirst bool
	looseToren         bool // the fighter is never placed on the map
}

var orcAt15ft = reachPlan{creature: orcKey, name: orcName, cols: 40, toCol: 4}

// creatureNPC makes an NPC from a creature's stat block and returns its ID.
func (a *armed) creatureNPC(t *testing.T, key, name string) string {
	t.Helper()
	res, err := a.master.characters.CreateNpcFromCreature(t.Context(), connect.NewRequest(&charactersv1.CreateNpcFromCreatureRequest{
		CampaignId: a.campaignID, CreatureKey: key, Name: name, Kind: charactersv1.CharacterKind_CHARACTER_KIND_MINION, IdempotencyKey: newKey(),
	}))
	if err != nil {
		t.Fatalf("CreateNpcFromCreature(%s) error = %v", key, err)
	}
	return res.Msg.GetCharacter().GetId()
}

// reachFight starts a combat with the creature, the goblin (its ally) and the heroes. The creature is on turn, or
// Toren when heroFirst.
func reachFight(t *testing.T, p reachPlan) *cx {
	t.Helper()
	a := newArmed(t)
	a.useFlatMap(t, int(p.cols))
	s := plan{
		npcs:     []*playv1.Participant{{CharacterId: a.creatureNPC(t, p.creature, p.name)}, {CharacterId: a.goblin.GetId()}},
		npcRolls: []int{15, 2}, reveal: []string{p.name, "Goblin"}, theatre: p.theatre,
		players: map[string]int32{"Toren": 5, "Pensantus": 4, "Brisa": 3},
	}
	if p.heroFirst {
		s.players["Toren"] = 20
	}
	if !p.theatre {
		s.at = map[string][2]int32{p.name: {creatureCol, 5}, "Toren": {p.toCol, 5}, "Goblin": {1, 1}, "Pensantus": {1, 8}, "Brisa": {1, 9}}
		if p.looseToren {
			delete(s.at, "Toren")
		}
	}
	return &cx{armed: a, e: a.start(t, s)}
}

// looseOrc is a fight on a map with a second orc that has no square, on turn.
func looseOrc(t *testing.T) *cx {
	t.Helper()
	x := reachFight(t, orcAt15ft)
	x.h.roller.queue(1)
	x.mustAddMonsters(t, x.e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = orcKey, 1, looseOrcName, new(false)
	})
	x.e = x.passTo(t, x.e, looseOrcName)
	return x
}

// wantAttackGoes rolls the attack as the master and wants it accepted.
func (x *cx) wantAttackGoes(t *testing.T, call, attacker, key, target string) *playv1.RollAttackResponse {
	t.Helper()
	res, err := x.attack(t, x.master, x.e, attacker, key, target, inAppRoll)
	if err != nil {
		t.Fatalf("%s error = %v", call, err)
	}
	return res
}

func TestIssue1252_TheMastersGrappleAt15ftIsWarned(t *testing.T) {
	t.Parallel()
	x := reachFight(t, orcAt15ft)
	x.statesWarning(t, warned{
		actor: orcName, call: x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, orcName, "Toren"),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 10, x.id(t, "Toren"))}, answer: x.answersContest, kept: x.masterLines(x.e),
	})
}

func TestIssue1252_TheMastersShoveAt15ftIsWarned(t *testing.T) {
	t.Parallel()
	x := reachFight(t, orcAt15ft)
	x.statesWarning(t, warned{
		actor: orcName, call: x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE, orcName, "Toren"),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 10, x.id(t, "Toren"))}, answer: x.answersContest, kept: x.masterLines(x.e),
	})
}

func TestIssue1252_TheMastersTargetListMarksTheFighterOutOfReach(t *testing.T) {
	t.Parallel()
	x := reachFight(t, orcAt15ft)
	toren := x.id(t, "Toren")
	opts := x.mustOptions(t, x.master, x.e, orcName)
	for _, tg := range grappleOption(opts, playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE).GetTargets() {
		if tg.GetCombatantId() != toren {
			continue
		}
		if tg.GetEligible() || tg.GetReason() != playv1.ContestTargetReason_CONTEST_TARGET_REASON_OUT_OF_REACH {
			t.Errorf("the master's fighter at 15 ft = %v, want not eligible: out of reach", tg)
		}
		return
	}
	t.Fatal("the master's grapple list has no fighter")
}

func TestIssue1252_TheMastersGreataxeAt15ftIsWarned(t *testing.T) {
	t.Parallel()
	x := reachFight(t, orcAt15ft)
	x.statesWarning(t, warned{
		actor: orcName, call: x.attackCall(t, x.e, orcName, firstLine, "Toren", inAppRoll),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 10, x.id(t, "Toren"))}, kept: x.masterLines(x.e),
	})
}

// heroAt15ft is a fight with Toren on turn, 15 ft from the orc.
func heroAt15ft(t *testing.T) *cx {
	t.Helper()
	p := orcAt15ft
	p.heroFirst = true
	return reachFight(t, p)
}

func TestIssue1252_TheMastersMeleeForAPlayersCharacterAt15ftIsWarned(t *testing.T) {
	t.Parallel()
	x := heroAt15ft(t)
	x.statesWarning(t, warned{
		actor: "Toren", call: x.attackCall(t, x.e, "Toren", battleaxe, orcName, inAppRoll),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 10, x.id(t, orcName))}, kept: x.masterLines(x.e),
	})
}

func TestIssue1252_TheMastersHelpAt15ftIsWarned(t *testing.T) {
	t.Parallel()
	x := reachFight(t, orcAt15ft)
	x.statesWarning(t, warned{
		actor: orcName, call: x.helpCall(t, orcName, "Goblin", "Toren"),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 10, x.id(t, "Toren"))}, kept: x.masterLines(x.e),
	})
}

func TestIssue1252_AStatBlockShortbowPast320ftIsWarned(t *testing.T) {
	t.Parallel()
	x := reachFight(t, reachPlan{creature: goblinKey, name: archerName, cols: 70, toCol: 67}) // 330 ft
	x.statesWarning(t, warned{
		actor: archerName, call: x.attackCall(t, x.e, archerName, secondLine, "Toren", inAppRoll),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 10, x.id(t, "Toren"))}, kept: x.masterLines(x.e),
	})
}

// Board mw-02: a sword past its reach at a target behind a wall, in one warning.
func TestIssue1252_ASwordPastItsReachAtTotalCoverIsWarnedOnce(t *testing.T) {
	t.Parallel()
	x := reachFight(t, reachPlan{creature: goblinKey, name: archerName, cols: 40, toCol: 4})
	walls, ok := x.h.svc.terrain.(*flatMap)
	if !ok {
		t.Fatal("the fight has no flat map")
	}
	walls.wall(grid.Square{Col: 2, Row: 5})
	toren := x.id(t, "Toren")
	x.statesWarning(t, warned{
		actor: archerName, call: x.attackCall(t, x.e, archerName, firstLine, "Toren", inAppRoll),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 10, toren), brk(ruleTotalCover, 0, toren)}, kept: x.masterLines(x.e),
	})
}

func TestIssue1252_AStatBlockShortbowAt200ftGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	x := reachFight(t, reachPlan{creature: goblinKey, name: archerName, cols: 70, toCol: 41}) // 200 ft
	res := x.wantAttackGoes(t, "a shortbow at 200 ft", archerName, secondLine, "Toren")
	if got := res.GetRoll().GetMode(); got != playv1.RollMode_ROLL_MODE_DISADVANTAGE {
		t.Errorf("the shortbow past its normal range rolled with %v, want disadvantage", got)
	}
}

func TestIssue1252_APlayersGrappleAt15ftIsStillRefused(t *testing.T) {
	t.Parallel()
	x := heroAt15ft(t)
	_, err := x.grapple(t, x.caio, "Toren", orcName, 10)
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH)
}

func noMapFight(t *testing.T) *cx {
	t.Helper()
	p := orcAt15ft
	p.theatre = true
	return reachFight(t, p)
}

func TestIssue1252_WithoutAMapTheMastersGrappleGoes(t *testing.T) {
	t.Parallel()
	x := noMapFight(t)
	if _, err := x.grapple(t, x.master, orcName, "Toren", 10); err != nil {
		t.Fatalf("a grapple without a map error = %v", err)
	}
}

func TestIssue1252_WithoutAMapTheMastersAttackGoes(t *testing.T) {
	t.Parallel()
	x := noMapFight(t)
	x.wantAttackGoes(t, "an attack without a map", orcName, firstLine, "Toren")
}

func TestIssue1252_WithoutAMapTheMastersHelpGoes(t *testing.T) {
	t.Parallel()
	x := noMapFight(t)
	helped(t)(x.helpAttack(t, x.master, orcName, "Goblin", "Toren"))
}

func TestIssue1252_AnNPCWithNoSquareGrapplesWithNoWarning(t *testing.T) {
	t.Parallel()
	x := looseOrc(t)
	if _, err := x.grapple(t, x.master, looseOrcName, "Toren", 10); err != nil {
		t.Fatalf("a grapple of an orc with no square error = %v", err)
	}
}

func TestIssue1252_AnNPCWithNoSquareAttacksWithNoWarning(t *testing.T) {
	t.Parallel()
	x := looseOrc(t)
	x.wantAttackGoes(t, "an attack of an orc with no square", looseOrcName, firstLine, "Toren")
}

func TestIssue1252_TheAnswerToAnOfferByHandAt15ftRolls(t *testing.T) {
	t.Parallel()
	x := heroAt15ft(t)
	id := x.mustOffer(t, x.e, "Toren", orcName).GetOpportunityOfferId()
	if _, err := x.attackWithOffer(t, x.master, x.e, orcName, firstLine, "Toren", id, inAppRoll); err != nil {
		t.Fatalf("the answer to an offer out of reach error = %v", err)
	}
}

func TestIssue1252_AReachOf10ftHitsAt10ftWithNoWarning(t *testing.T) {
	t.Parallel()
	x := reachFight(t, reachPlan{creature: plesiosaurus, name: longNeckName, cols: 40, toCol: 3})
	x.h.roller.queue(19)
	res := x.wantAttackGoes(t, "a bite at 10 ft", longNeckName, firstLine, "Toren")
	if res.GetPendingDamage() == nil {
		t.Errorf("the bite at 10 ft = %v, want a hit", res)
	}
}

func TestIssue1252_GrappledSetByHandAt30ftIsApplied(t *testing.T) {
	t.Parallel()
	p := orcAt15ft
	p.toCol = 7 // 30 ft
	x := reachFight(t, p)
	if _, err := x.master.combat.SetCombatantConditions(t.Context(), connect.NewRequest(&playv1.SetCombatantConditionsRequest{
		CampaignId: x.campaignID, EncounterId: x.e.GetId(), CombatantId: x.id(t, "Toren"), IdempotencyKey: newKey(),
		Conditions: &playv1.ConditionList{Keys: []string{condGrappled}},
	})); err != nil {
		t.Fatalf("SetCombatantConditions() error = %v", err)
	}
	if !x.hasCondition(t, "Toren", condGrappled) {
		t.Error("the master's Grappled was not applied")
	}
}

// looseTarget is a fight on a map with the orc on turn and Toren with no square.
func looseTarget(t *testing.T) *cx {
	t.Helper()
	p := orcAt15ft
	p.looseToren = true
	return reachFight(t, p)
}

func TestIssue1252_ATargetWithNoSquareIsGrappledWithNoWarning(t *testing.T) {
	t.Parallel()
	x := looseTarget(t)
	if _, err := x.grapple(t, x.master, orcName, "Toren", 10); err != nil {
		t.Fatalf("a grapple of a fighter with no square error = %v", err)
	}
}

func TestIssue1252_ATargetWithNoSquareIsAttackedWithNoWarning(t *testing.T) {
	t.Parallel()
	x := looseTarget(t)
	x.wantAttackGoes(t, "an attack on a fighter with no square", orcName, firstLine, "Toren")
}

func TestIssue1252_ATargetWithNoSquareIsHelpedAgainstWithNoWarning(t *testing.T) {
	t.Parallel()
	x := looseTarget(t)
	helped(t)(x.helpAttack(t, x.master, orcName, "Goblin", "Toren"))
}

func TestIssue1252_TheMastersTargetListKeepsATargetWithNoSquareEligible(t *testing.T) {
	t.Parallel()
	x := looseTarget(t)
	toren := x.id(t, "Toren")
	opts := x.mustOptions(t, x.master, x.e, orcName)
	for _, tg := range grappleOption(opts, playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE).GetTargets() {
		if tg.GetCombatantId() != toren {
			continue
		}
		if !tg.GetEligible() {
			t.Errorf("the master's fighter with no square = %v, want eligible", tg)
		}
		return
	}
	t.Fatal("the master's grapple list has no fighter")
}
