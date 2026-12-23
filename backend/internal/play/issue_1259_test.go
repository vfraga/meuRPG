package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// #1259: the master's attacks and casts at a target behind total cover are warned. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

var shotWall = grid.Square{Col: 6, Row: 3}

// goblinShot puts the goblin on turn at (9,3) and Toren at (3,3) on an open map, with nobody next to the
// goblin: its shot is a plain d20.
func goblinShot(t *testing.T) (*armed, *playv1.Encounter, *flatMap) {
	t.Helper()
	a := newArmed(t)
	o := a.useFlatMap(t, gridColumns)
	e := a.passTo(t, a.threeAndAGoblin(t), "Goblin")
	a.put(t, "Goblin", 9, 3)
	a.put(t, "Pensantus", 14, 8)
	return a, e, o
}

func TestIssue1259_TheMastersTargetListMarksTheTargetUntargetable(t *testing.T) {
	t.Parallel()
	a, e, o := goblinShot(t)
	o.wall(shotWall)
	toren := a.id(t, "Toren")
	for _, at := range a.mustOptions(t, a.master, e, "Goblin").GetAttackTargets() {
		if at.GetAttackKey() != shortBow {
			continue
		}
		for _, tg := range at.GetTargets() {
			if tg.GetCombatantId() == toren {
				if !tg.GetUntargetable() {
					t.Errorf("the master's Toren = %v, want untargetable", tg)
				}
				return
			}
		}
	}
	t.Fatal("the master's list of the shortbow has no Toren")
}

// wizardWall is the wizard at (1,5) and Toren at (9,5), 40 ft, with a wall between them.
func wizardWall(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	o := a.useFlatMap(t, gridColumns)
	e := a.wizardFight(t, false, map[string][2]int32{npcMage: {1, 5}, "Toren": {9, 5}, "Pensantus": {1, 7}, "Brisa": {1, 8}})
	o.wall(grid.Square{Col: 5, Row: 5})
	return a, e
}

func TestIssue1259_APlayersShotThroughAWallIsStillRefused(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	o := a.useFlatMap(t, gridColumns)
	e := a.passTo(t, a.threeAndAGoblin(t), "Pensantus")
	o.wall(grid.Square{Col: 7, Row: 3}) // between Pensantus (10,3) and the goblin (4,3)
	_, err := a.attack(t, a.ana, e, "Pensantus", fireBolt, "Goblin", d20(15))
	wantEncounterBlocked(t, err, reasonCoverTotal)
}

// The master's lists mark total cover as a player's do, and a player's list keeps marking what the map covers.
func TestIssue1259_APlayersTargetListStillMarksTheTargetBehindAWall(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	o := a.useFlatMap(t, gridColumns)
	e := a.passTo(t, a.threeAndAGoblin(t), "Pensantus")
	o.wall(grid.Square{Col: 7, Row: 3}) // between Pensantus (10,3) and the goblin (4,3)
	if tg := targetOf(a.mustOptions(t, a.ana, e, "Pensantus"), fireBolt, "Goblin"); tg == nil || !tg.GetUntargetable() {
		t.Errorf("the player's Goblin for Fire Bolt = %v, want listed and untargetable", tg)
	}
}

func TestIssue1259_AShotAtHalfCoverRollsWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e, o := goblinShot(t)
	base := byLabel(t, a.get(t, a.master), "Toren").GetArmorClass()
	o.half = []grid.Square{shotWall}
	res := a.mustAttack(t, a.master, e, "Goblin", shortBow, "Toren", d20(1))
	if got := res.GetRoll().GetTargetArmorClass(); got != base+2 {
		t.Errorf("armor class = %d, want %d (half cover)", got, base+2)
	}
}

func TestIssue1259_AShotAfterTheMarkIsClearedRollsWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e, _ := goblinShot(t)
	c := &cave{armed: a}
	c.mark(t, "Toren", playv1.CoverDegree_COVER_DEGREE_TOTAL)
	c.mark(t, "Toren", playv1.CoverDegree_COVER_DEGREE_NONE)
	a.mustAttack(t, a.master, e, "Goblin", shortBow, "Toren", d20(1))
}

