package characters

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/platform/logging"
	"github.com/PuraFome/meuRPG/backend/internal/platform/names"
	"github.com/PuraFome/meuRPG/backend/internal/platform/sessiontell"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

// "Pedir ajustes" (RN-15, MR-024).
//
// The master cannot only approve or reject a pending character (a rejection deletes
// it): he can send it back with a reason. The character stays PENDING, its player edits
// it and sends it again, and the master may approve or reject at any moment. The
// state of the request is a row of character_reviews; no row means REVIEW_AWAITING.
//
// The reason is free text of the master about the player, so it is personal data of the
// player (docs/privacy.md): only the master and the owning player read it, no log line
// carries it (only its length), and it is deleted when the character is approved or
// rejected and, by the table's foreign keys, when the character, the campaign or the
// player's account is deleted. After the resubmission it stays for the master's history
// until one of those.

// MaxReviewReasonLength is the longest reason, in characters.
const MaxReviewReasonLength = 500

// The database's values for character_reviews.status.
const (
	reviewChangesRequested = "changes_requested"
	reviewResubmitted      = "resubmitted"
)

// The events ReviewHost.PublishCharacterEvent tells the streams: the master asked for changes,
// the owner sent the character again, a dead character lives again. They are strings so that
// package play, which implements the interface, needs no import of this one.
const (
	hintChangesRequested = "changes_requested"
	hintResubmitted      = "resubmitted"
	hintRevived          = "revived"
	// hintInfusionsChanged: the infusions of a character changed (a content-free hint to the master and the owner).
	hintInfusionsChanged = "infusions_changed"
)

// reviewToProto is a review row as the master and the owner read it.
func reviewToProto(r charactersdb.CharacterReview) *charactersv1.CharacterReview {
	out := &charactersv1.CharacterReview{
		Status:      charactersv1.Review_REVIEW_CHANGES_REQUESTED,
		Reason:      r.Reason,
		RequestedAt: timestamppb.New(r.RequestedAt),
	}
	if r.Status == reviewResubmitted {
		out.Status = charactersv1.Review_REVIEW_RESUBMITTED
	}
	if r.ResubmittedAt != nil {
		out.ResubmittedAt = timestamppb.New(*r.ResubmittedAt)
	}
	return out
}

// reviewStatusToProto is the status alone, which is all a list carries.
func reviewStatusToProto(status string) charactersv1.Review {
	switch status {
	case reviewChangesRequested:
		return charactersv1.Review_REVIEW_CHANGES_REQUESTED
	case reviewResubmitted:
		return charactersv1.Review_REVIEW_RESUBMITTED
	}
	return charactersv1.Review_REVIEW_AWAITING
}

// mayReadReview says whether the caller is the master or the character's owner: the only
// ones who read the review (RN-10).
func mayReadReview(m authz.Membership, row charactersdb.Character) bool {
	if isMaster(m) {
		return true
	}
	return row.PlayerUserID != nil && *row.PlayerUserID == m.UserID
}

// fillReview sets what a pending character carries for the master and the owner: the review
// (REVIEW_AWAITING when the master asked nothing) and whether the owner may send it again.
// Everyone else, and any other character, gets nothing. It reads outside a transaction.
func (s *Service) fillReview(ctx context.Context, c *charactersv1.Character, row charactersdb.Character, m authz.Membership) error {
	if row.Kind != kindPlayer || row.Status != statusPending || !mayReadReview(m, row) {
		return nil
	}
	r, err := s.queries.GetCharacterReview(ctx, row.ID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		c.Review = &charactersv1.CharacterReview{Status: charactersv1.Review_REVIEW_AWAITING}
		return nil
	case err != nil:
		return wrap("read the review", err)
	}
	c.Review = reviewToProto(r)
	c.CanResubmit = !isMaster(m) && r.Status == reviewChangesRequested
	return nil
}

