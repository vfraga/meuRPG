package play

import (
	"encoding/json"
	"fmt"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/undotest"
)

// The master's three ends in a running fight ("Encerrar" on an effect, "Tirar de um alvo", "Encerrar zona") are steps
// of "Desfazer": one press is one step, whole, and the action before it can then be taken back too (#2139).

// endCase is a fight ready for one press of the master that ends something.
type endCase struct {
	a     *armed
	e     *playv1.Encounter
	act   func(t *testing.T) // the step made right before the press; nil when the setup leaves a question that waits
	press func(t *testing.T)
	// took checks that the press did what the case is about.
	took func(t *testing.T)
	// passes says the press passes the turn, which waited for the question it closed.
	passes bool
}

// goesBack makes the step, presses, takes the press back with no difference and no line left, and then takes back the
// step before, with the picture from before it.
func (k endCase) goesBack(t *testing.T) {
	t.Helper()
	w := &undoWatch{a: k.a, names: undotest.NewNames()}
	var first []string
	if k.act != nil {
		w = newUndoWatch(t, k.a) // before the step: the vitals it corrects would close the chain
		first = w.picture(t)
		k.act(t)
	}
	before := w.picture(t)
	prior := k.a.log(t, k.a.master, k.e).GetUndoableEventId()
	if k.act != nil && prior == "" {
		t.Fatal("the step before the press is not offered: the case proves nothing")
	}
	stood := k.a.turnStand(t, k.e)
	k.press(t)
	if k.took != nil {
		k.took(t)
	}
	if moved := k.a.turnStand(t, k.e) != stood; moved != k.passes {
		t.Errorf("the press moved the turn, the round or the economy: %v, want %v", moved, k.passes)
	}
	k.a.takeBackPress(t, k.e, prior)
	if d := difference(before, w.picture(t)); len(d) != 0 {
		t.Errorf("after the undo of the press the combat differs:\n%v", d)
	}
	if got := k.a.log(t, k.a.master, k.e).GetUndoableEventId(); got != prior {
		t.Fatalf("after the undo the master is offered %q, want the step before, %q", got, prior)
	}
	if k.act == nil {
		return
	}
	k.a.undoLast(t, k.e)
	if d := difference(first, w.picture(t)); len(d) != 0 {
		t.Errorf("after the undo of the step before the press the combat differs:\n%v", d)
	}
}

// takeBackPress requires that a press made after prior is offered by "Desfazer" and takes it back.
func (a *armed) takeBackPress(t *testing.T, e *playv1.Encounter, prior string) {
	t.Helper()
	id := a.log(t, a.master, e).GetUndoableEventId()
	if id == "" || id == prior {
		t.Fatalf("after the press the master is offered %q (before it, %q), want the press", id, prior)
	}
	if err := a.undo(t, a.master, e, id); err != nil {
		t.Fatalf("UndoLastAction(the press) error = %v", err)
	}
}

// turnStand is the round, who is on turn and what each combatant spent of its turn.
func (a *armed) turnStand(t *testing.T, e *playv1.Encounter) string {
	t.Helper()
	now := a.get(t, a.master)
	out := fmt.Sprintf("round %d, on turn %s", now.GetRound(), now.GetCurrentCombatantId())
	cs, err := a.h.svc.queries.ListCombatants(t.Context(), e.GetId())
	if err != nil {
		t.Fatalf("ListCombatants() error = %v", err)
	}
	for _, c := range cs {
		raw, err := json.Marshal(turnSnapOf(c))
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		out += "; " + c.ID + " " + string(raw)
	}
	return out
}

func allEndsGoBack(t *testing.T, cases map[string]func(t *testing.T) endCase) {
	t.Helper()
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			setup(t).goesBack(t)
		})
	}
}

// pressEnd is "Encerrar" on the effect of the key that the label is under.
func (a *armed) pressEnd(e *playv1.Encounter, key, label string, scope playv1.EffectEndScope) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		if _, err := a.rpcEnd(t, a.master, e, a.rpcEffectID(t, key, label), scope); err != nil {
			t.Fatalf("EndLastingEffect(%s on %s) error = %v", key, label, err)
		}
	}
}

// pressRemove is "Tirar de um alvo" of the effect of the key, on the label.
func (a *armed) pressRemove(e *playv1.Encounter, key, label string) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		if _, err := a.rpcRemove(t, a.master, e, a.rpcEffectID(t, key, label), a.id(t, label)); err != nil {
			t.Fatalf("RemoveEffectTarget(%s from %s) error = %v", key, label, err)
		}
	}
}

// wantOnNone requires that none of the labels is under the key.
func (a *armed) wantOnNone(e *playv1.Encounter, key string, labels ...string) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		for _, l := range labels {
			a.wantEffects(t, e, "after the press", l, key, 0)
		}
	}
}

const (
	oneOnly = playv1.EffectEndScope_EFFECT_END_SCOPE_THIS
	allHeld = playv1.EffectEndScope_EFFECT_END_SCOPE_CONCENTRATION_GROUP
)

