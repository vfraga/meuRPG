package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// While a damage on a character waits for the master, and once it is discarded, the log gives the master and the
// character's player the amount after the steps; every other player reads it as rolled, whether or not the character
// resists it. These tests need the database (MEURPG_TEST_DATABASE_URL).

// damageAmounts are the amounts of the damage of the log as u reads it, oldest line first: the attack's, each spell
// target's, each trap's damage and each effect's.
func (a *armed) damageAmounts(t *testing.T, u *user, e *playv1.Encounter) (out []int32) {
	t.Helper()
	for _, l := range logEntries(a.log(t, u, e)) {
		if d := l.GetDamage(); d != nil {
			out = append(out, d.GetAmount())
		}
		for _, tg := range l.GetSpell().GetTargets() {
			out = append(out, tg.GetDamage().GetAmount())
		}
		for _, c := range l.GetTrap().GetCaught() {
			for _, d := range c.GetDamages() {
				out = append(out, d.GetAmount())
			}
		}
		if f := l.GetEffect(); f.GetChange() == playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_DAMAGE {
			out = append(out, f.GetAmount())
		}
	}
	return out
}

// wantWaitingThenDiscarded reads the one damage while it waits and after the master discards it, and the undo's
// question of the discard: steps is what the master and the owner read, rolled what the other player reads.
func (a *armed) wantWaitingThenDiscarded(t *testing.T, e *playv1.Encounter, id string, owner, other *user, steps, rolled int32) {
	t.Helper()
	check := func(when string) {
		for who, tc := range map[string]struct {
			u    *user
			want int32
		}{"the master": {a.master, steps}, "the owner": {owner, steps}, "another player": {other, rolled}} {
			if got := a.damageAmounts(t, tc.u, e); !slices.Equal(got, []int32{tc.want}) {
				t.Errorf("%s: %s reads %v, want [%d]", when, who, got, tc.want)
			}
		}
	}
	check("waiting")
	if _, err := a.settle(t, a.master, e, id, false); err != nil {
		t.Fatalf("DiscardPendingDamage() error = %v", err)
	}
	check("discarded")
	if got := a.log(t, a.master, e).GetUndoStep().GetAmount(); got != steps {
		t.Errorf("the undo of the discard says %d, want %d", got, steps)
	}
}

// An attack on Brisa: with a resistance she and the master read half; the world with none is what another player
// reads in both.
func TestAWaitingAttackReadsItsAmountAfterTheSteps(t *testing.T) {
	t.Parallel()
	for name, resists := range map[string]bool{"resisted": true, "not resisted": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmedWith(t, func(a *armed) { tieflingToren(t, a) })
			npc := a.master.fullNPC(t, a.campaignID, "Diabrete", "race:human", "class:fighter", 3, abilities(10, 12, 14, 10, 14), []string{rapier})
			e := a.start(t, plan{
				npcs: []*playv1.Participant{{CharacterId: npc.GetId()}}, npcRolls: []int{20},
				players: map[string]int32{"Toren": 5, "Pensantus": 4, "Brisa": 3}, reveal: []string{"Diabrete"},
				at: map[string][2]int32{"Brisa": {3, 3}, "Diabrete": {4, 3}, "Toren": {10, 3}, "Pensantus": {8, 8}},
			})
			if resists {
				a.resistOn(t, e, "Brisa", "resist", "damage-type:piercing", true, "all")
			}
			id := a.mustAttack(t, a.master, e, "Diabrete", rapier, "Brisa", d20(15)).GetPendingDamage().GetId()
			rolled := a.mustDamage(t, a.master, e, id, typedDamage(6)).GetPendingDamage().GetAmount()
			steps := rolled
			if resists {
				steps = rolled / 2
			}
			a.wantWaitingThenDiscarded(t, e, id, a.bia, a.ana, steps, rolled)
		})
	}
}