// requiredKey checks the idempotency key of a call that needs one.
func requiredKey(raw string) (string, error) {
	key, err := idem.Clean(raw)
	if err != nil {
		return "", invalidArgument(fieldErr("idempotency_key", "must be 1 to 64 characters"))
	}
	if key == "" {
		return "", invalidArgument(fieldErr("idempotency_key", "is required"))
	}
	return key, nil
}

// keyOf is the key as it is stored: scoped to the campaign and the caller, so two people
// can reuse the same string (idem.Scope).
func keyOf(m authz.Membership, key string) *string {
	return idem.Scope(m.CampaignID+":"+m.UserID, key)
}

// RequestCharacterChanges implements charactersv1connect.CharacterServiceHandler.
func (s *Service) RequestCharacterChanges(
	ctx context.Context,
	req *connect.Request[charactersv1.RequestCharacterChangesRequest],
) (*connect.Response[charactersv1.RequestCharacterChangesResponse], error) {
	in, err := changeRequestOf(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	m := in.m
	content, err := s.contentFor(ctx, nil, m.CampaignID) // before the write: a failure after the commit would make the client retry it
	if err != nil {
		return nil, s.dbError(ctx, "read rules content", err)
	}
	var row charactersdb.Character
	var replayed bool
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		row, replayed, err = s.requestChangesTx(ctx, s.queries.WithTx(tx), in)
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "request changes of a character", err)
	}
	if !replayed {
		logging.Event(ctx, s.logger, "character.changes_requested", slog.String("character_id", row.ID), slog.Int("reason_length", utf8.RuneCountInString(in.reason)))
		s.publishCharacterEvent(ctx, m.CampaignID, row, hintChangesRequested)
	}
	c, err := s.characterAfterWrite(ctx, content, row, m)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&charactersv1.RequestCharacterChangesResponse{Character: c}), nil
}

// changeRequest is a RequestCharacterChanges request once checked: the master's
// membership, the character's ID, the cleaned reason, and the scoped key and hash of
// the request (idem).
type changeRequest struct {
	m            authz.Membership
	id, reason   string
	scoped, hash *string
}

// changeRequestOf checks a RequestCharacterChanges request before anything is read: the
// caller, the character's ID, the key and the reason, in this order.
func changeRequestOf(ctx context.Context, msg *charactersv1.RequestCharacterChangesRequest) (changeRequest, error) {
	m, id, err := masterAndCharacter(ctx, msg.GetCampaignId(), msg.GetCharacterId())
	if err != nil {
		return changeRequest{}, err
	}
	key, err := requiredKey(msg.GetIdempotencyKey())
	if err != nil {
		return changeRequest{}, err
	}
	reason, err := names.CleanText(msg.GetReason(), MaxReviewReasonLength)
	if err != nil {
		return changeRequest{}, invalidArgument(fieldErr("reason", "must be at most %d characters", MaxReviewReasonLength))
	}
	if reason == "" {
		return changeRequest{}, invalidArgument(fieldErr("reason", "is required"))
	}
	return changeRequest{m: m, id: id, reason: reason, scoped: keyOf(m, key), hash: idem.Hash(msg)}, nil
}

// requestChangesTx is RequestCharacterChanges's transaction: it locks the character and
// writes the request, unless the key's first call did it already (replayed).
func (s *Service) requestChangesTx(ctx context.Context, q *charactersdb.Queries, in changeRequest) (row charactersdb.Character, replayed bool, err error) {
	row, err = visibleForUpdate(ctx, q, in.m, in.id)
	if err != nil {
		return row, false, err
	}
	if err := requireAnswerablePending(row); err != nil {
		return row, false, err
	}
	replayed, err = requestReplayed(ctx, q, row.ID, in.scoped, in.hash)
	if err != nil || replayed {
		return row, replayed, err
	}
	if _, err := q.UpsertCharacterReviewRequest(ctx, charactersdb.UpsertCharacterReviewRequestParams{
		CharacterID: row.ID, CampaignID: in.m.CampaignID, PlayerUserID: *row.PlayerUserID, Reason: in.reason,
		Now: s.now(), RequestKey: in.scoped, RequestHash: in.hash,
	}); err != nil {
		return row, false, wrap("request changes", err)
	}
	return row, false, nil
}

