package play

import (
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// space_squares by who reads it (RN-10): the master, the rider's own player, another player and the table screen.
func TestRN10_SpaceSquaresByViewer(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	c.spaceFight(t)
	c.steed(t)
	c.sitOn(t, "Toren", "Ogro")
	readers := map[string]*user{"master": c.master, "owner": c.caio, "another player": c.ana}
	check := func(state string, rider, mount int32) {
		t.Helper()
		for name, u := range readers {
			want := rider
			if name == "master" {
				want = 2
			}
			c.wantSides(t, state+", "+name, u, want, mount)
		}
		res, err := c.master.screen.GetTableScreen(t.Context(), connect.NewRequest(&playv1.GetTableScreenRequest{CampaignId: c.campaignID}))
		if err != nil {
			t.Fatalf("GetTableScreen() error = %v", err)
		}
		// The screen names the creature the table sees, and a hidden one nowhere.
		if tv := res.Msg.GetStage().GetCombat(); tv != nil {
			tv.Log = nil // the lines of what the table saw before stay
		}
		if got := protojson.Format(res.Msg); strings.Contains(got, `"Ogro"`) != (rider != 0) {
			t.Errorf("%s: the table screen names the ogre = %v: %s", state, strings.Contains(got, `"Ogro"`), got)
		}
	}
	check("a mount in sight", 2, 2)
	c.execSQL(t, `UPDATE combatants SET hidden = true WHERE id = $1`, c.id(t, "Ogro"))
	check("a hidden mount", 0, 2)
}

// wantSides checks the space_squares the user reads: Toren's, a goblin's and the ogre's, when it is listed.
func (c *cave) wantSides(t *testing.T, what string, u *user, toren, ogre int32) {
	t.Helper()
	e := c.get(t, u)
	if got := byLabel(t, e, "Toren").GetSpaceSquares(); got != toren {
		t.Errorf("%s: Toren's space_squares = %d, want %d", what, got, toren)
	}
	if got := byLabel(t, e, "Goblin 1").GetSpaceSquares(); got != 0 {
		t.Errorf("%s: a goblin's space_squares = %d, want 0", what, got)
	}
	for _, o := range e.GetCombatants() {
		if o.GetLabel() == "Ogro" && o.GetSpaceSquares() != ogre {
			t.Errorf("%s: the ogre's space_squares = %d, want %d", what, o.GetSpaceSquares(), ogre)
		}
	}
}
