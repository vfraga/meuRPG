package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/reflect/protoreflect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Mirror Image against several rays, and the live hints of an effect the attacker may not read.

func TestTheAppRollsTheDuplicatesD20OfEveryRay(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.passTo(t, a.mirrorFight(t), "Brisa")
	a.h.roller.queue(6, 15, 3, 15, 8, 15, heldSentinel) // each ray: the duplicates' d20, then its own
	res := a.mustCast(t, a.bia, e, "Brisa", scorchingRay, slotOfLevel(2), pensantusRays(t, a), spellRollInApp)
	a.wantOneFaceLeft(t)
	targets := res.GetCast().GetTargets()
	if len(targets) != 3 {
		t.Fatalf("the cast has %d results, want one for each ray", len(targets))
	}
	for i, want := range []struct {
		face, needed, left int32
		struck             bool
	}{{6, 6, 2, true}, {3, 8, 2, false}, {8, 8, 1, true}} {
		got := targets[i].GetDuplicateRoll()
		wantStruck(t, "a ray", got, want.struck, want.struck, want.left)
		wantFace(t, "a ray", got, want.face, want.needed, false)
	}
}

func TestUndoKindSpellCastThatDestroysEveryDuplicate(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.passTo(t, a.mirrorFight(t), "Brisa")
	before := a.mustMirror(t).GetRoundsLeft()
	newUndoWatch(t, a).run(t, "the rays", nil, func() {
		a.mustCast(t, a.bia, e, "Brisa", scorchingRay, slotOfLevel(2), pensantusRays(t, a), withRays(mirrorRays(6, 8, 11)...))
		a.wantDuplicates(t, "after the rays", 0)
	})
	a.wantDuplicates(t, "after the undo", 3)
	if got := a.mustMirror(t).GetRoundsLeft(); got != before {
		t.Errorf("rounds left after the undo = %d, want %d", got, before)
	}
}

// liveKinds is the kinds of the events each stream heard since the last call, in order.
func (a *armed) liveKinds(t *testing.T, ws ...*watcher) [][]protoreflect.Name {
	t.Helper()
	a.master.markCurrentMap(t, a.campaignID, a.mapID, ws...)
	out := make([][]protoreflect.Name, len(ws))
	for i, w := range ws {
		for _, ev := range w.beforeMarker(t) {
			ev.ProtoReflect().Range(func(f protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
				out[i] = append(out[i], f.Name())
				return true
			})
		}
	}
	return out
}

// An attack that destroyed a duplicate of a hidden effect sends each player the hints of an
// ordinary miss.
func TestAHiddenMirrorImageSendsTheHintsOfAnOrdinaryMiss(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.castersFight(t, 1)
	a.mirror(t, e)
	card := a.mustMirror(t)
	a.hideCard(t, e, card.GetId())
	e = a.passTo(t, e, "Toren")
	ws := []*watcher{a.caio.watch(t, a.campaignID), a.bia.watch(t, a.campaignID)}
	for _, w := range ws {
		w.ready(t)
	}

	a.h.roller.queue(14)
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", d20(10))
	hidden := a.liveKinds(t, ws...)
	a.wantDuplicates(t, "the hidden effect", 2)
	if _, err := a.master.lasting.EndLastingEffect(t.Context(), connect.NewRequest(&playv1.EndLastingEffectRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), EffectId: card.GetId(), Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS, IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndLastingEffect() error = %v", err)
	}
	a.liveKinds(t, ws...)
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", d20(2))
	plain := a.liveKinds(t, ws...)

	for i, who := range []string{"the attacker's player", "another player"} {
		if !slices.Equal(hidden[i], plain[i]) {
			t.Errorf("%s hears %v, want the hints of an ordinary miss %v", who, hidden[i], plain[i])
		}
	}
}
