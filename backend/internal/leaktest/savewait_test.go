package leaktest

import (
	"errors"
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A creature the roller's player sees and another player does not (RN-10, the fog with each player's own eyes): the save its
// damage asks holds the turn, the roller reads the wait, and the other player reads none. What that player is refused
// meanwhile names nobody.

// sharedTurn puts Pensantus and Toren at one initiative and passes turns until theirs, which they share.
func (w *world) sharedTurn() {
	w.t.Helper()
	ctx := w.t.Context()
	ids := []string{w.combatant(w.pens).GetId(), w.combatant(w.toren).GetId()}
	if _, err := w.pool.Exec(ctx, `UPDATE combatants SET initiative = 40 WHERE id = ANY($1::uuid[])`, ids); err != nil {
		w.t.Fatal(err)
	}
	for range 40 {
		cur := must(w.master.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
		if slices.Contains(ids, cur.GetCurrentCombatantId()) {
			w.encounter = cur
			return
		}
		w.deathSaveDue(cur)
		must(w.master.combat.EndTurn(ctx, rq(&playv1.EndTurnRequest{CampaignId: w.campaign, EncounterId: cur.GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound()})))
	}
	w.t.Fatal("the players' turn never came")
}

func TestRN10_TheWaitForASaveOfACreatureOnePlayerDoesNotSee(t *testing.T) {
	w := newWorld(t)
	ctx := t.Context()
	w.ownEyes()
	sheet := w.fullSheet("class:wizard", "race:human", 1)
	sheet.GetFull().WeaponKeys = []string{"equipment:dagger"}
	must(w.master.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: w.toren.GetId(), Revision: w.toren.GetRevision(), Name: w.toren.GetName(), Sheet: sheet,
	})))
	npc := w.combatant(w.seenNPC)
	w.setHidden(npc, false)
	if _, err := w.pool.Exec(ctx, `UPDATE combatants SET concentration_spell = 'spell:web' WHERE id = $1`, npc.GetId()); err != nil {
		t.Fatal(err)
	}
	w.sharedTurn()
	toren, pens := w.combatant(w.toren), w.combatant(w.pens)
	(&hintTable{world: w}).setHitPoints(w.pens.GetId(), 5)
	w.placeForced(w.master, w.encounter.GetId(), placement{pens.GetId(), 5, 8}, placement{toren.GetId(), alsoOut[0], alsoOut[1]}, placement{npc.GetId(), outOfSight[0], outOfSight[1]})

	hit := must(w.caio.combat.RollAttack(ctx, rq(&playv1.RollAttackRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), AttackerId: toren.GetId(), AttackKey: "equipment:dagger", TargetId: npc.GetId(),
		IdempotencyKey: newKey(), Roll: &playv1.RollAttackRequest_D20Face{D20Face: 20}, // a 20 hits whatever the armor class
	})))
	must(w.caio.combat.RollDamage(ctx, rq(&playv1.RollDamageRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), PendingDamageId: hit.GetPendingDamage().GetId(), IdempotencyKey: newKey(),
		Roll: &playv1.RollDamageRequest_RollInApp{RollInApp: true},
	})))

	read := func(p *person) *playv1.Encounter {
		return must(p.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
	}
	if got := read(w.caio).GetReactionWait().GetTitlePt(); got != "Esperando o mestre" {
		t.Errorf("the roller's wait = %q, want the master awaited", got)
	}
	if got := read(w.ana).GetReactionWait(); got != nil {
		t.Errorf("the other player's wait = %v, want none", got)
	}
	if read(w.master).GetReactionWait() == nil {
		t.Error("the master reads no wait")
	}
	_, err := w.ana.combat.TakeAction(ctx, rq(&playv1.TakeActionRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: pens.GetId(), ActionKey: "standard:dodge", IdempotencyKey: newKey()}))
	wantSaveRefusal(t, err)
}

// wantSaveRefusal checks the whole refusal of an action while a concentration save waits: its words and its reason.
func wantSaveRefusal(t *testing.T, err error) {
	t.Helper()
	wantRefusal(t, err, "a concentration save waits for its answer", playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CONCENTRATION_SAVE_PENDING)
}

// wantRefusal checks a refusal of the combat: its code, its words and its reason.
func wantRefusal(t *testing.T, err error, words string, reason playv1.EncounterBlockedReason) {
	t.Helper()
	var refused *connect.Error
	if !errors.As(err, &refused) || refused.Code() != connect.CodeFailedPrecondition || refused.Message() != words {
		t.Fatalf("the refusal = %v, want a failed precondition %q", err, words)
	}
	for _, d := range refused.Details() {
		v, err := d.Value()
		if err != nil {
			t.Fatal(err)
		}
		if b, ok := v.(*playv1.EncounterBlocked); ok && b.GetReason() == reason {
			return
		}
	}
	t.Errorf("the refusal = %v, want the reason %v", err, reason)
}