// requireAnswerablePending refuses a character the master cannot send back: an NPC, one
// that does not wait for approval, and one with no player left to answer.
func requireAnswerablePending(row charactersdb.Character) error {
	if row.Kind != kindPlayer {
		return invalidArgument(fieldErr("character_id", "is an NPC: only player characters wait for approval"))
	}
	if row.Status != statusPending {
		return errBlocked(charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_NOT_PENDING, row.ID)
	}
	if row.PlayerUserID == nil {
		return invalidArgument(fieldErr("character_id", "has no player to answer: approve or reject it"))
	}
	return nil
}

// requestReplayed says whether the character's review was written by a call with this
// key: the first call did it, so nothing changes and nothing is published. The same key
// with another request is refused.
func requestReplayed(ctx context.Context, q *charactersdb.Queries, characterID string, scoped, hash *string) (bool, error) {
	prior, err := q.GetCharacterReview(ctx, characterID)
	switch {
	case err == nil && prior.RequestKey != nil && *prior.RequestKey == *scoped:
		if err := idem.SameRequest(prior.RequestHash, hash); err != nil {
			return false, err
		}
		return true, nil
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		return false, wrap("read the review", err)
	}
	return false, nil
}

// ResubmitCharacter implements charactersv1connect.CharacterServiceHandler.
func (s *Service) ResubmitCharacter(
	ctx context.Context,
	req *connect.Request[charactersv1.ResubmitCharacterRequest],
) (*connect.Response[charactersv1.ResubmitCharacterResponse], error) {
	in, err := resubmissionOf(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	m := in.m
	content, err := s.contentFor(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read rules content", err)
	}
	var row charactersdb.Character
	var replayed bool
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		row, replayed, err = s.resubmitTx(ctx, s.queries.WithTx(tx), in)
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "resubmit a character", err)
	}
	if !replayed {
		logging.Event(ctx, s.logger, "character.resubmitted", slog.String("character_id", row.ID))
		s.publishCharacterEvent(ctx, m.CampaignID, row, hintResubmitted)
	}
	c, err := s.characterAfterWrite(ctx, content, row, m)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&charactersv1.ResubmitCharacterResponse{Character: c}), nil
}

// resubmission is a ResubmitCharacter request once checked: the caller's membership
// (a pending one too), the character's ID, and the scoped key and hash of the request.
type resubmission struct {
	m            authz.Membership
	id           string
	scoped, hash *string
}

// resubmissionOf checks a ResubmitCharacter request before anything is read: the
// caller, the character's ID and the key, in this order.
func resubmissionOf(ctx context.Context, msg *charactersv1.ResubmitCharacterRequest) (resubmission, error) {
	m, err := authz.RequireCampaignMemberOrPending(ctx, msg.GetCampaignId())
	if err != nil {
		return resubmission{}, err
	}
	id, ok := uid.Canonical(msg.GetCharacterId())
	if !ok {
		return resubmission{}, errCharacterNotFound()
	}
	key, err := requiredKey(msg.GetIdempotencyKey())
	if err != nil {
		return resubmission{}, err
	}
	return resubmission{m: m, id: id, scoped: keyOf(m, key), hash: idem.Hash(msg)}, nil
}

