package play

import (
	"fmt"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// "Encerrar zona" is a step of "Desfazer": the area comes back with who is in it, what it holds, the question it waits on
// and what the players see through it (#2139).

// endArea is the press of "Encerrar zona" on the only area of the spell.
func (c *cave) endArea(spell string) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		c.endZone(t, c.oneZone(t, c.master, spell).GetId())
	}
}

func (c *cave) wantNoArea(spell string) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		if n := c.zonesOf(t, spell); n != 0 {
			t.Fatalf("%d areas of %s after the press, want none", n, spell)
		}
	}
}

func TestUndoEnds_EndingAnAreaGoesBack(t *testing.T) {
	t.Parallel()
	allEndsGoBack(t, map[string]func(t *testing.T) endCase{
		"a Web that holds the goblin": func(t *testing.T) endCase {
			t.Helper()
			c, e, _ := webOverTheGoblin(t)
			return endCase{a: c.armed, e: e, act: c.poisons(e, "Brisa"), press: c.endArea(webSpell), took: func(t *testing.T) {
				t.Helper()
				c.wantNoArea(webSpell)(t)
			}}
		},
		"a Grease, which nobody concentrates on": func(t *testing.T) endCase {
			t.Helper()
			c := greaseCave(t)
			c.castGrease(t, greaseOrigin)
			e := c.get(t, c.master)
			return endCase{a: c.armed, e: e, act: c.poisons(e, "Brisa"), press: c.endArea(greaseKey), took: c.wantNoArea(greaseKey)}
		},
		"Spirit Guardians": func(t *testing.T) endCase {
			t.Helper()
			c := zoneCave(t)
			c.zoneFight(t)
			c.castSpiritGuardians(t, 3)
			e := c.get(t, c.master)
			return endCase{a: c.armed, e: e, act: c.poisons(e, "Brisa"), press: c.endArea(spiritGuardiansKey), took: c.wantNoArea(spiritGuardiansKey)}
		},
		"a Moonbeam with a saving throw waiting": beamWithASaveWaiting,
		"a Grease whose save the turn waits for": greaseWithTheTurnWaiting,
	})
}

// beamWithASaveWaiting is a druid's Moonbeam that asks the save of Pensantus, who teleported into it; nobody has rolled.
func beamWithASaveWaiting(t *testing.T) endCase {
	t.Helper()
	c := newCaveOf(t, 5, []string{mistyStep}, func(a *armed) *charactersv1.Character {
		return a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 3, abilities(12, 12, 14, 16, 10), nil, nil, nil, []string{moonbeamKey})
	})
	e := c.zoneFight(t)
	c.mustMove(t, c.master, "Ogro", 17, 2) // the landing square is free
	c.mustCastArea(t, c.caio, "Toren", moonbeamKey, slotOfLevel(2), at(8, 7), nil)
	c.passTo(t, e, "Pensantus")
	if _, err := c.misty(t, c.ana, at(8, 7)); err != nil {
		t.Fatalf("CastSpell(Misty Step) error = %v", err)
	}
	c.wantWritten(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open' AND kind = 'effect_save'`)
	return endCase{a: c.armed, e: c.get(t, c.master), act: c.poisons(e, "Brisa"), press: c.endArea(moonbeamKey), took: func(t *testing.T) {
		t.Helper()
		if w := c.windowOf(t, c.ana, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE); w != nil {
			t.Fatalf("the save is still asked after the press: %v", w)
		}
	}}
}

