package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Walking and flying in one turn (SRD 5.1, "Using Different Speeds"): a creature
// with both chooses the way of each move, what was moved comes off each speed,
// and where it ends, on the ground or in the air, says what the ground does to
// it. Toren stands on (6,7), on turn. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

var (
	modeWalk = playv1.MoveMode_MOVE_MODE_WALK
	modeFly  = playv1.MoveMode_MOVE_MODE_FLY
)

// givenSpeeds gives a combatant a walking and a fly speed, in the air or not as
// one that joined the combat with them is.
func (c *cave) givenSpeeds(t *testing.T, label string, walk, fly int) {
	t.Helper()
	c.execSQL(t, `UPDATE combatants SET speed_ft = $2, speed_fly_ft = $3 WHERE id = $1`, c.id(t, label), walk, fly)
	c.airborneFromSpeeds(t, label)
}

// hasAirborne says whether the table keeps who is in the air. The helpers below
// write the column only where it exists, so that the other tests run either way.
func (a *armed) hasAirborne(t *testing.T) bool {
	t.Helper()
	var has bool
	if err := a.h.pool.QueryRow(t.Context(), `SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'combatants' AND column_name = 'airborne')`).Scan(&has); err != nil {
		t.Fatalf("look for the airborne column: %v", err)
	}
	return has
}

// setAirborne puts a combatant in the air or on the ground in the table.
func (a *armed) setAirborne(t *testing.T, label string, air bool) {
	t.Helper()
	if a.hasAirborne(t) {
		a.execSQL(t, `UPDATE combatants SET airborne = $2 WHERE id = $1`, a.id(t, label), air)
	}
}

// airborneFromSpeeds puts a combatant whose speeds a test wrote where one that
// joined with them is: in the air when it flies at least as fast as it walks.
func (a *armed) airborneFromSpeeds(t *testing.T, label string) {
	t.Helper()
	if a.hasAirborne(t) {
		a.execSQL(t, `UPDATE combatants SET airborne = COALESCE(speed_fly_ft, 0) > 0 AND speed_fly_ft >= speed_ft WHERE id = $1`, a.id(t, label))
	}
}

// modeCave is the cave with Toren on turn, given the two speeds.
func modeCave(t *testing.T, walk, fly int) *cave {
	t.Helper()
	c := newCave(t)
	c.fight(t)
	c.givenSpeeds(t, "Toren", walk, fly)
	return c
}

func inMode(m playv1.MoveMode) func(*playv1.MoveCombatantRequest) {
	return func(r *playv1.MoveCombatantRequest) { r.Mode = m }
}

// modeOptions is GetMoveOptions in the mode, as Toren's player.
func modeOptions(t *testing.T, c *cave, m playv1.MoveMode) (*playv1.GetMoveOptionsResponse, error) {
	t.Helper()
	return modeOptionsAs(t, c, c.caio, m)
}

