package play

import (
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A hit with no damage is a hit: the reactions to it are asked, and what follows it comes once it stands (#1034).
// These tests need the database (MEURPG_TEST_DATABASE_URL).

const rugSmother = "monster:rug-of-smothering#smother"

// shieldWaits is the pending damage id of the only Shield prompt the master reads.
func (a *armed) shieldWaits(t *testing.T) string {
	t.Helper()
	prompts := a.get(t, a.master).GetReactionPrompts()
	if len(prompts) != 1 {
		t.Fatalf("Shield prompts = %v, want one", prompts)
	}
	return prompts[0].GetPendingDamageId()
}

// wantEmptyHit checks the status of the only pending damage row, and that nobody reads a damage to roll or to apply.
func (a *armed) wantEmptyHit(t *testing.T, e *playv1.Encounter, who, status string) {
	t.Helper()
	var got string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT status FROM pending_damages WHERE encounter_id = $1`, e.GetId()).Scan(&got); err != nil {
		t.Fatalf("read the hit: %v", err)
	}
	if got != status {
		t.Errorf("the hit's row = %s, want %s", got, status)
	}
	if open := a.mustOptions(t, a.master, a.get(t, a.master), who).GetPendingDamages(); len(open) != 0 {
		t.Errorf("the master reads damage to roll: %v", open)
	}
}

func (a *armed) creatureOffers(t *testing.T) []*playv1.HitRiderOffer {
	t.Helper()
	return ridersOfKind(a.get(t, a.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE)
}

// offerPending is the pending damage the only creature offer is tied to.
func (a *armed) offerPending(t *testing.T) string {
	t.Helper()
	var id string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT coalesce(pending_id::text, '') FROM hit_riders WHERE kind = $1`, riderCreature).Scan(&id); err != nil {
		t.Fatalf("read the offer: %v", err)
	}
	return id
}

// tendrilOnPensantus is the roper's tendril hitting the wizard, whose Shield would stop it (total 15, AC 12).
func tendrilOnPensantus(t *testing.T) (*armed, *playv1.Encounter, string, string) {
	t.Helper()
	a, e, who := creatureFight(t, true, "monster:roper", false)
	res := a.mustAttack(t, a.master, e, who, roperTendril, "Pensantus", d20(8))
	if res.GetPendingDamage() != nil {
		t.Errorf("the attack answers a damage: %v", res.GetPendingDamage())
	}
	pending := a.shieldWaits(t)
	return a, e, who, pending
}

func TestEmptyHit_ShieldThatStopsItLeavesNothing(t *testing.T) {
	t.Parallel()
	a, e, who, pending := tendrilOnPensantus(t)
	a.wantEmptyHit(t, e, who, pendingAwaitingReaction)
	if got := a.creatureOffers(t); len(got) != 0 {
		t.Errorf("offers while Shield is asked = %v", got)
	}
	res, err := a.useReaction(t, a.ana, e, pending, slotOfLevel(1))
	if err != nil {
		t.Fatalf("UseReaction() error = %v", err)
	}
	if res.GetOutcome() != playv1.ReactionOutcome_REACTION_OUTCOME_STOPPED {
		t.Errorf("outcome = %v, want stopped", res.GetOutcome())
	}
	a.wantEmptyHit(t, e, who, pendingDiscarded)
	if got := a.creatureOffers(t); len(got) != 0 {
		t.Errorf("offers after Shield = %v", got)
	}
}

func TestEmptyHit_APassedShieldBringsTheOffer(t *testing.T) {
	t.Parallel()
	a, e, who, pending := tendrilOnPensantus(t)
	if _, err := a.declineReaction(t, a.ana, e, pending); err != nil {
		t.Fatalf("DeclineReaction() error = %v", err)
	}
	a.wantEmptyHit(t, e, who, pendingApplied)
	offers := a.creatureOffers(t)
	if len(offers) != 1 || a.offerPending(t) != pending {
		t.Errorf("offers = %v, want one on %s", offers, pending)
	}
}

func TestEmptyHit_WithNobodyToAnswerTheOfferComesAtOnce(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, true, "monster:roper", false)
	before := a.vitals(t, a.toren).GetHitPointsCurrent()
	a.mustAttack(t, a.master, e, who, roperTendril, "Toren", d20(19))
	a.wantEmptyHit(t, e, who, pendingApplied)
	if got := a.creatureOffers(t); len(got) != 1 || a.offerPending(t) == "" {
		t.Errorf("offers = %v, want one tied to the hit", got)
	}
	if after := a.vitals(t, a.toren).GetHitPointsCurrent(); after != before {
		t.Errorf("Toren's hit points = %d, want %d", after, before)
	}
}

func TestEmptyHit_AHoldTakenPastTheReachStays(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, false, "monster:rug-of-smothering", false) // Toren 10 ft away, the reach is 5
	a.mustAttack(t, a.master, e, who, rugSmother, "Toren", func(r *playv1.RollAttackRequest) {
		d20(19)(r)
		r.ConfirmedRules = []playv1.MasterRule{ruleReach}
	})
	offers := a.creatureOffers(t)
	if len(offers) != 1 {
		t.Fatalf("offers = %v, want the smother's", offers)
	}
	if _, err := a.useRider(t, a.master, e, offers[0].GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY); err != nil {
		t.Fatalf("UseHitRider(apply) error = %v", err)
	}
	var taken int32
	if err := a.h.pool.QueryRow(t.Context(), `SELECT taken_ft FROM combat_holds WHERE grappled_id = $1`, a.id(t, "Toren")).Scan(&taken); err != nil {
		t.Fatalf("read the hold: %v", err)
	}
	if taken != 10 {
		t.Errorf("taken_ft = %d, want 10", taken)
	}
}