// greaseWithTheTurnWaiting is Toren ending his turn in a Grease: the turn waits for his save, and ending the area passes it.
func greaseWithTheTurnWaiting(t *testing.T) endCase {
	t.Helper()
	c := greaseCave(t)
	e := c.passTo(t, c.zoneFight(t), "Pensantus")
	c.mustCastArea(t, c.ana, "Pensantus", greaseKey, slotOfLevel(1), at(17, 7), nil)
	c.execSQL(t, `UPDATE combatants SET grid_col = 17, grid_row = 7 WHERE id = $1`, c.id(t, "Toren")) // no save for walking in
	c.passTo(t, e, "Toren")
	return endCase{a: c.armed, e: c.get(t, c.master), passes: true, act: func(t *testing.T) {
		t.Helper()
		c.mustEndTurnRaw(t, e)
		c.wantWritten(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`)
	}, press: c.endArea(greaseKey), took: c.wantNoArea(greaseKey)}
}

// sights is what each player sees of the map.
func (f *fogCave) sights(t *testing.T) string {
	t.Helper()
	out := ""
	for _, u := range []*user{f.caio, f.ana, f.bia} {
		res, err := f.mapsAs(u).GetMapVision(t.Context(), connect.NewRequest(&mapsv1.GetMapVisionRequest{CampaignId: f.campaignID, MapId: f.mapID}))
		if err != nil {
			t.Fatalf("GetMapVision() error = %v", err)
		}
		out += fmt.Sprintf("%x;", res.Msg.GetStates())
	}
	return out
}

// On a fogged map each player sees after the undo what they saw before the press.
func TestUndoEnds_EndingAnAreaThatBlocksTheSightGoesBack(t *testing.T) {
	t.Parallel()
	for name, spell := range map[string]string{"a Fog Cloud": fogCloudKey, "a Darkness": darknessKey} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := obscureCave(t)
			f := newFogCaveWith(t, c)
			f.paint(t, mapsv1.MapLayer_MAP_LAYER_LIGHT, int32(grid.Bright), &mapsv1.MapSquare{Col: 6, Row: 7}, &mapsv1.MapSquare{Col: 7, Row: 7})
			c.start(t, plan{
				npcs:     []*playv1.Participant{{CharacterId: c.bestiaryNPC(t, "monster:bandit", "Vigia").GetId()}},
				npcRolls: []int{2},
				players:  map[string]int32{"Pensantus": 20, "Toren": 15, "Brisa": 1},
				reveal:   []string{"Vigia"},
				at:       map[string][2]int32{"Toren": {6, 7}, "Pensantus": {12, 7}, "Brisa": {3, 8}, "Vigia": {7, 7}},
			})
			level := int32(1)
			if spell == darknessKey {
				level = 2
			}
			c.mustCastArea(t, c.ana, "Pensantus", spell, slotOfLevel(level), at(7, 7), nil)
			e := c.get(t, c.master)
			var with string
			k := endCase{a: c.armed, e: e, act: func(t *testing.T) {
				t.Helper()
				c.poisons(e, "Brisa")(t)
				with = f.sights(t)
			}, press: c.endArea(spell), took: func(t *testing.T) {
				t.Helper()
				if f.sights(t) == with {
					t.Fatal("ending the area changed nothing the players see: the case proves nothing")
				}
			}}
			k.goesBack(t)
			// goesBack ends with the step before taken back too, which changes no sight.
			if got := f.sights(t); got != with {
				t.Error("the players do not see after the undo what they saw before the press")
			}
		})
	}
}

// The area ended by hand, and then its caster loses the concentration by another step, which is offered first; taking
// the area back is the second press.
func TestUndoEnds_TheConcentrationEndedAfterTheAreaGoesBackFirst(t *testing.T) {
	t.Parallel()
	c, e, held := webOverTheGoblin(t)
	w := newUndoWatch(t, c.armed)
	before := w.picture(t)
	c.endArea(webSpell)(t)
	press := lastUndoable(t, c.armed)
	ended := w.picture(t)
	if _, err := c.conditions(t, c.master, e, "Pensantus", nil, false, true); err != nil {
		t.Fatalf("SetCombatantConditions(end the concentration) error = %v", err)
	}
	c.wantStepOffered(t, e, eventConditionsSet)
	c.armed.undoLast(t, e)
	if d := difference(ended, w.picture(t)); len(d) != 0 {
		t.Errorf("after the undo of the concentration's end the combat differs from the one with the area ended:\n%v", d)
	}
	c.wantNoArea(webSpell)(t)
	if got := lastUndoable(t, c.armed); got != press {
		t.Fatalf("offered %q after it, want the end of the area %q", got, press)
	}
	c.armed.undoLast(t, e)
	if d := difference(before, w.picture(t)); len(d) != 0 {
		t.Errorf("after the undo of the end of the area the combat differs:\n%v", d)
	}
	if got := c.heldEffects(t, webSpell); got != held {
		t.Errorf("effects of the web after the undo = %d, want %d", got, held)
	}
}