// modeOptionsAs is GetMoveOptions of Toren in the mode, as u.
func modeOptionsAs(t *testing.T, c *cave, u *user, m playv1.MoveMode) (*playv1.GetMoveOptionsResponse, error) {
	t.Helper()
	res, err := u.combat.GetMoveOptions(t.Context(), connect.NewRequest(&playv1.GetMoveOptionsRequest{
		CampaignId: c.campaignID, EncounterId: c.get(t, c.master).GetId(), CombatantId: c.id(t, "Toren"), Mode: m,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

func mustModeOptions(t *testing.T, c *cave, m playv1.MoveMode) *playv1.GetMoveOptionsResponse {
	t.Helper()
	o, err := modeOptions(t, c, m)
	if err != nil {
		t.Fatalf("GetMoveOptions(%v) error = %v", m, err)
	}
	return o
}

// wantUsed checks what Toren spent.
func wantUsed(t *testing.T, c *cave, used int32) {
	t.Helper()
	if got := c.rideRowOf(t, "Toren").UsedDft; got != used {
		t.Errorf("Toren used %d, want %d", got, used)
	}
}

// wantAir checks Combatant.airborne of Toren as the master reads it.
func wantAir(t *testing.T, c *cave, air bool) {
	t.Helper()
	if got := c.who(t, c.master, "Toren").GetAirborne(); got != air {
		t.Errorf("airborne = %v, want %v", got, air)
	}
}

// Red: a creature of 30 ft walking and 30 ft flying walks 10 ft and then long
// jumps with that running start.
func TestAWalkOfACreatureThatFliesIsARunningStart(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeWalk))
	c.mustMove(t, c.caio, "Toren", 11, 7, jumpTo(longKind))
	wantUsed(t, c, 250)
}

// Red: the options price a square of difficult terrain by the mode, say what is
// left in each, and agree with the move.
func TestTheOptionsPriceTheWayChosen(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.terrain.paintDifficult(grid.Square{Col: 7, Row: 7})
	c.fight(t)
	c.givenSpeeds(t, "Toren", 30, 30)
	for _, tc := range []struct {
		mode playv1.MoveMode
		cost int32
	}{{modeWalk, 100}, {modeFly, 50}} {
		o := mustModeOptions(t, c, tc.mode)
		if o.GetMode() != tc.mode || !o.GetModeChoice() || o.GetWalkLeftDft() != 300 || o.GetFlyLeftDft() != 300 {
			t.Errorf("%v: mode %v, choice %v, walk %d, fly %d; want the mode, a choice, 300 and 300", tc.mode, o.GetMode(), o.GetModeChoice(), o.GetWalkLeftDft(), o.GetFlyLeftDft())
		}
		if r := reachableAt(o, 7, 7); r == nil || r.GetCostDft() != tc.cost {
			t.Errorf("%v: (7,7) = %v, want cost %d", tc.mode, r, tc.cost)
		}
		c.mustMove(t, c.caio, "Toren", 7, 7, inMode(tc.mode))
		wantUsed(t, c, tc.cost)
		c.undoLast(t)
	}
}

// Red: 10 ft on foot, then 10 ft of flight over water: no extra for the water,
// and nothing left in the air.
func TestAFlightAfterAWalkCrossesWaterAtTheLine(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.terrain.paintSurface(grid.SurfaceWater, grid.Square{Col: 9, Row: 7}, grid.Square{Col: 10, Row: 7})
	c.fight(t)
	c.givenSpeeds(t, "Toren", 40, 20)
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeWalk))
	c.mustMove(t, c.caio, "Toren", 10, 7, inMode(modeFly))
	wantUsed(t, c, 200)
	o := mustModeOptions(t, c, modeWalk)
	if o.GetFlyLeftDft() != 0 || o.GetWalkLeftDft() != 200 {
		t.Errorf("walk left %d, fly left %d; want 200 and 0", o.GetWalkLeftDft(), o.GetFlyLeftDft())
	}
}

// Red: what was moved counts against both speeds, and the combatant shows the
// most it has left.
func TestWhatWasMovedComesOffBothSpeeds(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 10, 80)
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeWalk))
	for mode, left := range map[playv1.MoveMode]int32{modeWalk: 0, modeFly: 700} {
		o := mustModeOptions(t, c, mode)
		if o.GetWalkLeftDft() != 0 || o.GetFlyLeftDft() != 700 || o.GetMovementLeftDft() != left {
			t.Errorf("%v: walk %d, fly %d, left %d; want 0, 700 and %d", mode, o.GetWalkLeftDft(), o.GetFlyLeftDft(), o.GetMovementLeftDft(), left)
		}
	}
	if got := c.who(t, c.caio, "Toren").GetMovementLeftDft(); got != 700 {
		t.Errorf("the combatant's movement left = %d, want 700", got)
	}
}

