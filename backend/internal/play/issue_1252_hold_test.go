package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1252: a grapple the master confirmed from past the reach holds where it was taken or nearer. These tests need the
// database (MEURPG_TEST_DATABASE_URL).

// orcHolds is a fight where the orc grapples Toren, who stands on toCol of the orc's row, and wins: responder
// rolls Toren's side.
func orcHolds(t *testing.T, toCol int32, responder func(x *cx) *user, confirmed ...playv1.MasterRule) *cx {
	t.Helper()
	p := orcAt15ft
	p.toCol = toCol
	x := reachFight(t, p)
	if err := x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, orcName, "Toren")(confirmed...); err != nil {
		t.Fatalf("StartContest() error = %v", err)
	}
	for _, c := range x.state(t, x.master).GetContests() {
		if c.GetStatus() == playv1.ContestStatus_CONTEST_STATUS_AWAITING_DEFENDER {
			x.mustRespond(t, responder(x), c.GetId(), playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, 1)
		}
	}
	x.wantHeld(t, "a won grapple", true)
	return x
}

func byTheMaster(x *cx) *user { return x.master }

func byTorensPlayer(x *cx) *user { return x.caio }

// wantHeld checks that Toren is grappled, or not.
func (x *cx) wantHeld(t *testing.T, when string, want bool) {
	t.Helper()
	if got := x.hasCondition(t, "Toren", condGrappled); got != want {
		t.Fatalf("after %s Toren grappled = %v, want %v", when, got, want)
	}
}

// takenFt reads how far apart the two were when Toren was taken.
func (x *cx) takenFt(t *testing.T) int32 {
	t.Helper()
	var ft int32
	if err := x.h.pool.QueryRow(t.Context(), `SELECT taken_ft FROM combat_holds WHERE grappled_id = $1`, x.id(t, "Toren")).Scan(&ft); err != nil {
		t.Fatalf("read the hold: %v", err)
	}
	return ft
}

func TestIssue1252_AGrappleConfirmedPastTheReachHoldsUntilTheyAreFartherApart(t *testing.T) {
	t.Parallel()
	x := orcHolds(t, 4, byTheMaster, ruleReach) // 15 ft
	if got := x.takenFt(t); got != 15 {
		t.Errorf("taken_ft = %d, want 15", got)
	}
	x.setConditions(t, x.e, "Goblin", condProne)
	x.wantHeld(t, "another write", true)
	x.put(t, "Toren", 3, 5) // 10 ft, still past the reach of 5 ft
	x.wantHeld(t, "a move nearer", true)
	x.put(t, "Toren", 4, 5)
	x.wantHeld(t, "a move back to where it was taken", true)
	x.put(t, "Toren", 5, 5) // 20 ft
	x.wantHeld(t, "a move 5 ft farther", false)
}

func TestIssue1252_APlayersAnswerToAConfirmedGrappleKeepsTheHold(t *testing.T) {
	t.Parallel()
	x := orcHolds(t, 4, byTorensPlayer, ruleReach)
	x.setConditions(t, x.e, "Goblin", condProne)
	x.wantHeld(t, "another write", true)
	x.put(t, "Toren", 5, 5)
	x.wantHeld(t, "a move 5 ft farther", false)
}

func TestIssue1252_AGrappleInReachEndsPastTheReach(t *testing.T) {
	t.Parallel()
	x := orcHolds(t, 2, byTheMaster) // 5 ft
	if got := x.takenFt(t); got != 0 {
		t.Errorf("taken_ft = %d, want 0", got)
	}
	x.put(t, "Toren", 3, 5)
	x.wantHeld(t, "a move past the reach", false)
}

func TestIssue1252_AHoldFromAHitConfirmedPastTheReachHoldsUntilTheyAreFartherApart(t *testing.T) {
	t.Parallel()
	x := reachFight(t, reachPlan{creature: constrictorKey, name: "Laço", cols: 40, toCol: 4}) // 15 ft
	x.h.roller.queue(19)
	hit := x.mustAttack(t, x.master, x.e, "Laço", "basic:1", "Toren", confirmingAttack(inAppRoll, []playv1.MasterRule{ruleReach}))
	x.land(t, x.e, hit.GetPendingDamage().GetId())
	x.applyRider(t, x.e)
	x.wantHeld(t, "a hit confirmed past the reach", true)
	x.setConditions(t, x.e, "Goblin", condProne)
	x.wantHeld(t, "another write", true)
	x.put(t, "Toren", 5, 5) // 20 ft
	x.wantHeld(t, "a move 5 ft farther", false)
}
