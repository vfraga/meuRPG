package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The live move and the log line of a creature of 2 x 2 squares reach who sees any square of it, and nobody else (RN-10).
func TestRN10_SpaceAnOgresMoveAndLineReachWhoSeesAFarSquare(t *testing.T) {
	t.Parallel()
	f := newFogCave(t)
	f.spaceFight(t)
	f.groupVision(t, false)
	f.aim(t, map[string][2]int32{
		"Goblin 1": {20, 2}, "Goblin 2": {21, 2}, "Goblin 3": {22, 2},
		"Brisa": {17, 4}, "Pensantus": {18, 3}, "Escudeiro": {19, 3}, "Toren": {12, 7},
	})
	col := f.firstColumnAtTheEdgeOfSight(t)
	players := map[string]*user{"caio": f.caio, "ana": f.ana, "bia": f.bia}
	s := f.watchAll(t)
	f.mustMove(t, f.master, "Ogro", col, 7) // outside its turn: a placement, live but no line of the log
	sees := f.whoSeesTheOgreAt(t, players, col)
	const marker = 15
	f.markEnd(t, marker)
	ogre := f.id(t, "Ogro")
	for name, w := range map[string]*watcher{"master": s.master, "caio": s.caio, "ana": s.ana, "bia": s.bia} {
		heard := slices.ContainsFunc(f.collect(t, w, marker), movedOf(ogre))
		if want := name == "master" || sees[name]; heard != want {
			t.Errorf("%s hears the ogre's move: %v, want %v", name, heard, want)
		}
	}
	f.mustMove(t, f.master, "Brisa", 17, 3) // back where she stood: her player sees as at the move
	sees = f.whoSeesTheOgreAt(t, players, col)
	f.wantOgreActionLine(t, players, sees)
}

// whoSeesTheOgreAt is who sees a square of the ogre on (col, 7); the fixture wants Toren's player among them and not
// every player.
func (f *fogCave) whoSeesTheOgreAt(t *testing.T, players map[string]*user, col int32) map[string]bool {
	t.Helper()
	sees := map[string]bool{}
	for name, u := range players {
		for _, sq := range [][2]int{{0, 7}, {1, 7}, {0, 8}, {1, 8}} {
			sees[name] = sees[name] || f.seesSquare(t, u, int(col)+sq[0], sq[1])
		}
	}
	if !sees["caio"] || (sees["ana"] && sees["bia"]) {
		t.Fatalf("the fixture: sees = %v, want Toren's player and not every player", sees)
	}
	return sees
}

// wantOgreActionLine checks the line of an act of the ogre, on its own turn: it goes by the same squares as the move.
func (f *fogCave) wantOgreActionLine(t *testing.T, players map[string]*user, sees map[string]bool) {
	t.Helper()
	e := f.passTo(t, f.get(t, f.master), "Ogro")
	lines := map[string]int{}
	for name, u := range players {
		lines[name] = strings.Count(f.logOf(t, u), "Ogro")
	}
	if _, err := f.takeActionRaw(t, f.master, e, "Ogro", "standard:dodge", nil); err != nil {
		t.Fatalf("TakeAction(standard:dodge) error = %v", err)
	}
	for name, u := range players {
		if got := strings.Count(f.logOf(t, u), "Ogro") > lines[name]; got != sees[name] {
			t.Errorf("%s reads the line of the ogre's action: %v, want %v", name, got, sees[name])
		}
	}
}

func movedOf(id string) func(*playv1.WatchGameSessionResponse) bool {
	return func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetCombatantMoved().GetCombatantId() == id }
}

// The maps module is told the space of a rider as its mount's, unless the mount is hidden.
func TestRN10_SpaceCombatPositionsOfARider(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.fight(t)
	c.steed(t)
	c.sitOn(t, "Toren", "Ogro")
	toren := byLabel(t, c.get(t, c.master), "Toren").GetCharacterId()
	for _, tc := range []struct {
		hidden bool
		side   int
	}{{false, 2}, {true, 0}} {
		c.execSQL(t, `UPDATE combatants SET hidden = $1 WHERE id = $2`, tc.hidden, c.id(t, "Ogro"))
		pos, err := c.h.svc.CombatPositions(t.Context(), nil, c.campaignID, c.mapID)
		if err != nil {
			t.Fatalf("CombatPositions() error = %v", err)
		}
		if got := pos.Spaces[toren].Side; got != tc.side {
			t.Errorf("mount hidden %v: Toren's space has side %d, want %d", tc.hidden, got, tc.side)
		}
	}
}

