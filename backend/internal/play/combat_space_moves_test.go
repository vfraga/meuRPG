package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Teleports, pushes and traps with a creature of 2 x 2 squares (#973).

func TestSpaceTeleportOntoAFarSquareIsRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		master bool
		want   playv1.EncounterBlockedReason
	}{
		{"a player", false, blockedUnavailable},
		{"the master", true, blockedOccupied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newMistyCave(t)
			e := c.spaceFight(t)
			c.passTo(t, e, "Pensantus")
			c.aim(t, map[string][2]int32{"Ogro": {9, 7}, "Pensantus": {12, 7}})
			u := c.ana
			if tc.master {
				u = c.master
			}
			_, err := c.misty(t, u, at(10, 8)) // the ogre's (c+1, r+1)
			wantBlockedBy(t, "Misty Step onto the far square", err, tc.want)
		})
	}
}

// waveAt puts the three creatures on their squares and has Pensantus cast Thunderwave toward the east.
func (c *cave) waveAt(t *testing.T, at map[string][2]int32) {
	t.Helper()
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	c.aim(t, at)
	c.wave(t)
}

func TestSpaceAPushStopsBeforeAFarSquare(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	// The ogre stands outside the cube (columns 18 to 20) with (21, 6), not its stored square, on the goblin's way.
	c.waveAt(t, map[string][2]int32{"Ogro": {21, 5}, "Pensantus": {17, 6}, "Goblin 1": {19, 6}})
	wantSquare(t, c, "Goblin 1", [2]int32{20, 6})
	if tg := c.castTargetsOf(t, c.get(t, c.master))["Goblin 1"]; tg.GetPushedFt() != 5 || !tg.GetPushStopped() {
		t.Errorf("the log says Goblin 1 was pushed %d ft, stopped %v, want 5 ft and stopped", tg.GetPushedFt(), tg.GetPushStopped())
	}
}

func TestSpaceAPushedOgreStopsWhenItsFarSideMeetsAWall(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	// Walls on columns 22 and 23: the ogre stored on column 20 goes one square east, squeezed there, and finds no room for
	// the second.
	c.terrain.addWalls(grid.Square{Col: 22, Row: 5}, grid.Square{Col: 22, Row: 6})
	c.waveAt(t, map[string][2]int32{"Ogro": {20, 5}, "Pensantus": {18, 5}})
	if got := c.square(t, "Ogro"); got[0] != 21 {
		t.Errorf("the pushed ogre stands on %v, want column 21", got)
	}
	if !c.who(t, c.master, "Ogro").GetSqueezed() {
		t.Error("the pushed ogre is not squeezed beside the wall")
	}
	if tg := c.castTargetsOf(t, c.get(t, c.master))["Ogro"]; !tg.GetPushStopped() {
		t.Errorf("the log says the ogre was pushed %d ft, stopped %v, want stopped", tg.GetPushedFt(), tg.GetPushStopped())
	}
}

func TestSpaceAFarSquareEnteringATrapFiresIt(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	r.trap(t, "Fosso Dourado", 9, 8, pit("1d6"))
	r.spaceFight(t)
	// Toren is made Large, a player's creature of 2 x 2 squares: from (6, 7) to (8, 7) only his (c+1, r+1) enters (9, 8).
	r.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, r.id(t, "Toren"))
	r.h.roller.queue(4)
	if _, err := r.moveResult(t, r.caio, "Toren", 8, 7); err != nil {
		t.Fatalf("MoveCombatant() error = %v", err)
	}
	if n := len(r.trapDamages(t)); n != 1 {
		t.Errorf("trap damages = %d, want the trap fired by the far square", n)
	}
}

