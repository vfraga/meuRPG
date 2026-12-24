package play

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Who reads what of the duplicates' d20 (RN-10, RN-20).

func TestTheFaceOfTheDuplicatesD20IsTheMastersAndTheAttackersPlayers(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.mirrorFight(t)
	res := a.axePensantus(t, e, 14, 15)
	wantFace(t, "the attacker's answer", res.GetRoll().GetDuplicateRoll(), 14, 6, true)
	for _, tc := range []struct {
		who          string
		u            *user
		face, needed int32
	}{
		{"the master", a.master, 14, 6},
		{"the attacker's player", a.caio, 14, 6},
		{"the bearer's player", a.ana, 0, 0},
		{"another player", a.bia, 0, 0},
	} {
		got := a.newestAttack(t, tc.u, e).GetDuplicateRoll()
		wantStruck(t, tc.who, got, true, true, 2)
		if got.GetFace() != tc.face || got.GetNeeded() != tc.needed {
			t.Errorf("%s reads face %d, needed %d; want %d, %d", tc.who, got.GetFace(), got.GetNeeded(), tc.face, tc.needed)
		}
	}
}

// comparableLine is the line without what differs between any two attacks: its identity, its time and
// its dice.
func comparableLine(line *playv1.CombatLogEntry) *playv1.CombatLogEntry {
	out := proto.Clone(line).(*playv1.CombatLogEntry)
	out.Id, out.Seq, out.At, out.Undoable, out.AttackRoll = "", 0, nil, false, nil
	return out
}

// With the effect hidden by the master, the attacker's player is told of no duplicate: nothing in
// the options, no refusal, and an attack that destroyed one reads, field by field, like a miss.
func TestAHiddenMirrorImageReadsAsAnOrdinaryMissToTheAttacker(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.castersFight(t, 1)
	a.mirror(t, e)
	card := a.mustMirror(t)
	a.hideCard(t, e, card.GetId())
	e = a.passTo(t, e, "Toren")
	if tg := a.battleaxeOn(t, a.caio, e, "Pensantus"); tg.GetDuplicates() != 0 || tg.GetDuplicateFrom() != 0 {
		t.Errorf("Toren's player reads %d duplicates from %d, want none", tg.GetDuplicates(), tg.GetDuplicateFrom())
	}
	if tg := a.battleaxeOn(t, a.master, e, "Pensantus"); tg.GetDuplicates() != 3 {
		t.Errorf("the master reads %d duplicates, want 3", tg.GetDuplicates())
	}

	a.h.roller.queue(14)
	hidden := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", d20(10)) // 16: destroys a duplicate
	hiddenLine := a.newestAttack(t, a.caio, e)
	wantStruck(t, "the master's line", a.newestAttack(t, a.master, e).GetDuplicateRoll(), true, true, 2)
	a.wantDuplicates(t, "the hidden effect", 2)
	if other := a.newestAttack(t, a.bia, e).GetDuplicateRoll(); other != nil {
		t.Errorf("another player reads %v of a hidden effect", other)
	}

	if _, err := a.master.lasting.EndLastingEffect(t.Context(), connect.NewRequest(&playv1.EndLastingEffectRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), EffectId: card.GetId(), Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS, IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndLastingEffect() error = %v", err)
	}
	plain := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", d20(2)) // 8 against 12
	realLine := a.newestAttack(t, a.caio, e)

	mine, theirs := proto.Clone(hidden.GetRoll()).(*playv1.AttackRoll), proto.Clone(plain.GetRoll()).(*playv1.AttackRoll)
	mine.D20, theirs.D20 = nil, nil
	if !proto.Equal(mine, theirs) || hidden.GetPendingDamage() != nil {
		t.Errorf("the answer = %v (pending %v)\nwant an ordinary miss %v", mine, hidden.GetPendingDamage(), theirs)
	}
	if !proto.Equal(comparableLine(hiddenLine), comparableLine(realLine)) {
		t.Errorf("the log line = %v\nwant an ordinary miss %v", comparableLine(hiddenLine), comparableLine(realLine))
	}
}
