package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// #1180: outside a combat, on the session's map, a player cannot target a creature behind total cover (SRD 5.1,
// Spellcasting, Targets, "A Clear Path to the Target"), as in a combat; the wall counts only when the player knows it
// (RN-10). The cast sheet's hint marks such a target with a reason. These tests need the database
// (MEURPG_TEST_DATABASE_URL). The fixture is the cave: Brisa the cleric stands at (3,7), Toren 15 ft east of her at
// (6,7) on the open strip of row 7, and the wall of a test goes at (4,7).

var (
	brisaSquare = grid.Square{Col: 3, Row: 7}
	torenSquare = grid.Square{Col: 6, Row: 7}
	wallBetween = grid.Square{Col: 4, Row: 7}
	// fogWall crosses the line from Brisa to Toren and touches no square Brisa sees (with no light and no darkvision she sees her own square only).
	fogWall = grid.Square{Col: 5, Row: 7}
)

// healerCave is the cave with Brisa a cleric of level 3 who prepared Healing Word and Cure Wounds, and no combat.
func healerCave(t *testing.T) *cave {
	t.Helper()
	return newCaveFrom(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2,
			&rulesv1.AbilityScores{Strength: 15, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, []string{burningHands}, []string{burningHands})
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey},
			nil, nil, []string{healingWord, cureWounds})
	})
}

// standOn puts the character's token on the square of the session's map.
func (c *cave) standOn(t *testing.T, ch *charactersv1.Character, sq grid.Square) {
	t.Helper()
	x, y := atBP(sq)
	c.h.placeToken(c.mapID, ch.GetId(), int(x), int(y))
}

// healToren is Brisa's Healing Word at Toren outside a combat.
func (c *cave) healToren(t *testing.T) (*playv1.CastSpellOutsideCombatResponse, error) {
	t.Helper()
	return c.castOut(t, c.bia, c.bri, healingWord, slotOfLevel(1), false, []*charactersv1.Character{c.toren})
}

// torenReach is the cast sheet's hint for Healing Word at Toren, as Brisa's player reads it.
func (c *cave) torenReach(t *testing.T) *playv1.CastingReach {
	t.Helper()
	o, err := c.casting(t, c.bia, c.bri)
	if err != nil {
		t.Fatalf("GetCastOptions() error = %v", err)
	}
	for _, s := range o.GetSpells() {
		if s.GetSpell().GetKey() != healingWord {
			continue
		}
		for _, r := range s.GetReach() {
			if r.GetCharacterId() == c.toren.GetId() {
				return r
			}
		}
	}
	t.Fatal("the cast sheet lists no reach of Healing Word at Toren")
	return nil
}

// A wall between two player tokens: Brisa's Healing Word at Toren is refused for total cover, with the combat's reason,
// and costs no slot (on main the cast heals).
func TestIssue1180_AHealingWordBehindAWallIsRefused(t *testing.T) {
	t.Parallel()
	c := healerCave(t)
	c.standOn(t, c.bri, brisaSquare)
	c.standOn(t, c.toren, torenSquare)
	c.terrain.addWalls(wallBetween)
	_, err := c.healToren(t)
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_COVER_TOTAL)
	if used := usedSlots(c.vitals(t, c.bri), 1); used != 0 {
		t.Errorf("the refused cast spent %d 1st-level slots", used)
	}
}

// The cast sheet's hint marks the target behind the wall as not reachable, with a reason, and the same pair with no wall
// as reachable (and a cast accepted).
func TestIssue1180_TheCastSheetMarksATargetBehindAWall(t *testing.T) {
	t.Parallel()
	c := healerCave(t)
	c.standOn(t, c.bri, brisaSquare)
	c.standOn(t, c.toren, torenSquare)
	if r := c.torenReach(t); !r.GetInRange() || r.GetReasonPt() != "" {
		t.Errorf("with no wall the hint for Toren is %v, want in reach and no reason", r)
	}
	if _, err := c.healToren(t); err != nil {
		t.Fatalf("Healing Word at Toren with no wall error = %v, want it accepted", err)
	}
	c.terrain.addWalls(wallBetween)
	if r := c.torenReach(t); r.GetInRange() || r.GetReasonPt() == "" {
		t.Errorf("with a wall the hint for Toren is %v, want not in reach and a reason", r)
	}
}

// fogWallSquare is fogWall as the map writes a square.
func fogWallSquare() *mapsv1.MapSquare {
	return &mapsv1.MapSquare{Col: conv.Int32(fogWall.Col), Row: conv.Int32(fogWall.Row)}
}

