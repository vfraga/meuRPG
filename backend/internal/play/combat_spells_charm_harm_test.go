package play

import (
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// What ends a charm (SRD 5.1, Charm Person; RN-22): damage above 0 from the caster's side, on the creature it hurt only, or the
// master by hand. These tests need the database (MEURPG_TEST_DATABASE_URL).

// charmStrike has u hit the target with the attack and the dice sum, and applies the damage if it waits for the master.
func (a *armed) charmStrike(t *testing.T, e *playv1.Encounter, u *user, attacker, key, target string, sum int32) {
	t.Helper()
	hit := a.mustAttack(t, u, e, attacker, key, target, d20(19))
	pending := hit.GetPendingDamage()
	if pending == nil {
		t.Fatalf("the attack of %s on %s = %v, want a hit", attacker, target, hit.GetRoll())
	}
	res := a.mustDamage(t, u, e, pending.GetId(), typedDamage(sum))
	if res.GetPendingDamage().GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
		return
	}
	if _, err := a.settle(t, a.master, e, pending.GetId(), true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
}

// allyHits has Toren hit the target on his turn.
func (a *armed) allyHits(t *testing.T, e *playv1.Encounter, target string) {
	t.Helper()
	a.passTo(t, e, "Toren")
	a.charmStrike(t, e, a.caio, "Toren", battleaxe, target, 1)
}

// charmBoth charms the two bandits, or stops the test.
func (a *armed) charmBoth(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	a.castCharm(t, a.ana, e, charmPersonSpell, 2, []int{1, 1, 1, 1}, "Bandido", "Bandida")
	a.wantCharmed(t, e, "after the cast", charmPersonSpell, "Bandido", "Bandida")
	if t.Failed() {
		t.FailNow()
	}
}

func TestDamageFromTheCastersSideEndsTheCharmOfTheCreatureItHurtsOnly(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, banditB)
	a.charmBoth(t, e)
	a.allyHits(t, e, "Bandido")
	a.wantNotCharmed(t, e, "after an ally's hit", charmPersonSpell, "Bandido")
	a.wantCharmed(t, e, "the other", charmPersonSpell, "Bandida")
}

// Harm from the target's own side or from nobody leaves the charm; an ally's hit then ends it.
func TestHarmThatIsNotFromTheCastersSideLeavesTheCharm(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		harm func(*testing.T, *armed, *playv1.Encounter)
	}{
		{"a creature of the target's own side", func(t *testing.T, a *armed, e *playv1.Encounter) {
			a.passTo(t, e, "Goblin")
			a.charmStrike(t, e, a.master, "Goblin", sword, "Bandido", 1)
		}},
		{"nobody: the master's correction", func(t *testing.T, a *armed, e *playv1.Encounter) {
			if _, err := a.adjustHP(t, e, "Bandido", damageHP(2)); err != nil {
				t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := charmTable(t, banditA, banditB)
			a.charmBoth(t, e)
			tc.harm(t, a, e)
			a.wantCharmed(t, e, "after "+tc.name, charmPersonSpell, "Bandido", "Bandida")
			a.allyHits(t, e, "Bandido")
			a.wantNotCharmed(t, e, "then an ally's hit", charmPersonSpell, "Bandido")
		})
	}
}

// trapHurts plants a trap's damage for the character, as the master applies it.
func (a *armed) trapHurts(t *testing.T, e *playv1.Encounter, amount int32) {
	t.Helper()
	d, err := playdb.New(a.h.pool).InsertTrapDamage(t.Context(), playdb.InsertTrapDamageParams{
		GameSessionID: a.master.liveSession(t, a.campaignID).GetGameSession().GetId(), TrapPointID: newKey(), FireID: newKey(),
		CharacterID: a.bri.GetId(), DiceCount: 1, DiceSides: 6, DamageType: "damage-type:piercing", Faces: []int32{amount},
		RollTotal: amount, Amount: amount, CreatedAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("InsertTrapDamage() error = %v", err)
	}
	if _, err := a.master.play.ApplyTrapDamage(t.Context(), connect.NewRequest(&playv1.ApplyTrapDamageRequest{
		CampaignId: a.campaignID, TrapDamageId: d.ID, IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ApplyTrapDamage() error = %v", err)
	}
}

func TestATrapsDamageLeavesTheCharm(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA)
	a.castCharm(t, a.ana, e, charmPersonSpell, 1, []int{1}, "Brisa")
	a.wantCharmed(t, e, "after the cast", charmPersonSpell, "Brisa")
	if t.Failed() {
		t.FailNow()
	}
	a.trapHurts(t, e, 3)
	a.wantCharmed(t, e, "after the trap", charmPersonSpell, "Brisa")
	a.allyHits(t, e, "Brisa")
	a.wantNotCharmed(t, e, "then an ally's hit", charmPersonSpell, "Brisa")
}

// A werewolf in human form takes nothing from a mundane axe, so the charm stays; a spell's damage, whose dealer is its caster,
// ends it.
func TestDamageReducedToNothingLeavesTheCharmAndASpellsDamageEndsIt(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, werewolf)
	a.castCharm(t, a.ana, e, charmPersonSpell, 1, []int{1, 1}, "Lobisomem")
	a.wantCharmed(t, e, "after the cast", charmPersonSpell, "Lobisomem")
	if t.Failed() {
		t.FailNow()
	}
	hp, _, _ := a.hp(t, "Lobisomem")
	a.allyHits(t, e, "Lobisomem")
	if after, _, _ := a.hp(t, "Lobisomem"); after != hp {
		t.Fatalf("the werewolf has %d hit points after the axe, want %d", after, hp)
	}
	a.wantCharmed(t, e, "after damage of 0", charmPersonSpell, "Lobisomem")

	a.passTo(t, e, "Brisa")
	a.h.roller.queue(1) // the werewolf fails the Sacred Flame's Dexterity save
	cast := a.mustCast(t, a.bia, e, "Brisa", sacredFlame, nil, a.at(t, "Lobisomem"), noCastRoll)
	a.mustDamage(t, a.bia, e, cast.GetCast().GetTargets()[0].GetPendingDamageId(), typedDamage(3))
	a.wantNotCharmed(t, e, "after an ally's spell", charmPersonSpell, "Lobisomem")
}

// The dealer of a zone's damage is who cast the zone.
func TestAnAllysZoneDamageEndsTheCharm(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, banditB)
	a.charmBoth(t, e)
	a.stand(t, squares{"Brisa": {8, 3}, "Bandido": {6, 3}, "Goblin": {14, 6}, "Bandida": {2, 7}, "Toren": {2, 5}})
	a.passTo(t, e, "Brisa")
	a.mustCast(t, a.bia, e, "Brisa", spiritGuardiansKey, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(8, 3)}
	})
	hp, _, _ := a.hp(t, "Bandido")
	a.h.roller.queue(1, 1, 1, 1) // the bandit fails the Wisdom save as its turn starts, then 3d8
	a.passTo(t, e, "Bandido")
	if after, _, _ := a.hp(t, "Bandido"); after >= hp {
		t.Fatalf("the bandit has %d hit points, want the aura's damage from %d", after, hp)
	}
	a.wantNotCharmed(t, e, "after the aura", charmPersonSpell, "Bandido")
	a.wantCharmed(t, e, "outside the aura", charmPersonSpell, "Bandida")
}