// Mounting takes the mount's space for the traps: an armed pit under a far square of the horse fires.
func TestSpaceMountingEntersATrapUnderTheMountsFarSquare(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	r.trap(t, "Fosso Dourado", 8, 8, pit("1d6"))
	r.spaceFight(t)
	r.mustMark(t, "Ogro", "controlled")
	r.side(t, "Ogro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	r.mustMove(t, r.master, "Ogro", 7, 7) // covers (7..8, 7..8), beside Toren on (6, 7)
	r.h.roller.queue(4)
	r.mustMount(t, r.caio, "Toren", "Ogro")
	if n := len(r.trapDamages(t)); n != 1 {
		t.Errorf("trap damages = %d, want the trap fired by the mount's far square", n)
	}
}

// Two traps entered by one step of a big creature both fire.
func TestSpaceAStepIntoTwoTrapsFiresBoth(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	r.trap(t, "Fosso Dourado", 9, 7, pit("1d6"))
	r.trap(t, "Fosso de Ferro", 9, 8, pit("1d6"))
	r.spaceFight(t)
	r.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, r.id(t, "Toren"))
	r.h.roller.queue(4, 4)
	if _, err := r.moveResult(t, r.caio, "Toren", 8, 7); err != nil {
		t.Fatalf("MoveCombatant() error = %v", err)
	}
	if n := len(r.trapDamages(t)); n != 2 {
		t.Errorf("trap damages = %d, want both traps fired", n)
	}
}

// bigToren is the trap rig with Toren Large on (6, 7), covering (6..7, 7..8).
func bigToren(t *testing.T, r *trapRig) {
	t.Helper()
	r.spaceFight(t)
	r.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, r.id(t, "Toren"))
}

// A trap under a far square of a big creature is one it stands in: walking on does not fire it.
func TestSpaceATrapUnderAFarSquareIsStoodInAndDoesNotFire(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	r.trap(t, "Fosso Dourado", 7, 8, pit("1d6"))
	bigToren(t, r)
	if _, err := r.moveResult(t, r.caio, "Toren", 8, 7); err != nil {
		t.Fatalf("MoveCombatant() error = %v", err)
	}
	if n := len(r.trapDamages(t)); n != 0 {
		t.Errorf("trap damages = %d, want none: Toren stood in it", n)
	}
}

// The warning of a known trap reads every square of the mover's space on the way.
func TestSpaceAKnownTrapUnderAFarSquareIsWarnedOf(t *testing.T) {
	t.Parallel()
	r := newTrapRig(t)
	hole := r.trap(t, "Fosso Dourado", 9, 8, pit("1d6"))
	bigToren(t, r)
	if _, err := r.mc(r.master).RevealTrap(t.Context(), connect.NewRequest(&mapsv1.RevealTrapRequest{
		CampaignId: r.campaignID, MapId: r.mapID, PointId: hole.GetId(), CharacterIds: []string{r.toren.GetId()},
	})); err != nil {
		t.Fatalf("RevealTrap() error = %v", err)
	}
	marked := map[[2]int32]bool{}
	for _, s := range mustOptionsOf(t, r, r.caio).GetReachable() {
		marked[[2]int32{s.GetCol(), s.GetRow()}] = s.GetKnownTrapPointId() == hole.GetId()
	}
	if !marked[[2]int32{8, 7}] || marked[[2]int32{7, 7}] {
		t.Errorf("(8, 7) marked %v and (7, 7) %v, want the first alone", marked[[2]int32{8, 7}], marked[[2]int32{7, 7}])
	}
}

// A big creature provokes when its whole space leaves a reach, and the options warn of it.
func TestSpaceABigMoverThatLeavesAReachProvokes(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Toren"))
	c.mustMove(t, c.master, "Toren", 10, 7) // covers (10..11, 7..8)
	c.mustMove(t, c.master, "Goblin 1", 12, 7)
	goblin := c.id(t, "Goblin 1")
	opts, err := c.options(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions() error = %v", err)
	}
	warned := slices.ContainsFunc(opts.GetReachable(), func(s *playv1.ReachableSquare) bool {
		return s.GetCol() == 8 && s.GetRow() == 7 && slices.Contains(s.GetProvokesReactorIds(), goblin)
	})
	if !warned {
		t.Error("the options do not warn that the walk to (8, 7) provokes the goblin")
	}
	res, err := c.moveResponse(t, c.caio, "Toren", 8, 7)
	if err != nil || !res.GetProvoked() {
		t.Errorf("the walk to (8, 7): provoked %v, error %v; want an offer to the goblin", res.GetProvoked(), err)
	}
}
