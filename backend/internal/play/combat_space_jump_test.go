package play

import (
	"strings"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The long jump and the drag of a creature of 2 x 2 squares (#973). These tests need the database
// (MEURPG_TEST_DATABASE_URL). The fixture is spaceFight's cave; a Large Toren on (6, 7) takes (6..7, 7..8).

// bigJumper is spaceFight with Toren Large, after a run, his jump 30 ft long.
func bigJumper(t *testing.T) *cave {
	t.Helper()
	c := newCave(t)
	c.spaceFight(t)
	c.execSQL(t, `UPDATE combatants SET size = 'large', jump_long_dft = 300, speed_ft = 60 WHERE id = $1`, c.id(t, "Toren"))
	c.withRunningStart(t, "Toren")
	return c
}

func TestSpaceALongJumpNeedsTheWholeLandingFree(t *testing.T) {
	t.Parallel()
	c := bigJumper(t)
	c.mustMove(t, c.master, "Ogro", 11, 7)
	opts, err := c.jumpOptions(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions(jump) error = %v", err)
	}
	if squareAt(opts, 10, 7) != nil || squareAt(opts, 9, 7) == nil {
		t.Errorf("(10, 7) = %v, (9, 7) = %v; want only the landing clear of the ogre", squareAt(opts, 10, 7), squareAt(opts, 9, 7))
	}
	wantBlockedBy(t, "a jump onto the ogre's square", longJump(t, c, c.caio, 10, 7), reasonOccupied)
}

func TestRN10_SpaceAJumpStoppedByAHiddenOgreTellsNobodyOfIt(t *testing.T) {
	t.Parallel()
	c := bigJumper(t)
	c.mustMove(t, c.master, "Ogro", 11, 7)
	c.hide(t, "Ogro")
	ogre := c.id(t, "Ogro")
	res, err := c.caio.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: c.campaignID, EncounterId: c.get(t, c.master).GetId(), CombatantId: c.id(t, "Toren"), IdempotencyKey: newKey(), Col: 10, Row: 7, Jump: playv1.JumpKind_JUMP_KIND_LONG,
	}))
	if err != nil || !res.Msg.GetStoppedEarly() {
		t.Fatalf("MoveCombatant() = %v, %v, want the jump stopped", res, err)
	}
	if toren := c.who(t, c.caio, "Toren"); toren.GetCol() != 6 || toren.GetRow() != 7 || toren.GetMovementUsedDft() != 0 {
		t.Errorf("Toren on (%d, %d) with %d spent, want (6, 7) and nothing", toren.GetCol(), toren.GetRow(), toren.GetMovementUsedDft())
	}
	if text := asJSON(t, res.Msg); strings.Contains(text, ogre) || strings.Contains(text, "Ogro") {
		t.Errorf("the answer names the ogre: %s", text)
	}
	c.wantNobodyReads(t, ogre, "Ogro")
	if got := c.who(t, c.master, "Ogro").GetSpaceSquares(); got != 2 {
		t.Errorf("the master reads the ogre with space_squares %d, want 2", got)
	}
}

// wantNobodyReads checks that no player's combat or log, nor the table screen, has any of the secrets.
func (c *cave) wantNobodyReads(t *testing.T, secrets ...string) {
	t.Helper()
	screen, err := c.master.screen.GetTableScreen(t.Context(), connect.NewRequest(&playv1.GetTableScreenRequest{CampaignId: c.campaignID}))
	if err != nil {
		t.Fatalf("GetTableScreen() error = %v", err)
	}
	read := map[string]string{"the table screen": asJSON(t, screen.Msg)}
	for name, u := range map[string]*user{"Toren's player": c.caio, "another player": c.ana, "a third player": c.bia} {
		e := c.get(t, u)
		read[name+"'s combat"], read[name+"'s log"] = asJSON(t, e), asJSON(t, c.log(t, u, e))
	}
	for who, text := range read {
		for _, secret := range secrets {
			if strings.Contains(text, secret) {
				t.Errorf("%s has %q", who, secret)
			}
		}
	}
}