func TestIssue1259_AnAreaThatSeesTheTargetReachesItThroughTheCastersWall(t *testing.T) {
	t.Parallel()
	a, _ := wizardWall(t)
	res := (&cave{armed: a}).mustCastArea(t, a.master, npcMage, fireball, slotOfLevel(3), at(10, 5), nil)
	toren := byLabel(t, a.get(t, a.master), "Toren").GetId()
	for _, tg := range res.GetCast().GetTargets() {
		if tg.GetCombatantId() == toren {
			return
		}
	}
	t.Errorf("the Fireball %v does not reach Toren", res.GetCast().GetTargets())
}

// markedInTheatre is a combat without a map, with a goblin scout the players see, turn on turn and target
// marked with total cover.
func markedInTheatre(t *testing.T, turn, target string) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := multiattackFight(t, "monster:goblin", "Batedor")
	if _, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Batedor"), IdempotencyKey: newKey(), Hidden: false,
	})); err != nil {
		t.Fatalf("SetCombatantHidden(Batedor) error = %v", err)
	}
	e = a.passTo(t, e, turn)
	(&cave{armed: a}).mark(t, target, playv1.CoverDegree_COVER_DEGREE_TOTAL)
	return a, e
}

func TestIssue1259_APlayersShotAtAMarkedTargetWithoutAMapIsStillRefused(t *testing.T) {
	t.Parallel()
	a, e := markedInTheatre(t, "Pensantus", "Batedor")
	_, err := a.attack(t, a.ana, e, "Pensantus", fireBolt, "Batedor", d20(15))
	wantEncounterBlocked(t, err, reasonCoverTotal)
}

// coverWarned is the warning of total cover for one target.
func coverWarned(actor string, call ruleCall, kept func(*testing.T) [][]playv1.MasterRule, target string) warned {
	return warned{actor: actor, call: call, kept: kept, breaks: []*playv1.MasterRuleBreak{brk(ruleTotalCover, 0, target)}}
}

// shotCall is the goblin's shot at Toren through what block puts in the way.
func shotCall(t *testing.T, block func(*armed, *flatMap)) (*armed, warned) {
	t.Helper()
	a, e, o := goblinShot(t)
	block(a, o)
	return a, coverWarned("Goblin", a.attackCall(t, e, "Goblin", shortBow, "Toren", d20(15)), a.masterLines(e), a.id(t, "Toren"))
}

// healingWordThroughAWall is the master's Healing Word at Toren behind the wall, outside a combat.
func healingWordThroughAWall(t *testing.T, c *cave, caster *charactersv1.Character) (*armed, warned) {
	t.Helper()
	return c.armed, coverWarned("", c.outsideCall(t, caster, healingWord, c.toren), c.masterCasts(), c.toren.GetId())
}

func TestIssue1259_TheMastersCallThroughTotalCoverIsWarned(t *testing.T) {
	t.Parallel()
	for name, state := range map[string]func(t *testing.T) (*armed, warned){
		"a shot through a wall": func(t *testing.T) (*armed, warned) {
			t.Helper()
			return shotCall(t, func(_ *armed, o *flatMap) { o.wall(shotWall) })
		},
		"a shot at a marked target": func(t *testing.T) (*armed, warned) {
			t.Helper()
			return shotCall(t, func(a *armed, _ *flatMap) { (&cave{armed: a}).mark(t, "Toren", playv1.CoverDegree_COVER_DEGREE_TOTAL) })
		},
		"a spell attack line through a wall": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := wizardWall(t)
			return a, coverWarned(npcMage, a.attackCall(t, e, npcMage, fireBolt, "Toren", d20(15)), a.masterLines(e), a.id(t, "Toren"))
		},
		"a listed cast through a wall": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := wizardWall(t)
			call := a.listedCall(t, e, npcMage, holdPerson, 2, a.at(t, "Toren"), noCastRoll)
			return a, coverWarned(npcMage, call, a.masterLines(e), a.id(t, "Toren"))
		},
		"a shot at a marked target without a map": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := markedInTheatre(t, "Batedor", "Toren")
			return a, coverWarned("Batedor", a.attackCall(t, e, "Batedor", shortBow, "Toren", d20(15)), a.masterLines(e), a.id(t, "Toren"))
		},
		"a Healing Word of an NPC outside a combat": func(t *testing.T) (*armed, warned) {
			t.Helper()
			c := healerCave(t)
			priest := c.clericNPC(t, "Irmã Lúcia")
			c.onStage(t, priest)
			c.standOn(t, priest, brisaSquare)
			c.standOn(t, c.toren, torenSquare)
			c.terrain.addWalls(wallBetween)
			return healingWordThroughAWall(t, c, priest)
		},
		"a Healing Word of a player's cleric outside a combat": func(t *testing.T) (*armed, warned) {
			t.Helper()
			c := walledPair(t)
			return healingWordThroughAWall(t, c, c.bri)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, w := state(t)
			a.statesWarning(t, w)
		})
	}
}