// Red: a move in the air is no running start; a walk after it is one, on its own
// length only.
func TestOnlyAWalkBuildsTheRunningStart(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	refused := func(what string, col int32) {
		t.Helper()
		_, err := c.move(t, c.caio, "Toren", col, 7, jumpTo(longKind))
		if b := wantEncounterBlocked(t, err, reasonTooFar); b.GetJumpLimitDft() != 80 || b.GetJumpRunningStart() {
			t.Errorf("%s: limit %d, running %v; want 80 and false", what, b.GetJumpLimitDft(), b.GetJumpRunningStart())
		}
	}
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeFly))
	refused("after a flight of 10 ft", 10)
	c.mustMove(t, c.caio, "Toren", 9, 7, inMode(modeWalk))
	refused("after a walk of 5 ft", 11)
	c.mustMove(t, c.caio, "Toren", 10, 7, inMode(modeWalk))
	c.mustMove(t, c.caio, "Toren", 12, 7, jumpTo(longKind))
	wantUsed(t, c, 300)
}

// Control: a creature that never chooses flies, as it costs today.
func TestACreatureThatNeverChoosesMovesAsBefore(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.terrain.paintDifficult(grid.Square{Col: 7, Row: 7})
	c.fight(t)
	c.givenSpeeds(t, "Toren", 30, 30)
	c.mustMove(t, c.caio, "Toren", 7, 7)
	wantUsed(t, c, 50)
}

// Red: after a walk, a move with no mode stays on foot.
func TestAMoveWithNoModeStaysOnFootAfterAWalk(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.terrain.paintDifficult(grid.Square{Col: 9, Row: 7})
	c.fight(t)
	c.givenSpeeds(t, "Toren", 30, 30)
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeWalk))
	c.mustMove(t, c.caio, "Toren", 9, 7)
	wantUsed(t, c, 200)
}

// Red on foot, control in the air: Spike Growth hurts a creature that walks
// through it and not one that flies over it. Pensantus, an ally of the Ogro, stands on the line, and the
// space of a creature costs 5 ft more in the air too. The Ogro is of one square here:
// a 2 x 2 creature ends on every square it newly enters in a walk of two.
func TestSpikeGrowthHurtsTheWayOnFootOnly(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		mode  playv1.MoveMode
		cost  int32
		hurts bool
	}{"on foot": {modeWalk, 200, true}, "in the air": {modeFly, 150, false}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := spikeCave(t)
			c.castSpikes(t, 14, 7)
			c.execSQL(t, `UPDATE combatants SET size = 'medium' WHERE id = $1`, c.id(t, "Ogro"))
			c.side(t, "Ogro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
			c.mustMove(t, c.master, "Ogro", 11, 7)
			c.mustMove(t, c.master, "Pensantus", 12, 7)
			c.givenSpeeds(t, "Ogro", 40, 60)
			c.passTo(t, c.get(t, c.master), "Ogro")
			if _, err := c.move(t, c.master, "Ogro", 13, 7, inMode(tc.mode)); err != nil {
				t.Fatalf("MoveCombatant(Ogro) error = %v", err)
			}
			if got := c.rideRowOf(t, "Ogro").UsedDft; got != tc.cost {
				t.Errorf("the Ogro used %d, want %d", got, tc.cost)
			}
			if got := c.spikeDamagesOf(t, "Ogro"); (len(got) != 0) != tc.hurts {
				t.Errorf("damages = %v, want hurt %v", got, tc.hurts)
			}
		})
	}
}

// Red: a prone creature that walked crawls.
func TestAProneCreatureThatWalksCrawls(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	c.mustMove(t, c.caio, "Toren", 7, 7, inMode(modeWalk))
	conditioned("Toren", "condition:prone")(t, c)
	c.mustMove(t, c.caio, "Toren", 8, 7)
	wantUsed(t, c, 150)
	if got := lastMove(t, c.log(t, c.master, c.get(t, c.master))); !got.GetMoveCrawling() {
		t.Errorf("the log = %v, want a crawl", got)
	}
}

