package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What ends Invisibility besides a weapon attack, its undo, and the effect outside a combat.
// The fixture is newVeilers (lasting_effects_invisibility_test.go).

// veiledEnder is a thing the bearer does on its turn that ends the invisibility.
type veiledEnder struct {
	name, bearer string
	act          func(t *testing.T, a *armed, e *playv1.Encounter)
}

// veiledTurn casts Invisibility on the bearer on Pensantus's turn and passes to the bearer's.
func (a *armed) veiledTurn(t *testing.T, e *playv1.Encounter, bearer string) *playv1.Encounter {
	t.Helper()
	a.veil(t, e, bearer)
	a.mustVeil(t, bearer, veilKey)
	if bearer == "Pensantus" {
		a.passTo(t, e, "Toren")
	}
	return a.passTo(t, e, bearer)
}

func spellRollInApp(r *playv1.CastSpellRequest) {
	r.Roll = &playv1.CastSpellRequest_RollInApp{RollInApp: true}
}

// contestAct starts Toren's grapple or shove on the goblin.
func contestAct(purpose playv1.ContestPurpose) func(*testing.T, *armed, *playv1.Encounter) {
	return func(t *testing.T, a *armed, e *playv1.Encounter) {
		t.Helper()
		t.Helper()
		c := &cx{armed: a, e: e}
		a.h.roller.queue(10)
		c.mustStart(t, a.caio, func(r *playv1.StartContestRequest) {
			r.InitiatorId, r.TargetId, r.Purpose = a.id(t, "Toren"), a.id(t, "Goblin"), purpose
		})
	}
}

// The cast that gives the invisibility to its own caster does not end it (veiledTurn checks
// it); any other spell of the bearer does, as a grapple and a shove do.
func TestASpellAGrappleOrAShoveEndsInvisibility(t *testing.T) {
	t.Parallel()
	enders := []veiledEnder{
		{"a spell attack cantrip of the caster itself", "Pensantus", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.mustAttack(t, a.ana, e, "Pensantus", fireBolt, "Goblin", inAppRoll)
		}},
		{"a spell attack with a slot", "Brisa", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.mustCast(t, a.bia, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, "Goblin"), spellRollInApp)
		}},
		{"a cantrip with a saving throw", "Brisa", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.mustCast(t, a.bia, e, "Brisa", sacredFlame, nil, a.at(t, "Goblin"), noCastRoll)
		}},
		{"a bonus action spell with no attack", "Brisa", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.mustCast(t, a.bia, e, "Brisa", healingWord, slotOfLevel(1), a.at(t, "Toren"), noCastRoll)
		}},
		{"a grapple", "Toren", contestAct(playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE)},
		{"a shove", "Toren", contestAct(playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE)},
	}
	for _, c := range enders {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a := newVeilers(t)
			e := a.veiledTurn(t, a.castersFight(t, 1), c.bearer)
			c.act(t, a, e)
			a.wantVeil(t, c.bearer, veilKey, false)
			a.wantConcentrating(t, "")
		})
	}
}

// Shield, cast with the reaction, is a spell: it ends the invisibility of its caster.
func TestAReactionSpellEndsInvisibility(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	a.veil(t, e, "Pensantus")
	a.mustVeil(t, "Pensantus", veilKey)
	e = a.passTo(t, e, "Capitão Goblin")
	a.h.roller.queue(19, 19) // disadvantage against a target it cannot see
	hit := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", inAppRoll)
	a.wantVeil(t, "Pensantus", veilKey, true)
	if _, err := a.useReaction(t, a.ana, e, hit.GetPendingDamage().GetId(), slotOfLevel(1)); err != nil {
		t.Fatalf("UseReaction() error = %v", err)
	}
	a.wantVeil(t, "Pensantus", veilKey, false)
	a.wantConcentrating(t, "")
}

// A creature of the master's loses it with its attack too.
func TestAnNPCsAttackEndsInvisibility(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	e = a.veiledTurn(t, e, "Capitão Goblin")
	a.h.roller.queue(3, 3)
	res := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", inAppRoll)
	if res.GetRoll().GetMode() != playv1.RollMode_ROLL_MODE_ADVANTAGE {
		t.Errorf("the invisible Capitão's attack = %v, want advantage", res.GetRoll())
	}
	a.wantVeil(t, "Capitão Goblin", veilKey, false)
	a.wantConcentrating(t, "")
}

