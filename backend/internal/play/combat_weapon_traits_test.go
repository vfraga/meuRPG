package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The weapon traits of a stat block against a resistance to nonmagical attacks (#1037, SRD 5.1
// "Magic Weapons", "Angelic Weapons", "Hellish Weapons"). These tests need the database.

// monsterHit puts the attacker's NPC and a grick in a theatre combat, has the attacker hit the grick
// with its first attack and the given dice sums (its weapon's, and its second damage part's when it has one), and returns the master's damage line and the grick's
// hit points.
func monsterHit(t *testing.T, attacker string, dice, extra int32) (*playv1.CombatLogDamage, int32) {
	t.Helper()
	a := newArmed(t)
	e := a.monsterSetup(t, true)
	add := func(key string) string {
		a.h.roller.queue(1)
		res := a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
			r.CreatureKey, r.Count, r.Hidden = key, 1, new(false)
		})
		return byLabelID(t, res.GetEncounter(), res.GetCombatantIds()[0])
	}
	from, grick := add(attacker), add("monster:grick")
	e = a.begin(t, a.get(t, a.master))
	e = a.passTo(t, e, from)
	hit := a.mustAttack(t, a.master, e, from, "basic:0", grick, d20(15))
	roll := typedDamage(dice)
	if extra > 0 {
		roll = typedParts(&playv1.TypedPart{PartKey: partWeapon, Sum: dice}, &playv1.TypedPart{PartKey: planPartKey(1), Sum: extra})
	}
	dmg := a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), roll).GetPendingDamage()
	if dmg.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
		if _, err := a.actionsRestApply(t, a.master, e, dmg.GetId(), nil); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
	}
	hp, _, _ := a.hp(t, grick)
	for _, r := range a.log(t, a.master, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK {
				return en.GetDamage(), hp
			}
		}
	}
	t.Fatal("no attack line")
	return nil, 0
}

// A grick takes the whole blow of a creature with a weapon trait, with no resistance step, and half
// of a goblin's.
func TestWeaponTraitsOfAnNPCPassTheNonmagicalResistance(t *testing.T) {
	t.Parallel()
	const grickHP = 27
	for _, tc := range []struct {
		name, attacker     string
		dice, extra, taken int32
		steps              int
	}{
		{"balor, Magic Weapons", "monster:balor", 6, 3, 6 + 8 + 3, 0},
		{"deva, Angelic Weapons", "monster:deva", 4, 4, 4 + 4 + 4, 0},
		{"erinyes, Hellish Weapons", "monster:erinyes", 4, 3, 4 + 4 + 3, 0},
		{"goblin, no trait", "monster:goblin", 4, 0, (4 + 2) / 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			line, hp := monsterHit(t, tc.attacker, tc.dice, tc.extra)
			if got := len(line.GetSteps()); got != tc.steps {
				t.Errorf("steps = %v, want %d", line.GetSteps(), tc.steps)
			}
			if hp != grickHP-tc.taken {
				t.Errorf("the grick has %d hit points, want %d", hp, grickHP-tc.taken)
			}
		})
	}
}
