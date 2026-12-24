package leaktest

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The d20 of Mirror Image's duplicates (RN-20): everyone who sees the attack reads what came of it; its face and the
// number it needed are the master's and the attacker's player's. Here the attacker is the master's, so no player and no
// table screen reads either.

func TestTheFaceOfTheDuplicatesRollStaysWithTheAttackersSide(t *testing.T) {
	rt := newRollsTable(t)
	w, m := rt.world, rt.master
	rt.buildRows()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("the table: %v", r)
		}
	}()
	const face, needed = 13, 6
	w.secrets.number("duplicates-face", face, "face")
	w.secrets.number("duplicates-needed", needed, "needed")
	must(m.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:mirror-image",
		TargetIds: []string{rt.ids[labelToren]}, CasterId: rt.ids[labelToren],
		Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: rt.ids[labelToren]},
	})))
	rt.toTurn("Esqueleto")
	key := rt.optionsOf(m, "Esqueleto").GetAttackTargets()[0].GetAttackKey()
	rt.mustAttack(m, "Esqueleto", key, labelToren, []int32{5}, func(r *playv1.RollAttackRequest) { r.DuplicateD20Face = face })
	if got := rt.duplicatesOf(m); got.GetFace() != face || got.GetNeeded() != needed || !got.GetStruck() {
		t.Fatalf("the master reads %v, want the face %d and the number %d (the positive control)", got, face, needed)
	}
	for _, p := range []*person{rt.caio, rt.ana} {
		if got := rt.duplicatesOf(p); !got.GetStruck() || got.GetFace() != 0 || got.GetNeeded() != 0 {
			t.Errorf("%s reads %v, want that a duplicate took the attack and no number", p.name, got)
		}
	}
	rt.ask(t, "an attack on a duplicate")
}

// An opportunity attack at a skeleton on the square it left, in two worlds with the same faces: Toren's player reads the
// same answer, log lines and stream in both. The master's read of the first world is the positive control.
func TestTheSameAttackReadsAlikeInBothWorlds(t *testing.T) {
	var with, without worldAttackRead
	t.Run("first world", func(t *testing.T) { with = worldAttackRun(t, true) })
	t.Run("second world", func(t *testing.T) { without = worldAttackRun(t, false) })
	if with.answer != without.answer {
		t.Errorf("Caio's answers differ:\n first  %s\n second %s", with.answer, without.answer)
	}
	if with.line != without.line {
		t.Errorf("Caio's log lines differ:\n first  %s\n second %s", with.line, without.line)
	}
	if with.stream != without.stream {
		t.Errorf("Caio's streams differ:\n first  %s\n second %s", with.stream, without.stream)
	}
	if with.master.GetFace() != 20 || !with.master.GetStruck() {
		t.Errorf("the master reads %v, want the face 20 on a duplicate (the positive control)", with.master)
	}
}

// worldAttackRead is what one world gave: Caio's answer, the log lines written after the attack and the stream hints, and the master's duplicates.
type worldAttackRead struct {
	answer, line, stream string
	master               *playv1.DuplicateRoll
}

