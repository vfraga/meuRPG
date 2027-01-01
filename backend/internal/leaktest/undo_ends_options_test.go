package leaktest

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The mode of a player's attack counts what the master hides, as "Outra fonte" (RN-10). So the end of a hidden effect and
// its undo change the turn options of a player who sees the creature, and they are told to read the combat again.

// attackOn is the options Ana reads on her turn, and in them her first attack on the creature.
func (z *effTable) attackOn(t *testing.T, sym string) (*playv1.GetTurnOptionsResponse, *playv1.TargetInReach) {
	t.Helper()
	opts := must(z.ana.combat.GetTurnOptions(t.Context(), rq(&playv1.GetTurnOptionsRequest{CampaignId: z.campaign, EncounterId: z.enc.GetId(), CombatantId: z.ids["ana"]})))
	for _, g := range opts.GetAttackTargets() {
		for _, tg := range g.GetTargets() {
			if tg.GetCombatantId() == z.ids[sym] {
				return opts, tg
			}
		}
	}
	t.Fatalf("Ana has no attack on %s: %v", sym, opts.GetAttackTargets())
	return nil, nil
}

// withoutModes is the options with, on every attack's target, the mode and its sources taken out, and the critical hit
// that a paralysis gives a hit from beside, which goes with the mode.
func withoutModes(opts *playv1.GetTurnOptionsResponse) *playv1.GetTurnOptionsResponse {
	out := proto.Clone(opts).(*playv1.GetTurnOptionsResponse)
	for _, g := range out.GetAttackTargets() {
		for _, tg := range g.GetTargets() {
			tg.RollMode, tg.Sources, tg.CriticalOnHit = playv1.RollMode_ROLL_MODE_UNSPECIFIED, nil, false
		}
	}
	return out
}

// hintsOf runs the step and returns the kinds of event Ana's and Caio's streams got of it.
func (z *effTable) hintsOf(watchers []*streamWatcher, step func()) (heard [2][]string) {
	z.t.Helper()
	z.settle(watchers...)
	from := []int{watchers[0].count(), watchers[1].count()}
	step()
	z.settle(watchers...)
	for i, sw := range watchers {
		heard[i] = eventCasesAfter(sw, from[i])
	}
	return heard
}

func TestTheEndOfAHiddenEffectAndItsUndoAreToldWhenAnAttackModeChanges(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"spell:hold-person", "spell:faerie-fire"} { // one gives a condition, one none
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			z := newEffTableWith(t, effOptions{fixedOrder: true})
			// A stands beside Ana: her attack is a melee one, that no distance gives a mode of its own (a ranged attack
			// within 5 feet would have disadvantage, and cancel the advantage the effect gives).
			z.put("A", 3, 6)
			effect := z.addHidden(key, "A", "", playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS)
			watchers := []*streamWatcher{z.watchStream(z.ana), z.watchStream(z.caio)}
			before, with := z.attackOn(t, "A")
			wantOutraFonte(t, "before the end", with)

			heard := z.hintsOf(watchers, func() { pressEndOfEffect(playv1.EffectEndScope_EFFECT_END_SCOPE_THIS)(z, effect) })
			wantHeardTheCombat(t, "the end", heard)
			ended, without := z.attackOn(t, "A")
			if without.GetRollMode() != playv1.RollMode_ROLL_MODE_NORMAL || len(without.GetSources()) != 0 {
				t.Errorf("after the end Ana reads %v, want a normal roll with no source", without)
			}

			wantHeardTheCombat(t, "the undo", z.hintsOf(watchers, z.undoLast))
			after, again := z.attackOn(t, "A")
			wantOutraFonte(t, "after the undo", again)
			if !proto.Equal(withoutModes(before), withoutModes(ended)) || !proto.Equal(withoutModes(before), withoutModes(after)) {
				t.Errorf("the options differ beyond the mode and its sources: %v, %v and %v", before, ended, after)
			}
		})
	}
}

// wantOutraFonte requires advantage from one source that names nothing.
func wantOutraFonte(t *testing.T, when string, tg *playv1.TargetInReach) {
	t.Helper()
	got := tg.GetSources()
	if tg.GetRollMode() != playv1.RollMode_ROLL_MODE_ADVANTAGE || len(got) != 1 ||
		got[0].GetKind() != playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_OTHER_SOURCE || got[0].GetTextPt() != "Outra fonte: vantagem" {
		t.Errorf("%s Ana reads %v, want advantage from \"Outra fonte\" alone", when, tg)
	}
}

// wantHeardTheCombat requires that Ana, who sees the creature, heard that the combat changed, that Caio, who does not,
// heard nothing, and that nobody heard of the log.
func wantHeardTheCombat(t *testing.T, when string, heard [2][]string) {
	t.Helper()
	if !slices.Equal(heard[0], []string{"encounter_changed"}) || len(heard[1]) != 0 {
		t.Errorf("%s: Ana heard %v and Caio %v, want encounter_changed and nothing", when, heard[0], heard[1])
	}
}