// A combat that ends while a familiar's sight is changing has the change filed as one outside a combat.
func TestMR036_SpaceFamiliarSightOfACombatThatEndedIsFiledOutsideTheCombat(t *testing.T) {
	t.Parallel()
	s := newShapers(t)
	owl := s.nanquim(t)
	e := s.pensantusFirst(t, map[string][2]int32{"Pensantus": {4, 4}, "Nanquim": {6, 4}})
	if _, err := s.endTurn(t, s.master, e, true); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	// Outside a combat the sight is measured between the tokens of the current map.
	x, y := centerBP(4, 4)
	s.h.placeToken(s.mapID, s.pens.GetId(), x, y)
	s.placeCreatureToken(t, owl, 6, 4)
	s.h.svc.afterSightRead = func(string) {
		s.h.svc.afterSightRead = nil
		s.endCombat(t, e)
	}
	t.Cleanup(func() { s.h.svc.afterSightRead = nil })
	s.mustSight(t, s.ana, s.pens, true)
	var combat *string
	if err := s.h.pool.QueryRow(t.Context(), `SELECT encounter_id::text FROM session_events WHERE kind = $1 ORDER BY seq DESC LIMIT 1`, eventFamiliarSight).Scan(&combat); err != nil {
		t.Fatalf("read the event: %v", err)
	}
	if combat != nil {
		t.Errorf("the sight is filed under the combat %s", *combat)
	}
}

// The table screen reads as a player with no character: under the fog neither its order nor its lines name an ogre, seen by
// a far square, seen by nobody or hidden by the master.
func TestRN10_SpaceTheTableScreenNamesNoOgreOfTheFog(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		far    bool
		hidden bool
	}{{"seen by a far square", true, false}, {"seen by no player", false, false}, {"hidden", true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFogCave(t)
			f.ogreActsUnderTheFog(t, tc.far, tc.hidden)
			f.wantNoOgreOnTheTableScreen(t)
		})
	}
}

// ogreActsUnderTheFog puts the ogre where a player sees a far square of it (far) or nobody sees it, hides it when asked,
// and has it dodge on its turn.
func (f *fogCave) ogreActsUnderTheFog(t *testing.T, far, hidden bool) {
	t.Helper()
	f.spaceFight(t)
	f.groupVision(t, false)
	f.aim(t, map[string][2]int32{
		"Goblin 1": {20, 2}, "Goblin 2": {21, 2}, "Goblin 3": {22, 2},
		"Brisa": {17, 4}, "Pensantus": {18, 3}, "Escudeiro": {19, 3}, "Toren": {12, 7},
	})
	col := int32(21)
	if far {
		col = f.firstColumnAtTheEdgeOfSight(t)
	}
	f.mustMove(t, f.master, "Ogro", col, 7)
	if hidden {
		f.execSQL(t, `UPDATE combatants SET hidden = true WHERE id = $1`, f.id(t, "Ogro"))
	}
	e := f.passTo(t, f.get(t, f.master), "Ogro")
	if _, err := f.takeActionRaw(t, f.master, e, "Ogro", "standard:dodge", nil); err != nil {
		t.Fatalf("TakeAction(standard:dodge) error = %v", err)
	}
}

// wantNoOgreOnTheTableScreen checks the lines and the order the table screen shows, against the master's log, which names it.
func (f *fogCave) wantNoOgreOnTheTableScreen(t *testing.T) {
	t.Helper()
	if !strings.Contains(f.logOf(t, f.master), "Ogro") {
		t.Fatal("the fixture: the master's log does not name the ogre")
	}
	res, err := f.master.screen.GetTableScreen(t.Context(), connect.NewRequest(&playv1.GetTableScreenRequest{CampaignId: f.campaignID}))
	if err != nil {
		t.Fatalf("GetTableScreen() error = %v", err)
	}
	tv := res.Msg.GetStage().GetCombat()
	if tv == nil {
		t.Fatal("the fixture: the table screen does not show the combat")
	}
	if got := strings.Join(tv.GetLog(), "\n"); strings.Contains(got, "Ogro") {
		t.Errorf("the table screen's lines name the ogre: %q", got)
	}
	if slices.ContainsFunc(tv.GetOrder(), func(c *playv1.TvCombatant) bool { return c.GetName() == "Ogro" }) {
		t.Errorf("the table screen's order lists the ogre")
	}
}