// Red: prone in the air it keeps flying; choosing to walk lands it, crawling.
func TestAProneFlierKeepsFlyingUntilItWalks(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 60)
	conditioned("Toren", "condition:prone")(t, c)
	c.mustMove(t, c.caio, "Toren", 7, 7)
	wantUsed(t, c, 50)
	wantAir(t, c, true)
	if c.who(t, c.master, "Toren").GetCrawling() {
		t.Error("a prone flier in the air is said to crawl")
	}
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeWalk))
	wantUsed(t, c, 150)
	wantAir(t, c, false)
	if !c.who(t, c.master, "Toren").GetCrawling() {
		t.Error("a prone creature on the ground is not said to crawl")
	}
}

// Red: a prone creature on the ground does not take off.
func TestAProneCreatureOnTheGroundDoesNotTakeOff(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	c.mustMove(t, c.caio, "Toren", 7, 7, inMode(modeWalk))
	conditioned("Toren", "condition:prone")(t, c)
	_, err := c.move(t, c.caio, "Toren", 8, 7, inMode(modeFly))
	wantBlockedBy(t, "taking off prone", err, reasonStandUpFirst)
	wantUsed(t, c, 50)
}

// Red: a way the creature does not have is invalid, and it has no choice to
// make. A creature that hovers has none either
// (TestAHoveringMonsterHasNoWayToChoose).
func TestAWayTheCreatureDoesNotHaveIsInvalid(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		walk, fly int
		mode      playv1.MoveMode
	}{
		"fly with no fly speed":      {30, 0, modeFly},
		"walk with no walking speed": {0, 30, modeWalk},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := modeCave(t, tc.walk, tc.fly)
			_, err := c.move(t, c.caio, "Toren", 7, 7, inMode(tc.mode))
			wantCode(t, name, err, connect.CodeInvalidArgument)
			_, err = modeOptions(t, c, tc.mode)
			wantCode(t, "GetMoveOptions "+name, err, connect.CodeInvalidArgument)
			if mustModeOptions(t, c, playv1.MoveMode_MOVE_MODE_UNSPECIFIED).GetModeChoice() {
				t.Error("mode_choice = true, want false")
			}
		})
	}
}

// Red: a jump lands, and is paid by the walking speed.
func TestAJumpLandsAndIsPaidByTheWalkingSpeed(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 5, 30)
	wantAir(t, c, true)
	c.mustMove(t, c.caio, "Toren", 7, 7, jumpTo(longKind))
	wantUsed(t, c, 50)
	wantAir(t, c, false)
	_, err := c.move(t, c.caio, "Toren", 8, 7, jumpTo(longKind))
	wantBlockedBy(t, "a jump past the walking speed", err, reasonTooFar)
}

// Red: the undo of a walk puts the creature back in the air.
func TestTheUndoOfAWalkPutsTheCreatureBackInTheAir(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	c.mustMove(t, c.caio, "Toren", 7, 7, inMode(modeWalk))
	wantAir(t, c, false)
	c.undoLast(t)
	wantAir(t, c, true)
}

// Red: standing up on the ground costs half of the walking speed.
func TestStandingUpOnTheGroundCostsHalfOfTheWalkingSpeed(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 60)
	c.mustMove(t, c.caio, "Toren", 7, 7, inMode(modeWalk))
	conditioned("Toren", "condition:prone")(t, c)
	if _, err := c.standUp(t, c.caio, c.get(t, c.master), "Toren"); err != nil {
		t.Fatalf("StandUp() error = %v", err)
	}
	wantUsed(t, c, 200)
}

// Control: standing up in the air costs what it costs today, half of the fly
// speed.
func TestStandingUpInTheAirCostsHalfOfTheFlySpeed(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 60)
	conditioned("Toren", "condition:prone")(t, c)
	if _, err := c.standUp(t, c.caio, c.get(t, c.master), "Toren"); err != nil {
		t.Fatalf("StandUp() error = %v", err)
	}
	wantUsed(t, c, 300)
}

