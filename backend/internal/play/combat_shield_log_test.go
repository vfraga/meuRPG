package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The armor class on the master's line of an attack Shield answered is the raised one it was compared with, whether
// or not it stopped the hit; no player's line has a class (RN-20). These tests need the database (MEURPG_TEST_DATABASE_URL).

// attackClasses are the armor classes of the attack lines the master reads, latest first; players must read none.
func (a *armed) attackClasses(t *testing.T, e *playv1.Encounter) []int32 {
	t.Helper()
	for who, u := range map[string]*user{"Ana": a.ana, "Caio": a.caio, "Bia": a.bia} {
		for _, en := range logLinesOf(t, a, u, e, playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK) {
			if en.TargetArmorClass != nil {
				t.Errorf("%s reads the armor class %d on a line", who, en.GetTargetArmorClass())
			}
		}
	}
	var out []int32
	for _, en := range logLinesOf(t, a, a.master, e, playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK) {
		out = append(out, en.GetTargetArmorClass())
	}
	return out
}

func TestRN20_TheMastersLineHasTheArmorClassShieldRaised(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		face  int32
		raise int32
	}{
		"Shield stops the hit":    {face: 9, raise: 5},
		"Shield does not stop it": {face: 19, raise: 5},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newCasters(t)
			e := a.castersFightNPCFirst(t)
			hit := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(tc.face))
			before := a.attackClasses(t, e)
			if len(before) != 1 || before[0] == 0 {
				t.Fatalf("the master reads the classes %v, want one", before)
			}
			res, err := a.useReaction(t, a.ana, e, hit.GetPendingDamage().GetId(), slotOfLevel(1))
			if err != nil {
				t.Fatalf("UseReaction() error = %v", err)
			}
			if stopped := res.GetOutcome() == playv1.ReactionOutcome_REACTION_OUTCOME_STOPPED; stopped != (tc.face == 9) {
				t.Fatalf("outcome = %v", res.GetOutcome())
			}
			if after := a.attackClasses(t, e); len(after) != 1 || after[0] != before[0]+tc.raise {
				t.Errorf("the master reads the classes %v, want %d", after, before[0]+tc.raise)
			}
		})
	}
}

// The same Shield stops another hit that still waits: its line has the raised class too.
func TestRN20_TheOtherHitShieldStoppedHasTheRaisedArmorClass(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFightNPCFirst(t)
	first := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(9)).GetPendingDamage()
	if _, err := a.declineReaction(t, a.ana, e, first.GetId()); err != nil {
		t.Fatalf("DeclineReaction() error = %v", err)
	}
	a.execSQL(t, `UPDATE combatants SET action_used = false, attacks_made = 0 WHERE id = $1`, a.id(t, "Capitão Goblin"))
	second := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(9)).GetPendingDamage()
	before := a.attackClasses(t, e)
	if len(before) != 2 || before[0] != before[1] {
		t.Fatalf("the master reads the classes %v, want two alike", before)
	}
	if _, err := a.useReaction(t, a.ana, e, second.GetId(), slotOfLevel(1)); err != nil {
		t.Fatalf("UseReaction() error = %v", err)
	}
	if got := a.pendingStatus(t, first.GetId()); got != "discarded" {
		t.Fatalf("the first hit is %q, want discarded", got)
	}
	after := a.attackClasses(t, e)
	if len(after) != 2 || after[0] != before[0]+5 || after[1] != before[1]+5 {
		t.Errorf("the master reads the classes %v, want both %d", after, before[0]+5)
	}
}

// A hit that still waits when Shield goes up is compared with the raised class and stands: its line has that class.
func TestRN20_TheOtherHitShieldDidNotStopHasTheRaisedArmorClass(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFightNPCFirst(t)
	first := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(19)).GetPendingDamage()
	if _, err := a.declineReaction(t, a.ana, e, first.GetId()); err != nil {
		t.Fatalf("DeclineReaction() error = %v", err)
	}
	a.execSQL(t, `UPDATE combatants SET action_used = false, attacks_made = 0 WHERE id = $1`, a.id(t, "Capitão Goblin"))
	second := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(9)).GetPendingDamage()
	before := a.attackClasses(t, e)
	if len(before) != 2 || before[0] != before[1] {
		t.Fatalf("the master reads the classes %v, want two alike", before)
	}
	if _, err := a.useReaction(t, a.ana, e, second.GetId(), slotOfLevel(1)); err != nil {
		t.Fatalf("UseReaction() error = %v", err)
	}
	if got := a.pendingStatus(t, first.GetId()); got != "awaiting_roll" {
		t.Fatalf("the first hit is %q, want awaiting_roll", got)
	}
	after := a.attackClasses(t, e)
	if len(after) != 2 || after[0] != before[0]+5 || after[1] != before[1]+5 {
		t.Errorf("the master reads the classes %v, want both %d", after, before[0]+5)
	}
}

// A Magic Missile meets no armor class: the master's line of the cast Shield stopped shows none.
func TestRN20_AMagicMissileShieldStoppedHasNoArmorClass(t *testing.T) {
	t.Parallel()
	a, e := counterFight(t)
	if _, err := a.cast(t, a.master, e, "Mago Sombrio", magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Pensantus", 3)}, noCastRoll); err != nil {
		t.Fatalf("CastSpell(Magic Missile) error = %v", err)
	}
	a.mustAnswer(t, a.ana, e, a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId(), passAnswer)
	a.mustAnswer(t, a.ana, e, a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_SHIELD).GetId(), useAnswer(1))
	var seen int
	for _, en := range logEntries(a.log(t, a.master, e)) {
		for _, tg := range en.GetSpell().GetTargets() {
			seen++
			if tg.TargetArmorClass != nil {
				t.Errorf("the master reads the armor class %d on a Magic Missile", tg.GetTargetArmorClass())
			}
		}
	}
	if seen == 0 {
		t.Fatal("the master reads no target of the cast, so it proves nothing")
	}
}
