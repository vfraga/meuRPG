package leaktest

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
)

// Who a creature's attack holds (AttackTargets.held_ids) is read by the master alone, a hidden creature's grip too: a
// constrictor snake holds Toren, and no player, the table screen included, reads the snake's lists.
func TestWhoACreatureHoldsIsTheMastersAlone(t *testing.T) {
	w := newWorld(t)
	snake := w.monsterOnTurn("monster:constrictor-snake", w.secrets.marker("snake-name"), true)
	w.applyRider(w.hitToren(snake, "basic:1"))
	options := &playv1.GetTurnOptionsRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: snake.GetId()}
	field := []byte("heldIds")

	master := w.master.call(playv1connect.CombatServiceGetTurnOptionsProcedure, options)
	if !master.ok() || !bytes.Contains(master.body, field) {
		t.Fatalf("the master's options of the snake name nobody it holds: the rest proves nothing: %d %s", master.status, shorten(master.body))
	}
	for _, p := range []*person{w.ana, w.caio} {
		if r := p.call(playv1connect.CombatServiceGetTurnOptionsProcedure, options); r.ok() || bytes.Contains(r.body, field) {
			t.Errorf("%s reads the options of the snake: %d %s", p.name, r.status, shorten(r.body))
		}
	}
	screen := must(w.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign})))
	if body := []byte(jsonOf(screen)); bytes.Contains(body, field) {
		t.Errorf("the table screen carries who the snake holds: %s", shorten(body))
	}
}

const (
	gripSnake    = "Laço"
	gripSnakeKey = "monster:constrictor-snake#constrict"
)

// constrictTheShrub is the table where Caio's snake holds the shrub by its hit.
func constrictTheShrub(t *testing.T) *rollsTable {
	t.Helper()
	rt := newRollsTableWith(t, func(rt *rollsTable) {
		w := rt.world
		must(w.master.characters.GiveCreature(t.Context(), rq(&charactersv1.GiveCreatureRequest{
			CampaignId: w.campaign, CharacterId: w.toren.GetId(), MonsterKey: "monster:constrictor-snake", Name: gripSnake,
		})))
	})
	w, ctx := rt.world, t.Context()
	for label, sq := range map[string][2]int32{gripSnake: {3, 2}, "Bandido": {2, 3}} {
		must(w.master.combat.MoveCombatant(ctx, rq(&playv1.MoveCombatantRequest{
			CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[label], IdempotencyKey: newKey(), Col: sq[0], Row: sq[1], Forced: true,
		})))
	}
	if _, err := w.pool.Exec(ctx, `UPDATE combatants SET hp_current = 200, hp_max = 200 WHERE id = $1`, rt.ids["Arbusto"]); err != nil {
		t.Fatalf("keep the shrub standing: %v", err)
	}
	rt.toTurn(gripSnake)
	hit := must(w.master.combat.RollAttack(ctx, rq(rt.constrict("Arbusto")))).GetPendingDamage().GetId()
	rolled := must(w.master.combat.RollDamage(ctx, rq(&playv1.RollDamageRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), PendingDamageId: hit, IdempotencyKey: newKey(),
		Roll: &playv1.RollDamageRequest_RollInApp{RollInApp: true},
	})))
	if rolled.GetPendingDamage().GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
		must(w.master.combat.ApplyPendingDamage(ctx, rq(&playv1.ApplyPendingDamageRequest{
			CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), PendingDamageId: hit, IdempotencyKey: newKey(),
		})))
	}
	offers := rt.encounterOf(w.master).GetHitRiders()
	if len(offers) != 1 {
		t.Fatalf("offers = %v, want the grapple's", offers)
	}
	w.applyRider(offers[0].GetId())
	return rt
}

// constrict is the snake's attack on the target.
func (rt *rollsTable) constrict(target string) *playv1.RollAttackRequest {
	return &playv1.RollAttackRequest{
		CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), AttackerId: rt.ids[gripSnake], AttackKey: gripSnakeKey, TargetId: rt.ids[target],
		IdempotencyKey: newKey(), Roll: &playv1.RollAttackRequest_D20Face{D20Face: 19},
	}
}