func TestUndoEnds_EndingAnEffectGoesBack(t *testing.T) {
	t.Parallel()
	allEndsGoBack(t, map[string]func(t *testing.T) endCase{
		"Hold Person by hand on two creatures, with a clock": holdOnTwoEnds,
		"Heroism, with the temporary hit points it gave":     heroismEnds,
		"Haste, and the lethargy it leaves goes":             hasteEnds,
		"a condition marked by hand":                         looseConditionEnds,
		"a druid's beast form":                               beastFormEnds,
		"a hold that asks the save the turn waits for":       waitingSaveEnds,
	})
}

func holdOnTwoEnds(t *testing.T) endCase {
	t.Helper()
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, holdPerson, []string{"Goblin", "Toren"}, a.rounds(t, 10, "Goblin"))
	return endCase{
		a: a, e: e, act: a.poisons(e, "Brisa"), press: a.pressEnd(e, holdPerson, "Goblin", oneOnly),
		took: a.wantOnNone(e, holdPerson, "Goblin", "Toren"),
	}
}

func heroismEnds(t *testing.T) endCase {
	t.Helper()
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, heroismSpell, []string{"Toren"}, withCaster(t, a, "Pensantus"))
	a.passTo(t, e, "Pensantus")
	e = a.turnOf(t, "Toren")
	if a.vitals(t, a.toren).GetHitPointsTemporary() == 0 {
		t.Fatal("Heroism gave Toren no temporary hit points")
	}
	return endCase{
		a: a, e: e, act: a.hurts(e, "Goblin"), press: a.pressEnd(e, heroismSpell, "Toren", oneOnly),
		took: a.wantOnNone(e, heroismSpell, "Toren"),
	}
}

func hasteEnds(t *testing.T) endCase {
	t.Helper()
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, hasteKey, []string{"Toren"}, a.rounds(t, 3, "Toren"))
	return endCase{
		a: a, e: e, act: a.hurts(e, "Goblin"), press: a.pressEnd(e, hasteKey, "Toren", oneOnly),
		took: func(t *testing.T) {
			t.Helper()
			if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), lethargyKey) == nil {
				t.Fatal("the end of Haste left Toren no lethargy")
			}
		},
	}
}

// The condition was marked before the step that the undo of the press leaves offered.
func looseConditionEnds(t *testing.T) endCase {
	t.Helper()
	const frightened = "condition:frightened"
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.setConditions(t, e, "Goblin", frightened)
	return endCase{a: a, e: e, act: a.hurts(e, "Goblin"), press: func(t *testing.T) {
		t.Helper()
		id := looseConditionPrefix + a.id(t, "Goblin") + ":" + frightened
		if _, err := a.rpcEnd(t, a.master, e, id, oneOnly); err != nil {
			t.Fatalf("EndLastingEffect(the condition) error = %v", err)
		}
	}, took: func(t *testing.T) {
		t.Helper()
		if hasCondition(a.get(t, a.master), t, "Goblin", frightened) {
			t.Fatal("the goblin is still frightened after the press")
		}
	}}
}

// The form, the beast's hit points and the form's clock come back.
func beastFormEnds(t *testing.T) endCase {
	t.Helper()
	s, e := formWolfFight(t, 0)
	return endCase{a: s.armed, e: e, act: s.hurts(e, "Goblin"), press: func(t *testing.T) {
		t.Helper()
		if err := s.coreEndEffect(t, e, "Sálvia", wildShapeEffect, oneOnly); err != nil {
			t.Fatalf("EndLastingEffect(the form) error = %v", err)
		}
	}, took: func(t *testing.T) {
		t.Helper()
		if ends, left := s.formClocks(t); ends != -1 || left != -1 || s.vitals(t, s.bri).GetWildShape() != nil {
			t.Fatalf("after the press the form is still there (clock %d/%d)", ends, left)
		}
	}}
}

// The end of the goblin's turn asks the save of Hold Person and the turn waits for it: ending the effect closes the
// question and passes the turn, and the undo gives the turn and the question back.
func waitingSaveEnds(t *testing.T) endCase {
	t.Helper()
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, holdPerson, []string{"Goblin"}, a.rounds(t, 10, "Goblin"))
	a.passTo(t, e, "Goblin")
	return endCase{a: a, e: e, passes: true, act: func(t *testing.T) {
		t.Helper()
		a.mustEndTurnRaw(t, e)
		a.wantWritten(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open' AND kind = 'effect_save'`)
	}, press: a.pressEnd(e, holdPerson, "Goblin", oneOnly), took: a.wantOnNone(e, holdPerson, "Goblin")}
}

