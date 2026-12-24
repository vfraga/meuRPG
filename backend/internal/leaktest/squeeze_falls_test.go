package leaktest

import (
	"slices"
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A big rider that gets off or falls and a big caster that teleports beside a hidden creature (#973), from two sides of
// the space each, with a creature the master reads there.

// hugeRidingWorld is ridingWorld with a Huge mount on at and Toren, Large, on it, the hidden creature on hidden. The open
// room east of the cave holds them: columns 16 to 22.
func hugeRidingWorld(t *testing.T, at, hidden [2]int32) (w *world, mount, unseen, rider *playv1.Combatant) {
	t.Helper()
	w, mount, unseen, rider = ridingWorld(t)
	if _, err := w.pool.Exec(t.Context(), `UPDATE combatants SET size = CASE WHEN id = $1 THEN 'huge' ELSE 'large' END WHERE id IN ($1, $2)`, mount.GetId(), rider.GetId()); err != nil {
		t.Fatalf("make the pair big: %v", err)
	}
	// The boss and the bandit leave the room, and the hidden creature its first square, before the mount needs them.
	w.placeForced(w.master, w.encounter.GetId(), placement{w.combatant(w.boss).GetId(), 12, 13}, placement{w.combatant(w.bandit).GetId(), 9, 12},
		placement{unseen.GetId(), hidden[0], hidden[1]}, placement{mount.GetId(), at[0], at[1]})
	return w, mount, unseen, rider
}

// readsNothingOfTheHidden fails when a player's copy or one of the answers names the hidden creature, which the master reads.
func (w *world) readsNothingOfTheHidden(t *testing.T, hidden *playv1.Combatant, answers ...string) {
	t.Helper()
	copies := w.copies(w.encounter.GetId())
	if !strings.Contains(copies[w.master.name], hidden.GetLabel()) {
		t.Fatalf("the positive control failed: the master reads no %q", hidden.GetLabel())
	}
	for _, needle := range []string{hidden.GetId(), hidden.GetLabel(), "combatantIds"} {
		for _, got := range append([]string{copies[w.ana.name], copies[w.caio.name]}, answers...) {
			if strings.Contains(got, needle) {
				t.Errorf("a player reads %q: %s", needle, got)
			}
		}
	}
}

// The hidden creature holds a far square of the space the rider would get off into: the dismount stops early.
func TestSqueezeABigRidersDismountBesideAHiddenCreatureTellsNothingOnEachSide(t *testing.T) {
	for name, tc := range map[string]struct{ to, hidden [2]int32 }{
		"east":  {[2]int32{19, 2}, [2]int32{20, 3}},
		"south": {[2]int32{16, 5}, [2]int32{17, 6}},
	} {
		t.Run(name, func(t *testing.T) {
			w, _, hidden, rider := hugeRidingWorld(t, [2]int32{16, 2}, tc.hidden)
			if got := w.dismount(w.master, rider, tc.to[0], tc.to[1]); got.ok() || !strings.Contains(string(got.body), "NO_ROOM_TO_DISMOUNT") {
				t.Fatalf("the positive control failed: the master's dismount = %d %s, want NO_ROOM_TO_DISMOUNT", got.status, got.body)
			}
			res := w.dismount(w.caio, rider, tc.to[0], tc.to[1])
			if !res.ok() || !stoppedEarly(res) {
				t.Fatalf("Caio's dismount = %d %s, want it stopped early", res.status, res.body)
			}
			w.readsNothingOfTheHidden(t, hidden, string(res.body))
		})
	}
}

// The mount drops and the hidden creature holds a far square of the nearest landing: the rider falls elsewhere.
func TestSqueezeABigRidersFallBesideAHiddenCreatureTellsNothingOnEachSide(t *testing.T) {
	for name, tc := range map[string]struct{ mount, hidden [2]int32 }{
		"east": {[2]int32{16, 2}, [2]int32{20, 3}},
		"west": {[2]int32{20, 2}, [2]int32{18, 3}},
	} {
		t.Run(name, func(t *testing.T) {
			w, mount, hidden, rider := hugeRidingWorld(t, tc.mount, tc.hidden)
			must(w.master.combat.AdjustCombatantHitPoints(t.Context(), rq(&playv1.AdjustCombatantHitPointsRequest{
				CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: mount.GetId(), IdempotencyKey: newKey(),
				Change: &playv1.AdjustCombatantHitPointsRequest_Damage{Damage: mount.GetHitPointsMax()},
			})))
			asked := w.encounterOf(w.caio).GetReactionWindows()
			if len(asked) == 0 {
				t.Fatal("Caio reads no window of his falling rider")
			}
			res := must(w.caio.combat.AnswerReaction(t.Context(), rq(&playv1.AnswerReactionRequest{
				CampaignId: w.campaign, EncounterId: w.encounter.GetId(), WindowId: asked[0].GetId(), Answer: playv1.ReactionChoice_REACTION_CHOICE_PASS, IdempotencyKey: newKey(),
			})))
			fallen := w.encounterOf(w.master).GetCombatants()
			i := slices.IndexFunc(fallen, func(c *playv1.Combatant) bool { return c.GetId() == rider.GetId() })
			if i < 0 || fallen[i].GetMountedOnId() != "" {
				t.Fatalf("the positive control failed: the rider did not fall: %s", jsonOf(w.encounterOf(w.master)))
			}
			// Large, it must not hold the hidden creature's square.
			if dc, dr := tc.hidden[0]-fallen[i].GetCol(), tc.hidden[1]-fallen[i].GetRow(); dc >= 0 && dc < 2 && dr >= 0 && dr < 2 {
				t.Errorf("the rider fell onto (%d, %d), over the hidden creature", fallen[i].GetCol(), fallen[i].GetRow())
			}
			w.readsNothingOfTheHidden(t, hidden, jsonOf(res))
		})
	}
}

// A Large wizard teleports where the hidden creature holds a far square of the space: the player reads that the cast
// failed and nothing else, and the master who is there.
func TestSqueezeABigCastersTeleportBesideAHiddenCreatureTellsNothingOnEachSide(t *testing.T) {
	for name, tc := range map[string]struct{ to, hidden [2]int32 }{
		"east":  {[2]int32{6, 5}, [2]int32{7, 6}},
		"south": {[2]int32{5, 8}, [2]int32{6, 9}},
	} {
		t.Run(name, func(t *testing.T) {
			z := newZoneTableOf(t, fogCaster, "spell:misty-step")
			z.large(t, z.wizardC, wizardCol, wizardRow)
			z.forceMove(z.casterC, tc.hidden[0], tc.hidden[1])
			z.untilTurn(z.wizardC)
			if _, err := z.mistyTo(t, z.master, tc.to); err == nil || !strings.Contains(err.Error(), "another combatant") {
				t.Fatalf("the positive control failed: the master's cast = %v, want the square occupied", err)
			}
			res, err := z.mistyTo(t, z.ana, tc.to)
			if err != nil || !res.GetCast().GetFailed() || res.GetCast().GetFailedWhyPt() != "" {
				t.Fatalf("Ana's cast onto the hidden creature = %v, %v; want one that failed and names no cause", res, err)
			}
			z.anaReadsNothingOfTheCaster(t, jsonOf(res))
		})
	}
}

// mistyTo casts the wizard's Misty Step onto to as p.
func (z *zoneTable) mistyTo(t *testing.T, p *person, to [2]int32) (*playv1.CastSpellResponse, error) {
	t.Helper()
	res, err := p.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: z.campaign, EncounterId: z.enc.GetId(), CasterId: z.wizardC, SpellKey: "spell:misty-step", Slot: &playv1.SpellSlot{Level: 2}, IdempotencyKey: newKey(),
		Destination: &playv1.SpellOrigin{Col: to[0], Row: to[1]},
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

// anaReadsNothingOfTheCaster fails when Ana reads the hidden caster in the answer or in her combat, which the master reads.
func (z *zoneTable) anaReadsNothingOfTheCaster(t *testing.T, answer string) {
	t.Helper()
	read := z.read(z.ana)
	for _, needle := range []string{z.casterC, z.casterName, "combatantIds"} {
		if strings.Contains(answer, needle) || strings.Contains(read, needle) {
			t.Errorf("Ana reads %q", needle)
		}
	}
	if !strings.Contains(z.read(z.master), z.casterName) {
		t.Errorf("the positive control failed: the master reads no %q", z.casterName)
	}
}
