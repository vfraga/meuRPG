package play

import (
	"context"
	"fmt"
	"slices"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/sessiontell"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// Bringing the dead back (RN-03, SRD 5.1 "Dropping to 0 Hit Points" and Revivify). The master's
// "Reviver" is CharacterService.ReviveCharacter, which asks this package, through
// characters.ReviewHost, to put the character's combatant back in the combat it was in. The spell
// Revivify (revivify.go) does the same through reviveCombatant. A creature that lives again
// keeps its place in the initiative order and acts on its next turn: the SRD has no "no turn
// this round" rule.

// eventCharacterRevived is the log line "O mestre reviveu <name>" (session_event_kinds).
const eventCharacterRevived = "character_revived"

// The events characters.ReviewHost.PublishCharacterEvent names.
const (
	characterChangesRequested = "changes_requested"
	characterResubmitted      = "resubmitted"
	characterRevived          = "revived"
	characterInfusionsChanged = "infusions_changed"
)

// reviveCombatant puts a dead combatant back in the fight where it was in the order, with no
// death save counted, out of the running turn (so it acts on its next one). A player's
// character gets its hit points from the characters module (the caller did it); an NPC gets
// 1 hit point here. The combat is touched.
func (s *Service) reviveCombatant(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	if err := c.q.ReviveCombatant(ctx, who.ID); err != nil {
		return fmt.Errorf("revive the combatant: %w", err)
	}
	if who.Kind != kindPlayer {
		if err := c.q.SetCombatantHitPoints(ctx, playdb.SetCombatantHitPointsParams{
			ID: who.ID, HpCurrent: new(int32(1)), HpTemp: who.HpTemp, Defeated: false,
		}); err != nil {
			return fmt.Errorf("give the creature its hit point: %w", err)
		}
	}
	return touch(ctx, c)
}

// ReviveInCombat implements characters.ReviewHost: the character's combatant in the campaign's
// combat that is not ended, if it is dead there (the master confirmed the death in this combat),
// lives again, inside tx, and the combat's log says "O mestre reviveu <name>". It returns the
// combat's ID, or "" when the character is in none, or is in it but was not defeated (the
// master marked it dead from its page): then the combat only settles, and the caller writes
// the line to the session.
func (s *Service) ReviveInCombat(ctx context.Context, tx pgx.Tx, campaignID, characterID, actorUserID string, at time.Time, t sessiontell.Tell) (string, error) {
	// Dying ended what was on the character; living again brings back none of it (RN-22).
	gone, err := s.queries.WithTx(tx).DeleteCharacterEffectsOfCharacter(ctx, characterID)
	if err != nil {
		return "", fmt.Errorf("clear the old effects of the revived character: %w", err)
	}
	tellOf(t).steps().effectsTold(characterEffects(gone)...)
	if _, _, err := s.vitals.SetEffectArmor(ctx, tx, campaignID, characterID, 0, 0); err != nil && connect.CodeOf(err) != connect.CodeNotFound {
		return "", err
	}
	return s.settleCombatFor(ctx, tx, campaignID, characterID, actorUserID, at, t, true)
}

// SettleCombatOf implements characters.ReviewHost: a change on a character's page settles the open combat it fights in (none:
// nothing happens), so nothing waits for an answer nobody can give. It needs SettlingSight; tx takes the session before the character.
func (s *Service) SettleCombatOf(ctx context.Context, tx pgx.Tx, campaignID, characterID, actorUserID string, at time.Time, t sessiontell.Tell) error {
	_, err := s.settleCombatFor(ctx, tx, campaignID, characterID, actorUserID, at, t, false)
	return err
}

// settleCombatFor is both: with revive, a defeated combatant of the character comes back first and the combat's ID is returned.
func (s *Service) settleCombatFor(ctx context.Context, tx pgx.Tx, campaignID, characterID, actorUserID string, at time.Time, t sessiontell.Tell, revive bool) (string, error) {
	q := s.queries.WithTx(tx)
	session, enc, found, err := openCombatOf(ctx, q, campaignID)
	if err != nil || !found {
		return "", err
	}
	cs, err := q.ListCombatants(ctx, enc.ID)
	if err != nil {
		return "", fmt.Errorf("list the combatants: %w", err)
	}
	if !slices.ContainsFunc(cs, func(x playdb.Combatant) bool { return x.Kind == kindPlayer && x.CharacterID == characterID }) {
		return "", nil
	}
	c, err := s.settlingTx(ctx, combatTx{tx: tx, q: q, session: session, enc: enc, now: at, actorUserID: actorUserID, master: true, hints: tellOf(t).h})
	if err != nil {
		return "", err
	}
	who := defeatedPlayerOf(cs, characterID)
	if !revive || who == nil { // no line in the combat, but what waited for the character may end
		if err := touch(ctx, c); err != nil {
			return "", err
		}
		t.EncounterChanged(enc.ID)
		if err := s.endWhatTheDeadHeld(ctx, c, cs, characterID); err != nil {
			return "", err
		}
		return "", s.settleAndTell(ctx, c)
	}
	if err := s.reviveCombatant(ctx, c, *who); err != nil {
		return "", err
	}
	c.characterID = &characterID
	if err := insertEvent(ctx, c, eventCharacterRevived, &actorUserID, nil, actionEvent{Round: c.enc.Round, Actor: who.ID, Secret: who.Hidden}); err != nil {
		return "", err
	}
	return enc.ID, s.settleAndTell(ctx, c)
}

// endWhatTheDeadHeld ends, when the character's combatant is dead and still in the order (the master marked it dead from its
// page), what a death ends (SRD 5.1): the concentration, as at 0 hit points, and the effects, as ConfirmDeath does. The settle
// that follows closes its saving throws (reaction.Facts.Dead).
func (s *Service) endWhatTheDeadHeld(ctx context.Context, c *combatTx, cs []playdb.Combatant, characterID string) error {
	i := slices.IndexFunc(cs, func(x playdb.Combatant) bool {
		return x.Kind == kindPlayer && x.CharacterID == characterID && !x.Defeated
	})
	if i < 0 {
		return nil
	}
	who := cs[i]
	if dead, err := s.isDead(ctx, c.tx, c.session.CampaignID, who); err != nil || !dead {
		return err
	}
	if who.ConcentrationSpell != nil {
		if err := s.endConcentrationAtZero(ctx, c, who, ""); err != nil {
			return err
		}
	}
	now, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	return s.endEffectsOfTheDead(ctx, c, now, who)
}

// defeatedPlayerOf is the combatant of the character in cs when it is defeated, the last
// one when several match; nil otherwise.
func defeatedPlayerOf(cs []playdb.Combatant, characterID string) *playdb.Combatant {
	for _, x := range slices.Backward(cs) {
		if x.Kind == kindPlayer && x.CharacterID == characterID && x.Defeated {
			return &x
		}
	}
	return nil
}

// PublishCharacterEvent implements characters.ReviewHost: the hint that a pending character's
// review changed (to the master and the owner), or that a dead character lives again (the same,
// and the vitals, which everyone in the session reads). It carries no reason (RN-10). Call it
// after the commit.
func (s *Service) PublishCharacterEvent(ctx context.Context, campaignID, ownerUserID, characterID, event string) {
	s.tellCharacterEvent(ctx, s.sayNow, campaignID, ownerUserID, characterID, event)
}

// tellCharacterEvent is PublishCharacterEvent through say: an after-commit step of Service.tx tells it with the session's number.
func (s *Service) tellCharacterEvent(ctx context.Context, say sayFn, campaignID, ownerUserID, characterID, event string) {
	var msg *playv1.WatchGameSessionResponse
	switch event {
	case characterChangesRequested:
		msg = &playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_CharacterChangesRequested_{
			CharacterChangesRequested: &playv1.WatchGameSessionResponse_CharacterChangesRequested{CharacterId: characterID},
		}}
	case characterResubmitted:
		msg = &playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_CharacterResubmitted_{
			CharacterResubmitted: &playv1.WatchGameSessionResponse_CharacterResubmitted{CharacterId: characterID},
		}}
	case characterRevived:
		msg = &playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_CharacterRevived_{
			CharacterRevived: &playv1.WatchGameSessionResponse_CharacterRevived{CharacterId: characterID},
		}}
		if v, err := s.vitals.GetVitals(ctx, campaignID, characterID); err == nil {
			say(campaignID, vitalsHint(v))
		}
	case characterInfusionsChanged:
		msg = &playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_CharacterInfusionsChanged_{
			CharacterInfusionsChanged: &playv1.WatchGameSessionResponse_CharacterInfusionsChanged{CharacterId: characterID},
		}}
	default:
		return
	}
	say(campaignID, live.Event{Audience: live.Audience{Master: true, UserID: ownerUserID}, Message: msg})
}