// Desfazer of what ended the invisibility gives it back with the same clock and concentration.
func TestUndoKindThingThatEndedInvisibility(t *testing.T) {
	t.Parallel()
	enders := []veiledEnder{
		{"the attack", "Toren", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) { r.D20Faces = []int32{2, 3} })
		}},
		{"the cast", "Brisa", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.mustCast(t, a.bia, e, "Brisa", sacredFlame, nil, a.at(t, "Goblin"), noCastRoll)
		}},
	}
	for _, c := range enders {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a := newVeilers(t)
			e := a.veiledTurn(t, a.castersFight(t, 1), c.bearer)
			w := newUndoWatch(t, a)
			w.run(t, c.name, nil, func() {
				c.act(t, a, e)
				a.wantVeil(t, c.bearer, veilKey, false)
				a.wantConcentrating(t, "")
			})
			a.wantVeil(t, c.bearer, veilKey, true)
			a.wantConcentrating(t, veilKey)
		})
	}
}

// Desfazer of the cast takes the condition and the concentration away.
func TestUndoKindSpellCastInvisibility(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	w := newUndoWatch(t, a)
	w.run(t, "Invisibilidade", nil, func() {
		a.veil(t, e, "Toren")
		a.wantVeil(t, "Toren", veilKey, true)
		a.wantConcentrating(t, veilKey)
	})
	a.wantVeil(t, "Toren", veilKey, false)
	a.wantConcentrating(t, "")
}

// wantCastEnded checks the cast outside a combat ended and nobody concentrates on it.
func (a *armed) wantCastEnded(t *testing.T, id string) {
	t.Helper()
	if got := a.castByID(t, a.master, id); got.GetStatus() != playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_ENDED || got.GetConcentrating() {
		t.Errorf("the emptied cast = %v, want ended with no concentration", got)
	}
}

// Out of a combat the effect is a row of the target, and another cast by the target ends it. The
// cast that gives it to the caster itself does not.
func TestASpellOutsideACombatEndsInvisibility(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ self bool }{"a target that is not the caster": {false}, "the caster itself": {true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newVeilers(t)
			bearer, u := a.bri, a.bia
			if c.self {
				bearer, u = a.pens, a.ana
			}
			veil := a.mustCastOut(t, a.ana, a.pens, veilKey, slotOfLevel(2), false, []*charactersv1.Character{bearer}).GetCast()
			if n := a.effectRows(t, bearer.GetId(), veilKey); n != 1 {
				t.Fatalf("%s has %d rows of the spell, want 1", bearer.GetName(), n)
			}
			if c.self {
				a.mustCastOut(t, u, bearer, mageArmorKey, slotOfLevel(1), false, []*charactersv1.Character{bearer})
			} else {
				a.mustCastOut(t, u, bearer, cureWounds, slotOfLevel(1), false, []*charactersv1.Character{a.toren})
			}
			if n := a.effectRows(t, bearer.GetId(), veilKey); n != 0 {
				t.Errorf("%s has %d rows after casting, want none", bearer.GetName(), n)
			}
			a.wantCastEnded(t, veil.GetId())
		})
	}
}

// The effect cast before a fight enters it with the time it has left (599 rounds after 6 seconds)
// and an attack there still ends it.
func TestInvisibilityCastBeforeTheFightEndsWithAnAttackInIt(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	a.mustCastOut(t, a.ana, a.pens, veilKey, slotOfLevel(2), false, []*charactersv1.Character{a.toren})
	a.advanceGameTime(t, 6)
	e := a.closeFight(t)
	a.mustVeil(t, "Toren", veilKey)
	if got := cardOf(t, byLabel(t, e, "Toren"), veilKey).GetRoundsLeft(); got != 599 {
		t.Errorf("Toren's card has %d rounds left, want 599", got)
	}
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) { r.D20Faces = []int32{2, 3} })
	a.wantVeil(t, "Toren", veilKey, false)
	if n := a.effectRows(t, a.toren.GetId(), veilKey); n != 0 {
		t.Errorf("Toren has %d rows of the spell after the attack, want none", n)
	}
}