// grapple puts Goblin 1 on (col, row) in Toren's hold.
func (c *cave) grapple(t *testing.T, col, row int32, size string) {
	t.Helper()
	c.mustMove(t, c.master, "Goblin 1", col, row)
	c.execSQL(t, `UPDATE combatants SET size = $2 WHERE id = $1`, c.id(t, "Goblin 1"), size)
	c.setConditions(t, c.get(t, c.master), "Goblin 1", "condition:grappled")
	c.execSQL(t, `INSERT INTO combat_holds (grappled_id, encounter_id, grappler_id, escape_dc, created_at) SELECT $1, encounter_id, $2, 10, now() FROM combatants WHERE id = $1`,
		c.id(t, "Goblin 1"), c.id(t, "Toren"))
}

// wantDragged checks where the walk or jump of Toren to (col, row) is told to leave the goblin, and then leaves it.
func wantDragged(t *testing.T, c *cave, opts *playv1.GetMoveOptionsResponse, col, row int32, want [2]int32, edit ...func(*playv1.MoveCombatantRequest)) {
	t.Helper()
	sq := squareAt(opts, col, row)
	if got := [2]int32{sq.GetDraggedTo().GetCol(), sq.GetDraggedTo().GetRow()}; got != want {
		t.Errorf("options (%d, %d) = %v, want the goblin left on %v", col, row, sq, want)
	}
	if _, err := c.move(t, c.caio, "Toren", col, row, edit...); err != nil {
		t.Fatalf("MoveCombatant() error = %v", err)
	}
	held := c.rideRowOf(t, "Goblin 1")
	if got := [2]int32{held.Col, held.Row}; got != want {
		t.Errorf("the goblin on %v, want %v", got, want)
	}
}

func TestSpaceABigGrapplerDragsBehindItsWholeSpace(t *testing.T) {
	t.Parallel()
	c := bigJumper(t)
	c.grapple(t, 5, 7, "small")
	opts, err := c.options(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions() error = %v", err)
	}
	wantDragged(t, c, opts, 8, 7, [2]int32{7, 7})
}

func TestSpaceABigGrapplerJumpsAndDrags(t *testing.T) {
	t.Parallel()
	c := bigJumper(t)
	c.grapple(t, 5, 7, "small")
	c.withRunningStart(t, "Toren")
	opts, err := c.jumpOptions(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions(jump) error = %v", err)
	}
	wantDragged(t, c, opts, 10, 7, [2]int32{9, 7}, jumpTo(playv1.JumpKind_JUMP_KIND_LONG))
}

// bigPrisoner is Toren, of one square, on (10, 7) holding a Large goblin on (8, 7).
func bigPrisoner(t *testing.T) *cave {
	t.Helper()
	c := newCave(t)
	c.spaceFight(t)
	c.execSQL(t, `UPDATE combatants SET speed_ft = 120 WHERE id = $1`, c.id(t, "Toren"))
	c.mustMove(t, c.master, "Toren", 10, 7)
	c.grapple(t, 8, 7, "large")
	return c
}

func TestSpaceABigPrisonerEndsBehindTheGrappler(t *testing.T) {
	t.Parallel()
	c := bigPrisoner(t)
	opts, err := c.options(t, c.caio, "Toren")
	if err != nil {
		t.Fatalf("GetMoveOptions() error = %v", err)
	}
	wantDragged(t, c, opts, 12, 7, [2]int32{10, 7})
}

func TestRN10_SpaceADragIntoAHiddenCreatureIsAWalksRefusal(t *testing.T) {
	t.Parallel()
	c := bigPrisoner(t)
	c.h.svc.terrain = openFloor()
	c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, "Goblin 2"))
	c.mustMove(t, c.master, "Goblin 2", 10, 8) // only the prisoner, on (11..12, 7..8), would cover its far square (11, 8)
	c.hide(t, "Goblin 2")
	_, err := c.move(t, c.caio, "Toren", 13, 7)
	wantBlockedBy(t, "a drag over a hidden creature", err, reasonMoveBlocked)
	goblin := c.id(t, "Goblin 2")
	for _, secret := range []string{goblin, "Goblin 2"} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("the refusal reads %q: %v", secret, err)
		}
	}
	c.wantNobodyReads(t, goblin, "Goblin 2")
}