// Red: the master's forced move changes where the creature is only when it says
// the way.
func TestTheMastersForcedMoveSetsTheWayOnlyWhenItSaysOne(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	c.mustMove(t, c.master, "Toren", 7, 7)
	wantAir(t, c, true)
	c.mustMove(t, c.master, "Toren", 8, 7, inMode(modeWalk))
	wantAir(t, c, false)
	c.mustMove(t, c.master, "Toren", 9, 7)
	wantAir(t, c, false)
	c.mustMove(t, c.master, "Toren", 8, 7, inMode(modeFly))
	wantAir(t, c, true)
}

// Red: in the air and crawling are read by the owner and the master; another
// player gets neither.
func TestAirborneAndCrawlingAreTheOwnersAndTheMasters(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	check := func(air, crawl bool) {
		t.Helper()
		for _, u := range []*user{c.master, c.caio} {
			if got := c.who(t, u, "Toren"); got.GetAirborne() != air || got.GetCrawling() != crawl {
				t.Errorf("airborne %v, crawling %v; want %v and %v", got.GetAirborne(), got.GetCrawling(), air, crawl)
			}
		}
		if got := c.who(t, c.ana, "Toren"); got.GetAirborne() || got.GetCrawling() {
			t.Errorf("another player reads airborne %v, crawling %v; want neither", got.GetAirborne(), got.GetCrawling())
		}
	}
	check(true, false)
	c.mustMove(t, c.caio, "Toren", 7, 7, inMode(modeWalk))
	conditioned("Toren", "condition:prone")(t, c)
	check(false, true)
}

// Red: a walk and then a flight leave no running start: the long jump is held to
// the standing 8 ft.
func TestAFlightAfterAWalkLeavesNoRunningStart(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeWalk))
	c.mustMove(t, c.caio, "Toren", 9, 7, inMode(modeFly))
	_, err := c.move(t, c.caio, "Toren", 11, 7, jumpTo(longKind))
	if b := wantEncounterBlocked(t, err, reasonTooFar); b.GetJumpLimitDft() != 80 || b.GetJumpRunningStart() {
		t.Errorf("limit %d, running %v; want 80 and false", b.GetJumpLimitDft(), b.GetJumpRunningStart())
	}
}

// Red: a flight uses up the walking speed of 10 ft, so a jump, paid on foot, is
// too far though the creature is still in the air with 50 ft of flight left.
func TestAJumpAfterAFlightIsPaidByTheWalkingSpeed(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 10, 60)
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeFly))
	_, err := c.move(t, c.caio, "Toren", 9, 7, jumpTo(longKind))
	wantBlockedBy(t, "a jump with nothing left on foot", err, reasonTooFar)
	wantUsed(t, c, 100)
}

// Control: a creature with no walking speed jumps as it does today.
func TestACreatureThatCannotWalkJumpsAsBefore(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 0, 30)
	c.mustMove(t, c.caio, "Toren", 7, 7, jumpTo(longKind))
	wantUsed(t, c, 50)
}

// Red: after a walk, the options with no mode are the options on foot.
func TestTheOptionsWithNoModeStayOnFootAfterAWalk(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.terrain.paintDifficult(grid.Square{Col: 9, Row: 7})
	c.fight(t)
	c.givenSpeeds(t, "Toren", 30, 30)
	c.mustMove(t, c.caio, "Toren", 8, 7, inMode(modeWalk))
	o := mustModeOptions(t, c, playv1.MoveMode_MOVE_MODE_UNSPECIFIED)
	if o.GetMode() != modeWalk {
		t.Errorf("mode = %v, want walk", o.GetMode())
	}
	if r := reachableAt(o, 9, 7); r == nil || r.GetCostDft() != 100 {
		t.Errorf("(9,7) = %v, want cost 100", r)
	}
}

