package play

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The damage on the line of a zone's saving throw (RN-20): the owner of a damaged character and the master read the
// amount taken, and applied; every other player reads it as rolled, never changed by what the target resists or by
// what the master applied; a hidden creature gives a player no line. The beam rolls 5 and 5: 10, or 5 on a passed save. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

const radiantResistance = `[{"kind":"resistance","damage_types":["damage-type:radiant"]}]`

// putModifiers puts a lasting effect on the combatant with exactly these modifiers: radiant resistance, or none.
func (c *cave) putModifiers(t *testing.T, e *playv1.Encounter, label, modifiers string) {
	t.Helper()
	c.mustAddEffect(t, e, resistanceKey, []string{label}, withCaster(t, c.armed, "Brisa"))
	c.execSQL(t, `UPDATE combatant_states SET modifiers = $1 WHERE combatant_id = $2 AND source_key = $3`, modifiers, c.id(t, label), resistanceKey)
}

// saveLines are the lines of the beam's saving throws u reads.
func (c *cave) saveLines(t *testing.T, u *user) []*playv1.CombatLogEffect {
	t.Helper()
	var out []*playv1.CombatLogEffect
	for _, en := range c.catchLines(t, u, moonbeamKey) {
		switch en.GetEffect().GetChange() {
		case playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_SAVED, playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_SAVE_FAILED:
			out = append(out, en.GetEffect())
		}
	}
	return out
}

// wantSaveAmount checks the amount of the one save line of each reader.
func (c *cave) wantSaveAmount(t *testing.T, step string, want int32, readers map[string]*user) {
	t.Helper()
	for who, u := range readers {
		lines := c.saveLines(t, u)
		if len(lines) != 1 {
			t.Fatalf("%s: %s reads %d save lines, want 1: %v", step, who, len(lines), lines)
		}
		if got := lines[0].GetAmount(); got != want {
			t.Errorf("%s: %s reads the amount %d, want %d", step, who, got, want)
		}
	}
}

func TestRN20_TheSaveLineOfAResistingEnemyHasTheRolledDamageForThePlayers(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		d20           int
		rolled, taken int32
	}{
		"failed": {d20: 1, rolled: 10, taken: 5},
		"passed": {d20: 20, rolled: 5, taken: 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := ogreWalksIntoTheBeam(t)
			c.putModifiers(t, c.get(t, c.master), "Ogro", radiantResistance)
			c.h.roller.queue(tc.d20, 5, 5)
			c.mustMove(t, c.master, "Ogro", 10, 7)
			c.wantSaveAmount(t, "the master", tc.taken, map[string]*user{"the master": c.master})
			c.wantSaveAmount(t, "the players", tc.rolled, map[string]*user{"Caio": c.caio, "Ana": c.ana, "Bia": c.bia})
		})
	}
}

func TestRN10_TheSaveLineOfAHiddenCreatureReachesNoPlayer(t *testing.T) {
	t.Parallel()
	c := ogreWalksIntoTheBeam(t)
	e := c.get(t, c.master)
	hideAgain(t, c.armed, e, "Ogro")
	c.h.roller.queue(1, 5, 5)
	c.mustMove(t, c.master, "Ogro", 10, 7)
	if lines := c.saveLines(t, c.master); len(lines) != 1 {
		t.Fatalf("the master reads %d save lines, so the scan proves nothing", len(lines))
	}
	for who, u := range map[string]*user{"Caio": c.caio, "Ana": c.ana, "Bia": c.bia} {
		if lines := c.saveLines(t, u); len(lines) != 0 {
			t.Errorf("%s reads the save lines %v of a hidden creature", who, lines)
		}
	}
}

// pensantusInTheBeam has Pensantus, with the modifiers on him, walk into the beam and roll the save in the app. It answers
// the damage that waits for the master.
func pensantusInTheBeam(t *testing.T, d20 int, modifiers string) (*cave, *playv1.Encounter, string) {
	t.Helper()
	c := druidCave(t)
	e := c.zoneFight(t)
	c.mustCastArea(t, c.caio, "Toren", moonbeamKey, slotOfLevel(2), at(14, 7), nil)
	c.passTo(t, e, "Pensantus")
	c.putModifiers(t, c.get(t, c.master), "Pensantus", modifiers)
	c.walk(t, c.ana, "Pensantus", 14, 7)
	c.answerInApp(t, c.ana, d20, 5, 5)
	var pending string
	if err := c.h.pool.QueryRow(t.Context(), `SELECT id FROM pending_damages WHERE target_id = $1`, c.id(t, "Pensantus")).Scan(&pending); err != nil {
		t.Fatalf("read the damage that waits: %v", err)
	}
	return c, e, pending
}

