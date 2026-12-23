package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The speeds of an NPC made from a stat block (#1046, SRD 5.1 "Speed" and "Flying", "Climbing,
// Swimming, and Crawling"). These tests need the database (MEURPG_TEST_DATABASE_URL).

const beastLabel = "Bicho"

// beastFight is the cave fight with one NPC made from the creature, on (18,5), and the party.
func beastFight(t *testing.T, c *cave, monster string) {
	t.Helper()
	res, err := c.master.characters.CreateNpcFromCreature(t.Context(), connect.NewRequest(&charactersv1.CreateNpcFromCreatureRequest{
		CampaignId: c.campaignID, CreatureKey: monster, Name: beastLabel, Kind: charactersv1.CharacterKind_CHARACTER_KIND_MINION, IdempotencyKey: newKey(),
	}))
	if err != nil {
		t.Fatalf("CreateNpcFromCreature(%s) error = %v", monster, err)
	}
	c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: res.Msg.GetCharacter().GetId()}},
		npcRolls: []int{2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		reveal:   []string{beastLabel},
		at:       map[string][2]int32{"Toren": {6, 7}, "Pensantus": {5, 8}, "Brisa": {4, 7}, beastLabel: {18, 5}},
	})
}

// eastOfBeast are the squares a Large creature on (18,5) enters when it walks two squares east.
func eastOfBeast() []grid.Square {
	var out []grid.Square
	for col := 19; col <= 21; col++ {
		out = append(out, grid.Square{Col: col, Row: 5}, grid.Square{Col: col, Row: 6})
	}
	return out
}

// walkBeast passes to the NPC's turn, moves it 10 ft east and returns what the move spent.
func walkBeast(t *testing.T, c *cave) int32 {
	t.Helper()
	c.passTo(t, c.get(t, c.master), beastLabel)
	if _, err := c.move(t, c.master, beastLabel, 20, 5); err != nil {
		t.Fatalf("the NPC cannot move two squares east: %v", err)
	}
	return c.who(t, c.master, beastLabel).GetMovementUsedDft()
}

// A flying NPC pays only the length of its line over difficult terrain.
func TestAnNPCFliesOverDifficultTerrain(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		monster   string
		walk, fly int32
	}{
		{"monster:giant-eagle", 10, 80},
		{"monster:imp", 20, 40},
	} {
		t.Run(tc.monster, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.terrain.paintDifficult(eastOfBeast()...)
			beastFight(t, c, tc.monster)
			if got := c.who(t, c.master, beastLabel); got.GetSpeedFt() != tc.walk || got.GetSpeedFlyFt() != tc.fly {
				t.Errorf("walk %d, fly %d; want %d and %d", got.GetSpeedFt(), got.GetSpeedFlyFt(), tc.walk, tc.fly)
			}
			if got := walkBeast(t, c); got != 100 {
				t.Errorf("10 ft of flight over rubble spent %d, want 100", got)
			}
		})
	}
}

// A swimming or climbing speed lifts the extra foot of water or of a climbable surface; a creature
// without it still pays.
func TestAnNPCSwimsAndClimbsOnItsStatBlockSpeeds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, monster     string
		surface           grid.Surface
		swim, climb, used int32
	}{
		{"a crocodile swims", "monster:crocodile", grid.SurfaceWater, 30, 0, 100},
		{"a giant spider climbs", "monster:giant-spider", grid.SurfaceClimb, 0, 30, 100},
		{"a goblin pays for the water", "monster:goblin", grid.SurfaceWater, 0, 0, 200},
		{"a goblin pays for the climb", "monster:goblin", grid.SurfaceClimb, 0, 0, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.terrain.paintSurface(tc.surface, eastOfBeast()...)
			beastFight(t, c, tc.monster)
			if got := c.who(t, c.master, beastLabel); got.GetSpeedSwimFt() != tc.swim || got.GetSpeedClimbFt() != tc.climb {
				t.Errorf("swim %d, climb %d; want %d and %d", got.GetSpeedSwimFt(), got.GetSpeedClimbFt(), tc.swim, tc.climb)
			}
			if got := walkBeast(t, c); got != tc.used {
				t.Errorf("the move spent %d, want %d", got, tc.used)
			}
		})
	}
}

// The master reads the burrow speed of a burrower.
func TestAnNPCCarriesItsBurrowSpeed(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	beastFight(t, c, "monster:ankheg")
	if got := c.who(t, c.master, beastLabel).GetSpeedBurrowFt(); got != 10 {
		t.Errorf("burrow = %d, want 10", got)
	}
}

// An NPC's speeds are the master's, like its walking speed (RN-20).
func TestAPlayerDoesNotReadAnNPCsSpeeds(t *testing.T) {
	t.Parallel()
	for _, monster := range []string{"monster:giant-eagle", "monster:crocodile", "monster:ankheg"} {
		t.Run(monster, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			beastFight(t, c, monster)
			got := c.who(t, c.caio, beastLabel)
			if got.GetSpeedFt() != 0 || got.GetSpeedDft() != 0 || got.GetSpeedFlyFt() != 0 || got.GetSpeedSwimFt() != 0 ||
				got.GetSpeedClimbFt() != 0 || got.GetSpeedBurrowFt() != 0 {
				t.Errorf("the player reads the NPC's speeds: %v", got)
			}
		})
	}
}
