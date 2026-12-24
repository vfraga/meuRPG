package play

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/undotest"
)

// What a hidden creature that cuts the commanded creature's walk tells the players: the same as a wall they do not
// know of at the same square. The cave is dark with the fog on, so nobody knows of the wall; these tests need the
// database.

const (
	walkToCol = 14 // the walk passes walkStop
	walkStop  = 13 // the square the goblin or the wall holds
)

// hiddenWalk is one table's walk of the cannon from next to its owner towards walkToCol.
type hiddenWalk struct {
	stoppedEarly bool  // as the stored event says
	col          int32 // where the cannon ended, as the master reads it
	stored       stored
	owner        []string // the owner's answer and log
	other        []string // another player's encounter and log
}

// walkOfCannon plays the walk with the goblin on goblinAt and, with wall, a wall on the square the other table
// puts the goblin on. The fog is on, so no player knows of a wall in the dark.
func walkOfCannon(t *testing.T, goblinAt [2]int32, wall bool) hiddenWalk {
	t.Helper()
	f := newCannoneers(t)
	msvc, server := f.h.mapsService(t)
	maps := &fogCave{cave: &cave{armed: f.armed}, msvc: msvc, server: server}
	if wall {
		maps.paint(t, mapsv1.MapLayer_MAP_LAYER_WALL, 1, &mapsv1.MapSquare{Col: walkStop, Row: cannonStartLine})
	}
	f.execSQL(t, `UPDATE maps SET fog_enabled = true WHERE id = $1`, f.mapID)
	f.summonBefore(t)
	p := f.cannonPlan(false)
	p.reveal = nil
	f.start(t, p)
	f.putCannon(t, cannonStartCol, cannonStartLine)
	f.put(t, "Goblin", goblinAt[0], goblinAt[1])

	res, err := f.ana.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: f.campaignID, EncounterId: f.get(t, f.master).GetId(), CombatantId: f.cannonOf(t, f.master).GetId(),
		IdempotencyKey: newKey(), Col: walkToCol, Row: cannonStartLine,
	}))
	if err != nil {
		t.Fatalf("the owner's walk of the cannon: %v", err)
	}
	out := hiddenWalk{col: f.cannonOf(t, f.master).GetCol(), stored: f.stored(t)}
	if err := f.h.pool.QueryRow(t.Context(),
		`SELECT COALESCE((payload->>'stopped_early')::BOOLEAN, false) FROM session_events WHERE kind = 'combatant_moved' ORDER BY seq DESC LIMIT 1`,
	).Scan(&out.stoppedEarly); err != nil {
		t.Fatalf("read the walk's event: %v", err)
	}
	master := f.get(t, f.master)
	mine := undotest.NewNames()
	out.owner = slices.Concat(readingLines(t, mine, "answer", res.Msg), readingLines(t, mine, "log", f.log(t, f.ana, master)))
	theirs := undotest.NewNames()
	out.other = slices.Concat(readingLines(t, theirs, "combat", f.get(t, f.bia)), readingLines(t, theirs, "log", f.log(t, f.bia, master)))
	for _, line := range slices.Concat(out.owner, out.other) {
		if strings.Contains(line, "Goblin") {
			t.Errorf("a player reads the hidden creature: %s", line)
		}
	}
	return out
}

// readingLines is a message as "path=value" lines, the IDs named in the order met, the times only set or not.
func readingLines(t *testing.T, names *undotest.Names, section string, m proto.Message) []string {
	t.Helper()
	raw, err := protojson.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal(%s) error = %v", section, err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", section, err)
	}
	var out undotest.Lines
	out.Flatten(names.Mask, section, v)
	return out.State
}

// A hidden creature in the way cuts the walk short before its square, and the owner and another player read what
// they read of a wall they do not know of there.
func TestCannonCommandWalkIntoAHiddenCreatureDoesNotNameIt(t *testing.T) {
	t.Parallel()
	away := [2]int32{13, 8}
	open := walkOfCannon(t, away, false)
	if open.stoppedEarly || open.col != walkToCol {
		t.Fatalf("with the way free the cannon ends on col %d, stopped early %v; want col %d and false", open.col, open.stoppedEarly, walkToCol)
	}
	creature := walkOfCannon(t, [2]int32{walkStop, cannonStartLine}, false)
	walled := walkOfCannon(t, away, true)
	for name, got := range map[string]hiddenWalk{"the hidden creature": creature, "the unknown wall": walled} {
		if !got.stoppedEarly || got.col != walkStop-1 {
			t.Errorf("with %s the cannon ends on col %d, stopped early %v; want col %d and true", name, got.col, got.stoppedEarly, walkStop-1)
		}
		if s := got.stored; !s.OwnerBonus || !s.Commanded || s.MovedDft <= 0 {
			t.Errorf("with %s the order goes with the walk: stored = %+v, want the owner's bonus spent, commanded and MovedDft above 0", name, s)
		}
	}
	if creature.stored != walled.stored {
		t.Errorf("stored = %+v with the hidden creature, %+v with the wall", creature.stored, walled.stored)
	}
	for who, pair := range map[string][2][]string{"the owner": {walled.owner, creature.owner}, "another player": {walled.other, creature.other}} {
		if diff := undotest.Difference(pair[0], pair[1]); len(diff) != 0 || !slices.Equal(pair[0], pair[1]) {
			t.Errorf("%s reads the hidden creature unlike a wall (- wall, + creature):\n%s", who, strings.Join(diff, "\n"))
		}
	}
}
