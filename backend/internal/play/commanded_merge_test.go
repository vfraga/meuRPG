package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Where the rules of a commanded creature and of the chain's familiar meet the whole space of a creature (SRD 5.1,
// Size) and who perceives whom (Blur, Mirror Image). These tests need the database (MEURPG_TEST_DATABASE_URL).

// The order's distance is from the nearest square of the owner's space: a Large owner anchored 65 ft away holds a
// square 60 ft away.
func TestCannonCommandMeasuresFromTheOwnersWholeSpace(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	c.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, c.id(t, cannonOwner))
	c.put(t, cannonOwner, ownerFarCol, cannonStartLine)
	c.putCannon(t, cannonPast60, cannonStartLine)
	if got := c.cannonOf(t, c.ana).GetCommandBlock(); got != codeNone {
		t.Errorf("command_block = %v, want none", got)
	}
	if err := c.walk(t, c.ana, cannonPast60, cannonStartLine+1); err != nil {
		t.Errorf("walk at 60 ft from the owner's space: %v", err)
	}
}

// A mount the owner's player does not see lends the owner no space: the master alone reads the order as in range.
func TestCannonCommandTellsNothingOfAnUnseenMount(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	c.put(t, cannonOwner, ownerFarCol, cannonStartLine)
	c.putCannon(t, cannonPast60, cannonStartLine)
	c.execSQL(t, `UPDATE combatants SET size = 'large', hidden = true, grid_col = $2, grid_row = $3 WHERE id = $1`, c.id(t, "Goblin"), ownerFarCol, cannonStartLine)
	c.execSQL(t, `UPDATE combatants SET mounted_on_id = $2 WHERE id = $1`, c.id(t, cannonOwner), c.id(t, "Goblin"))
	for name, tc := range map[string]struct {
		as   *user
		want rulesv1.DisabledReasonCode
	}{
		"master": {c.master, codeNone},
		"owner":  {c.ana, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OUT_OF_RANGE},
	} {
		if got := c.cannonOf(t, tc.as).GetCommandBlock(); got != tc.want {
			t.Errorf("%s reads command_block = %v, want %v", name, got, tc.want)
		}
	}
}

// The cannon of the tests has the blindsight of its base (60 ft), so it needs no sight up close (SRD 5.1, Blur and
// Mirror Image): only a target farther away than that is blurred for it, or has images.
func TestCannonAttackOnABlurredTargetAndOnOneWithImages(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		effect string
		col    int32
		check  func(t *testing.T, r *playv1.AttackRoll)
	}{
		"blur past its blindsight":     {blurKey, cannonPast60, wantBlurredRoll},
		"blur within its blindsight":   {blurKey, cannonAt60, wantPlainRoll},
		"images past its blindsight":   {mirrorKey, cannonPast60, wantDuplicateRoll},
		"images within its blindsight": {mirrorKey, cannonAt60, wantPlainRoll},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newOrdered(t, false)
			// Written, not moved: a move past the others would offer them attacks.
			for label, at := range map[string][2]int32{"Canhão": {ownerFarCol, cannonStartLine}, "Goblin": {tc.col, cannonStartLine}} {
				c.execSQL(t, `UPDATE combatants SET grid_col = $2, grid_row = $3 WHERE id = $1`, c.id(t, label), at[0], at[1])
			}
			c.mustAddEffect(t, c.e, tc.effect, []string{"Goblin"}, nil)
			c.h.roller.queue(15, 15)
			res, err := c.shoot(t, c.ana, c.shotKey(t))
			if err != nil {
				t.Fatalf("the cannon's attack: %v", err)
			}
			tc.check(t, res.GetRoll())
		})
	}
}

func TestFamiliarAttackOnABlurredTargetAndOnOneWithImages(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		effect string
		check  func(t *testing.T, r *playv1.AttackRoll)
	}{
		"blur":   {blurKey, wantBlurredRoll},
		"images": {mirrorKey, wantDuplicateRoll},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newChainTable(t, loneWarlock())
			c.mustAddEffect(t, c.e, tc.effect, []string{"Goblin"}, nil)
			c.h.roller.queue(15, 15, 15)
			res, err := c.attackAs(t, c.bia, c.e, "Fagulha", c.key, "Goblin", inAppRoll, true)
			if err != nil {
				t.Fatalf("the familiar's attack: %v", err)
			}
			tc.check(t, res.GetRoll())
		})
	}
}

func wantBlurredRoll(t *testing.T, r *playv1.AttackRoll) {
	t.Helper()
	wantBlurred(t, "the attack", r.GetMode(), r.GetSources())
}

func wantDuplicateRoll(t *testing.T, r *playv1.AttackRoll) {
	t.Helper()
	if r.GetDuplicateRoll() == nil {
		t.Error("no duplicate_roll: the images were not read")
	}
}

func wantPlainRoll(t *testing.T, r *playv1.AttackRoll) {
	t.Helper()
	if r.GetMode() != playv1.RollMode_ROLL_MODE_NORMAL || r.GetDuplicateRoll() != nil {
		t.Errorf("mode %v, duplicate_roll %v; want a normal roll that meets no image", r.GetMode(), r.GetDuplicateRoll())
	}
}
