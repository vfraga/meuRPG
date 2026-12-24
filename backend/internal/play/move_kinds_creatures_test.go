package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The master's creatures and the ways of moving: an NPC of the bestiary flies, lands and jumps with the speeds of its stat
// block, is felt by tremorsense only on the ground, and holds as far as it reaches. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

// tremorCave is the turn of an eagle (walk 10 ft, fly 80 ft) on (10,7), beside a blinded bulette (tremorsense 60 ft) of the
// party's side on (9,7). With a rider, an orc sits on the eagle.
func tremorCave(t *testing.T, rider bool) *cave {
	t.Helper()
	c := newCave(t)
	e := c.start(t, plan{
		npcs: []*playv1.Participant{
			{CharacterId: c.bestiaryNPC(t, "monster:giant-eagle", "Alvo").GetId()},
			{CharacterId: c.bestiaryNPC(t, "monster:orc", "Ginete").GetId()},
			{CharacterId: c.bestiaryNPC(t, "monster:bulette", "Vigia").GetId()},
		},
		npcRolls: []int{20, 19, 2},
		players:  map[string]int32{"Toren": 5, "Pensantus": 4, "Brisa": 3},
		reveal:   []string{"Alvo", "Ginete", "Vigia"},
		at:       map[string][2]int32{"Toren": {1, 7}, "Pensantus": {2, 7}, "Brisa": {3, 7}, "Vigia": {8, 7}, "Alvo": {10, 7}, "Ginete": {16, 8}},
	})
	c.side(t, "Vigia", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	c.setConditions(t, e, "Vigia", "condition:blinded")
	if rider {
		c.sitOn(t, "Ginete", "Alvo")
	}
	c.passTo(t, e, "Alvo")
	return c
}

// Tremorsense feels what touches the ground (SRD 5.1), so a creature that may fly is felt once it landed and not once it
// takes off, and so is the pair on it. The master's warning says what the move then offers.
func TestTremorsenseFeelsAFlierThatLandedUntilItTakesOff(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		land  bool
		rider bool
		mode  playv1.MoveMode
		want  []string
	}{
		{"in the air", false, false, modeFly, nil},
		{"landed, it walks off", true, false, modeWalk, []string{"Vigia"}},
		{"landed, it takes off", true, false, modeFly, nil},
		{"a pair in the air", false, true, modeFly, nil},
		{"a pair that landed walks off", true, true, modeWalk, []string{"Vigia"}},
		{"a pair that landed takes off", true, true, modeFly, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runLandedTremor(t, tc.land, tc.rider, tc.mode, tc.want)
		})
	}
}

// runLandedTremor moves the eagle off beside the bulette, landed first or not, and checks the warning and the offers.
func runLandedTremor(t *testing.T, land, rider bool, mode playv1.MoveMode, want []string) {
	t.Helper()
	c := tremorCave(t, rider)
	if land {
		if _, err := c.move(t, c.master, "Alvo", 10, 7, inMode(modeWalk)); err != nil {
			t.Fatalf("the landing = %v", err)
		}
	}
	opts, err := c.optionsInMode(t, "Alvo", mode)
	if err != nil {
		t.Fatalf("GetMoveOptions error = %v", err)
	}
	if r := squareAt(opts, 12, 7); r == nil || (len(r.GetProvokesReactorIds()) > 0) != (len(want) > 0) {
		t.Errorf("the warning on (12,7) = %v, want an attack: %v", r, len(want) > 0)
	}
	if _, err := c.move(t, c.master, "Alvo", 12, 7, inMode(mode)); err != nil {
		t.Fatalf("the move = %v", err)
	}
	c.wantOffered(t, "leaving the bulette", want...)
}