// A concentration that a player cast, ended whole: the caster concentrates again, with its areas and effects.
func TestUndoEnds_EndingAWholeConcentrationGoesBack(t *testing.T) {
	t.Parallel()
	allEndsGoBack(t, map[string]func(t *testing.T) endCase{
		"a Web, its area and who it holds": func(t *testing.T) endCase {
			t.Helper()
			c, e, _ := webOverTheGoblin(t)
			return endCase{
				a: c.armed, e: e, act: c.poisons(e, "Brisa"), press: c.pressEnd(e, webSpell, "Goblin", allHeld),
				took: func(t *testing.T) {
					t.Helper()
					c.wantNoWeb(t)
					if got := c.concentrationAs(t, c.master, "Pensantus"); got != "" {
						t.Fatalf("Pensantus concentrates on %q after the press, want none", got)
					}
				},
			}
		},
		"a Bless on two heroes": func(t *testing.T) endCase {
			t.Helper()
			a, e := blessOn(t, "Toren", "Pensantus")
			return endCase{
				a: a, e: e, act: a.poisons(e, "Goblin"), press: a.pressEnd(e, blessKey, "Toren", allHeld),
				took: a.wantOnNone(e, blessKey, "Toren", "Pensantus"),
			}
		},
	})
}

// blessOn is a fight on Brisa's turn in which she cast Bless on the labels.
func blessOn(t *testing.T, labels ...string) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newBlessParty(t)
	e := a.passTo(t, a.closeFight(t), "Brisa")
	a.mustCast(t, a.bia, e, "Brisa", blessKey, slotOfLevel(1), a.at(t, labels...), noCastRoll)
	return a, e
}

func TestUndoEnds_TakingATargetOffGoesBack(t *testing.T) {
	t.Parallel()
	allEndsGoBack(t, map[string]func(t *testing.T) endCase{
		"one of the three of a Bless": func(t *testing.T) endCase {
			t.Helper()
			a, e := blessOn(t, "Toren", "Pensantus", "Brisa")
			return endCase{
				a: a, e: e, act: a.poisons(e, "Goblin"), press: a.pressRemove(e, blessKey, "Toren"),
				took: func(t *testing.T) {
					t.Helper()
					a.wantEffects(t, e, "after the press", "Toren", blessKey, 0)
					a.wantEffects(t, e, "after the press", "Pensantus", blessKey, 1)
					a.wantEffects(t, e, "after the press", "Brisa", blessKey, 1)
				},
			}
		},
		"the last target of a Bless": func(t *testing.T) endCase {
			t.Helper()
			a, e := blessOn(t, "Toren")
			return endCase{
				a: a, e: e, act: a.poisons(e, "Goblin"), press: a.pressRemove(e, blessKey, "Toren"),
				took: a.wantOnNone(e, blessKey, "Toren"),
			}
		},
		"the target of a Haste": func(t *testing.T) endCase {
			t.Helper()
			k := hasteEnds(t)
			k.press = k.a.pressRemove(k.e, hasteKey, "Toren")
			return k
		},
		"the held creature whose save the turn waits for": func(t *testing.T) endCase {
			t.Helper()
			k := waitingSaveEnds(t)
			k.press = k.a.pressRemove(k.e, holdPerson, "Goblin")
			return k
		},
	})
}

// The end passes the turn that waited for a save, and the next creature starts its own under a fire that drops it (an NPC
// takes the damage at once, a character's waits for the master).
func TestUndoEnds_AFallAtTheTurnAnEndPassedGoesBack(t *testing.T) {
	t.Parallel()
	allEndsGoBack(t, map[string]func(t *testing.T) endCase{
		"the damage applied":       func(t *testing.T) endCase { t.Helper(); return fallAfterTheEnd(t, "Brisa", "Goblin") },
		"the damage still waiting": func(t *testing.T) endCase { t.Helper(); return fallAfterTheEnd(t, "Goblin", "Toren") },
	})
}

// fallAfterTheEnd has held end its turn held by Hold Person, and next, who has 1 hit point, burn at the start of its own.
func fallAfterTheEnd(t *testing.T, held, next string) endCase {
	t.Helper()
	a := newBlessParty(t)
	e := a.closeFight(t)
	if next == "Toren" {
		a.correct(t, a.toren, hpIs(1))
	} else if _, err := a.adjustHP(t, e, next, damageHP(6)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	a.mustAddEffect(t, e, "effect:web-fire", []string{next}, a.rounds(t, 3, next))
	a.mustAddEffect(t, e, holdPerson, []string{held}, a.rounds(t, 10, held))
	a.passTo(t, e, held)
	return endCase{a: a, e: e, passes: true, act: func(t *testing.T) {
		t.Helper()
		a.mustEndTurnRaw(t, e)
		a.wantWritten(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open' AND kind = 'effect_save'`)
	}, press: func(t *testing.T) {
		t.Helper()
		a.h.roller.queue(4, 4)
		a.pressEnd(e, holdPerson, held, oneOnly)(t)
	}, took: func(t *testing.T) {
		t.Helper()
		if next == "Toren" {
			a.wantWritten(t, `SELECT count(*) FROM pending_damages`)
		} else if hp, _, _ := a.hp(t, next); hp != 0 {
			t.Fatalf("%s has %d hit points after the press, want 0", next, hp)
		}
	}}
}