// The attack that answers an offer is warned, and the confirmed call is the next try on the same offer.
func TestIssue1259_AnAnswerToAnOfferThroughTotalCoverGoesOnceConfirmed(t *testing.T) {
	t.Parallel()
	a, e := spentReactorOffer(t)
	offer := a.mustOffer(t, e, "Toren", "Batedor").GetEncounter().GetOpportunityOffers()[0].GetId()
	(&cave{armed: a}).mark(t, "Toren", playv1.CoverDegree_COVER_DEGREE_TOTAL)
	call := func(confirmed ...playv1.MasterRule) error {
		_, err := a.attackWithOffer(t, a.master, e, "Batedor", sword, "Toren", offer, confirmingAttack(d20(1), confirmed))
		return err
	}
	a.statesWarning(t, coverWarned("Batedor", call, a.masterLines(e), a.id(t, "Toren")))
}

// One warning names every rule a cast breaks, each target behind total cover once.
func TestIssue1259_OneWarningNamesTheCountTheCoverAndTheRange(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	o := a.useFlatMap(t, gridColumns)
	e := a.wizardFight(t, false, map[string][2]int32{npcMage: {1, 5}, "Toren": {9, 5}, "Brisa": {15, 5}, "Pensantus": {1, 7}})
	o.wall(grid.Square{Col: 5, Row: 5}) // between the wizard and both targets
	toren, brisa := a.id(t, "Toren"), a.id(t, "Brisa")
	a.statesWarning(t, warned{
		actor: npcMage, call: a.listedCall(t, e, npcMage, holdPerson, 2, a.at(t, "Toren", "Brisa"), noCastRoll), kept: a.masterLines(e),
		breaks: []*playv1.MasterRuleBreak{brk(ruleSpellRange, 10, brisa), brk(ruleTotalCover, 0, toren), brk(ruleTotalCover, 0, brisa), overCount(1)},
	})
}

// Twinned Spell checks each target on its own: two covered ones are two breaks, and no count.
func TestIssue1259_ATwinnedCastAtTwoCoveredTargetsNamesBoth(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	e := a.sorcererFight(t, nil)
	for _, label := range []string{"Goblin", "Capitão Goblin"} {
		(&cave{armed: a}).mark(t, label, playv1.CoverDegree_COVER_DEGREE_TOTAL)
	}
	goblin, captain := a.id(t, "Goblin"), a.id(t, "Capitão Goblin")
	call := func(confirmed ...playv1.MasterRule) error {
		_, err := a.master.combat.CastSpell(t.Context(), connect.NewRequest(&playv1.CastSpellRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CasterId: a.id(t, "Nael"), SpellKey: holdPerson, Slot: slotOfLevel(2), Targets: a.at(t, "Goblin"),
			Metamagic:      []*playv1.MetamagicChoice{{Key: rules.MetamagicTwinned, TargetIds: []string{captain}}},
			IdempotencyKey: newKey(), Roll: &playv1.CastSpellRequest_RollInApp{RollInApp: true}, ConfirmedRules: confirmed,
		}))
		return err
	}
	a.statesWarning(t, warned{
		actor: "Nael", call: call, kept: a.masterLines(e),
		breaks: []*playv1.MasterRuleBreak{brk(ruleTotalCover, 0, goblin), brk(ruleTotalCover, 0, captain)},
	})
}