// resubmitTx is ResubmitCharacter's transaction: it locks the owner's pending character
// and marks the master's request answered, unless the key's first call did it already
// (replayed).
func (s *Service) resubmitTx(ctx context.Context, q *charactersdb.Queries, in resubmission) (row charactersdb.Character, replayed bool, err error) {
	row, err = visibleForUpdate(ctx, q, in.m, in.id)
	if err != nil {
		return row, false, err
	}
	// Only the owner: the master and any other member get the answer of a character
	// that is not there, so nobody probes an ID.
	if isMaster(in.m) || row.PlayerUserID == nil || *row.PlayerUserID != in.m.UserID {
		return row, false, errCharacterNotFound()
	}
	if row.Status != statusPending {
		return row, false, errBlocked(charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_NOT_PENDING, row.ID)
	}
	replayed, err = resubmitReplayed(ctx, q, row.ID, in.scoped, in.hash)
	if err != nil || replayed {
		return row, replayed, err
	}
	now := s.now()
	if _, err := q.MarkCharacterReviewResubmitted(ctx, charactersdb.MarkCharacterReviewResubmittedParams{
		CharacterID: row.ID, Now: &now, ResubmitKey: in.scoped, ResubmitHash: in.hash,
	}); err != nil {
		return row, false, wrap("resubmit a character", err)
	}
	return row, false, nil
}

// resubmitReplayed says whether the character was resubmitted by a call with this key
// (the same key with another request is refused), and refuses a character the master
// asked nothing of: no review, or one answered already.
func resubmitReplayed(ctx context.Context, q *charactersdb.Queries, characterID string, scoped, hash *string) (bool, error) {
	prior, err := q.GetCharacterReview(ctx, characterID)
	switch {
	case err == nil && prior.ResubmitKey != nil && *prior.ResubmitKey == *scoped:
		if err := idem.SameRequest(prior.ResubmitHash, hash); err != nil {
			return false, err
		}
		return true, nil
	case errors.Is(err, pgx.ErrNoRows) || (err == nil && prior.Status != reviewChangesRequested):
		return false, errBlocked(charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_NO_CHANGES_REQUESTED, characterID)
	case err != nil:
		return false, wrap("read the review", err)
	}
	return false, nil
}

