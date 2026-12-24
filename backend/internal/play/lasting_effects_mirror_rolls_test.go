package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The duplicates' d20: rolled in the app before the attack's, or typed; and which spells ask for it.

func TestTheAppRollsTheDuplicatesD20BeforeTheAttacks(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.mirrorFight(t)
	a.h.roller.queue(14, 10)
	res := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", inAppRoll)
	got := res.GetRoll().GetDuplicateRoll()
	wantFace(t, "the app's roll", got, 14, 6, false)
	wantStruck(t, "the app's roll", got, true, true, 2)
	if total := res.GetRoll().GetD20().GetTotal(); total != 16 {
		t.Errorf("the attack's total = %d, want 16: the second die is the attack's", total)
	}

	e = a.passTo(t, e, "Brisa")
	a.h.roller.queue(14, 15)
	bolt := a.mustCast(t, a.bia, e, "Brisa", acidArrow, slotOfLevel(2), a.at(t, "Pensantus"), spellRollInApp).GetCast().GetTargets()[0]
	wantFace(t, "the spell's roll", bolt.GetDuplicateRoll(), 14, 8, false)
	wantStruck(t, "the spell's roll", bolt.GetDuplicateRoll(), true, true, 1)
}

// wantNothingSpent runs a call that must be refused and leave the combat, the log and the rows as
// they were.
func (w *undoWatch) wantNothingSpent(t *testing.T, what string, call func() error, check func(err error)) {
	t.Helper()
	before := w.picture(t)
	check(call())
	if d := difference(before, w.picture(t)); len(d) != 0 {
		t.Errorf("%s changed the combat:\n%v", what, d)
	}
}

func needsFace(t *testing.T) func(err error) {
	t.Helper()
	return func(err error) {
		if err == nil {
			t.Error("the call without the duplicates' face succeeded")
			return
		}
		wantEncounterBlocked(t, err, reasonNoFace)
	}
}

func TestATypedAttackWithoutTheDuplicatesFaceSpendsNothing(t *testing.T) {
	t.Parallel()
	for _, key := range []string{battleaxe, shortbowKey} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			a := newMirrorers(t)
			a.stockArrows(t, a.toren)
			e := a.mirrorFight(t)
			a.put(t, "Goblin", 9, 5) // nobody hostile beside the archer
			newUndoWatch(t, a).wantNothingSpent(t, "the refused attack", func() error {
				_, err := a.attack(t, a.caio, e, "Toren", key, "Pensantus", d20(15))
				return err
			}, needsFace(t))
		})
	}
}

// Every attack roll of a cast needs its face: a single ray without one refuses the whole cast.
func TestATypedSpellAttackWithoutTheDuplicatesFaceSpendsNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, spell string
		targets     func(t *testing.T, a *armed) []*playv1.SpellTarget
		roll        func(*playv1.CastSpellRequest)
	}{
		{"one attack", acidArrow, func(t *testing.T, a *armed) []*playv1.SpellTarget { t.Helper(); return a.at(t, "Pensantus") }, d20Face(15)},
		{"the third ray", scorchingRay, pensantusRays, withRays(mirrorRays(6, 6, 0)...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newMirrorers(t)
			e := a.passTo(t, a.mirrorFight(t), "Brisa")
			newUndoWatch(t, a).wantNothingSpent(t, "the refused cast", func() error {
				_, err := a.cast(t, a.bia, e, "Brisa", tc.spell, slotOfLevel(2), tc.targets(t, a), tc.roll)
				return err
			}, needsFace(t))
		})
	}
}

// A face out of 1 to 20 is invalid, and so is a typed face with the app's roll (as ray_rolls is).
func TestABadDuplicatesFaceIsInvalid(t *testing.T) {
	t.Parallel()
	for name, roll := range map[string]func(*playv1.RollAttackRequest){
		"21":               typedBoth(21, 15),
		"minus one":        typedBoth(-1, 15),
		"with roll in app": func(r *playv1.RollAttackRequest) { inAppRoll(r); r.DuplicateD20Face = 12 },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newMirrorers(t)
			e := a.mirrorFight(t)
			newUndoWatch(t, a).wantNothingSpent(t, "the refused attack", func() error {
				_, err := a.attack(t, a.caio, e, "Toren", battleaxe, "Pensantus", roll)
				return err
			}, func(err error) { wantCode(t, name, err, connect.CodeInvalidArgument) })
		})
	}
}

// pensantusRays is the three rays of Scorching Ray, all on Pensantus.
func pensantusRays(t *testing.T, a *armed) []*playv1.SpellTarget {
	t.Helper()
	return rayTargets(t, a, map[string]int32{"Pensantus": 3}, "Pensantus")
}

// mirrorRays is three typed rays of a d20 of 15 (a total of 20), each with its duplicates' face.
func mirrorRays(faces ...int32) []*playv1.RayRoll {
	out := rays([]int32{15}, []int32{15}, []int32{15})
	for i, f := range faces {
		out[i].DuplicateD20Face = f
	}
	return out
}

// Each ray is an attack roll of its own, and the number needed follows the duplicates left.
func TestEachRayMeetsTheDuplicatesOnItsOwn(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.passTo(t, a.mirrorFight(t), "Brisa")
	res := a.mustCast(t, a.bia, e, "Brisa", scorchingRay, slotOfLevel(2), pensantusRays(t, a), withRays(mirrorRays(6, 6, 8)...))
	targets := res.GetCast().GetTargets()
	if len(targets) != 3 {
		t.Fatalf("the cast has %d results, want one for each ray", len(targets))
	}
	for i, want := range []struct {
		face, needed, left int32
		struck             bool
	}{{6, 6, 2, true}, {6, 8, 2, false}, {8, 8, 1, true}} {
		got := targets[i].GetDuplicateRoll()
		wantStruck(t, "a ray", got, want.struck, want.struck, want.left)
		wantFace(t, "a ray", got, want.face, want.needed, true)
	}
	if d := res.GetCast().GetPendingDamages(); len(d) != 1 {
		t.Errorf("pending damages = %d, want 1: the one ray that reached Pensantus", len(d))
	}
	a.wantDuplicates(t, "after the rays", 1)
}

// Magic Missile has no attack roll, and Hold Person and Burning Hands ask saving throws.
func TestSpellsWithNoAttackRollDoNotMeetTheDuplicates(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		spell string
		level int32
		darts int32
	}{{magicMissileSpell, 1, 3}, {holdPerson, 2, 0}, {burningHands, 1, 0}} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()
			a := newMirrorers(t)
			e := a.passTo(t, a.mirrorFight(t), "Brisa")
			a.stand(t, map[string][2]int32{"Toren": {10, 3}, "Capitão Goblin": {10, 5}, "Goblin": {10, 7}}) // only Pensantus in the cone
			target := darts(a, t, "Pensantus", tc.darts)
			res := a.mustCast(t, a.bia, e, "Brisa", tc.spell, slotOfLevel(tc.level), []*playv1.SpellTarget{target}, noCastRoll)
			for _, got := range res.GetCast().GetTargets() {
				if got.GetDuplicateRoll() != nil {
					t.Errorf("duplicate_roll = %v, want none", got.GetDuplicateRoll())
				}
			}
			a.wantDuplicates(t, "after it", 3)
		})
	}
}