// Red: take_off_blocked holds a player's prone creature on the ground, and its
// options in the air of the take-off are refused. In the air it is false, and
// the master is never held.
func TestAProneCreatureOnTheGroundIsToldItCannotTakeOff(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	blocked := func(what string, u *user, want bool) {
		t.Helper()
		o, err := modeOptionsAs(t, c, u, playv1.MoveMode_MOVE_MODE_UNSPECIFIED)
		if err != nil {
			t.Fatalf("%s: GetMoveOptions error = %v", what, err)
		}
		if o.GetTakeOffBlocked() != want {
			t.Errorf("%s: take_off_blocked = %v, want %v", what, o.GetTakeOffBlocked(), want)
		}
	}
	conditioned("Toren", "condition:prone")(t, c)
	blocked("prone in the air", c.caio, false)
	c.mustMove(t, c.caio, "Toren", 7, 7, inMode(modeWalk))
	blocked("prone on the ground", c.caio, true)
	blocked("the master", c.master, false)
	_, err := modeOptions(t, c, modeFly)
	wantBlockedBy(t, "the flight's options of a prone creature", err, reasonStandUpFirst)
	o, err := modeOptionsAs(t, c, c.master, modeFly)
	if err != nil {
		t.Fatalf("the master's flight options = %v", err)
	}
	if o.GetMode() != modeFly {
		t.Errorf("the master's mode = %v, want fly", o.GetMode())
	}
}

// Red: mounting costs half of the speed the rider stands on, the walking one
// after a walk (5 ft, then 15 ft).
func TestMountingAfterAWalkCostsHalfOfTheWalkingSpeed(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 60)
	c.steed(t)
	c.mustMove(t, c.caio, "Toren", 6, 6, inMode(modeWalk))
	c.mustMount(t, c.caio, "Toren", "Ogro")
	wantUsed(t, c, 200)
}

// Control: in the air it costs half of the fly speed, as today.
func TestMountingInTheAirCostsHalfOfTheFlySpeed(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 60)
	c.steed(t)
	c.mustMount(t, c.caio, "Toren", "Ogro")
	wantUsed(t, c, 300)
}

// Red: dismounting on the ground costs half of the walking speed.
func TestDismountingOnTheGroundCostsHalfOfTheWalkingSpeed(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 60)
	c.steed(t)
	c.sitOn(t, "Toren", "Ogro")
	c.setAirborne(t, "Toren", false)
	if _, err := c.dismountAs(t, c.caio, "Toren", 6, 7); err != nil {
		t.Fatalf("DismountCombatant() error = %v", err)
	}
	wantUsed(t, c, 150)
}

// Red: a dragged creature keeps its own airborne, whatever way its grappler
// goes.
func TestADraggedCreatureKeepsItsOwnAirborne(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		grapplerFly int
		heldAir     bool
	}{"in the air, dragged on foot": {0, true}, "on the ground, dragged by a flier": {60, false}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := dragJumpCave(t)
			c.givenSpeeds(t, "Toren", 30, tc.grapplerFly)
			c.givenSpeeds(t, "Goblin 1", 30, 60)
			c.setAirborne(t, "Goblin 1", tc.heldAir)
			c.mustMove(t, c.caio, "Toren", 7, 7)
			if got := c.who(t, c.master, "Goblin 1").GetAirborne(); got != tc.heldAir {
				t.Errorf("the goblin's airborne = %v, want %v", got, tc.heldAir)
			}
		})
	}
}

