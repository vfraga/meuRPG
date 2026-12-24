package play

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/heldmsg"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// The one way to drop a held roll. A spend of the Inspiration deletes the character's row and the hold remembers it
// (inspiration_holds.favor_spent); a hold dropped before it is answered is a roll that never happens, with no event to undo, so the
// Inspiration is lost unless it is given back here. Every delete of inspiration_holds goes through this file, before the row is
// gone: the generated Delete* queries are called nowhere else, and no path may rely on the foreign key's cascade (combatants and
// encounters delete their holds by it), so a path that deletes a combatant calls forgetHoldsOf first (archtest).

// favorBackOfRoll gives the Inspiration a roll spent back when the roll is gone (its undo, a held roll forgotten) and closes as kept
// the refund prompt of that spend. When the master already answered that prompt "Devolver", the Inspiration was given back once: it is not
// given again (the character may have passed it away or spent it since), and the prompt keeps its answer. promptID is the prompt the spend
// opened, which the roll's event or its hold remembers (never found by a key, which two spends can share); empty when the spend opened none,
// and then there is nothing to read or to close and the give-back is unconditional.
func favorBackOfRoll(ctx context.Context, q *playdb.Queries, campaignID, characterID, promptID string) error {
	if promptID != "" {
		prompt, err := q.GetFavorRefundPrompt(ctx, playdb.GetFavorRefundPromptParams{ID: promptID, CampaignID: campaignID})
		switch {
		case errors.Is(err, pgx.ErrNoRows): // the prompt is gone: there is no answer to honor
		case err != nil:
			return fmt.Errorf("read the refund of the roll: %w", err)
		case prompt.Status == refundReturned:
			return nil
		}
	}
	if err := favorGiveBack(ctx, q, campaignID, characterID); err != nil {
		return err
	}
	return keepRefundOfRoll(ctx, q, campaignID, promptID)
}

// keepRefundOfRoll closes as kept the refund prompt of a roll that is gone: the Inspiration went back with the roll, so the master's
// question has no spend left to refund. No event is written for it: the roll's own undo is the record, and the transaction that drops the
// roll moves the session's number. Only that prompt closes, so another roll's of the same character, even under the same key, stays.
func keepRefundOfRoll(ctx context.Context, q *playdb.Queries, campaignID, promptID string) error {
	if promptID == "" {
		return nil
	}
	if _, err := q.KeepFavorRefundPrompt(ctx, playdb.KeepFavorRefundPromptParams{ID: promptID, CampaignID: campaignID}); err != nil {
		return fmt.Errorf("keep the refund question of the roll: %w", err)
	}
	return nil
}

// refundSpentFavor is the master's refund of an Inspiration a roll spent for nothing (favor_refund.go): the one other way the row is given
// back. The roller must have none now: one that has it (the spend was given back already by the roll's undo, or the master granted another)
// answers ALREADY_HAS, so a spend is never refunded twice and the one-row rule is never the silent reason.
func refundSpentFavor(ctx context.Context, q *playdb.Queries, campaignID, characterID string) error {
	if _, err := q.InsertCharacterFavor(ctx, playdb.InsertCharacterFavorParams{CharacterID: characterID, CampaignID: campaignID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return favorBlocked(playv1.FavorBlockedReason_FAVOR_BLOCKED_REASON_ALREADY_HAS, "the character has the inspiration: there is nothing to give back")
		}
		return fmt.Errorf("give the character's inspiration back: %w", err)
	}
	return nil
}

// dropped is what follows every delete of a held roll. The Inspiration spent on a roll dropped before it was answered goes back, since no
// roll event exists for that spend, and the refund prompt it opened closes as kept. The master and the roll's readers are told, through
// the change's transaction, that the questions changed. A change with no hints has nothing to tell them through: the drop stands, and an
// error is logged unless the path says it has nobody to tell by design (gateEnv.untold).
func dropped(ctx context.Context, env gateEnv, r playdb.DeleteInspirationHoldRow) error {
	if r.UnsettledFavor && r.CharacterID != "" {
		if err := favorBackOfRoll(ctx, env.q, r.CampaignID, r.CharacterID, deref(r.FavorPromptID)); err != nil {
			return err
		}
	}
	if r.Unanswered && r.WindowHold {
		if err := endCutWait(ctx, env, r); err != nil {
			return err
		}
	}
	if env.h == nil {
		if !env.untold {
			cmp.Or(env.log, slog.Default()).ErrorContext(ctx, "play: a held roll was dropped with nobody to tell", "campaign_id", r.CampaignID)
		}
		return nil
	}
	return env.heldRowChanged(ctx, heldRoll{CampaignID: r.CampaignID, CharacterID: r.CharacterID, UserID: r.UserID, CombatantID: deref(r.CombatantID), EncounterID: deref(r.EncounterID)})
}

