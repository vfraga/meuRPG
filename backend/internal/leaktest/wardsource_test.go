package leaktest

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The ward against a creature's type (SRD 5.1, Protection from Evil and Good, RN-10): that the attacker is of one of its
// kinds is the master's to know. The master reads the ward as the source of the disadvantage; no player and no table
// screen reads the kind of source or its sentence.

func TestTheWardBehindARollIsTheMastersAlone(t *testing.T) {
	rt := newRollsTable(t)
	w, m := rt.world, rt.master
	rt.buildRows()
	srd, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("rules.LoadSRD() error = %v", err)
	}
	sentence := srd.NamePT("spell:protection-from-evil-and-good") + ": desvantagem"
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("the table: %v", r)
		}
	}()
	for _, n := range []string{"ADVANTAGE_SOURCE_KIND_TARGET_WARD", sentence} {
		w.secrets.add(&canary{needle: n, kind: "ward-source"})
	}
	must(m.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:protection-from-evil-and-good",
		TargetIds: []string{rt.ids[labelToren]}, CasterId: rt.ids[labelToren],
		Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: rt.ids[labelToren]},
	})))
	rt.toTurn("Esqueleto")
	key := rt.optionsOf(m, "Esqueleto").GetAttackTargets()[0].GetAttackKey()
	got := rt.targetOf(m, "Esqueleto", key, labelToren).GetSources()
	if !hasSource(got, playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_TARGET_WARD) ||
		!slices.ContainsFunc(got, func(src *playv1.AdvantageSource) bool { return src.GetTextPt() == sentence }) {
		t.Fatalf("the master reads %v, want the ward as %q (the positive control)", got, sentence)
	}
	rt.mustAttack(m, "Esqueleto", key, labelToren, []int32{5, 6}, nil)
	rt.ask(t, "an attack on a warded creature")
}