// The undo takes back all of the hit in each state.
func TestEmptyHit_UndoWhileShieldIsAsked(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, true, "monster:roper", false)
	newUndoWatch(t, a).run(t, "a hit that waits", nil, func() { a.mustAttack(t, a.master, e, who, roperTendril, "Pensantus", d20(8)) })
}

func TestEmptyHit_UndoOfAPassedShield(t *testing.T) {
	t.Parallel()
	a, e, _, pending := tendrilOnPensantus(t)
	newUndoWatch(t, a).run(t, "a Shield passed", nil, func() {
		if _, err := a.declineReaction(t, a.ana, e, pending); err != nil {
			t.Fatalf("DeclineReaction() error = %v", err)
		}
	})
}

func TestEmptyHit_UndoOfAShieldThatStopped(t *testing.T) {
	t.Parallel()
	a, e, _, pending := tendrilOnPensantus(t)
	newUndoWatch(t, a).run(t, "a Shield used", nil, func() {
		if _, err := a.useReaction(t, a.ana, e, pending, slotOfLevel(1)); err != nil {
			t.Fatalf("UseReaction() error = %v", err)
		}
	})
}

// A beast form's attack with no damage takes the same road: the hit's row closes by itself.
func TestEmptyHit_ABeastFormsWeb(t *testing.T) {
	t.Parallel()
	a, e := shapedFight(t, 8, "monster:giant-spider", true, nil)
	res := a.mustAttack(t, a.bia, e, "Sálvia", spiderWeb, banditLabel, d20(19))
	if res.GetPendingDamage() != nil {
		t.Errorf("the web answers a damage: %v", res.GetPendingDamage())
	}
	a.wantEmptyHit(t, e, "Sálvia", pendingApplied)
}

// wantPlainLine requires one attack among what the reader's log says: a hit, and nothing of a damage.
func wantPlainLine(t *testing.T, reader string, log []*playv1.CombatLogEntry) {
	t.Helper()
	var lines []*playv1.CombatLogEntry
	for _, entry := range log {
		if entry.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK {
			lines = append(lines, entry)
		}
	}
	if len(lines) != 1 {
		t.Errorf("%s reads the attack lines %v, want one", reader, lines)
		return
	}
	if got := lines[0].GetOutcome(); got != playv1.AttackOutcome_ATTACK_OUTCOME_HIT {
		t.Errorf("%s reads the outcome %v, want a hit", reader, got)
	}
	if got := lines[0].GetDamage(); got != nil {
		t.Errorf("%s reads a damage on a hit with none: %v", reader, got)
	}
}

// wantPlainHit requires the line of the only attack to say the hit and nothing of a damage, for each reader, and the table screen
// to say the same. The table screen shows the combat.
func (a *armed) wantPlainHit(t *testing.T, e *playv1.Encounter, when string, readers map[string]*user) {
	t.Helper()
	for who, u := range readers {
		wantPlainLine(t, when+", "+who, a.logEntries(t, u, e))
	}
	var shown []string
	for _, line := range a.mustGetScreen(t).GetStage().GetCombat().GetLog() {
		if strings.Contains(line, " atacou ") {
			shown = append(shown, line)
		}
	}
	if len(shown) != 1 || !strings.HasSuffix(shown[0], ": acertou") {
		t.Errorf("%s, the table screen reads %q, want one hit and nothing of a damage", when, shown)
	}
}

// showCombat puts the combat on the table screen.
func (a *armed) showCombat(t *testing.T) {
	t.Helper()
	if _, err := a.setScreen(a.master, 0, false, kCombat); err != nil {
		t.Fatalf("SetTableScreen() error = %v", err)
	}
}

func TestEmptyHit_TheLineWhileShieldIsAskedAndAfterItPasses(t *testing.T) {
	t.Parallel()
	a, e, _, pending := tendrilOnPensantus(t)
	a.showCombat(t)
	readers := map[string]*user{"the master": a.master, "the target's player": a.ana, "another player": a.caio}
	a.wantPlainHit(t, e, "Shield asked", readers)
	if _, err := a.declineReaction(t, a.ana, e, pending); err != nil {
		t.Fatalf("DeclineReaction() error = %v", err)
	}
	a.wantPlainHit(t, e, "Shield passed", readers)
}

func TestEmptyHit_TheLineWithNobodyToAnswer(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, true, "monster:roper", false)
	a.showCombat(t)
	a.mustAttack(t, a.master, e, who, roperTendril, "Toren", d20(19))
	a.wantPlainHit(t, e, "with no reaction", map[string]*user{"the master": a.master, "the target's player": a.caio, "another player": a.ana})
}

func TestEmptyHit_TheLineOfAPlayersWeb(t *testing.T) {
	t.Parallel()
	a, e := shapedFight(t, 8, "monster:giant-spider", true, nil)
	a.showCombat(t)
	a.mustAttack(t, a.bia, e, "Sálvia", spiderWeb, banditLabel, d20(19))
	a.wantPlainHit(t, e, "a druid's web", map[string]*user{"the master": a.master, "the druid's player": a.bia, "another player": a.caio})
}