// endCutWait writes the event that ends the wait of the Cutting Words lines of a window's roll forgotten with no answer: secret,
// with the group of the cut and nothing of the roll. A roll no die came off writes none, and neither does a campaign with no open
// session, whose end ended its combat and every line with it. It is written beside the change's own event, straight to the session,
// so that the change's stamp, lines and riders stay as they are; the transaction holds the session's row lock.
func endCutWait(ctx context.Context, env gateEnv, r playdb.DeleteInspirationHoldRow) error {
	session, err := env.q.GetOpenGameSession(ctx, r.CampaignID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the open session: %w", err)
	}
	held, group, err := heldEventOf(ctx, env.q, session.ID, r.IdempotencyKey)
	if err != nil || group == "" {
		return err
	}
	_, err = writeCutEnd(ctx, env, session.ID, r.EncounterID, group, held.Round)
	return err
}

// writeCutEnd writes that event for the group of a combat, when a die came off its roll; it says whether it did.
func writeCutEnd(ctx context.Context, env gateEnv, sessionID string, encounterID *string, group string, round int32) (bool, error) {
	// The answers say a die came off: the windows go with a bard who leaves the combat.
	cut, err := env.q.HasAskedCut(ctx, playdb.HasAskedCutParams{EncounterID: encounterID, GroupID: group})
	if err != nil {
		return false, fmt.Errorf("find the cut of a held roll: %w", err)
	}
	if !cut {
		return false, nil
	}
	body, err := json.Marshal(actionEvent{Round: round, Secret: true, Fogged: true, Reaction: &reactionEvent{Kind: reactionHeldDropped, Group: group}})
	if err != nil {
		return false, fmt.Errorf("encode the drop of a held roll: %w", err)
	}
	seq, err := env.q.NextSessionEventSeq(ctx, sessionID)
	if err != nil {
		return false, fmt.Errorf("next event number: %w", err)
	}
	_, err = insertSessionEvent(ctx, env.q, playdb.InsertSessionEventParams{
		GameSessionID: sessionID, Seq: seq, Kind: eventHeldRollDropped, Payload: body, CreatedAt: env.now, EncounterID: encounterID,
	})
	return true, err
}

// endCutsOfRoller is endCutWait for a roller that leaves the combat while its cut action waits for windows, with no question of
// it: the lines stop waiting, the windows still open close and the action is dropped, so no replay writes a second drop.
func endCutsOfRoller(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	holds, err := c.q.ListHeldReactionHolds(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the held actions: %w", err)
	}
	for _, h := range holds {
		if h.ActorID != who.ID {
			continue
		}
		cut, err := writeCutEnd(ctx, combatGate(c), c.session.ID, &c.enc.ID, h.GroupID, c.enc.Round)
		if err != nil {
			return err
		}
		if !cut {
			continue
		}
		if err := dropHeldAction(ctx, c, h); err != nil {
			return err
		}
	}
	return nil
}

// dropHeldAction closes the open windows of a held action and marks it dropped.
func dropHeldAction(ctx context.Context, c *combatTx, h playdb.ReactionHold) error {
	open, err := openWindowsOf(ctx, c)
	if err != nil {
		return err
	}
	for _, w := range open {
		if w.GroupID != h.GroupID {
			continue
		}
		if _, err := c.svc.closeWindow(ctx, c, w, windowClosed, reaction.ReasonTriggerGone, windowOutcome{}, c.lastAnswered); err != nil {
			return err
		}
	}
	if err := c.q.SetReactionHoldState(ctx, playdb.SetReactionHoldStateParams{ID: h.ID, State: "dropped"}); err != nil {
		return fmt.Errorf("drop a held action: %w", err)
	}
	return nil
}

