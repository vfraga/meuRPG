package play

import (
	"slices"
	"strings"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// An area that follows a creature, through size changes and rides (#973). These tests need the database.

// catches counts the lines of creatures the areas caught.
func (a *armed) catches(t *testing.T) int {
	t.Helper()
	var n int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM session_events WHERE kind = $1`, eventZoneTriggered).Scan(&n); err != nil {
		t.Fatalf("count the catches: %v", err)
	}
	return n
}

// guardiansShapers is the shapers' fight with an area of one square on Sálvia and the enemies far from her.
func guardiansShapers(t *testing.T) (*shapers, *playv1.Encounter) {
	t.Helper()
	s := newShapers(t)
	e := s.fight(t)
	s.execSQL(t, `UPDATE combatants SET grid_col = 20, grid_row = 7 WHERE id IN ($1, $2)`, s.id(t, "Capitão Goblin"), s.id(t, "Goblin"))
	s.zoneAt(t, spiritGuardiansKey, "Sálvia", grid.Square{Col: 6, Row: 5})
	return s, e
}

func TestSpaceZonesAFormOfTheSameSizeLaysNothingAgain(t *testing.T) {
	t.Parallel()
	s, _ := guardiansShapers(t)
	s.execSQL(t, `UPDATE combatants SET grid_col = 6, grid_row = 6 WHERE id = $1`, s.id(t, "Goblin"))
	one := []grid.Square{{Col: 6, Row: 5}}
	s.mustAssume(t, s.bia, s.bri, "monster:wolf")
	if got := s.zoneSquaresNow(t); !slices.Equal(got, one) || s.catches(t) != 0 {
		t.Errorf("after the wolf form: %v and %d catches, want the area as it was and none", got, s.catches(t))
	}
	s.mustLeave(t, s.bia, s.bri)
	if got := s.zoneSquaresNow(t); !slices.Equal(got, one) {
		t.Errorf("after the wolf form ended: %v, want the area as it was", got)
	}
}

func TestSpaceZonesAFormThatEndsByTheHitPointsShrinksTheArea(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*playv1.AdjustCharacterVitalsRequest){
		"0 hit points":        func(r *playv1.AdjustCharacterVitalsRequest) { r.HitPointsCurrent = new(int32(0)) },
		"the master's change": func(r *playv1.AdjustCharacterVitalsRequest) { r.WildShapeHitPointsCurrent = new(int32(0)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, _ := guardiansShapers(t)
			s.mustAssume(t, s.bia, s.bri, "monster:riding-horse")
			big := s.zoneSquaresNow(t)
			s.correct(t, s.bri, edit)
			if got := s.zoneSquaresNow(t); len(got) >= len(big) || s.catches(t) != 0 {
				t.Errorf("area: %d squares, %d as a horse, %d catches, want a smaller one and none", len(got), len(big), s.catches(t))
			}
		})
	}
}

// The end of the form makes the area smaller, which reaches nobody new; the undo of the end grows it onto (10, 5).
func TestSpaceZonesTheUndoOfALeaveCatchesNobody(t *testing.T) {
	t.Parallel()
	s, e := guardiansShapers(t)
	s.mustAssume(t, s.bia, s.bri, "monster:riding-horse")
	s.mustLeave(t, s.bia, s.bri)
	// (10, 5) is in the horse's area only.
	s.execSQL(t, `UPDATE combatants SET grid_col = 10, grid_row = 5 WHERE id = $1`, s.id(t, "Goblin"))
	s.undoLast(t, e)
	s.undoLast(t, e)
	if n := s.catches(t); n != 0 {
		t.Errorf("the undos caught %d, want none", n)
	}
}

// A form of the same side reads no sight, so a combat that changes meanwhile does not abort it.
func TestSpaceZonesAFormOfTheSameSideIsNotHeldToTheSight(t *testing.T) {
	t.Parallel()
	f := newFogCaveWith(t, newCaveOf(t, 9, []string{thunderwave}, func(a *armed) *charactersv1.Character {
		return a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 7, abilities(12, 12, 14, 16, 10),
			nil, nil, nil, []string{moonbeamKey})
	}))
	e := f.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: f.goblins.GetId()}},
		npcRolls: []int{2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5},
		at:       map[string][2]int32{"Toren": {6, 7}, "Pensantus": {18, 7}, "Brisa": {22, 2}, "Goblin": {3, 7}},
	})
	f.h.svc.afterSightRead = func(string) {
		f.execSQL(t, `UPDATE encounters SET revision = revision + 1 WHERE id = $1`, e.GetId())
	}
	t.Cleanup(func() { f.h.svc.afterSightRead = nil })
	f.mustAssume(t, f.caio, f.toren, "monster:wolf")
}

// Fog and no torch: of the two creatures the grown area reaches, Pensantus's darkvision sees the ogre and no player sees the goblin.
func TestSpaceZonesAGrownAreaTellsOnlyWhoSeesTheCreature(t *testing.T) {
	t.Parallel()
	f := newFogCaveWith(t, newCaveOf(t, 9, []string{thunderwave}, func(a *armed) *charactersv1.Character {
		return a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 7, abilities(12, 12, 14, 16, 10),
			nil, nil, nil, []string{moonbeamKey})
	}))
	f.torch(t, false)
	e := f.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: f.ogre.GetId()}, {CharacterId: f.goblins.GetId()}},
		npcRolls: []int{2, 2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5},
		reveal:   []string{"Ogro", "Goblin"},
		at:       map[string][2]int32{"Toren": {6, 7}, "Pensantus": {18, 7}, "Brisa": {22, 2}, "Ogro": {10, 7}, "Goblin": {3, 7}},
	})
	f.zoneAt(t, spiritGuardiansKey, "Toren", grid.Square{Col: 6, Row: 7})
	f.execSQL(t, `UPDATE spell_zones SET damage_dice = '3d8', damage_type = 'damage-type:radiant'`)
	streams := f.watchAll(t)
	f.h.roller.queue(20, 1, 1, 1, 20, 1, 1, 1)
	f.mustAssume(t, f.caio, f.toren, "monster:riding-horse")
	if n := f.catches(t); n != 2 {
		t.Fatalf("catches = %d, want the ogre and the goblin", n)
	}
	f.markEnd(t, 21)
	ogre, goblin := f.id(t, "Ogro"), f.id(t, "Goblin")
	if all := asJSON(t, f.log(t, f.master, e)); !strings.Contains(all, ogre) || !strings.Contains(all, goblin) {
		t.Errorf("the master's log does not name both: %s", all)
	}
	if mine := asJSON(t, f.log(t, f.ana, e)); !strings.Contains(mine, ogre) {
		t.Errorf("Pensantus's player does not read the ogre they see: %s", mine)
	}
	for _, p := range []struct {
		name   string
		u      *user
		w      *watcher
		unseen []string
	}{
		{"Toren's player", f.caio, streams.caio, []string{"Ogro", "Goblin"}},
		{"Pensantus's player", f.ana, streams.ana, []string{"Goblin"}},
		{"Brisa's player", f.bia, streams.bia, []string{"Ogro", "Goblin"}},
	} {
		f.noLeak(t, p.name+"'s log", asJSON(t, f.log(t, p.u, e)), p.unseen...)
		f.noLeak(t, p.name+"'s copy", asJSON(t, f.get(t, p.u)), p.unseen...)
		f.noLeak(t, p.name+"'s stream", asJSONAll(t, f.collect(t, p.w, 21)), p.unseen...)
	}
}

// Toren casts from the ogre's space or from his own square; the undo of the ride gives the area those squares back.
func TestSpaceZonesTheUndoOfARideLaysTheRidersAreaBack(t *testing.T) {
	t.Parallel()
	for name, mounted := range map[string]bool{"mount": false, "dismount": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			undoneRide(t, mounted)
		})
	}
}

func undoneRide(t *testing.T, mounted bool) {
	t.Helper()
	c := zoneCave(t)
	c.zoneFight(t)
	c.mustMove(t, c.master, "Toren", 6, 7)
	c.mustMark(t, "Ogro", "controlled")
	c.side(t, "Ogro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	col := int32(6)
	if mounted {
		c.sitOn(t, "Toren", "Ogro")
		col = 7
	}
	c.mustCastArea(t, c.caio, "Toren", spiritGuardiansKey, slotOfLevel(3), at(col, 7), nil)
	before := c.zoneSquaresNow(t)
	if !mounted {
		c.mustMount(t, c.master, "Toren", "Ogro")
	} else if _, err := c.dismountAs(t, c.master, "Toren", 6, 7); err != nil {
		t.Fatalf("DismountCombatant() error = %v", err)
	}
	if got := c.zoneSquaresNow(t); slices.Equal(got, before) {
		t.Fatalf("the ride did not move the area: %v", got)
	}
	c.undoLast(t)
	if got := c.zoneSquaresNow(t); !slices.Equal(got, before) {
		t.Errorf("after the undo: %v, want %v", got, before)
	}
}

// Brisa on (9, 9) mounts the ogre stored on (7, 7): two squares between the stored ones, one step.
func TestSpaceZonesAMountIsOneStepOfTheSpikes(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.castSpikes(t, 7, 7)
	c.mustMove(t, c.master, "Brisa", 9, 9)
	c.mustMark(t, "Ogro", "controlled")
	c.side(t, "Ogro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	c.passTo(t, e, "Brisa")
	c.mustMount(t, c.master, "Brisa", "Ogro")
	if got := c.spikeDamagesOf(t, "Brisa"); !slices.Equal(got, []int{2}) {
		t.Errorf("damages = %v, want one of 2 dice: one step", got)
	}
}
