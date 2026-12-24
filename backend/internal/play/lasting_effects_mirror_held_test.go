package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// An attack that waits for an answer keeps the duplicates' d20 it was rolled with: it is rolled
// once, and the pin that carries it is the server's alone.

// wantOneFaceLeft checks that the roller gave every queued die but the sentinel.
func (a *armed) wantOneFaceLeft(t *testing.T) {
	t.Helper()
	if n := a.h.roller.pending(); n != 1 {
		t.Errorf("the roller has %d queued faces left, want the sentinel alone", n)
	}
	a.h.roller.drain()
}

// SRD 5.1, Halfling, Lucky: the 1 is rolled again; the duplicates' d20 is not.
func TestLuckyDoesNotRollTheDuplicatesD20Again(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = mirrorToren(t, a, "race:halfling")
		mirrorCasters(t, a)
	})
	e := a.mirrorFight(t)
	a.h.roller.queue(14, 1, 15, heldSentinel)
	held := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", inAppRoll)
	if held.GetHeldRollOffer() == nil {
		t.Fatalf("the attack = %v, want Lucky's question", held)
	}
	if _, err := a.answerLucky(t, a.caio, e, held.GetHeldRollOffer().GetHoldId(), rerollInApp); err != nil {
		t.Fatalf("AnswerLucky() error = %v", err)
	}
	a.wantOneFaceLeft(t)
	got := a.newestAttack(t, a.master, e).GetDuplicateRoll()
	wantFace(t, "after the answer", got, 14, 6, false)
	wantStruck(t, "after the answer", got, true, true, 2)
	a.wantDuplicates(t, "after the answer", 2)
}

// newProtectedMirror is the fight where Toren, with a shield and the Protection style, stands next
// to Pensantus and the goblin, on its turn, can attack him.
func newProtectedMirror(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		res, err := a.caio.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
			CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Toren", Sheet: protector().sheet(),
		}))
		if err != nil {
			t.Fatalf("CreateCharacter(Toren) error = %v", err)
		}
		a.toren = res.Msg.GetCharacter()
		mirrorCasters(t, a)
	})
	e := a.castersFight(t, 1)
	a.mirror(t, e)
	a.mustMirror(t)
	e = a.passTo(t, e, "Goblin")
	a.put(t, "Goblin", 4, 5)
	return a, e
}

func TestAProtectionWindowDoesNotRollTheDuplicatesD20Again(t *testing.T) {
	t.Parallel()
	a, e := newProtectedMirror(t)
	a.h.roller.queue(14, 10, 10, heldSentinel)
	held := a.mustAttack(t, a.master, e, "Goblin", sword, "Pensantus", inAppRoll)
	w := a.windowOf(t, a.caio, playv1.ReactionKind_REACTION_KIND_PROTECTION)
	if !held.GetRoll().GetHeldForReaction() || w == nil {
		t.Fatalf("the attack = %v, window %v; want it held for Toren", held, w)
	}
	a.mustAnswer(t, a.caio, e, w.GetId(), useAnswer(0))
	a.wantOneFaceLeft(t)
	got := a.newestAttack(t, a.master, e).GetDuplicateRoll()
	wantFace(t, "after the window", got, 14, 6, false)
	wantStruck(t, "after the window", got, true, true, 2) // 10 + 4 = 14
	a.wantDuplicates(t, "after the window", 2)
}

func TestAClientCannotPinTheDuplicatesD20(t *testing.T) {
	t.Parallel()
	pin := &playv1.DuplicatePin{D20Faces: []int32{20}}
	a := newMirrorers(t)
	e := a.mirrorFight(t)
	a.h.roller.queue(3, 5) // the attack misses Pensantus: no damage is left open
	res := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", func(r *playv1.RollAttackRequest) { inAppRoll(r); r.DuplicatePin = pin })
	got := res.GetRoll().GetDuplicateRoll()
	wantFace(t, "the attack with a pin", got, 3, 6, false)
	wantStruck(t, "the attack with a pin", got, false, false, 3)
	_, err := a.attack(t, a.caio, e, "Toren", battleaxe, "Pensantus", func(r *playv1.RollAttackRequest) { d20(5)(r); r.DuplicatePin = pin })
	needsFace(t)(err)

	e = a.passTo(t, e, "Brisa")
	a.h.roller.queue(3, 5) // the attack misses Pensantus: no damage is left open
	spell := a.mustCast(t, a.bia, e, "Brisa", acidArrow, slotOfLevel(2), a.at(t, "Pensantus"), func(r *playv1.CastSpellRequest) { spellRollInApp(r); r.DuplicatePin = pin })
	wantFace(t, "the cast with a pin", spell.GetCast().GetTargets()[0].GetDuplicateRoll(), 3, 6, false)
}