// forgetHoldsOf drops every held roll of an owner (a combatant, or a character outside a combat), giving back the Inspiration the
// unanswered ones spent. The owner's query also drops the character's holds outside any combat (combatant_id IS NULL) when its combatant
// leaves or the combat ends: those are refunded the same way.
func forgetHoldsOf(ctx context.Context, env gateEnv, owner holdOwner) error {
	rows, err := env.q.DeleteInspirationHoldsOf(ctx, playdb.DeleteInspirationHoldsOfParams(owner))
	if err != nil {
		return fmt.Errorf("delete the held rolls: %w", err)
	}
	for _, r := range rows {
		if err := dropped(ctx, env, playdb.DeleteInspirationHoldRow(r)); err != nil {
			return err
		}
	}
	return nil
}

// deleteCombatant is the one function that deletes a combatant's row (archtest keeps the generated DeleteCombatant here). The foreign key
// would delete the combatant's held rolls and the Inspiration they spent with them, so they are forgotten first, with their refund.
func deleteCombatant(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	if err := forgetHoldsOf(ctx, combatGate(c), holdOwnerOfCombatant(who)); err != nil {
		return fmt.Errorf("forget the held rolls: %w", err)
	}
	if err := endCutsOfRoller(ctx, c, who); err != nil {
		return err
	}
	if err := c.q.KeepAnsweredWindowsOfLeaver(ctx, who.ID); err != nil { // the foreign key would delete what came off a held roll
		return fmt.Errorf("keep the answered windows: %w", err)
	}
	if err := landRiders(ctx, c.q, who.ID); err != nil { // the foreign key is about to take a mount's rider off it
		return err
	}
	if err := c.q.DeleteCombatant(ctx, who.ID); err != nil {
		return fmt.Errorf("delete the combatant: %w", err)
	}
	return nil
}

// forgetHold drops one held roll (the gate's: a question gone stale), giving back the Inspiration it spent when it was not answered.
func forgetHold(ctx context.Context, env gateEnv, id string) error {
	rows, err := env.q.DeleteInspirationHold(ctx, id)
	if err != nil {
		return fmt.Errorf("delete the held roll: %w", err)
	}
	for _, r := range rows {
		if err := dropped(ctx, env, r); err != nil {
			return err
		}
	}
	return nil
}

