package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// What each reader gets of the creature, and what the undo puts back.

// cannonView is the fields of the creature the readers differ on.
type cannonView struct {
	ActsOnBonus, Commanded               bool
	RangeFt                              int32
	Block                                rulesv1.DisabledReasonCode
	Stays, Owner                         string
	HasHP                                bool
	HP, HPMax, Speed, Used, Left         int32
	State                                playv1.CombatantState
	HasInitiative, HasFace, HasInitBonus bool
}

func viewOfCannon(c *playv1.Combatant) cannonView {
	return cannonView{
		ActsOnBonus: c.GetActsOnOwnerBonus(), Commanded: c.GetCommanded(), RangeFt: c.GetCommandRangeFt(), Block: c.GetCommandBlock(),
		Stays: c.GetStaysPt(), Owner: c.GetOwnerCharacterId(), HasHP: c.HitPointsCurrent != nil, HP: c.GetHitPointsCurrent(), HPMax: c.GetHitPointsMax(),
		Speed: c.GetSpeedFt(), Used: c.GetMovementUsedFt(), Left: c.GetMovementLeftFt(), State: c.GetState(),
		HasInitiative: c.Initiative != nil, HasFace: c.InitiativeFace != nil, HasInitBonus: c.InitiativeBonus != nil,
	}
}

func TestCannonFieldsEachReaderGets(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	full := cannonView{
		ActsOnBonus: true, RangeFt: cannonRangeFt, Stays: cannonStays, Owner: f.gaia.GetId(), HasHP: true, HP: cannonHP, HPMax: cannonHP,
		Speed: cannonSpeedFt, Left: cannonSpeedFt, State: playv1.CombatantState_COMBATANT_STATE_UNHURT,
	}
	other := cannonView{ActsOnBonus: true, Owner: f.gaia.GetId(), State: playv1.CombatantState_COMBATANT_STATE_UNHURT}
	for who, tc := range map[string]struct {
		u    *user
		want cannonView
	}{"master": {f.master, full}, "owner": {f.ana, full}, "other player": {f.caio, other}} {
		if got := viewOfCannon(f.cannonOf(t, tc.u)); got != tc.want {
			t.Errorf("%s reads %+v, want %+v", who, got, tc.want)
		}
	}
}

// Undoing the summon of the creature takes it out and gives the use back, and the same summon again seats it the same way.
func TestCannonSummonInTheFightIsUndone(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	e := f.start(t, f.cannonPlan(false))
	f.summonInFight(t, e)
	f.wantSeats(t, "summoned", cannonOwner, "Canhão", "Sálvia", "Toren", "Goblin")

	f.undoLast(t, e)
	f.wantSeats(t, "undone", cannonOwner, "Sálvia", "Toren", "Goblin")
	if used := usedOf(f.vitals(t, f.gaia), cannonUses); used != 0 {
		t.Errorf("uses spent after the undo = %d, want 0", used)
	}
	f.summonInFight(t, e)
	f.wantSeats(t, "summoned again", cannonOwner, "Canhão", "Sálvia", "Toren", "Goblin")
	if got := f.turnStateOf(t, f.cannonOf(t, f.master).GetId()); got != turnCommanded {
		t.Errorf("turn state after the second summon = %q, want %q", got, turnCommanded)
	}
}

// A damage that defeats the creature is undone with its turn state and its seat.
func TestCannonDefeatIsUndoneWithItsTurnStateAndSeat(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	e := f.fightWithCannon(t)
	id := f.cannonOf(t, f.master).GetId()
	before := f.initiativeRowOf(t, id)
	if _, err := f.adjustHP(t, e, "Canhão", damageHP(500)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints(cannon) error = %v", err)
	}
	if !f.cannonOf(t, f.master).GetDefeated() {
		t.Fatal("the cannon was not defeated")
	}
	f.undoLast(t, e)
	c := f.cannonOf(t, f.master)
	if c.GetDefeated() || c.GetHitPointsCurrent() != cannonHP {
		t.Errorf("after the undo: defeated %v, %d hit points; want alive with %d", c.GetDefeated(), c.GetHitPointsCurrent(), cannonHP)
	}
	if got := f.turnStateOf(t, id); got != turnCommanded || f.initiativeRowOf(t, id) != before {
		t.Errorf("after the undo: turn state %q, initiative %s; want %q and %s", got, f.initiativeRowOf(t, id), turnCommanded, before)
	}
	f.wantSeats(t, "undone", cannonOwner, "Canhão", "Sálvia", "Toren", "Goblin")
}

// The end of a turn is no action the undo takes back: after it nothing is offered to undo, and the state stays.
func TestCannonTurnEndIsNotUndone(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	e := f.fightWithCannon(t)
	id := f.cannonOf(t, f.master).GetId()
	f.mustEndTurn(t, f.ana, e)
	if got := f.log(t, f.master, e).GetUndoableEventId(); got != "" {
		t.Errorf("undoable event after the turn ended = %q, want none", got)
	}
	wantBlockedBy(t, "UndoLastAction after the turn ended", f.undo(t, f.master, e, newKey()), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOTHING_TO_UNDO)
	if got := f.turnStateOf(t, id); got != turnIdle {
		t.Errorf("turn state = %q, want %q", got, turnIdle)
	}
}
