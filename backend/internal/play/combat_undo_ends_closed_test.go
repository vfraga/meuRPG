package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// When an end is no step of its own, and when the step of an end is no longer offered (#2139).

// wantStepOffered requires that "Desfazer" offers a step of the kind.
func (a *armed) wantStepOffered(t *testing.T, e *playv1.Encounter, kind string) {
	t.Helper()
	id := a.log(t, a.master, e).GetUndoableEventId()
	var got string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT kind FROM session_events WHERE id = $1`, id).Scan(&got); err != nil {
		t.Fatalf("read the offered step %q: %v", id, err)
	}
	if got != kind {
		t.Errorf("the master is offered a step of the kind %q, want %q", got, kind)
	}
}

// The line of an end that came with another action is never a step: the step offered is that action.
func TestUndoEnds_TheLineOfAnEndThatCameWithAnActionIsNoStep(t *testing.T) {
	t.Parallel()
	for name, run := range map[string]func(t *testing.T) (*armed, *playv1.Encounter, string){
		"a clock that runs out at a turn's end": func(t *testing.T) (*armed, *playv1.Encounter, string) {
			t.Helper()
			a := newBlessParty(t)
			e := a.closeFight(t)
			a.mustAddEffect(t, e, "spell:longstrider", []string{"Toren"}, a.rounds(t, 1, "Toren"))
			for range 8 {
				if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), "spell:longstrider") != nil {
					a.mustEndTurn(t, a.master, e)
				}
			}
			return a, e, eventTurnEnded
		},
		"a move out of an area": func(t *testing.T) (*armed, *playv1.Encounter, string) {
			t.Helper()
			c, e, _ := webOverTheGoblin(t)
			c.mustMove(t, c.master, "Goblin", 15, 7)
			return c.armed, e, eventCombatantMoved
		},
		"a concentration that the caster stops": func(t *testing.T) (*armed, *playv1.Encounter, string) {
			t.Helper()
			a, e := blessOn(t, "Toren")
			a.endConcentration(t, e, "Brisa")
			return a, e, eventConditionsSet
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, kind := run(t)
			a.wantWritten(t, `SELECT count(*) FROM session_events WHERE kind = 'lasting_effect_ended'`)
			a.wantStepOffered(t, e, kind)
		})
	}
}

// wantNoEndMarked requires that no end of the session's events carries the mark of a step.
func (a *armed) wantNoEndMarked(t *testing.T) {
	t.Helper()
	a.wantWritten(t, `SELECT count(*) FROM session_events WHERE kind = 'lasting_effect_ended'`)
	if n := a.countOf(t, `SELECT count(*) FROM session_events WHERE kind = 'lasting_effect_ended' AND payload ? 'turn'`); n != 0 {
		t.Errorf("%d ends are marked as a step, want none", n)
	}
}

func TestUndoEnds_AFightInSetupHasNoStep(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.monsterSetup(t, true)
	a.mustAddEffect(t, e, "spell:longstrider", []string{"Toren"}, nil)
	a.pressEnd(e, "spell:longstrider", "Toren", oneOnly)(t)
	a.wantEffects(t, e, "after the end", "Toren", "spell:longstrider", 0)
	a.wantNoEndMarked(t)
	if got := a.log(t, a.master, e).GetUndoableEventId(); got != "" {
		t.Errorf("the log offers the undo of %q, want none", got)
	}
	if err := a.undo(t, a.master, e, a.lastEvent(t)); err == nil {
		t.Error("UndoLastAction() took back an end of a fight in setup")
	}
}

func TestUndoEnds_AnEffectEndedOutsideAFightIsNoStep(t *testing.T) {
	t.Parallel()
	a := blessedAndOut(t)
	res, err := a.master.lasting.ListCharacterEffects(t.Context(), connect.NewRequest(&playv1.ListCharacterEffectsRequest{CampaignId: a.campaignID}))
	if err != nil {
		t.Fatalf("ListCharacterEffects() error = %v", err)
	}
	i := slices.IndexFunc(res.Msg.GetEffects(), func(f *playv1.CharacterEffect) bool { return f.GetSourceKey() == blessKey })
	if i < 0 {
		t.Fatalf("effects after the fight = %v, want the Bless", res.Msg.GetEffects())
	}
	if _, err := a.master.lasting.EndLastingEffect(t.Context(), connect.NewRequest(&playv1.EndLastingEffectRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), EffectId: res.Msg.GetEffects()[i].GetId(), Scope: oneOnly,
	})); err != nil {
		t.Fatalf("EndLastingEffect() error = %v", err)
	}
	a.wantNoEndMarked(t)
}

// An end written by an older release carries no mark: it closes the way, and nothing is written.
func TestUndoEnds_AnEndWithNoMarkClosesTheWay(t *testing.T) {
	t.Parallel()
	for name, setup := range map[string]func(t *testing.T) endCase{
		"an effect ended": holdOnTwoEnds,
		"a target taken off": func(t *testing.T) endCase {
			t.Helper()
			k := holdOnTwoEnds(t)
			k.press = k.a.pressRemove(k.e, holdPerson, "Goblin")
			return k
		},
		"an area ended": func(t *testing.T) endCase {
			t.Helper()
			c, e, _ := webOverTheGoblin(t)
			return endCase{a: c.armed, e: e, act: c.poisons(e, "Brisa"), press: c.endArea(webSpell)}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := setup(t)
			k.act(t)
			k.press(t)
			k.a.execSQL(t, `UPDATE session_events SET payload = payload - 'turn' WHERE kind = 'lasting_effect_ended'`) // as older releases wrote it
			events := k.a.countOf(t, `SELECT count(*) FROM session_events`)
			wantEndNotOffered(t, k.a, k.e)
			if n := k.a.countOf(t, `SELECT count(*) FROM session_events`); n != events {
				t.Errorf("session events = %d, want %d: the refusal wrote", n, events)
			}
		})
	}
}

// A later correction of the target's hit points in the fight is a newer step: it goes back first, and then the end.
func TestUndoEnds_ALaterCorrectionInTheFightGoesBackFirst(t *testing.T) {
	t.Parallel()
	k := holdOnTwoEnds(t)
	w := newUndoWatch(t, k.a)
	before := w.picture(t)
	k.press(t)
	press := lastUndoable(t, k.a)
	k.a.hurts(k.e, "Goblin")(t)
	if got := lastUndoable(t, k.a); got == press {
		t.Fatal("the correction is not offered first")
	}
	k.a.undoLast(t, k.e)
	if got := lastUndoable(t, k.a); got != press {
		t.Fatalf("offered %q after the correction went back, want the end %q", got, press)
	}
	k.a.undoLast(t, k.e)
	if d := difference(before, w.picture(t)); len(d) != 0 {
		t.Errorf("after both undos the combat differs:\n%v", d)
	}
}

// A correction of a character's vitals ("Ajustar") does not close the way: the end is still offered, and its undo is refused
// when it names the character, as for any action, with nothing written (RN-02).
func TestUndoEnds_ALaterCorrectionOfACharacterRefusesTheUndo(t *testing.T) {
	t.Parallel()
	k := holdOnTwoEnds(t)
	w := newUndoWatch(t, k.a)
	k.press(t)
	k.a.correct(t, k.a.toren, k.a.lower(t, k.a.toren))
	press := lastUndoable(t, k.a)
	events, before := k.a.countOf(t, `SELECT count(*) FROM session_events`), w.picture(t)
	wantEncounterBlocked(t, k.a.undo(t, k.a.master, k.e, press), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_UNDO_TARGET_CHANGED)
	if n := k.a.countOf(t, `SELECT count(*) FROM session_events`); n != events {
		t.Errorf("session events = %d, want %d: the refusal wrote", n, events)
	}
	if d := difference(before, w.picture(t)); len(d) != 0 {
		t.Errorf("the refusal changed the combat:\n%v", d)
	}
}

// An area of a spell the catalog no longer knows ends as it always did, and its end closes the way: nothing could be
// given back of it.
func TestUndoEnds_AnAreaOfAForgottenSpellClosesTheWay(t *testing.T) {
	t.Parallel()
	c, e, _ := webOverTheGoblin(t)
	c.poisons(e, "Brisa")(t)
	zone := c.oneZone(t, c.master, webSpell).GetId()
	c.execSQL(t, `UPDATE spell_zones SET spell_key = 'spell:forgotten', def = NULL`)
	c.endZone(t, zone)
	c.wantWritten(t, `SELECT count(*) FROM session_events WHERE kind = 'lasting_effect_ended'`)
	wantEndNotOffered(t, c.armed, e)
}

// An end whose event is too large to keep what it ended is no step.
func TestUndoEnds_AnEndOverTheSizeBudgetIsNoStep(t *testing.T) {
	t.Parallel()
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, "spell:longstrider", []string{"Toren"}, nil)
	a.execSQL(t, `INSERT INTO combatant_states SELECT (jsonb_populate_record(s, jsonb_build_object('id', gen_random_uuid()))).*
		FROM combatant_states s, generate_series(1, 40) WHERE s.kind = 'effect'`) // forty rows of it make the event too large
	a.pressEnd(e, "spell:longstrider", "Toren", oneOnly)(t)
	a.wantNoEndMarked(t)
	wantEndNotOffered(t, a, e)
}