func worldAttackRun(t *testing.T, spell bool) worldAttackRead {
	t.Helper()
	rt := newRollsTableFog(t, true, nil)
	w, m := rt.world, rt.master
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("the table: %v", r)
		}
	}()
	ctx := t.Context()
	must(m.maps.SetMapFog(ctx, rq(&mapsv1.SetMapFogRequest{
		CampaignId: w.campaign, MapId: w.fogMap, FogEnabled: new(true), GroupVision: new(false), BaseLight: mapsv1.LightLevel_LIGHT_LEVEL_DARK.Enum(),
	})))
	must(m.maps.SetCarriedLight(ctx, rq(&mapsv1.SetCarriedLightRequest{CampaignId: w.campaign, MapId: w.fogMap, CharacterId: w.toren.GetId(), LightKey: "light:torch"})))
	skeleton := rt.ids["Esqueleto"]
	if spell {
		must(m.lasting.AddLastingEffect(ctx, rq(&playv1.AddLastingEffectRequest{
			CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:mirror-image",
			TargetIds: []string{skeleton}, CasterId: skeleton,
			Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: skeleton},
		})))
	}
	rt.toTurn("Esqueleto")
	must(m.combat.TakeAction(ctx, rq(&playv1.TakeActionRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: skeleton, ActionKey: "standard:dash", IdempotencyKey: newKey(),
	})))
	must(m.combat.MoveCombatant(ctx, rq(&playv1.MoveCombatantRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: skeleton, IdempotencyKey: newKey(), Col: 4, Row: 15,
	})))
	if rt.combatantOf(rt.caio, "Esqueleto") != nil {
		t.Fatal("Toren still sees the skeleton")
	}
	offers := rt.encounterOf(rt.caio).GetOpportunityOffers()
	if len(offers) != 1 {
		t.Fatalf("Toren's offers = %v, want the one on the skeleton", offers)
	}
	w.hints.Settle(t)
	sw := w.watchStream(rt.caio)
	if spell {
		sw.beatAfter(t, 0, func(int64) bool { return true }) // a slow world: this one has a heartbeat more before the attack
		rt.dice.ScriptFor(t, 20, 20)                         // the duplicates' d20: the attack's is typed
	}
	before := rt.entryIDs(rt.caio)
	res := rt.mustAttack(rt.caio, labelToren, offers[0].GetAttacks()[0].GetKey(), "Esqueleto", []int32{7}, func(r *playv1.RollAttackRequest) {
		r.OpportunityOfferId = offers[0].GetId()
	})
	out := worldAttackRead{answer: sameAcrossWorlds(t, res)}
	out.line = rt.linesSince(t, rt.caio, before)
	if out.line == "" {
		t.Fatal("Toren's player has no new line after the attack")
	}
	out.master = rt.lastDuplicatesOf(m)
	w.hints.Settle(t)
	must(m.play.EndGameSession(ctx, rq(&playv1.EndGameSessionRequest{CampaignId: w.campaign, GameSessionId: w.session})))
	select {
	case <-sw.done:
	case <-time.After(30 * time.Second):
		t.Fatal("Caio's stream did not end with the session")
	}
	out.stream = gameHints(sw.since(0))
	return out
}

// entryIDs are the ids of the log lines p reads now.
func (rt *rollsTable) entryIDs(p *person) map[string]bool {
	ids := map[string]bool{}
	for _, r := range rt.logOf(p).GetRounds() {
		for _, en := range r.GetEntries() {
			ids[en.GetId()] = true
		}
	}
	return ids
}

// linesSince are the log lines p reads that are not in before, as text comparable across worlds.
func (rt *rollsTable) linesSince(t *testing.T, p *person, before map[string]bool) string {
	t.Helper()
	lines := ""
	for _, r := range rt.logOf(p).GetRounds() {
		for _, en := range r.GetEntries() {
			if !before[en.GetId()] {
				lines += sameAcrossWorlds(t, en)
			}
		}
	}
	return lines
}

// lastDuplicatesOf is the duplicates' roll of the last line that has one in the log p reads.
func (rt *rollsTable) lastDuplicatesOf(p *person) *playv1.DuplicateRoll {
	var last *playv1.DuplicateRoll
	for _, r := range rt.logOf(p).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetDuplicateRoll() != nil {
				last = en.GetDuplicateRoll()
			}
		}
	}
	return last
}

// sameAcrossWorlds is a message as text, without what differs between two worlds by itself: ids, times and revisions.
func sameAcrossWorlds(t *testing.T, msg proto.Message) string {
	t.Helper()
	body, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	// protojson varies its spaces on purpose: compact them.
	var out bytes.Buffer
	if err := json.Compact(&out, body); err != nil {
		t.Fatalf("compact: %v", err)
	}
	return normalizeRead(readRevision.ReplaceAllString(out.String(), `"revision":0`))
}

// duplicatesOf is the duplicates' roll of the one attack on Toren that met them, in the log p reads.
func (rt *rollsTable) duplicatesOf(p *person) *playv1.DuplicateRoll {
	for _, r := range rt.logOf(p).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetDuplicateRoll() != nil && en.GetTargetId() == rt.ids[labelToren] {
				return en.GetDuplicateRoll()
			}
		}
	}
	return nil
}