func TestRN20_TheSaveLineOfACharacterThatWaitsHasTheAmountTaken(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		d20           int
		rolled, taken int32
	}{
		"failed": {d20: 1, rolled: 10, taken: 5},
		"passed": {d20: 20, rolled: 5, taken: 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, e, pending := pensantusInTheBeam(t, tc.d20, radiantResistance)
			owners := map[string]*user{"the master": c.master, "Ana": c.ana}
			c.wantSaveAmount(t, "waiting", tc.taken, owners)
			c.wantSaveAmount(t, "waiting", tc.rolled, map[string]*user{"Caio": c.caio, "Bia": c.bia})
			if _, err := c.settle(t, c.master, e, pending, true); err != nil {
				t.Fatalf("ApplyPendingDamage() error = %v", err)
			}
			c.wantSaveAmount(t, "applied", tc.taken, owners)
			c.wantSaveAmount(t, "applied", tc.rolled, map[string]*user{"Caio": c.caio, "Bia": c.bia})
		})
	}
}

// What the master applies with another amount is what the line says to him and to the target's player alone.
func TestTheSaveLineHasTheAmountTheMasterApplied(t *testing.T) {
	t.Parallel()
	c, e, pending := pensantusInTheBeam(t, 1, radiantResistance)
	amount := int32(3)
	if _, err := c.master.combat.ApplyPendingDamage(t.Context(), connect.NewRequest(&playv1.ApplyPendingDamageRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), PendingDamageId: pending, IdempotencyKey: newKey(), Amount: &amount,
	})); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	c.wantSaveAmount(t, "applied", amount, map[string]*user{"the master": c.master, "Ana": c.ana})
	c.wantSaveAmount(t, "applied", 10, map[string]*user{"Caio": c.caio, "Bia": c.bia})
}

func TestTheSaveLineOfADiscardedDamageSaysSo(t *testing.T) {
	t.Parallel()
	c, e, pending := pensantusInTheBeam(t, 1, radiantResistance)
	if _, err := c.settle(t, c.master, e, pending, false); err != nil {
		t.Fatalf("DiscardPendingDamage() error = %v", err)
	}
	for who, u := range map[string]*user{"the master": c.master, "Ana": c.ana, "Caio": c.caio} {
		lines := c.saveLines(t, u)
		if len(lines) != 1 || !lines[0].GetDiscarded() {
			t.Errorf("%s reads %v, want one line that says discarded", who, lines)
		}
	}
}

// wantSameLine checks that the player reads the same save line in the two worlds.
func wantSameLine(t *testing.T, step, who string, plain, resisting []*playv1.CombatLogEffect) {
	t.Helper()
	if len(plain) != 1 || len(resisting) != 1 {
		t.Fatalf("%s: %s reads %d and %d save lines, want 1 in each world", step, who, len(plain), len(resisting))
	}
	if !proto.Equal(plain[0], resisting[0]) {
		t.Errorf("%s: %s reads %v on a target that does not resist and %v on one that does", step, who, plain[0], resisting[0])
	}
}

// Two worlds with the same roll, in one the target resists: another player's line does not tell them apart.
func TestRN20_ASaveLineTellsAnotherPlayerNothingOfAResistance(t *testing.T) {
	t.Parallel()
	t.Run("an enemy", func(t *testing.T) {
		t.Parallel()
		world := func(modifiers string) *cave {
			c := ogreWalksIntoTheBeam(t)
			c.putModifiers(t, c.get(t, c.master), "Ogro", modifiers)
			c.h.roller.queue(1, 5, 5)
			c.mustMove(t, c.master, "Ogro", 10, 7)
			return c
		}
		plain, resisting := world(`[]`), world(radiantResistance)
		wantSameLine(t, "the walk", "Caio", plain.saveLines(t, plain.caio), resisting.saveLines(t, resisting.caio))
		wantSameLine(t, "the walk", "Ana", plain.saveLines(t, plain.ana), resisting.saveLines(t, resisting.ana))
	})
	t.Run("another player's character", func(t *testing.T) {
		t.Parallel()
		plain, plainE, plainPending := pensantusInTheBeam(t, 1, `[]`)
		resisting, e, pending := pensantusInTheBeam(t, 1, radiantResistance)
		same := func(step string) {
			wantSameLine(t, step, "Caio", plain.saveLines(t, plain.caio), resisting.saveLines(t, resisting.caio))
			wantSameLine(t, step, "Bia", plain.saveLines(t, plain.bia), resisting.saveLines(t, resisting.bia))
		}
		same("waiting")
		if _, err := plain.settle(t, plain.master, plainE, plainPending, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		if _, err := resisting.settle(t, resisting.master, e, pending, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		same("applied")
	})
}
