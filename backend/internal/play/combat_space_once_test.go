package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A creature the walker does not see costs once in a walk: the same walk through a hidden creature of one square, a
// Large one and a Huge one answers alike. Toren walks column 17 from row 4 to row 8, 4 squares, and each creature has
// its first square on his way at (17, 5).

// onceCreature is who stands in Toren's way: a combatant, its size (empty keeps its own) and its stored square.
type onceCreature struct {
	name, label, size string
	col, row          int32
}

var onceCreatures = []onceCreature{
	{"one square", "Goblin 1", "", 17, 5},
	{"Large", "Ogro", "", 16, 5},
	{"Huge", "Ogro", "huge", 16, 5},
}

// onceAnswer is what Toren's player learns of the walk.
type onceAnswer struct {
	col, row, usedDft, leftDft int32
	stopped, provoked          bool
	lineFt                     int32
	liveCol, liveRow           int32
}

// onceStage has Toren at (17, 4) with 60 ft of speed and the creature, of his side, on its way.
func onceStage(t *testing.T, who onceCreature) (*cave, *playv1.Encounter) {
	t.Helper()
	c := newCave(t)
	e := c.spaceFight(t)
	c.mustMove(t, c.master, "Ogro", 21, 2) // out of reach of the walk
	if who.size != "" {
		c.execSQL(t, `UPDATE combatants SET size = $2 WHERE id = $1`, c.id(t, who.label), who.size)
	}
	c.mustMove(t, c.master, who.label, who.col, who.row)
	c.side(t, who.label, playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	c.mustMove(t, c.master, "Toren", 17, 4)
	c.execSQL(t, `UPDATE combatants SET speed_ft = 60 WHERE id = $1`, c.id(t, "Toren"))
	return c, e
}

// walkedPast reads what Toren's player learns after the walk res answered, with the live move his stream heard.
func (c *cave) walkedPast(t *testing.T, e *playv1.Encounter, w *watcher, res *playv1.MoveCombatantResponse) onceAnswer {
	t.Helper()
	toren := c.who(t, c.caio, "Toren")
	out := onceAnswer{
		col: toren.GetCol(), row: toren.GetRow(), usedDft: toren.GetMovementUsedDft(),
		leftDft: toren.GetSpeedFt()*10 - toren.GetMovementUsedDft(),
		stopped: res.GetStoppedEarly(), provoked: res.GetProvoked(),
	}
	for _, round := range c.log(t, c.caio, e).GetRounds() { // the newest line first: the walk's
		for _, line := range round.GetEntries() {
			if out.lineFt == 0 && line.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_MOVED && line.GetActorId() == toren.GetId() {
				out.lineFt = line.GetDistanceFt()
			}
		}
	}
	for {
		if m := w.nextChange(t).GetCombatantMoved(); m != nil && m.GetCombatantId() == toren.GetId() && m.GetRow() == 8 {
			out.liveCol, out.liveRow = m.GetCol(), m.GetRow()
			return out
		}
	}
}

func walkPastOnTurn(t *testing.T, who onceCreature, hidden bool) onceAnswer {
	t.Helper()
	c, e := onceStage(t, who)
	if hidden {
		c.hide(t, who.label)
	}
	w := c.caio.watch(t, c.campaignID)
	w.ready(t)
	res, err := c.moveResponse(t, c.caio, "Toren", 17, 8)
	if err != nil {
		t.Fatalf("Toren's walk error = %v", err)
	}
	return c.walkedPast(t, e, w, res)
}

func TestRN10_SpaceAHiddenCreatureCostsOnceWhateverItsSize(t *testing.T) {
	t.Parallel()
	for i, who := range onceCreatures {
		seenDft := 250 + 50*int32Of(i) // one occupied square more for each row of its space the walk crosses
		t.Run(who.name, func(t *testing.T) {
			t.Parallel()
			want := onceAnswer{col: 17, row: 8, usedDft: 250, leftDft: 350, lineFt: 20, liveCol: 17, liveRow: 8}
			if got := walkPastOnTurn(t, who, true); got != want {
				t.Errorf("the walk past a hidden %s = %+v, want %+v", who.name, got, want)
			}
			if got := walkPastOnTurn(t, who, false); got.usedDft != seenDft || got.row != 8 {
				t.Errorf("the walk past a seen %s = %+v, want %d dft to row 8", who.name, got, seenDft)
			}
		})
	}
}

// releasePast is the cost of the readied walk the master releases for Toren's player.
func releasePast(t *testing.T, who onceCreature, hidden bool) (cost int32) {
	t.Helper()
	c, e := onceStage(t, who)
	c.mustReady(t, c.caio, c.readyMoveRequest(t, e))
	e = c.mustEndTurn(t, c.master, e)
	if hidden {
		c.hide(t, who.label)
	}
	c.mustFire(t, e, "Toren")
	before := c.who(t, c.caio, "Toren").GetMovementUsedDft()
	if _, err := c.move(t, c.master, "Toren", 17, 8, func(r *playv1.MoveCombatantRequest) { r.ReleaseReadied = true }); err != nil {
		t.Fatalf("hidden %v: the master's release error = %v", hidden, err)
	}
	toren := c.who(t, c.caio, "Toren")
	if toren.GetRow() != 8 || toren.GetMovementUsedDft() != before {
		t.Fatalf("hidden %v: Toren on row %d with %d dft used, want row 8 and the turn's %d", hidden, toren.GetRow(), toren.GetMovementUsedDft(), before)
	}
	if err := c.h.pool.QueryRow(t.Context(),
		`SELECT COALESCE((payload->>'cost_dft')::int, -1) FROM session_events WHERE kind = $1 ORDER BY seq DESC LIMIT 1`, eventCombatantMoved,
	).Scan(&cost); err != nil {
		t.Fatalf("read the move's cost: %v", err)
	}
	return cost
}

// The master who releases a player's readied walk charges what its player would be charged.
func TestRN10_SpaceTheMasterChargesAPlayersWalkByWhatThePlayerSees(t *testing.T) {
	t.Parallel()
	for i, who := range onceCreatures {
		t.Run(who.name, func(t *testing.T) {
			t.Parallel()
			for hidden, want := range map[bool]int32{true: 250, false: 250 + 50*int32Of(i)} {
				if cost := releasePast(t, who, hidden); cost != want {
					t.Errorf("hidden %v: the walk cost %d dft, want %d", hidden, cost, want)
				}
			}
		})
	}
}