// Red: the master's move of a landed NPC with no mode, and not forced, stays on
// foot and pays the difficult terrain.
func TestTheMastersMoveOfALandedCreatureWithNoModeStaysOnFoot(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.terrain.paintDifficult(grid.Square{Col: 11, Row: 7}) // the column the 2 x 2 ogre newly enters
	c.fight(t)
	c.mustMove(t, c.master, "Ogro", 9, 7)
	c.givenSpeeds(t, "Ogro", 40, 60)
	c.setAirborne(t, "Ogro", false)
	c.passTo(t, c.get(t, c.master), "Ogro")
	if _, err := c.move(t, c.master, "Ogro", 10, 7); err != nil {
		t.Fatalf("MoveCombatant(Ogro) error = %v", err)
	}
	if got := c.rideRowOf(t, "Ogro").UsedDft; got != 100 {
		t.Errorf("the Ogro used %d, want 100", got)
	}
	if c.who(t, c.master, "Ogro").GetAirborne() {
		t.Error("the Ogro took off")
	}
}

// Red: without a map a flier's spend and jump write no airborne, and a prone
// creature in the air pays the plain cost.
func TestWithoutAMapAFlierStaysInTheAirAndDoesNotCrawl(t *testing.T) {
	t.Parallel()
	a, e := jumpTheatre(t)
	a.execSQL(t, `UPDATE combatants SET speed_fly_ft = 60 WHERE id = $1`, a.id(t, "Toren"))
	a.airborneFromSpeeds(t, "Toren")
	air := func(what string) {
		t.Helper()
		if got := a.theatreCombatant(t, a.master, "Toren"); !got.GetAirborne() || got.GetCrawling() {
			t.Errorf("%s: airborne %v, crawling %v; want true and false", what, got.GetAirborne(), got.GetCrawling())
		}
	}
	air("premise")
	if _, err := a.jumpSpend(t, a.caio, e, "Toren", longKind, 50); err != nil {
		t.Fatalf("the jump = %v", err)
	}
	air("after a jump")
	a.setConditions(t, e, "Toren", "condition:prone")
	a.mustSpend(t, a.caio, e, "Toren", 10)
	air("after a spend while prone")
	if got := a.theatreCombatant(t, a.master, "Toren").GetMovementUsedDft(); got != 150 {
		t.Errorf("used %d, want 150 (5 ft of jump and 10 ft, not doubled)", got)
	}
}

// A creature whose fly speed hovers has no way to choose: walking is invalid.
func TestAHoveringFormHasNoWayToChoose(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	c.execSQL(t, `UPDATE combatants SET hovers = true WHERE id = $1`, c.id(t, "Toren"))
	_, err := c.move(t, c.caio, "Toren", 7, 7, inMode(modeWalk))
	wantCode(t, "a hovering creature's walk", err, connect.CodeInvalidArgument)
	if o := mustModeOptions(t, c, playv1.MoveMode_MOVE_MODE_UNSPECIFIED); o.GetModeChoice() || o.GetMode() != modeFly || o.GetWalkLeftDft() != 0 {
		t.Errorf("choice %v, mode %v, walk %d; want none, flight and 0", o.GetModeChoice(), o.GetMode(), o.GetWalkLeftDft())
	}
}

// A readied move is held to the most of both speeds, whatever way the readier stands in: it may be released on foot or in
// flight.
func TestAReadiedMoveHoldsTheMostOfBothSpeeds(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		walk, fly int
		air       bool
		release   playv1.MoveMode
	}{
		"landed, released flying":   {30, 60, false, modeFly},
		"in the air, released walk": {60, 30, true, modeWalk},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			e := a.threeAndAGoblin(t)
			if _, err := a.frozenMove(t, a.master, "Toren", 1, 6, func(r *playv1.MoveCombatantRequest) { r.Forced = true }); err != nil {
				t.Fatalf("the master puts Toren on the lane: %v", err)
			}
			a.execSQL(t, `UPDATE combatants SET speed_ft = $2, speed_fly_ft = $3 WHERE id = $1`, a.id(t, "Toren"), tc.walk, tc.fly)
			a.setAirborne(t, "Toren", tc.air)
			a.mustReady(t, a.caio, a.readyMoveRequest(t, e))
			e = a.mustEndTurn(t, a.master, e)
			if got := byLabel(t, a.get(t, a.master), "Toren").GetReadied().GetMoveFt(); got != 60 {
				t.Fatalf("move_ft = %d, want 60", got)
			}
			a.mustFire(t, e, "Toren")
			// 40 ft is past the 30 of the way Toren stands in.
			_, err := a.frozenMove(t, a.caio, "Toren", 9, 6)
			wantBlockedBy(t, "a move past the way Toren stands in", err, reasonTooFar)
			if _, err := a.frozenMove(t, a.caio, "Toren", 9, 6, inMode(tc.release)); err != nil {
				t.Fatalf("the readied move the other way: %v", err)
			}
		})
	}
}

