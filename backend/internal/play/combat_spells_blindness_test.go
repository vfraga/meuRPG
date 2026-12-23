package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Blindness/Deafness (SRD 5.1): the caster picks blinded or deafened, one pick for the cast. These tests need the
// database (MEURPG_TEST_DATABASE_URL).

func TestBlindnessNeedsOneOfItsTwoConditionsBeforeAnySlotIsSpent(t *testing.T) {
	t.Parallel()
	for name, pick := range map[string]string{"no pick": "", "another condition": "condition:prone"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := holdTable(t, banditA)
			a.h.roller.queue(1)
			_, err := a.cast(t, a.ana, e, "Pensantus", blindnessSpell, slotOfLevel(2), a.at(t, "Bandido"), pickCondition(t, pick))
			wantCode(t, "CastSpell(Blindness/Deafness)", err, connect.CodeInvalidArgument)
			if used := usedSlots(a.vitals(t, a.pens), 2); used != 0 {
				t.Errorf("slots of level 2 used = %d, want none", used)
			}
		})
	}
}

func TestAConditionPickOnASpellThatAsksNoneIsRefused(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA)
	_, err := a.cast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.at(t, "Bandido"), pickCondition(t, blindedC))
	wantCode(t, "CastSpell(Hold Person) with a pick", err, connect.CodeInvalidArgument)
	if used := usedSlots(a.vitals(t, a.pens), 2); used != 0 {
		t.Errorf("slots of level 2 used = %d, want none", used)
	}
}

func TestBlindnessTakesOneMoreCreatureForEachSlotAboveTheSecond(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA, banditB)
	both := a.at(t, "Bandido", "Bandida")
	if _, err := a.cast(t, a.ana, e, "Pensantus", blindnessSpell, slotOfLevel(2), both, pickCondition(t, blindedC)); err == nil {
		t.Fatal("two targets at slot level 2 were accepted, want a refusal")
	}
	a.castHold(t, a.ana, e, holdCases[0], []int{1, 1}, "Bandido", "Bandida")
	a.wantHeld(t, e, "slot level 3", holdCases[0], "Bandido", "Bandida")
}

// wantReadsCondition wants u to read the picked condition on Toren, and never the other one.
func (a *armed) wantReadsCondition(t *testing.T, who string, u *user, picked, other string) {
	t.Helper()
	got := byLabel(t, a.get(t, u), "Toren").GetConditions()
	if !slices.Contains(got, picked) || slices.Contains(got, other) {
		t.Errorf("the %s reads Toren's conditions %v, want %s and not %s", who, got, picked, other)
	}
}

// Blinded is public; deafened is for its bearer and the master.
func TestTheReadersOfBlindnessReadThePickedConditionAlone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		picked, other string
		everybody     bool
	}{{blindedC, deafenedC, true}, {deafenedC, blindedC, false}} {
		t.Run(tc.picked, func(t *testing.T) {
			t.Parallel()
			a, e := holdTable(t)
			a.h.roller.queue(1)
			a.mustCast(t, a.master, e, "Pensantus", blindnessSpell, slotOfLevel(2), a.at(t, "Toren"), pickCondition(t, tc.picked))
			a.wantReadsCondition(t, "master", a.master, tc.picked, tc.other)
			a.wantReadsCondition(t, "bearer's player", a.caio, tc.picked, tc.other)
			if tc.everybody {
				a.wantReadsCondition(t, "another player", a.bia, tc.picked, tc.other)
			}
		})
	}
}

func TestAReadiedBlindnessKeepsItsPick(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA)
	req := a.readySpell(t, e, "Pensantus", blindnessSpell, 2, "Bandido")
	setConditionKey(t, req, deafenedC)
	a.mustReady(t, a.ana, req)
	a.mustEndTurn(t, a.master, e)
	w := a.mustFire(t, e, "Pensantus")
	a.h.roller.queue(1)
	a.mustAnswer(t, a.ana, e, w.GetId(), useSpellAnswer)
	a.wantHeld(t, e, "after the release", holdCases[1], "Bandido")
	if hasCondition(a.get(t, a.master), t, "Bandido", blindedC) {
		t.Error("the bandit is blinded too")
	}
}

// Outside a fight the master narrates the save, and the cast still asks for the pick.
func TestBlindnessOutsideAFightAsksForThePick(t *testing.T) {
	t.Parallel()
	a := newHoldParty(t)
	toren := []*charactersv1.Character{a.toren}
	_, err := a.castOut(t, a.ana, a.pens, blindnessSpell, slotOfLevel(2), false, toren)
	wantCode(t, "CastSpellOutsideCombat with no pick", err, connect.CodeInvalidArgument)
	if used := usedSlots(a.vitals(t, a.pens), 2); used != 0 {
		t.Errorf("slots of level 2 used = %d, want none", used)
	}
	a.mustCastOut(t, a.ana, a.pens, blindnessSpell, slotOfLevel(2), false, toren, func(r *playv1.CastSpellOutsideCombatRequest) {
		setConditionKey(t, r, blindedC)
	})
}