func TestTheUndoOfTheDamagePutsTheCharmBack(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, banditB)
	a.charmBoth(t, e)
	a.allyHits(t, e, "Bandido")
	a.wantNotCharmed(t, e, "after an ally's hit", charmPersonSpell, "Bandido")
	a.mustUndo(t, e)
	a.wantCharmed(t, e, "after the undo of the damage", charmPersonSpell, "Bandido", "Bandida")
}

// The master ends one creature's charm with the call that takes a target off an effect.
func TestTheMasterEndsOneCharmByHand(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, banditB)
	a.charmBoth(t, e)
	held := a.effectsOf(t, e, "Bandido", charmPersonSpell)
	if _, err := a.master.lasting.RemoveEffectTarget(t.Context(), connect.NewRequest(&playv1.RemoveEffectTargetRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), EffectId: held[0].GetId(), CombatantId: a.id(t, "Bandido"),
	})); err != nil {
		t.Fatalf("RemoveEffectTarget() error = %v", err)
	}
	a.wantNotCharmed(t, e, "after the master ends it", charmPersonSpell, "Bandido")
	a.wantCharmed(t, e, "the other target of the cast", charmPersonSpell, "Bandida")
}

// charmRead is what u reads of the combatant's charm: the conditions and the effects.
func (a *armed) charmRead(t *testing.T, u *user, label string) (conditions []string, effects int) {
	t.Helper()
	c := byLabel(t, a.get(t, u), label)
	return c.GetConditions(), len(c.GetEffects())
}

// Charmed shows nothing outside: the master and the charmed character's player read it, another player reads the same as before.
func TestOnlyTheMasterAndTheCharmedPlayerReadACharm(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA)
	a.castCharm(t, a.ana, e, charmPersonSpell, 1, []int{1}, "Toren")
	for name, u := range map[string]*user{"the master": a.master, "Toren's player": a.caio} {
		if conditions, effects := a.charmRead(t, u, "Toren"); !slices.Contains(conditions, charmedC) || effects != 1 {
			t.Errorf("%s reads %v and %d effects, want Charmed and its effect", name, conditions, effects)
		}
	}
	for name, u := range map[string]*user{"the caster's player": a.ana, "another player": a.bia} {
		if conditions, effects := a.charmRead(t, u, "Toren"); len(conditions) != 0 || effects != 0 {
			t.Errorf("%s reads %v and %d effects, want nothing", name, conditions, effects)
		}
	}
}

// A player reads a charmed monster as they read one that passed its save.
func TestAPlayerReadsACharmedMonsterAsOneThatPassedItsSave(t *testing.T) {
	t.Parallel()
	a, e := charmTable(t, banditA, banditB)
	a.castCharm(t, a.ana, e, charmPersonSpell, 2, []int{1, 1, 20, 20}, "Bandido", "Bandida")
	a.wantCharmed(t, e, "after the cast", charmPersonSpell, "Bandido")
	for _, u := range []*user{a.ana, a.bia} {
		held, heldEffects := a.charmRead(t, u, "Bandido")
		passed, passedEffects := a.charmRead(t, u, "Bandida")
		if !slices.Equal(held, passed) || heldEffects != passedEffects {
			t.Errorf("a player reads %v (%d) and %v (%d), want the same", held, heldEffects, passed, passedEffects)
		}
	}
}
