package leaktest

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A big creature of a player's walks onto a hidden one (#973): what its player reads names nothing of it, on whatever
// side of the hidden creature's space the walk comes from.

// walkerWorld is a world with Pensantus Large on from and the hidden creature, Large too when large, on at.
func walkerWorld(t *testing.T, from, at [2]int32, large bool) (*world, *playv1.Combatant) {
	t.Helper()
	w := newWorld(t)
	hidden := w.combatant(w.hiddenNPC)
	if !hidden.GetHidden() {
		t.Fatalf("the fixture's hidden NPC combatant is not hidden")
	}
	size := "medium"
	if large {
		size = "large"
	}
	if _, err := w.pool.Exec(t.Context(), `UPDATE combatants SET size = $2, grid_col = $3, grid_row = $4 WHERE id = $1`, hidden.GetId(), size, at[0], at[1]); err != nil {
		t.Fatalf("place the hidden creature: %v", err)
	}
	if _, err := w.pool.Exec(t.Context(), `UPDATE combatants SET speed_ft = 120 WHERE id = $1`, w.combatant(w.pens).GetId()); err != nil {
		t.Fatalf("make Pensantus fast: %v", err)
	}
	must(w.master.play.AdjustCharacterVitals(t.Context(), rq(&playv1.AdjustCharacterVitalsRequest{
		CampaignId: w.campaign, CharacterId: w.pens.GetId(), IdempotencyKey: newKey(), ExpectedRevision: w.master.revisionOf(w, w.pens.GetId()), HitPointsCurrent: proto.Int32(5),
	}))) // the fixture left her down
	w.toTurnOf(w.pens.GetId())
	// The goblin she sees leaves the corridor, so that only the hidden creature is in the way.
	w.placeForced(w.master, w.encounter.GetId(), placement{w.combatant(w.seenNPC).GetId(), 1, 10}, placement{w.combatant(w.pens).GetId(), from[0], from[1]})
	return w, hidden
}

// walkOnto has Ana walk Pensantus to to and holds the answer, and her combat after it, to name nothing of the hidden
// creature. It returns where Pensantus ends.
func walkOnto(t *testing.T, w *world, hidden *playv1.Combatant, to [2]int32) [2]int32 {
	t.Helper()
	pens := w.combatant(w.pens).GetId()
	res, err := w.ana.combat.MoveCombatant(t.Context(), rq(&playv1.MoveCombatantRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: pens, IdempotencyKey: newKey(), Col: to[0], Row: to[1],
	}))
	var answer string
	if err != nil {
		answer = err.Error()
	} else {
		answer = jsonOf(res.Msg)
	}
	seen := jsonOf(must(w.ana.combat.GetEncounter(t.Context(), rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))))
	// The positive control: the master reads the hidden creature.
	if got := w.squeezeRead(t, w.master, hidden.GetId()); !strings.Contains(got, hidden.GetLabel()) {
		t.Fatalf("the positive control failed: the master reads no %q: %s", hidden.GetLabel(), got)
	}
	for _, needle := range []string{hidden.GetId(), hidden.GetLabel(), "combatantIds"} {
		if strings.Contains(answer, needle) || strings.Contains(seen, needle) {
			t.Errorf("walk to %v: Ana reads %q", to, needle)
		}
	}
	mine := must(w.master.combat.GetEncounter(t.Context(), rq(&playv1.GetEncounterRequest{CampaignId: w.campaign})))
	for _, c := range mine.GetEncounter().GetCombatants() {
		if c.GetId() == pens {
			return [2]int32{c.GetCol(), c.GetRow()}
		}
	}
	t.Fatal("Pensantus is not in the combat")
	return [2]int32{}
}

// The hidden creature holds (8..9, 7..8): a Large Pensantus walks at it from each side, squeezed by a wall beside her way,
// and stops before it, holding the squares off the wall. Her combat reads that she squeezes and nothing of the creature.
func TestSqueezeAWalkOntoAHiddenCreatureTellsNothingOnEachSide(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to, end [2]int32
		walls         [][2]int32
	}{
		"from the west":   {[2]int32{4, 7}, [2]int32{8, 7}, [2]int32{6, 7}, [][2]int32{{5, 8}, {6, 8}, {7, 8}}},
		"from the east":   {[2]int32{12, 7}, [2]int32{9, 7}, [2]int32{10, 7}, [][2]int32{{10, 8}, {11, 8}, {12, 8}, {13, 8}}},
		"from the bottom": {[2]int32{8, 11}, [2]int32{8, 8}, [2]int32{8, 9}, [][2]int32{{9, 9}, {9, 10}, {9, 11}, {9, 12}}},
		"the far corner":  {[2]int32{9, 11}, [2]int32{9, 8}, [2]int32{9, 9}, [][2]int32{{10, 9}, {10, 10}, {10, 11}, {10, 12}}},
	} {
		t.Run(name, func(t *testing.T) {
			w, hidden := walkerWorld(t, tc.from, [2]int32{8, 7}, true)
			pens := w.combatant(w.pens).GetId()
			if _, err := w.pool.Exec(t.Context(), `UPDATE combatants SET size = 'large' WHERE id = $1`, pens); err != nil {
				t.Fatalf("make Pensantus Large: %v", err)
			}
			w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, 1, tc.walls)
			if end := walkOnto(t, w, hidden, tc.to); end != tc.end {
				t.Errorf("Pensantus ends on %v, want %v, before the hidden creature", end, tc.end)
			}
			// The control: she is big and squeezed where she stopped, and reads it.
			if got := w.squeezeRead(t, w.ana, pens); !strings.Contains(got, "Espremido") {
				t.Errorf("Ana reads no Espremido of her own squeezed character: %s", got)
			}
		})
	}
}

// Walls under the corridor's lower row leave it one square wide: a Large Pensantus squeezes along it and a hidden
// creature in it stops the walk, told of by nothing but where it ends.
func TestSqueezeAHiddenCreatureInTheCorridorTellsNothing(t *testing.T) {
	w, hidden := walkerWorld(t, [2]int32{3, 7}, [2]int32{11, 7}, false)
	if _, err := w.pool.Exec(t.Context(), `UPDATE combatants SET size = 'large' WHERE id = $1`, w.combatant(w.pens).GetId()); err != nil {
		t.Fatalf("make Pensantus Large: %v", err)
	}
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, 1, [][2]int32{{7, 8}, {8, 8}, {9, 8}, {10, 8}, {11, 8}, {12, 8}})
	end := walkOnto(t, w, hidden, [2]int32{11, 7})
	if end != ([2]int32{9, 7}) {
		t.Errorf("Pensantus ends on %v, want (9, 7), before the hidden creature", end)
	}
	got := w.squeezeRead(t, w.ana, w.combatant(w.pens).GetId())
	if !strings.Contains(got, "Espremido") {
		t.Errorf("Ana reads no Espremido of her own squeezed character: %s", got)
	}
}