// pruneQuestions forgets every open question of the combat that waits for nothing any more (heldmsg.Waits), giving back the
// Inspiration it spent. It runs at the end of every settling of a combat.
func (s *Service) pruneQuestions(ctx context.Context, c *combatTx) error {
	open, cs, err := questionsOf(ctx, c)
	if err != nil || len(open) == 0 {
		return err
	}
	scene, err := s.sceneOf(ctx, c, cs, open)
	if err != nil {
		return err
	}
	for _, h := range open {
		scene.ByMaster = slices.ContainsFunc(cs, func(x playdb.Combatant) bool {
			return x.ID == deref(h.CombatantID) && conv.OrZero(x.UserID) != h.UserID
		})
		if waits, _ := heldmsg.Waits(h.Kind, h.Request, deref(h.CombatantID), scene); !waits {
			if err := forgetHold(ctx, combatGate(c), h.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// questionsOf lists the open questions of the combat c.enc, with its combatants when there is one: the rolls held in it, and the
// initiative of its players' characters, whose hold names no combat.
func questionsOf(ctx context.Context, c *combatTx) ([]playdb.InspirationHold, []playdb.Combatant, error) {
	if c.enc.ID == "" {
		return nil, nil, nil
	}
	open, err := c.q.ListOpenInspirationHoldsOfCampaign(ctx, c.session.CampaignID)
	if err != nil || len(open) == 0 {
		if err != nil {
			return nil, nil, fmt.Errorf("list the held rolls: %w", err)
		}
		return nil, nil, nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	return slices.DeleteFunc(open, func(h playdb.InspirationHold) bool {
		if h.EncounterID != nil {
			return *h.EncounterID != c.enc.ID
		}
		return heldKind(h.Kind) != heldInitiative ||
			!slices.ContainsFunc(cs, func(x playdb.Combatant) bool { return x.Kind == kindPlayer && x.CharacterID == h.CharacterID })
	}), cs, nil
}

// sceneOf is the combat as the questions read it. The hit points are read of the rollers alone.
func (s *Service) sceneOf(ctx context.Context, c *combatTx, cs []playdb.Combatant, open []playdb.InspirationHold) (heldmsg.Scene, error) {
	scene := heldmsg.Scene{Status: c.enc.Status, Fighters: map[string]heldmsg.Fighter{}}
	offers, err := c.q.ListPendingOpportunityOffers(ctx, c.enc.ID)
	if err != nil {
		return scene, fmt.Errorf("list the opportunity offers: %w", err)
	}
	for _, o := range offers {
		scene.Offers = append(scene.Offers, o.ID)
	}
	windows, err := openWindowsOf(ctx, c)
	if err != nil {
		return scene, err
	}
	for _, w := range windows {
		t := windowTriggerOf(w)
		scene.Windows = append(scene.Windows, heldmsg.Window{ID: w.ID, Kind: w.Kind, Reactor: conv.OrZero(w.ReactorID), Contest: t.Contest, Key: t.Key, MasterOnly: t.Handed || t.Hidden || t.Quiet})
	}
	grapples, err := c.q.ListHolds(ctx, c.enc.ID)
	if err != nil {
		return scene, fmt.Errorf("list the holds: %w", err)
	}
	for _, x := range cs {
		f := heldmsg.Fighter{Defeated: x.Defeated, InTurn: actsNow(c.enc, x), CannotAct: cannotActCode(x) != rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED, Unrolled: x.Initiative == nil}
		f.Grappled = slices.ContainsFunc(grapples, func(h playdb.CombatHold) bool { return h.GrappledID == x.ID })
		if slices.ContainsFunc(open, func(h playdb.InspirationHold) bool { return deref(h.CombatantID) == x.ID }) {
			if f.Down, f.Dying, err = s.fallenOf(ctx, c, x); err != nil {
				return scene, err
			}
		}
		scene.Fighters[x.ID] = f
	}
	return scene, nil
}

// fallenOf says whether a combatant is down, and dying: down, not stable and not dead, so it owes death saving throws.
func (s *Service) fallenOf(ctx context.Context, c *combatTx, x playdb.Combatant) (down, dying bool, err error) {
	down, err = s.isDown(ctx, c.tx, c.session.CampaignID, x)
	if err != nil || !down || x.DeathSuccesses >= combat.DeathSaveGoal {
		return down, false, err
	}
	dead, err := s.isDead(ctx, c.tx, c.session.CampaignID, x)
	return down, !dead, err
}

// forgetStaleHoldsOf drops the held rolls of a roller that went stale (heldRoll.stale), giving back what the unanswered ones spent. The
// roller is read where it is (its combatant and the round, or the die its character holds); a hold that still waits stays.
func (s *Service) forgetStaleHoldsOf(ctx context.Context, env gateEnv, r heldRoller) error {
	st, err := s.rollerStateOf(ctx, env, r)
	if err != nil {
		return err
	}
	stores := env.stores()
	open, err := stores.openOf(ctx, r.in(st))
	if err != nil {
		return err
	}
	for _, h := range open {
		if h.stale(st) {
			if err := stores.forget(ctx, h); err != nil {
				return fmt.Errorf("forget the old held roll: %w", err)
			}
		}
	}
	return nil
}

// forgetOrphanHolds drops the held rolls of the campaign that wait for a Bardic Inspiration die that ran out, giving back the
// Inspiration they spent.
func forgetOrphanHolds(ctx context.Context, env gateEnv, campaignID string) error {
	rows, err := env.q.DeleteOrphanInspirationHolds(ctx, campaignID)
	if err != nil {
		return fmt.Errorf("forget the rolls that waited for a die that ran out: %w", err)
	}
	for _, r := range rows {
		if err := dropped(ctx, env, playdb.DeleteInspirationHoldRow(r)); err != nil {
			return err
		}
	}
	return nil
}