// ReviewHost is what the characters module needs from the play module for the
// reviews and the revivals: the streams, and a combat that holds the character. cmd/api
// connects play.Service (SetReviewHost); without it, a review or a revival still works and
// nothing reaches a stream or a combat.
type ReviewHost interface {
	// PublishCharacterEvent tells the master and the character's owner (ownerUserID, empty
	// for none) that a review changed or a character lives again. A hint with no content
	// (RN-10): the reason is read, never streamed. Call it after the commit.
	PublishCharacterEvent(ctx context.Context, campaignID, ownerUserID, characterID, event string)
	// SettlingSight runs a write that may settle the campaign's combat: run opens the transaction, with the context it is
	// given, which carries what the players see of the combat.
	SettlingSight(ctx context.Context, campaignID string, run func(context.Context) error) error
	// ReviveInCombat puts the character back in the campaign's combat that is not ended,
	// inside tx, if it is one of its combatants: no longer defeated, no death save counted,
	// still in its place in the order, and acting on its next turn. It writes the line of
	// the combat's log ("O mestre reviveu <name>") and returns the combat's ID, empty when
	// the character is in none (the caller then writes the line to the session).
	ReviveInCombat(ctx context.Context, tx pgx.Tx, campaignID, characterID, actorUserID string, at time.Time, t sessiontell.Tell) (encounterID string, err error)
	// SettleCombatOf settles the campaign's combat that is not ended, inside tx, if the character is one of its combatants:
	// call it when the character is marked dead or its hit points are raised from its page, so that nothing in the combat
	// waits for an answer nobody can give. With no combat, or the character not in it, nothing happens. Call it inside
	// SettlingSight, in a transaction that took the session's row before the character's (InSession).
	SettleCombatOf(ctx context.Context, tx pgx.Tx, campaignID, characterID, actorUserID string, at time.Time, t sessiontell.Tell) error
	// ArmorWorn tells play that the character's sheet wears armor now, inside tx: the effects
	// that need none (Mage Armor, SRD 5.1: "the spell ends if the target dons armor") end. What the
	// streams are told goes through t, once the transaction committed.
	ArmorWorn(ctx context.Context, tx pgx.Tx, campaignID, characterID string, t sessiontell.Tell) error
	// GearChanged tells play that the character's armor or shield changed without donning
	// armor, inside tx: the base armor class an effect gives (Mage Armor, 13 + Dexterity, with
	// the shield) is worked out again from the gear it wears now. What the streams are told goes
	// through t, once the transaction committed.
	GearChanged(ctx context.Context, tx pgx.Tx, campaignID, characterID string, t sessiontell.Tell) error
	// EquipInCombat tells play that the character equips or stows a piece of gear, inside
	// the transaction that writes the sheet and before it writes, only when the state really
	// changes. Play may refuse (a coded error, which aborts the write) or spend the turn's
	// economy for the change in the combat that holds the character. The combat's streams are told
	// through t, once the transaction committed.
	EquipInCombat(ctx context.Context, tx pgx.Tx, campaignID, characterID, actorUserID string, change EquipChange, t sessiontell.Tell) error
	// InfusionChanged tells play what a write changed in the records of an artificer's infusions, inside tx, once for the whole
	// write (the records that ended first, then the one infused or moved): the session event of each change when the campaign
	// has an open session (none otherwise), and the open combat that holds the artificer or the holder, so its screens read their
	// turn and attack options again. Play may refuse (a coded error, which aborts the write). What the streams are told goes
	// through t, once the transaction committed.
	InfusionChanged(ctx context.Context, tx pgx.Tx, campaignID, actorUserID string, changes []link.InfusionChange, t sessiontell.Tell) error
	// PublishEncounterChanged tells every stream that the combat changed. Call it after the
	// commit.
	PublishEncounterChanged(ctx context.Context, campaignID, encounterID string)
	// PublishOpenEncounterChanged tells every stream of the campaign's open combat, if any, that it changed. Call it after the commit.
	PublishOpenEncounterChanged(ctx context.Context, campaignID string)
}

// EquipKind is the kind of gear a change moves; it is package link's type, which play shares.
type EquipKind = link.EquipKind

// EquipChange is one change of gear; it is package link's type, which play shares.
type EquipChange = link.EquipChange

// The kinds of gear SetEquipped moves.
const (
	EquipWeapon = link.EquipWeapon
	EquipShield = link.EquipShield
	EquipArmor  = link.EquipArmor
)

// SetReviewHost connects the play module.
func (s *Service) SetReviewHost(h ReviewHost) { s.reviewHost = h }

// settleCombatOf settles the combat a player character fights in, after a change of it made on its page.
func (s *Service) settleCombatOf(ctx context.Context, tx pgx.Tx, row charactersdb.Character, actorUserID string, t sessiontell.Tell) error {
	if s.reviewHost == nil || row.Kind != kindPlayer {
		return nil
	}
	return s.reviewHost.SettleCombatOf(ctx, tx, conv.OrZero(row.CampaignID), row.ID, actorUserID, s.now(), t)
}

// publishCharacterEvent tells the master and the owner of row, after the commit.
func (s *Service) publishCharacterEvent(ctx context.Context, campaignID string, row charactersdb.Character, event string) {
	if s.reviewHost == nil {
		return
	}
	s.reviewHost.PublishCharacterEvent(ctx, campaignID, conv.OrZero(row.PlayerUserID), row.ID, event)
}

// reviewStatuses reads the status of each open review of the campaign, by character ID.
func (s *Service) reviewStatuses(ctx context.Context, campaignID string) (map[string]string, error) {
	rows, err := s.queries.ListCharacterReviewStatuses(ctx, campaignID)
	if err != nil {
		return nil, wrap("list the reviews", err)
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[r.CharacterID] = r.Status
	}
	return out, nil
}
