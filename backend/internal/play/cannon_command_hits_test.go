package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The attacks of the stat blocks (their holds, figures and hits with no damage) when the attacker is a creature its owner
// commands: it hits on its owner's turn, and what waits holds that turn.

// newOrderedOf is newOrdered with the cannon made from another stat block.
func newOrderedOf(t *testing.T, base string, theatre bool) *ordered {
	t.Helper()
	entry := cannonEntry()
	entry.BaseKey = base
	f := newCannoneersOf(t, entry)
	f.summonBefore(t)
	c := &ordered{cannoneers: f, e: f.start(t, f.cannonPlan(theatre))}
	return c
}

// baseKey is the key of the attack the cannon has from its stat block with this name.
func (c *ordered) baseKey(t *testing.T, name string) string {
	t.Helper()
	var names []string
	for _, a := range c.mustOptions(t, c.master, c.get(t, c.master), "Canhão").GetOptions().GetAttacks() {
		if a.GetAttack().GetNamePt() == name {
			return a.GetAttack().GetKey()
		}
		names = append(names, a.GetAttack().GetNamePt()+"="+a.GetAttack().GetKey())
	}
	t.Fatalf("the creature has no attack %q: %v", name, names)
	return ""
}

func (c *ordered) wantTurnHeld(t *testing.T, when string, held bool) {
	t.Helper()
	_, err := c.endTurn(t, c.ana, c.get(t, c.master), false)
	if held {
		wantBlockedBy(t, "EndTurn "+when, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_PENDING_DAMAGE)
	} else if err != nil {
		t.Errorf("EndTurn %s: %v", when, err)
	}
}

// An order past the reach of the command, with an attack that already holds a creature, is one warning that names both.
func TestCannonCommandFarAndHoldingIsOneWarning(t *testing.T) {
	t.Parallel()
	c := newOrderedOf(t, "monster:giant-frog", false)
	c.put(t, cannonOwner, ownerFarCol, cannonStartLine)
	c.put(t, "Canhão", cannonPast60, cannonStartLine)
	c.put(t, "Goblin", cannonPast60+1, cannonStartLine)
	c.put(t, "Sálvia", cannonPast60, cannonStartLine+1)
	bite := c.baseKey(t, "Mordida")
	if _, err := c.h.pool.Exec(t.Context(), `INSERT INTO combat_holds (encounter_id, grappler_id, grappled_id, escape_dc, action_key, taken_ft, created_at)
		SELECT encounter_id, id, $2, 11, $3, 5, now() FROM combatants WHERE id = $1`, c.id(t, "Canhão"), c.id(t, "Goblin"), bite); err != nil {
		t.Fatalf("hold the goblin: %v", err)
	}
	attack := func(rules ...playv1.MasterRule) error {
		_, err := c.attack(t, c.master, c.get(t, c.master), "Canhão", bite, "Sálvia", confirmingAttack(d20(1), rules))
		return err
	}
	both := []playv1.MasterRule{ruleCommandFar, ruleGripFull}
	c.wantOneWarning(t, attack(), both, true)
	for _, one := range both { // confirming one of them is still warned of the other
		c.wantOneWarning(t, attack(one), both, true)
	}
	c.wantCommand(t, "after the warnings", false, false)
	if err := attack(both...); err != nil {
		t.Fatalf("confirmed: %v", err)
	}
	c.wantCommand(t, "confirmed", true, true)
}

// The master's figure goes with the hit of a commanded creature, whose damage holds its owner's turn.
func TestCannonCommandRollsTheMastersFigure(t *testing.T) {
	t.Parallel()
	c := newOrderedOf(t, "monster:hobgoblin", true)
	key := c.baseKey(t, "Espada longa")
	_, err := c.attack(t, c.ana, c.e, "Canhão", key, "Goblin", withFigure(19, figureTwo))
	wantCode(t, "the owner's figure", err, connect.CodePermissionDenied)
	p := c.mustAttack(t, c.master, c.e, "Canhão", key, "Goblin", withFigure(19, figureTwo)).GetPendingDamage()
	if p.GetDiceSides() != 10 || p.GetFigure() != figureTwo {
		t.Fatalf("the damage = %v, want the d10 of two hands", p)
	}
	for _, d := range c.mustOptions(t, c.ana, c.get(t, c.ana), "Canhão").GetPendingDamages() {
		if d.GetFigure() != rulesv1.DamageFigureKind_DAMAGE_FIGURE_KIND_UNSPECIFIED {
			t.Errorf("the owner reads the figure of %v", d)
		}
	}
	c.wantTurnHeld(t, "with the damage to roll", true)
	c.mustDamage(t, c.master, c.e, p.GetId(), inAppDamage)
	c.wantTurnHeld(t, "with the damage rolled", false)
}

// A hit with no damage of a commanded creature waits for nobody: its reminder does not hold the owner's turn.
func TestCannonCommandHitWithNoDamageHoldsNoTurn(t *testing.T) {
	t.Parallel()
	c := newOrderedOf(t, "monster:giant-spider", true)
	res := c.mustAttack(t, c.master, c.e, "Canhão", c.baseKey(t, "Teia"), "Goblin", d20(19))
	if res.GetPendingDamage() != nil {
		t.Errorf("the answer has a damage: %v", res.GetPendingDamage())
	}
	c.wantEmptyHit(t, c.e, "Canhão", pendingApplied)
	c.wantCommand(t, "after the web", true, true)
	if got := c.reminders(t); len(got) != 1 || !got[0].GetNoDamage() {
		t.Errorf("reminders = %v, want the web's", got)
	}
	c.wantTurnHeld(t, "after the web", false)
}

// The attack a warlock gives up to its familiar counts for the warlock and is none of the familiar's own.
func TestFamiliarAttack_IsNoneOfTheFamiliarsOwn(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, twoAttackWarlock())
	c.mustFamiliar(t, 1)
	if w, f := c.attacksMade(t, "Brisa"), c.attacksMade(t, "Fagulha"); w != 1 || f != 0 {
		t.Errorf("attacks made: the warlock %d, the familiar %d, want 1 and 0", w, f)
	}
	c.wantSpent(t, "after the familiar's attack", spent{action: true, attacks: 1, reaction: true, logged: 1})
	if _, err := c.warlockAttacks(t); err != nil {
		t.Errorf("the warlock's second attack: %v", err)
	}
}
