package leaktest

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
)

// Who perceives whom (SRD 5.1, Invisibility and Blur, RN-10, RN-20): a sense that takes a circumstance away is the
// master's to know. Caio's paladin, invisible, attacks a bat that perceives him by blindsight, then a blurred bandit; the
// bat attacks him blurred. The master reads the note of each sense (kind PERCEIVES_INVISIBLE); Caio reads the list he
// would expect and "Outra fonte", and the public source of the blur; Ana and the table screen read none of it.

const (
	perceivesNote  = "percebe o atacante"
	noSightNote    = "sem desvantagem, o atacante"
	perceivesKind  = "ADVANTAGE_SOURCE_KIND_PERCEIVES_INVISIBLE"
	blurSourceText = "Nublar: desvantagem"
)

// blurOn has the master put Blur on the combatant.
func (rt *rollsTable) blurOn(label string) {
	must(rt.master.lasting.AddLastingEffect(rt.t.Context(), rq(&playv1.AddLastingEffectRequest{
		CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:blur",
		TargetIds: []string{rt.ids[label]}, CasterId: rt.ids[label],
		Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: rt.ids[label]},
	})))
}

func (rt *rollsTable) conditionsOn(label string, keys ...string) {
	must(rt.master.combat.SetCombatantConditions(rt.t.Context(), rq(&playv1.SetCombatantConditionsRequest{
		CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[label], IdempotencyKey: newKey(),
		Conditions: &playv1.ConditionList{Keys: keys},
	})))
}

func TestTheSensesBehindARollAreTheMastersAlone(t *testing.T) {
	rt := newRollsTable(t)
	w, m, caio, ana := rt.world, rt.master, rt.caio, rt.ana
	rt.buildRows()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("the table: %v", r)
		}
	}()
	for _, n := range []string{perceivesNote, noSightNote, perceivesKind} {
		w.secrets.add(&canary{needle: n, kind: "sense-note"})
	}
	const bat = "Morcego"
	added := must(m.combat.AddMonsters(t.Context(), rq(&playv1.AddMonstersRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CreatureKey: "monster:giant-bat", Count: 1, Hidden: new(false), Name: w.secrets.public("vis-" + bat),
	})))
	rt.ids[bat] = added.GetCombatantIds()[0]
	must(m.combat.MoveCombatant(t.Context(), rq(&playv1.MoveCombatantRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[bat], IdempotencyKey: newKey(), Col: 1, Row: 3, Forced: true, // 2 x 2 squares, the last of them beside Toren
	})))
	w.secrets.add(&canary{needle: "monster:giant-bat", kind: "monster-key"})
	rt.rows = append(rt.rows, read{
		procedure: playv1connect.CombatServiceGetTurnOptionsProcedure, label: bat, allow: masterOnlyRead,
		why: "the options of a creature are the master's",
		req: func(w *world) proto.Message {
			return &playv1.GetTurnOptionsRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: rt.ids[bat]}
		},
	})

	// 1. Toren, invisible, attacks the bat.
	rt.toTurn(labelToren)
	rt.conditionsOn(labelToren, "condition:invisible")
	rt.checkPerceivedSources(t, "the options", rt.targetOf(caio, labelToren, dagger, bat).GetSources())
	if got := rt.targetOf(m, labelToren, dagger, bat).GetSources(); !hasSource(got, playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_PERCEIVES_INVISIBLE) {
		t.Fatalf("the master reads %v, want the note of the sense (the positive control)", got)
	}
	rt.checkPerceivedSources(t, "the roll", rt.mustAttack(caio, labelToren, dagger, bat, []int32{4}, nil).GetRoll().GetSources())
	rt.ask(t, "an invisible attacker the target perceives")

	// 2. The bandit is blurred: its source is public to whoever attacks.
	rt.toTurn("Esqueleto")
	rt.conditionsOn(labelToren)
	rt.blurOn("Bandido")
	rt.toTurn(labelToren)
	for who, p := range map[string]*person{"the master": m, "the attacker's player": caio} {
		if got := rt.targetOf(p, labelToren, dagger, "Bandido").GetSources(); !hasSource(got, playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_TARGET_EFFECT) {
			t.Errorf("%s reads %v, want the source of the blur", who, got)
		}
	}
	rt.mustAttack(caio, labelToren, dagger, "Bandido", []int32{5, 6}, nil)
	rt.ask(t, "an attack on a blurred creature")

	// 3. Toren is blurred, and the bat does not rely on sight.
	rt.blurOn(labelToren)
	rt.toTurn(bat)
	attacks := rt.optionsOf(m, bat).GetAttackTargets()
	got := rt.targetOf(m, bat, attacks[0].GetAttackKey(), labelToren).GetSources()
	if !hasSource(got, playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_PERCEIVES_INVISIBLE) || hasSource(got, playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_TARGET_EFFECT) {
		t.Fatalf("the master reads %v, want the note of the sense and no source of the blur", got)
	}
	rt.ask(t, "an attacker that does not rely on sight")

	for who, body := range map[string]string{
		"Ana's combat": protojson.Format(rt.encounterOf(ana)), "Ana's log": protojson.Format(rt.logOf(ana)),
		"the table screen": protojson.Format(w.readScreen(t, "after the senses", w.tvReader(), nil)),
	} {
		for _, word := range []string{perceivesNote, noSightNote, perceivesKind, blurSourceText, "ADVANTAGE_SOURCE_KIND_TARGET_EFFECT"} {
			if strings.Contains(body, word) {
				t.Errorf("%s holds %q", who, word)
			}
		}
	}
	t.Run("canaries are reachable", func(t *testing.T) { checkCanariesAreReachable(t, w, rt.got) })
}

// checkPerceivedSources checks what Caio reads: the list he would expect and one "Outra fonte".
func (rt *rollsTable) checkPerceivedSources(t *testing.T, what string, sources []*playv1.AdvantageSource) {
	t.Helper()
	if !hasSource(sources, playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_INVISIBLE_ATTACKER) ||
		!hasSource(sources, playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_OTHER_SOURCE) ||
		hasSource(sources, playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_PERCEIVES_INVISIBLE) {
		t.Errorf("Caio reads %s as %v, want his invisibility and one other source", what, sources)
	}
}