// optionsInMode are the move options the master reads for a way.
func (c *cave) optionsInMode(t *testing.T, label string, m playv1.MoveMode) (*playv1.GetMoveOptionsResponse, error) {
	t.Helper()
	res, err := c.master.combat.GetMoveOptions(t.Context(), connect.NewRequest(&playv1.GetMoveOptionsRequest{
		CampaignId: c.campaignID, EncounterId: c.get(t, c.master).GetId(), CombatantId: c.id(t, label), Mode: m,
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// The speeds the NPC card lists and the counters of the move are one number: what is left by either way is that way's speed
// now less what was spent, whatever changes the speeds.
func TestTheSpeedsNowAreTheOnesTheCountersCount(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*playdb.Combatant){
		"as it is":   func(*playdb.Combatant) {},
		"Dash":       func(c *playdb.Combatant) { c.Dashed = true },
		"half speed": func(c *playdb.Combatant) { c.EffectSpeedPct = 50 },
		"10 ft more": func(c *playdb.Combatant) { c.EffectSpeedAddFt = 10 },
		"grappled":   func(c *playdb.Combatant) { c.Conditions = []string{condGrappled} },
		"landed":     func(c *playdb.Combatant) { c.Airborne = false },
	} {
		c := playdb.Combatant{SpeedFt: 30, SpeedFlyFt: 80, Airborne: true, MovementUsedDft: 50}
		change(&c)
		out := &playv1.Combatant{}
		shareEconomy(out, c, grid.SurfaceFloor)
		now := out.GetSpeedsNow()
		if out.GetSpeedDft() != now.GetFlyDft() || out.GetMovementLeftDft() != max(now.GetFlyDft()-50, 0) {
			t.Errorf("%s: speed_dft = %d and left = %d, want %d and it less 50", name, out.GetSpeedDft(), out.GetMovementLeftDft(), now.GetFlyDft())
		}
		walk, fly := bodyOf(c).In(modeWalk).Speeds(), bodyOf(c).In(modeFly).Speeds()
		if got := [2]int{walk.FloorDFt, fly.FloorDFt}; got != [2]int{int(now.GetWalkDft()), int(now.GetFlyDft())} {
			t.Errorf("%s: the ways count from %v, the card says %d and %d", name, got, now.GetWalkDft(), now.GetFlyDft())
		}
	}
}

// eagleOverWeb is the turn of an eagle NPC on (16,5), beside Pensantus's Web over columns 17 to 20, rows 2 to 5.
func eagleOverWeb(t *testing.T) *cave {
	t.Helper()
	c := zoneCave(t)
	e := c.zoneFight(t)
	label := newcomer(t, e, c.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) { r.CreatureKey, r.Count = "monster:giant-eagle", 1 }).GetEncounter())
	c.execSQL(t, `UPDATE combatants SET label = 'Ave' WHERE id = $1`, c.id(t, label))
	c.mustMove(t, c.master, "Pensantus", 17, 7)
	c.mustMove(t, c.master, "Ave", 16, 5)
	c.passTo(t, c.get(t, c.master), "Pensantus")
	c.mustCastArea(t, c.ana, "Pensantus", webKey, slotOfLevel(2), at(18, 3), nil)
	c.passTo(t, c.get(t, c.master), "Ave")
	return c
}

// #1226 for the master's flier: an NPC with the fly speed of its stat block pays the Web it flies through.
func TestAnNPCThatFliesPaysForTheWeb(t *testing.T) {
	t.Parallel()
	c := eagleOverWeb(t)
	c.h.roller.queue(20) // the web's Dexterity save
	if _, err := c.move(t, c.master, "Ave", 18, 5); err != nil {
		t.Fatalf("the flight = %v", err)
	}
	if got := c.rideRowOf(t, "Ave").UsedDft; got != 200 {
		t.Errorf("flying through two web squares spent %d, want 200", got)
	}
}

// #1229 for the master's flier: it walks its 10 ft, flies the rest of its 80 and lands.
func TestAnNPCWalksFliesAndLands(t *testing.T) {
	t.Parallel()
	c := tremorCave(t, false)
	for _, step := range []struct {
		col  int32
		mode playv1.MoveMode
		used int32
		air  bool
	}{{11, modeWalk, 50, false}, {14, modeFly, 200, true}, {14, modeWalk, 200, false}} {
		if _, err := c.move(t, c.master, "Alvo", step.col, 7, inMode(step.mode)); err != nil {
			t.Fatalf("to column %d %v = %v", step.col, step.mode, err)
		}
		if got := c.who(t, c.master, "Alvo"); got.GetMovementUsedDft() != step.used || got.GetAirborne() != step.air {
			t.Errorf("at column %d: used %d, airborne %v; want %d and %v", step.col, got.GetMovementUsedDft(), got.GetAirborne(), step.used, step.air)
		}
	}
	wantLanded(t, c, c.master)
	_, err := c.move(t, c.master, "Alvo", 13, 7, inMode(modeWalk))
	wantBlockedBy(t, "a walk past the walking speed", err, reasonTooFar)
}

// #1229: a creature whose stat block has no walking speed never walks (SRD 5.1, "Speed"). A swarm of bats (fly 30 ft, no
// hover) has no choice, is refused the walk and the landing, and is in the air at the start, after a drag and after a jump.
func TestACreatureWithNoWalkingSpeedNeverWalks(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	beastFight(t, c, "monster:swarm-of-bats")
	inTheAir := func(when string) {
		t.Helper()
		if got := c.who(t, c.master, beastLabel); !got.GetAirborne() || got.GetSpeedFt() != 0 || got.GetSpeedDft() != 300 {
			t.Errorf("%s: airborne %v, walks %d ft, speed %d; want in the air, 0 and 300", when, got.GetAirborne(), got.GetSpeedFt(), got.GetSpeedDft())
		}
	}
	inTheAir("at the start")
	c.passTo(t, c.get(t, c.master), beastLabel)
	at := c.who(t, c.master, beastLabel)
	col, row := at.GetCol(), at.GetRow()

	opts, err := c.optionsInMode(t, beastLabel, playv1.MoveMode_MOVE_MODE_UNSPECIFIED)
	if err != nil {
		t.Fatalf("GetMoveOptions error = %v", err)
	}
	if opts.GetModeChoice() || opts.GetWalkLeftDft() != 0 || opts.GetFlyLeftDft() != 300 {
		t.Errorf("choice %v, %d left on foot, %d flying; want none, 0 and 300", opts.GetModeChoice(), opts.GetWalkLeftDft(), opts.GetFlyLeftDft())
	}
	_, err = c.optionsInMode(t, beastLabel, modeWalk)
	wantCode(t, "its walking options", err, connect.CodeInvalidArgument)
	_, err = c.move(t, c.master, beastLabel, col+1, row, inMode(modeWalk))
	wantCode(t, "its walk", err, connect.CodeInvalidArgument)
	_, err = c.move(t, c.master, beastLabel, col, row, inMode(modeWalk))
	wantCode(t, "its landing", err, connect.CodeInvalidArgument)

	c.mustMove(t, c.master, beastLabel, col+1, row)
	inTheAir("after a drag")
	if _, err := c.move(t, c.master, beastLabel, col+2, row, jumpTo(playv1.JumpKind_JUMP_KIND_LONG)); err != nil {
		t.Fatalf("the jump = %v", err)
	}
	inTheAir("after a jump")
}

// The other side of the rule: a fish walks nowhere and flies nowhere, so it keeps its best speed as its own.
func TestAFishKeepsItsSwimmingSpeedAsItsOwn(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	beastFight(t, c, "monster:reef-shark")
	if got := c.who(t, c.master, beastLabel); got.GetAirborne() || got.GetSpeedFt() != 40 || got.GetSpeedDft() != 400 {
		t.Errorf("airborne %v, speed_ft %d, speed_dft %d; want on the ground, 40 and 400", got.GetAirborne(), got.GetSpeedFt(), got.GetSpeedDft())
	}
}

// #1229: the master lands and lifts an NPC where it stands, with nothing left to move: no movement is spent, nobody gets an
// opportunity attack, and the undo of each puts it back as it was.
func TestTheMasterLandsAndLiftsAnNPCWhereItStands(t *testing.T) {
	t.Parallel()
	c := tremorCave(t, false)
	c.execSQL(t, `UPDATE combatants SET movement_used_dft = 800 WHERE id = $1`, c.id(t, "Alvo"))
	want := func(when string, air bool) {
		t.Helper()
		if got := c.who(t, c.master, "Alvo"); got.GetAirborne() != air || got.GetMovementUsedDft() != 800 || got.GetCol() != 10 || got.GetRow() != 7 {
			t.Errorf("%s: airborne %v, used %d, on (%d,%d); want %v, 800 and (10,7)", when, got.GetAirborne(), got.GetMovementUsedDft(), got.GetCol(), got.GetRow(), air)
		}
	}
	for _, step := range []struct {
		when string
		mode playv1.MoveMode
		air  bool
	}{{"landed", modeWalk, false}, {"lifted", modeFly, true}} {
		if _, err := c.move(t, c.master, "Alvo", 10, 7, inMode(step.mode)); err != nil {
			t.Fatalf("%s: MoveCombatant error = %v", step.when, err)
		}
		want(step.when, step.air)
		c.wantOffered(t, step.when)
	}
	c.undoLast(t)
	want("the lift undone", false)
	c.undoLast(t)
	want("the landing undone", true)
}

// The jump of the master's flier starts and ends on the ground.
func TestAnNPCThatFliesJumpsFromTheGround(t *testing.T) {
	t.Parallel()
	c := tremorCave(t, false)
	if _, err := c.move(t, c.master, "Alvo", 11, 7, jumpTo(playv1.JumpKind_JUMP_KIND_LONG)); err != nil {
		t.Fatalf("the jump = %v", err)
	}
	if c.who(t, c.master, "Alvo").GetAirborne() {
		t.Error("the eagle is in the air after its jump, want on the ground")
	}
}

// A hold farther than 5 ft (a snake that reaches 10 ft, an octopus that reaches 15) goes along with a long jump: the victim
// ends beside the landing, so the hold is neither broken nor stretched, wherever the jump goes and with the square behind
// taken.
func TestALongJumpKeepsAHoldFartherThanFiveFeet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, monster string
		from, to      [2]int32
		taken         bool
		want          [2]int32
	}{
		{"away from the victim", longSnake, [2]int32{5, 3}, [2]int32{7, 3}, false, [2]int32{6, 3}},
		{"past the victim's side", longSnake, [2]int32{5, 3}, [2]int32{4, 4}, false, [2]int32{5, 3}},
		{"with the square behind taken", longSnake, [2]int32{5, 3}, [2]int32{7, 3}, true, [2]int32{6, 2}},
		{"from 15 ft", octopusKey, [2]int32{6, 3}, [2]int32{8, 3}, false, [2]int32{7, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			c := a.arena(t, arenaPlan{monster: tc.monster, at: map[string][2]int32{"Hobgoblin": tc.from, "Goblin": {12, 8}}}) // the Goblin out of the octopus's landing
			c.grappleByDC(t, c.hob, "Toren", 16)
			if tc.taken {
				c.put(t, "Goblin", 6, 3)
			}
			c.mustJump(t, c.hob, tc.to)
			c.wantHold(t, "Toren", c.hob, 16)
			toren := byLabel(t, a.get(t, a.master), "Toren")
			if got := [2]int32{toren.GetCol(), toren.GetRow()}; !slices.Equal(got[:], tc.want[:]) {
				t.Errorf("the victim is on %v, want %v", got, tc.want)
			}
		})
	}
}

// mustJump is the master's long jump of a creature.
func (c *cx) mustJump(t *testing.T, label string, to [2]int32) {
	t.Helper()
	_, err := c.master.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: c.campaignID, EncounterId: c.e.GetId(), CombatantId: c.id(t, label), IdempotencyKey: newKey(),
		Col: to[0], Row: to[1], Jump: playv1.JumpKind_JUMP_KIND_LONG,
	}))
	if err != nil {
		t.Fatalf("the jump of %s = %v", label, err)
	}
}
