package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The space of a creature of 2 x 2 squares or larger (#973; SRD 5.1, "Creature Size"): an ogre stored at (c, r) takes
// (c, r) to (c+1, r+1). These tests need the database (MEURPG_TEST_DATABASE_URL). The fixture is the cave of
// combat_move_test.go, started by spaceFight.

// spaceFight is the cave's fight with every NPC far from the guard room and the corridor's middle, and the ogre on a
// square where its whole space is floor: (16, 2).
func (c *cave) spaceFight(t *testing.T) *playv1.Encounter {
	t.Helper()
	e := c.start(t, plan{
		npcs: []*playv1.Participant{
			{CharacterId: c.capitao.GetId()}, {CharacterId: c.goblins.GetId(), Count: 3}, {CharacterId: c.ogre.GetId()}, {CharacterId: c.squire.GetId()},
		},
		npcRolls: []int{2, 2, 2, 2, 2, 2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		reveal:   []string{"Capitão Goblin", "Goblin 1", "Goblin 2", "Goblin 3", "Ogro", "Escudeiro"},
		at: map[string][2]int32{
			"Toren": {6, 7}, "Pensantus": {5, 8}, "Brisa": {4, 7}, "Escudeiro": {3, 8},
			"Goblin 1": {1, 7}, "Goblin 2": {2, 7}, "Goblin 3": {1, 8}, "Capitão Goblin": {12, 13}, "Ogro": {16, 2},
		},
	})
	c.side(t, "Escudeiro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	return e
}

// ogreIn says whether (col, row) is a square of the space of an ogre stored at at.
func ogreIn(at [2]int32, col, row int32) bool {
	return col >= at[0] && col <= at[0]+1 && row >= at[1] && row <= at[1]+1
}

func TestSpaceMoveEndingOrCrossingAFarSquareIsRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		from, to [2]int32
		want     playv1.EncounterBlockedReason
	}{
		{"ends on the far square (18, 6)", [2]int32{18, 9}, [2]int32{18, 6}, reasonOccupied},
		{"crosses only the far square (18, 6)", [2]int32{19, 5}, [2]int32{17, 7}, reasonEnemy},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.spaceFight(t)
			c.mustMove(t, c.master, "Ogro", 17, 5) // covers (17..18, 5..6)
			c.mustMove(t, c.master, "Toren", tc.from[0], tc.from[1])
			opts, err := c.options(t, c.caio, "Toren")
			if err != nil {
				t.Fatalf("GetMoveOptions() error = %v", err)
			}
			if slices.ContainsFunc(opts.GetReachable(), func(r *playv1.ReachableSquare) bool { return r.GetCol() == tc.to[0] && r.GetRow() == tc.to[1] }) {
				t.Errorf("GetMoveOptions lists (%d, %d) as reachable", tc.to[0], tc.to[1])
			}
			_, err = c.move(t, c.caio, "Toren", tc.to[0], tc.to[1])
			wantBlockedBy(t, "Toren's walk", err, tc.want)
		})
	}
}

// walkAnswer is what a player learns of a walk that runs into something.
type walkAnswer struct {
	code            connect.Code
	message         string
	stopped         bool
	provoked        bool
	usedDft         int32
	stoppedOneShort bool
}

// walkOnHidden has Toren walk two squares onto to, a square of the hidden ogre stored at (17, 5), and answers what
// his player learns. It also checks that nothing in the answer names the ogre or its size.
func walkOnHidden(t *testing.T, from, to [2]int32) walkAnswer {
	t.Helper()
	c := newCave(t)
	c.spaceFight(t)
	c.mustMove(t, c.master, "Ogro", 17, 5)
	c.hide(t, "Ogro")
	c.mustMove(t, c.master, "Toren", from[0], from[1])
	ogreID := c.id(t, "Ogro")
	res, err := c.moveResponse(t, c.caio, "Toren", to[0], to[1])
	var out walkAnswer
	if err != nil {
		out.code, out.message = connect.CodeOf(err), err.Error()
	} else {
		out.stopped, out.provoked = res.GetStoppedEarly(), res.GetProvoked()
		text := asJSON(t, res)
		for _, secret := range []string{"Ogro", ogreID, "CREATURE_SIZE_LARGE"} {
			if strings.Contains(text, secret) {
				t.Errorf("the answer of the walk to %v has %q: %s", to, secret, text)
			}
		}
	}
	toren := c.who(t, c.caio, "Toren")
	at := [2]int32{toren.GetCol(), toren.GetRow()}
	if ogreIn([2]int32{17, 5}, at[0], at[1]) {
		t.Errorf("Toren walked to %v and stands on %v, a square of the hidden ogre", to, at)
	}
	out.usedDft = toren.GetMovementUsedDft()
	out.stoppedOneShort = at == [2]int32{(from[0] + to[0]) / 2, (from[1] + to[1]) / 2}
	return out
}

func TestRN10_SpaceAHiddenOgreAnswersTheSameOnEverySquare(t *testing.T) {
	t.Parallel()
	stored := walkOnHidden(t, [2]int32{17, 3}, [2]int32{17, 5})
	for _, tc := range []struct {
		name     string
		from, to [2]int32
	}{
		{"(18, 5)", [2]int32{18, 3}, [2]int32{18, 5}},
		{"(17, 6)", [2]int32{17, 8}, [2]int32{17, 6}},
		{"(18, 6)", [2]int32{18, 8}, [2]int32{18, 6}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := walkOnHidden(t, tc.from, tc.to); got != stored {
				t.Errorf("the walk onto %v = %+v, want the answer of the stored square %+v", tc.to, got, stored)
			}
		})
	}
}