// A fire trap on Toren, a tiefling, who resists fire, and on Brisa, who does not.
func TestAWaitingTrapDamageReadsItsAmountAfterTheSteps(t *testing.T) {
	t.Parallel()
	for target, steps := range map[string]int32{"Toren": 4, "Brisa": 9} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			r, p := newFireRig(t)
			e := r.fight(t)
			who := r.id(t, target)
			r.h.roller.queue(4, 5)
			if _, err := r.fireRaw(t, p, func(q *playv1.FireTrapRequest) { q.TargetIds = []string{who} }); err != nil {
				t.Fatalf("FireTrap() error = %v", err)
			}
			var id string
			if err := r.h.pool.QueryRow(t.Context(), `SELECT id FROM pending_damages WHERE target_id = $1 AND status = 'rolled'`, who).Scan(&id); err != nil {
				t.Fatalf("find the damage waiting on %s: %v", target, err)
			}
			owner := map[string]*user{"Toren": r.caio, "Brisa": r.bia}[target]
			r.wantWaitingThenDiscarded(t, e, id, owner, r.ana, steps, 9)
		})
	}
}

// The burning web's damage on Toren, who resists fire.
func TestAWaitingEffectDamageReadsItsAmountAfterTheSteps(t *testing.T) {
	t.Parallel()
	r, _ := newFireRig(t)
	e := r.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: r.goblin.GetId()}}, npcRolls: []int{1}, reveal: []string{"Goblin"},
		players: map[string]int32{"Pensantus": 20, "Toren": 12, "Brisa": 8},
		at:      map[string][2]int32{"Toren": {6, 7}, "Pensantus": {5, 8}, "Brisa": {4, 7}, "Goblin": {18, 5}},
	})
	r.mustAddEffect(t, e, "effect:web-fire", []string{"Toren"}, func(q *playv1.AddLastingEffectRequest) {
		q.PlayerVisible, q.Audience = new(true), playv1.EffectAudience_EFFECT_AUDIENCE_ALL
	})
	r.h.roller.queue(4, 4)
	e = r.passTo(t, e, "Toren")
	r.wantWaitingThenDiscarded(t, e, r.fireOnToren(t), r.caio, r.ana, 4, 8)
}

// A Magic Missile on Pensantus: the spell's target line follows the same rule.
func TestAWaitingSpellDamageReadsItsAmountAfterTheSteps(t *testing.T) {
	t.Parallel()
	a, e := counterFight(t)
	a.resistOn(t, e, "Pensantus", "resist", "damage-type:force", true, "all")
	if _, err := a.cast(t, a.master, e, "Mago Sombrio", magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Pensantus", 3)}, noCastRoll); err != nil {
		t.Fatalf("CastSpell(Magic Missile) error = %v", err)
	}
	a.mustAnswer(t, a.ana, e, a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId(), passAnswer)
	a.mustAnswer(t, a.ana, e, a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_SHIELD).GetId(), passAnswer)
	var id string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT id FROM pending_damages WHERE target_id = $1`, a.id(t, "Pensantus")).Scan(&id); err != nil {
		t.Fatalf("find the darts' damage: %v", err)
	}
	a.h.roller.queue(3, 3, 3)
	rolled := a.mustDamage(t, a.master, e, id, inAppDamage).GetPendingDamage().GetAmount()
	a.wantWaitingThenDiscarded(t, e, id, a.ana, a.caio, rolled/2, rolled)
}

// A pit on Toren, a monk of level 4 who resists nothing: Slow Fall takes the 30 points of the fall down to 10, which is
// what the card says. The firing's line and the undo's question say the 10; another player reads the fall as rolled.
func TestAWaitingFallReadsItsAmountAfterSlowFall(t *testing.T) {
	t.Parallel()
	r, e := slowFallRig(t, 4, "6d6", false, fiveSixTimes()...)
	r.torenFalls(t)
	r.mustAnswer(t, r.caio, e, r.windowOf(t, r.caio, slowFallKind).GetId(), use)
	r.wantWaitingThenDiscarded(t, e, r.torenFallID(t), r.caio, r.ana, 10, 30)
}