// The wall of a fog map that the player has not seen is not read: the cast is not refused, so the refusal never tells
// the player of a wall they do not know (RN-10). The torch is out and Brisa has no darkvision, so she knows no square.
func TestIssue1180_AWallThePlayerHasNotSeenDoesNotRefuseTheCast(t *testing.T) {
	t.Parallel()
	f := newFogCaveWith(t, healerCave(t))
	f.torch(t, false)
	f.groupVision(t, false)
	f.standOn(t, f.bri, brisaSquare)
	f.paint(t, mapsv1.MapLayer_MAP_LAYER_WALL, 1, fogWallSquare())
	if _, err := f.healToren(t); err != nil {
		t.Errorf("Healing Word at Toren behind a wall Brisa has not seen error = %v, want it accepted", err)
	}
}

// The wall of a fog map that the player has seen does refuse the cast, and the cast sheet marks Toren out of reach: Toren's
// torch lights the wall and the group sees what he lights.
func TestIssue1180_AWallThePlayerHasSeenRefusesTheCast(t *testing.T) {
	t.Parallel()
	f := newFogCaveWith(t, healerCave(t))
	f.torch(t, true)
	f.groupVision(t, true)
	f.standOn(t, f.bri, brisaSquare)
	f.paint(t, mapsv1.MapLayer_MAP_LAYER_WALL, 1, fogWallSquare())
	_, err := f.healToren(t)
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_COVER_TOTAL)
	if r := f.torenReach(t); r.GetInRange() || r.GetReasonPt() == "" {
		t.Errorf("the hint for Toren behind a seen wall is %v, want not in reach and a reason", r)
	}
}

// walledPair is the cave with Brisa and Toren on their squares and the wall between them.
func walledPair(t *testing.T) *cave {
	t.Helper()
	c := healerCave(t)
	c.standOn(t, c.bri, brisaSquare)
	c.standOn(t, c.toren, torenSquare)
	c.terrain.addWalls(wallBetween)
	return c
}

// The cast sheet on a fog map marks Toren in reach when the wall is one Brisa has not seen, and says nothing that gives it away.
func TestIssue1180_TheCastSheetOnTheFogMapDoesNotRevealAnUnseenWall(t *testing.T) {
	t.Parallel()
	f := newFogCaveWith(t, healerCave(t))
	f.torch(t, false)
	f.groupVision(t, false)
	f.standOn(t, f.bri, brisaSquare)
	f.paint(t, mapsv1.MapLayer_MAP_LAYER_WALL, 1, fogWallSquare())
	if r := f.torenReach(t); !r.GetInRange() || r.GetReasonPt() != "" {
		t.Errorf("the hint for Toren behind an unseen wall is %v, want in reach and no reason", r)
	}
}

// The master is warned of the cover: the same cast through the wall goes once the master confirms TOTAL_COVER.
func TestIssue1180_TheMastersCastThroughAWallIsWarned(t *testing.T) {
	t.Parallel()
	c := walledPair(t)
	through := c.outsideCall(t, c.bri, healingWord, c.toren)
	wantOnlyRule(t, "the master's Healing Word through a wall", through(), ruleTotalCover)
	if err := through(ruleTotalCover); err != nil {
		t.Errorf("the master's confirmed Healing Word through a wall error = %v, want it accepted", err)
	}
}

// An area spell is not a target pick: Burning Hands through the wall is not refused for cover.
func TestIssue1180_AnAreaSpellThroughAWallIsNotRefused(t *testing.T) {
	t.Parallel()
	c := walledPair(t)
	c.standOn(t, c.pens, grid.Square{Col: 2, Row: 7}) // the line to Toren crosses the wall
	_, err := c.castOut(t, c.ana, c.pens, burningHands, slotOfLevel(1), false, []*charactersv1.Character{c.toren})
	if err != nil {
		t.Errorf("Burning Hands through a wall error = %v, want it accepted", err)
	}
}

// With no token for the target nothing is refused: the master judges what the map does not show.
func TestIssue1180_ATargetWithNoTokenIsNotRefused(t *testing.T) {
	t.Parallel()
	c := healerCave(t)
	c.standOn(t, c.bri, brisaSquare)
	c.terrain.addWalls(wallBetween)
	if _, err := c.healToren(t); err != nil {
		t.Errorf("Healing Word at a target with no token error = %v, want it accepted", err)
	}
}

// A session with no map refuses nothing for cover, and the sheet marks Toren in reach.
func TestIssue1180_ASessionWithNoMapRefusesNothing(t *testing.T) {
	t.Parallel()
	c := walledPair(t)
	if _, err := c.h.pool.Exec(t.Context(), `UPDATE game_sessions SET current_map_id = NULL WHERE campaign_id = $1 AND ended_at IS NULL`, c.campaignID); err != nil {
		t.Fatal(err)
	}
	if r := c.torenReach(t); !r.GetInRange() {
		t.Errorf("the hint with no map is %v, want in reach", r)
	}
	if _, err := c.healToren(t); err != nil {
		t.Errorf("Healing Word with no map error = %v, want it accepted", err)
	}
}
