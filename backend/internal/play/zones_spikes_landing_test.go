package play

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Coming down from the air inside a Spike Growth counts as one square entered, 2d4, whichever move brings the creature
// down (RN-37), and the undo takes the open damage and its line. These tests need the database
// (MEURPG_TEST_DATABASE_URL). The spikes of spikeCave cover columns 10 to 18.

// wantSpikesOn checks the damages of the spikes waiting for the creature and how many lines the master reads.
func (c *cave) wantSpikesOn(t *testing.T, label string, dice ...int) {
	t.Helper()
	if got := c.spikeDamagesOf(t, label); !slices.Equal(got, dice) {
		t.Errorf("the damages of %s = %v, want %v", label, got, dice)
	}
}

// flyingOgreOverTheSpikes casts the spikes and puts the ogre, in the air, on the square, on its turn.
func flyingOgreOverTheSpikes(t *testing.T, col, row int32) *cave {
	t.Helper()
	c := spikeCave(t)
	c.castSpikes(t, 14, 7)
	c.mustMove(t, c.master, "Ogro", col, row)
	flying("Ogro", 60)(t, c)
	c.passTo(t, c.get(t, c.master), "Ogro")
	c.wantSpikesOn(t, "Ogro")
	return c
}

func TestSpikeGrowthHurtsWhoComesDownInside(t *testing.T) {
	t.Parallel()
	walking := inMode(playv1.MoveMode_MOVE_MODE_WALK)
	forced := func(r *playv1.MoveCombatantRequest) {
		r.Forced, r.Mode = true, playv1.MoveMode_MOVE_MODE_WALK
	}
	for name, tt := range map[string]struct {
		from, to [2]int32
		edit     func(*playv1.MoveCombatantRequest)
	}{
		"it lands where it stands":  {[2]int32{11, 7}, [2]int32{11, 7}, walking},
		"the master brings it down": {[2]int32{7, 7}, [2]int32{11, 7}, forced},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := flyingOgreOverTheSpikes(t, tt.from[0], tt.from[1])
			if _, err := c.move(t, c.master, "Ogro", tt.to[0], tt.to[1], tt.edit); err != nil {
				t.Fatalf("MoveCombatant(the ogre comes down) error = %v", err)
			}
			c.wantSpikesOn(t, "Ogro", 2)
			c.wantSpikeLine(t, "down", true, 0, c.master, c.caio, c.ana)
			c.undoLast(t)
			c.wantNoSpikes(t, "Ogro")
			if !c.who(t, c.master, "Ogro").GetAirborne() {
				t.Error("the undo did not put the ogre back in the air")
			}
		})
	}
}

// A long jump from the air comes down where it starts. The dragged creature is carried, not walked: a jump crosses no
// square, so only the jumper takes the spikes.
func TestSpikeGrowthHurtsWhoJumpsFromTheAirDragging(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	c.castSpikes(t, 14, 7)
	c.mustMove(t, c.master, "Pensantus", 2, 7)
	c.mustMove(t, c.master, "Toren", 11, 7) // the master's forced move travels nowhere
	c.mustMove(t, c.master, "Goblin", 10, 7)
	c.setConditions(t, c.get(t, c.master), "Goblin", "condition:grappled")
	c.execSQL(t, `INSERT INTO combat_holds (grappled_id, encounter_id, grappler_id, escape_dc, created_at) SELECT $1, encounter_id, $2, 10, now() FROM combatants WHERE id = $1`, c.id(t, "Goblin"), c.id(t, "Toren"))
	c.givenSpeeds(t, "Toren", 30, 60)
	c.withRunningStart(t, "Toren")
	c.mustMove(t, c.caio, "Toren", 13, 7, jumpTo(playv1.JumpKind_JUMP_KIND_LONG))
	c.wantSpikesOn(t, "Toren", 2)
	c.wantSpikesOn(t, "Goblin")
	c.wantSpikeLine(t, "down", true, 0, c.master, c.caio, c.ana)
	c.undoLast(t)
	c.wantNoSpikes(t, "Toren", "Goblin")
}

// Misty Step from a flying mount sets the rider down on the ground: it takes the square it comes down on.
func TestSpikeGrowthHurtsARiderMistyStepSetsDown(t *testing.T) {
	t.Parallel()
	c := newCaveOf(t, 9, []string{mistyStep}, func(a *armed) *charactersv1.Character {
		return a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 7, abilities(12, 12, 14, 16, 10),
			nil, nil, nil, []string{spikeGrowthKey})
	})
	c.castSpikes(t, 14, 7)
	c.mustMark(t, "Ogro", "controlled")
	c.side(t, "Ogro", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	flying("Ogro", 60)(t, c)
	c.passTo(t, c.get(t, c.master), "Pensantus")
	c.sitOn(t, "Pensantus", "Ogro")
	if _, err := c.misty(t, c.ana, at(11, 7)); err != nil {
		t.Fatalf("CastSpell(Misty Step) onto the spikes error = %v", err)
	}
	c.wantSpikesOn(t, "Pensantus", 2)
	c.wantSpikesOn(t, "Ogro")
	c.wantSpikeLine(t, "set down", true, 0, c.master, c.caio, c.ana)
	c.undoLast(t)
	c.wantNoSpikes(t, "Pensantus", "Ogro")
}