// namesNone fails when the text holds one of the needles.
func namesNone(t *testing.T, needles []string, what, text string) {
	t.Helper()
	for _, n := range needles {
		if strings.Contains(text, n) {
			t.Errorf("%s names the hidden creature (%s): %s", what, n, text)
		}
	}
}

// streamAfterNudge is what p's stream heard once a nudge sent now has reached it.
func (w *world) streamAfterNudge(t *testing.T, stream *streamWatcher) []*playv1.WatchGameSessionResponse {
	t.Helper()
	n := stream.count()
	must(w.master.play.NudgePlayer(t.Context(), rq(&playv1.NudgePlayerRequest{CampaignId: w.campaign, CharacterId: w.toren.GetId()})))
	for stream.count() == n {
		select {
		case <-stream.more:
		case <-time.After(20 * time.Second):
			t.Fatal("the nudge never reached the stream")
		}
	}
	return stream.since(0)
}

// The one a player's creature holds may be a creature the master hid after the hold: the player's refusal, its detail,
// the log and the stream name nobody hidden. Caio's snake holds the shrub, the master hides it and Caio constricts the
// bandit.
func TestAPlayersRefusedSecondGripNamesNobodyHidden(t *testing.T) {
	rt := constrictTheShrub(t)
	w, ctx := rt.world, t.Context()
	shrub := rt.combatantOf(w.master, "Arbusto")
	needles := []string{shrub.GetId(), shrub.GetLabel()}
	must(w.master.combat.SetCombatantHidden(ctx, rq(&playv1.SetCombatantHiddenRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: shrub.GetId(), IdempotencyKey: newKey(), Hidden: true,
	})))
	stream := w.watchStream(w.caio)
	rt.toTurn("Lobo")
	rt.toTurn(gripSnake)
	seen := map[string]bool{}
	for _, e := range w.logOfPerson(w.caio) {
		seen[e.GetId()] = true
	}

	refusal := w.caio.call(playv1connect.CombatServiceRollAttackProcedure, rt.constrict("Bandido"))
	if refusal.ok() || !bytes.Contains(refusal.body, []byte("already holds")) {
		t.Fatalf("Caio's second Constrict: status %d %s, want the refusal of the limit", refusal.status, refusal.body)
	}
	namesNone(t, needles, "the refusal", string(refusal.body))
	_, err := w.caio.combat.RollAttack(ctx, rq(rt.constrict("Bandido")))
	for _, d := range detailsOf(t, err) {
		namesNone(t, needles, "the error detail", jsonOf(d))
	}
	// the control: the master's warning for the same call does name who is held
	_, err = w.master.combat.RollAttack(ctx, rq(rt.constrict("Bandido")))
	if got := detailsOf(t, err); len(got) != 1 || !strings.Contains(jsonOf(got[0]), shrub.GetId()) {
		t.Fatalf("the master's warning = %v, want it to name the shrub: the rest proves nothing", got)
	}
	options := w.caio.call(playv1connect.CombatServiceGetTurnOptionsProcedure,
		&playv1.GetTurnOptionsRequest{CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[gripSnake]})
	namesNone(t, needles, "Caio's options", string(options.body))
	for _, e := range w.logOfPerson(w.caio) {
		if !seen[e.GetId()] {
			namesNone(t, needles, "a new line of the log", jsonOf(e))
		}
	}
	for _, ev := range w.streamAfterNudge(t, stream) {
		namesNone(t, needles, "the stream", jsonOf(ev))
	}
}

// detailsOf are the decoded details of a refused call.
func detailsOf(t *testing.T, err error) []proto.Message {
	t.Helper()
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok {
		t.Fatalf("error = %v, want a refusal", err)
	}
	var out []proto.Message
	for _, d := range ce.Details() {
		msg, err := d.Value()
		if err != nil {
			t.Fatalf("decode a detail: %v", err)
		}
		out = append(out, msg)
	}
	return out
}
