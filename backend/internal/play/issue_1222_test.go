package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1222: the master's casts past a spell's number of targets are warned. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

// countFight is the wizard in a combat without a map.
func countFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	e := a.wizardFight(t, true, nil)
	return a, e
}

func TestIssue1222_TheMastersCastPastItsCountIsWarned(t *testing.T) {
	t.Parallel()
	for name, state := range map[string]func(t *testing.T) (*armed, warned){
		"Hold Person at two with a 2nd-level slot": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := countFight(t)
			return a, warned{
				actor: npcMage, call: a.listedCall(t, e, npcMage, holdPerson, 2, a.at(t, "Toren", "Brisa"), noCastRoll),
				kept: a.masterLines(e), breaks: []*playv1.MasterRuleBreak{overCount(1)},
			}
		},
		"four rays with a 2nd-level slot": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := countFight(t)
			return a, warned{
				actor: npcMage, call: a.listedCall(t, e, npcMage, scorchingRay, 2, rayTargets(t, a, map[string]int32{"Toren": 4}, "Toren"), poolInApp),
				kept: a.masterLines(e), breaks: []*playv1.MasterRuleBreak{overCount(3)},
			}
		},
		"a 1st-level Bless at four outside a combat": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, priest, four := blessTable(t)
			return a, warned{call: a.outsideCall(t, priest, blessKey, four...), kept: a.masterCasts(), breaks: []*playv1.MasterRuleBreak{overCount(3)}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, w := state(t)
			a.statesWarning(t, w)
		})
	}
}

func TestIssue1222_HoldPersonWithAThirdLevelSlotTakesTwoWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := countFight(t)
	a.mustCast(t, a.master, e, npcMage, holdPerson, slotOfLevel(3), a.at(t, "Toren", "Brisa"), noCastRoll)
}

func TestIssue1222_ScorchingRayPastItsRaysIsWarned(t *testing.T) {
	t.Parallel()
	a, e := countFight(t)
	a.wantWarnedUnspent(t, npcMage, "four rays with a 2nd-level slot", func() error {
		_, err := a.cast(t, a.master, e, npcMage, scorchingRay, slotOfLevel(2), rayTargets(t, a, map[string]int32{"Toren": 4}, "Toren"), poolInApp)
		return err
	})
}

func TestIssue1222_MoreTargetsThanACastTakesIsRefusedForTheMasterToo(t *testing.T) {
	t.Parallel()
	a, e := countFight(t)
	_, err := a.cast(t, a.master, e, npcMage, scorchingRay, slotOfLevel(2), rayTargets(t, a, map[string]int32{"Toren": 11}, "Toren"), poolInApp)
	wantCode(t, "eleven rays", err, connect.CodeInvalidArgument)
}

// blessTable is the casting party with an NPC cleric and four characters to bless.
func blessTable(t *testing.T) (*armed, *charactersv1.Character, []*charactersv1.Character) {
	t.Helper()
	a := newCastingParty(t)
	priest := a.clericNPC(t, "Irmã Lúcia")
	a.onStage(t, priest)
	return a, priest, []*charactersv1.Character{a.toren, a.pens, a.bri, a.castCharEnemy(t, "Guarda do Portão")}
}

func TestIssue1222_BlessWithinItsCountGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ slot, targets int32 }{"three at the 1st level": {1, 3}, "four at the 2nd level": {2, 4}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, priest, four := blessTable(t)
			a.mustCastOut(t, a.master, priest, blessKey, slotOfLevel(tc.slot), false, four[:tc.targets])
		})
	}
}

func TestIssue1222_APlayersBlessPastItsCountIsStillRefused(t *testing.T) {
	t.Parallel()
	a, _, four := blessTable(t)
	// The fourth is an NPC: a player aims at one on the stage, naming its place there.
	a.onStage(t, four[3])
	var place string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT id FROM stage_npcs WHERE character_id = $1`, four[3].GetId()).Scan(&place); err != nil {
		t.Fatalf("read the NPC's place on the stage: %v", err)
	}
	_, err := a.castOut(t, a.bia, a.bri, blessKey, slotOfLevel(1), false, four, func(r *playv1.CastSpellOutsideCombatRequest) { r.TargetIds[3] = place })
	wantCode(t, "a player's Bless at four", err, connect.CodeInvalidArgument)
}

func TestIssue1222_TheMastersTargetsFarApartGoWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := newSrdTargets(t, "Mago", 4)
	a.mustCast(t, a.master, e, "Mago", acidSplash, nil, a.at(t, "Goblin 1", "Goblin 3"), noCastRoll)
}
