package play

import (
	"testing"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The release of a readied action on a creature with duplicates takes their typed d20 as a turn's
// attack does: AnswerReactionRequest.duplicate_d20_face, or each entry of ray_rolls.

// releaseRefusedThenUsed answers the window without the duplicates' face, which spends nothing,
// and then with it.
func (a *armed) releaseRefusedThenUsed(t *testing.T, u *user, e *playv1.Encounter, readier string, bare, full func(*playv1.AnswerReactionRequest)) {
	t.Helper()
	w := a.mustFire(t, e, readier)
	newUndoWatch(t, a).wantNothingSpent(t, "the refused release", func() error {
		_, err := a.answerReaction(t, u, e, w.GetId(), bare)
		return err
	}, needsFace(t))
	a.mustAnswer(t, u, e, w.GetId(), full)
}

func TestAReadiedAttackTakesTheDuplicatesFace(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.mirrorFight(t)
	a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	req := a.readyAttack(t, e)
	req.TargetCombatantId = a.id(t, "Pensantus")
	a.mustReady(t, a.caio, req)
	e = a.mustEndTurn(t, a.master, e)
	a.releaseRefusedThenUsed(t, a.caio, e, "Toren", useTyped(15), func(r *playv1.AnswerReactionRequest) {
		useTyped(15)(r)
		r.DuplicateD20Face = 14
	})
	got := a.newestAttack(t, a.master, e).GetDuplicateRoll()
	wantFace(t, "the release", got, 14, 6, true)
	wantStruck(t, "the release", got, true, true, 2)
}

func TestAReadiedSpellAttackTakesTheDuplicatesFace(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, spell string
		left        int32
		bare, full  func(*playv1.AnswerReactionRequest)
	}{
		{"one attack", acidArrow, 2, useTyped(15), func(r *playv1.AnswerReactionRequest) {
			useTyped(15)(r)
			r.DuplicateD20Face = 14
		}},
		{"rays", scorchingRay, 1, mirrorRelease(mirrorRays()), mirrorRelease(mirrorRays(6, 6, 8))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newMirrorers(t)
			e := a.passTo(t, a.mirrorFight(t), "Brisa")
			a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
			a.mustReady(t, a.bia, a.readySpell(t, e, "Brisa", tc.spell, 2, "Pensantus"))
			e = a.mustEndTurn(t, a.master, e)
			a.releaseRefusedThenUsed(t, a.bia, e, "Brisa", a.onPensantus(t, tc.bare), a.onPensantus(t, tc.full))
			a.wantDuplicates(t, "after the release", tc.left)
		})
	}
}

// mirrorRelease is "Usar" with the typed rays.
func mirrorRelease(r []*playv1.RayRoll) func(*playv1.AnswerReactionRequest) {
	return func(req *playv1.AnswerReactionRequest) {
		useSpellAnswer(req)
		req.RayRolls = r
	}
}

// onPensantus sends the three rays of a release to Pensantus; an answer with no rays is left alone.
func (a *armed) onPensantus(t *testing.T, set func(*playv1.AnswerReactionRequest)) func(*playv1.AnswerReactionRequest) {
	t.Helper()
	id := a.id(t, "Pensantus")
	return func(r *playv1.AnswerReactionRequest) {
		set(r)
		if len(r.GetRayRolls()) > 0 {
			r.Targets = []*playv1.SpellTarget{{CombatantId: id, Darts: 3}}
		}
	}
}