// A move that a creature the player does not see stops before its first square changes nothing: no take-off, no coming down.
func TestAMoveStoppedUnseenBeforeItsFirstSquareKeepsTheWay(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		air  bool
		col  int32
		edit func(*playv1.MoveCombatantRequest)
	}{
		"a walk out of the air": {true, 8, inMode(modeWalk)},
		"a take-off":            {false, 8, inMode(modeFly)},
		"a jump out of the air": {true, 7, jumpTo(longKind)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := spikeCave(t)
			c.castSpikes(t, 6, 7) // over Toren's own square: a flight that ended on foot would enter it
			for label, col := range map[string]int32{"Toren": 6, "Ogro": 7} {
				c.execSQL(t, `UPDATE combatants SET grid_col = $2, grid_row = 7 WHERE id = $1`, c.id(t, label), col)
			}
			c.givenSpeeds(t, "Toren", 30, 30)
			c.setAirborne(t, "Toren", tc.air)
			c.hide(t, "Ogro")
			c.mustMove(t, c.caio, "Toren", tc.col, 7, tc.edit)
			wantAir(t, c, tc.air)
			wantUsed(t, c, 0)
			if got := c.rideRowOf(t, "Toren"); got.Col != 6 {
				t.Errorf("Toren is on col %d, want 6", got.Col)
			}
			if got := c.spikeDamagesOf(t, "Toren"); len(got) != 0 {
				t.Errorf("damages = %v, want no zone entered", got)
			}
		})
	}
}

// A way that is none of the enum's is an invalid argument, in the move and in its options.
func TestAnUnknownWayIsInvalid(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	const unknown = playv1.MoveMode(7)
	_, err := c.move(t, c.caio, "Toren", 7, 7, inMode(unknown))
	wantCode(t, "a move of an unknown way", err, connect.CodeInvalidArgument)
	_, err = modeOptions(t, c, unknown)
	wantCode(t, "the options of an unknown way", err, connect.CodeInvalidArgument)
	wantUsed(t, c, 0)
}

// Toren walks 30 and flies 50, on the ground with 10 ft spent: the speed he reads is the one what is left is taken from.
func TestAGroundedFlierReadsTheSpeedItsMovementLeftIsTakenFrom(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 50)
	c.setAirborne(t, "Toren", false)
	c.execSQL(t, `UPDATE combatants SET movement_used_dft = 100, movement_used_ft = 10 WHERE id = $1`, c.id(t, "Toren"))
	if got := c.who(t, c.caio, "Toren"); got.GetSpeedDft() != 500 || got.GetMovementLeftDft() != 400 {
		t.Errorf("speed %d, left %d; want 500 and 400", got.GetSpeedDft(), got.GetMovementLeftDft())
	}
	if m := c.mustOptions(t, c.caio, c.get(t, c.caio), "Toren").GetOptions().GetEconomy().GetMovement(); m.GetSpeedDft() != 500 || m.GetLeftDft() != 400 {
		t.Errorf("turn options speed %d, left %d; want 500 and 400", m.GetSpeedDft(), m.GetLeftDft())
	}
}
