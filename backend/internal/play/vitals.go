package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"uuid"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/vitalsdiff"
)

// The kinds of session_events rows (session_event_kinds).
const eventCharacterVitalsAdjusted = "character_vitals_adjusted"

// adjustCall is what AdjustCharacterVitals reads from its request before the transaction.
type adjustCall struct {
	m        authz.Membership
	charText string
	keyText  string
	hash     *string
	msg      *playv1.AdjustCharacterVitalsRequest
}

// adjustRun is what the transaction of AdjustCharacterVitals leaves for after the commit.
type adjustRun struct {
	after        *playv1.CharacterVitals
	repeated     bool
	touched      *playdb.Encounter
	check        concentrationCheck // what the damage asks of a spell the character concentrates on
	visionMap    string             // the map whose fog the change touches
	zonesEnded   bool               // a zone that changes what is seen ended with a concentration
	shapeChanged bool
}

// readAdjustCall reads and checks the request. The refusals come in the order of the checks below.
func readAdjustCall(ctx context.Context, msg *playv1.AdjustCharacterVitalsRequest) (adjustCall, error) {
	m, err := authz.RequireCampaignRole(ctx, msg.GetCampaignId(), authz.RoleMaster)
	if err != nil {
		return adjustCall{}, err
	}
	characterID, err := uuid.Parse(msg.GetCharacterId())
	if err != nil {
		return adjustCall{}, connect.NewError(connect.CodeNotFound, errors.New("character not found"))
	}
	key, err := uuid.Parse(msg.GetIdempotencyKey())
	if err != nil {
		return adjustCall{}, connect.NewError(connect.CodeInvalidArgument, errors.New("idempotency_key must be a UUID"))
	}
	return adjustCall{m: m, charText: characterID.String(), keyText: key.String(), hash: idem.Hash(msg), msg: msg}, nil
}

// AdjustCharacterVitals implements playv1connect.PlayServiceHandler: the
// master's correction of a character's vitals (RN-02).
//
// One transaction (Service.tx: the open session's row locked first) checks the
// idempotency key, changes the vitals (through the VitalsKeeper) and appends the
// session event. The lock makes two corrections in the same session take
// turns, so the events get their numbers in order. The change moves the
// session's number and goes out on the live streams after the commit; the retry
// of a key tells the vitals again and moves nothing.
func (s *Service) AdjustCharacterVitals(
	ctx context.Context,
	req *connect.Request[playv1.AdjustCharacterVitalsRequest],
) (*connect.Response[playv1.AdjustCharacterVitalsResponse], error) {
	call, err := readAdjustCall(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	var run adjustRun
	err = s.SettlingSight(ctx, call.m.CampaignID, func(ctx context.Context) error {
		return s.txOpen(ctx, call.m.CampaignID, func(tx pgx.Tx, h *hints, session playdb.GameSession) error {
			run = adjustRun{} // a retry starts over
			return s.adjustWrite(ctx, tx, h, session, call, &run)
		})
	})
	if err != nil {
		return nil, s.dbError(ctx, "adjust a character's vitals", err)
	}
	if run.repeated {
		// Nothing changed: answer with the vitals as they are now.
		current, err := s.vitals.GetVitals(ctx, call.m.CampaignID, call.charText)
		if err != nil {
			return nil, s.dbError(ctx, "get vitals", err)
		}
		return connect.NewResponse(&playv1.AdjustCharacterVitalsResponse{Vitals: current}), nil
	}
	return connect.NewResponse(&playv1.AdjustCharacterVitalsResponse{Vitals: run.after, ConcentrationDc: run.check.dc, ConcentrationCastId: run.check.castID}), nil
}

// checkExpectedRevision refuses a correction written over vitals that changed since the caller read
// them (a combat, a rest or another correction), and one that does not say which it read: every
// value of a correction replaces the current one, so a change in between would be lost without a word.
// It runs in the transaction of the write; a writer under another lock (combat, a rest) is kept out by
// the database's serializable isolation, which aborts one of two transactions that read and write the row.
func (s *Service) checkExpectedRevision(ctx context.Context, tx pgx.Tx, call adjustCall) error {
	if call.msg.ExpectedRevision == nil {
		return errStaleVitals()
	}
	now, err := s.vitals.GetVitalsTx(ctx, tx, call.m.CampaignID, call.charText)
	if err != nil {
		return err
	}
	if now.GetRevision() != call.msg.GetExpectedRevision() {
		return errStaleVitals()
	}
	return nil
}

// errStaleVitals is the answer to a correction over vitals that are not the ones the caller read.
func errStaleVitals() error {
	return connect.NewError(connect.CodeAborted, errors.New("the character's numbers changed since you read them: read them again and try again"))
}

// retryOfCorrection answers a key that was already used: the same character's correction is a
// retry, another character's is a mistake.
func retryOfCorrection(done playdb.GetSessionEventByIdempotencyKeyRow, call adjustCall, run *adjustRun) error {
	if done.CharacterID == nil || *done.CharacterID != call.charText {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("idempotency_key was already used for another change"))
	}
	run.repeated = true // a retry of a correction already made
	return nil
}

// adjustWrite is the transaction of AdjustCharacterVitals (the session is locked, RN-02: during the session): retry, the
// change, the event, the beast form that ended, the combat that shows it, the concentration, and what it tells.
func (s *Service) adjustWrite(ctx context.Context, tx pgx.Tx, h *hints, session playdb.GameSession, call adjustCall, run *adjustRun) error {
	q := s.queries.WithTx(tx)
	done, again, err := eventByKey(ctx, q, session.ID, call.keyText, eventCharacterVitalsAdjusted, call.hash)
	if err != nil {
		return err
	}
	if again {
		if err := retryOfCorrection(done, call, run); err != nil {
			return err
		}
		return s.tellAdjustedAgain(ctx, tx, h, session, call)
	}
	if err := s.checkExpectedRevision(ctx, tx, call); err != nil {
		return err
	}
	// Healing from 0 also resets the death saves of the character's combatant
	// in the session's combat (RN-03).
	before, adjusted, err := s.changeVitals(ctx, q, tx, session.ID, call.m.CampaignID, call.charText, call.msg)
	if err != nil {
		return err
	}
	payload, err := vitalsPayload(before, adjusted)
	if err != nil {
		return err
	}
	if err := s.appendKeyedEvent(ctx, q, keyedEvent{
		sessionID: session.ID, kind: eventCharacterVitalsAdjusted, userID: call.m.UserID, characterID: &call.charText, key: call.keyText, hash: call.hash,
	}, json.RawMessage(payload)); err != nil {
		return err
	}
	run.shapeChanged = (before.GetWildShape() == nil) != (adjusted.GetWildShape() == nil)
	run.visionMap = conv.OrZero(session.CurrentMapID)
	ownBody, adjusted, err := s.leaveBeastForm(ctx, tx, q, session.ID, call, before, adjusted)
	if err != nil {
		return err
	}
	// A combat in progress with this character shows its state ("Caído", the
	// healing) from the vitals: its revision goes up in the same transaction, so
	// every screen reads it again.
	if run.touched, err = s.touchOwnBody(ctx, tx, q, session.ID, call, ownBody); err != nil {
		return err
	}
	if run.touched != nil {
		run.visionMap = conv.OrZero(run.touched.MapID)
		change := vitalsChange{call.m.UserID, call.charText, call.msg.GetEndStates(), before, adjusted, 0}
		if run.zonesEnded, err = s.followVitalsInCombat(ctx, tx, h, q, session, change, run.touched); err != nil {
			return err
		}
	}
	// Damage outside a combat asks the Constitution save of a spell the character
	// concentrates on (casting.go).
	if run.check, err = s.concentrationAfter(ctx, tx, q, session, h, call.m, before, adjusted); err != nil {
		return err
	}
	run.after = adjusted
	s.tellAdjusted(h, call.m.CampaignID, *run)
	return nil
}

// touchOwnBody is touchCombatOf for the master's correction, which may give the combatant its own body back: the zones
// that follow it are then laid again, on its own size.
func (s *Service) touchOwnBody(ctx context.Context, tx pgx.Tx, q *playdb.Queries, sessionID string, call adjustCall, ownBody *link.Character) (*playdb.Encounter, error) {
	if ownBody == nil { // no form ended: the side of its space is what it was
		return s.touchCombatOf(ctx, q, sessionID, call.charText, nil)
	}
	_, was, err := characterCombatant(ctx, q, sessionID, call.charText) // in the beast's size still
	if err != nil {
		return nil, err
	}
	touched, err := s.touchCombatOf(ctx, q, sessionID, call.charText, ownBody)
	if err != nil || touched == nil {
		return touched, err
	}
	return touched, s.relayZonesOfCharacter(ctx, q, tx, call.m.CampaignID, *touched, was)
}

// leaveBeastForm is what the master taking a druid out of its beast form (the beast's hit
// points to 0) leaves: the character's own numbers are back on its combatant, and the history
// says so (MR-037). It returns that body (nil when the form did not end) and the vitals as
// they are then. The event has no combat, so it is nothing for an undo to take back.
func (s *Service) leaveBeastForm(ctx context.Context, tx pgx.Tx, q *playdb.Queries, sessionID string, call adjustCall, before, adjusted *playv1.CharacterVitals) (*link.Character, *playv1.CharacterVitals, error) {
	if before.GetWildShape() == nil || adjusted.GetWildShape() != nil || adjusted.GetHitPointsCurrent() <= 0 {
		return nil, adjusted, nil
	}
	adjusted, body, err := s.vitals.SetWildShape(ctx, tx, call.m.CampaignID, call.charText, "", 0)
	if err != nil {
		return nil, adjusted, err
	}
	if err := dropFormClock(ctx, q, call.charText); err != nil {
		return nil, adjusted, err
	}
	seq, err := q.NextSessionEventSeq(ctx, sessionID)
	if err != nil {
		return nil, adjusted, fmt.Errorf("next event number: %w", err)
	}
	enc, who, _ := characterCombatant(ctx, q, sessionID, call.charText)
	encID, round, actor, hidden, _ := shapeLine(enc, who)
	ended, err := json.Marshal(actionEvent{OwnerCharacter: call.charText, Beast: before.GetWildShape().GetBeastKey(), Reason: endedByMaster, EncounterID: encID, Round: round, Actor: actor, Secret: hidden})
	if err != nil {
		return nil, adjusted, fmt.Errorf("encode the event payload: %w", err)
	}
	var encounterID *string
	if encID != "" {
		encounterID = &encID
	}
	if _, err := insertSessionEvent(ctx, q, playdb.InsertSessionEventParams{
		GameSessionID: sessionID, Seq: seq, Kind: eventWildShapeEnded, ActorUserID: &call.m.UserID, CharacterID: &call.charText, Payload: ended, CreatedAt: s.now(), EncounterID: encounterID,
	}); err != nil {
		return nil, adjusted, fmt.Errorf("insert session event: %w", err)
	}
	return &body, adjusted, nil
}

// tellAdjusted collects what the correction changed, for the streams and the fog once it is committed: the vitals, the combat
// that shows them, and the fog when the beast's senses went away or a cloud did (MR-036).
func (s *Service) tellAdjusted(h *hints, campaignID string, run adjustRun) {
	h.tell(campaignID, vitalsHint(run.after))
	if run.touched != nil {
		s.tellEncounterRowAfter(h, campaignID, *run.touched)
	}
	if run.shapeChanged || run.zonesEnded {
		s.tellVisionAfter(h, campaignID, run.visionMap)
	}
}

// tellAdjustedAgain fills h for a correction whose key was found stored, with what the first call would have told, worked out
// from the stored event: the first call may have died between its commit and its sending. Nothing was written, so h only
// replays. What the first call told is not kept, so this tells a superset to the audiences it reached at most: the character's
// vitals as they stand (to the master and its player), the casts to the master only (a concentration that ended told the
// players when its cast was public: that is not recovered), the combat that has the character as a player's combatant and the
// fog of the map the correction touched.
func (s *Service) tellAdjustedAgain(ctx context.Context, tx pgx.Tx, h *hints, session playdb.GameSession, call adjustCall) error {
	h.replay()
	q := s.queries.WithTx(tx)
	campaignID := call.m.CampaignID
	v, err := s.vitals.GetVitalsTx(ctx, tx, campaignID, call.charText)
	if err != nil {
		return err
	}
	h.tell(campaignID, vitalsHint(v))
	h.tell(campaignID, castsChangedEvent(true))
	visionMap := conv.OrZero(session.CurrentMapID)
	enc, cs, found, err := openCombatants(ctx, q, session.ID)
	if err != nil {
		return err
	}
	if found && playerFightsIn(cs, call.charText) {
		s.tellEncounterRowAfter(h, campaignID, enc)
		visionMap = conv.OrZero(enc.MapID)
	}
	s.tellVisionAfter(h, campaignID, visionMap)
	return nil
}

// tellVisionAfter collects the fog's hint of a map, which the maps module sends itself, once the transaction committed.
func (s *Service) tellVisionAfter(h *hints, campaignID, mapID string) {
	h.after(func(ctx context.Context, _ sayFn) { s.maps.VisionChanged(ctx, campaignID, mapID) })
}

// touchCombatOf tells the session's open combat that a character's vitals changed:
// when the character is a player's combatant in it, the combat's revision goes up
// (the "Caído" state and the healing show from the vitals, so every screen has to
// read it again), after giving the combatant its own body back when ownBody is the
// character's own numbers (its beast form ended). It returns the encounter as
// touched, nil when the character is not in the combat; the caller publishes
// encounter_changed after the commit. It runs in the change's transaction.
func (s *Service) touchCombatOf(ctx context.Context, q *playdb.Queries, sessionID, characterID string, ownBody *link.Character) (*playdb.Encounter, error) {
	enc, err := q.GetOpenEncounter(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find the open encounter: %w", err)
	}
	cs, err := q.ListCombatants(ctx, enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the combatants: %w", err)
	}
	i := slices.IndexFunc(cs, func(c playdb.Combatant) bool { return c.Kind == kindPlayer && c.CharacterID == characterID })
	if i < 0 {
		return nil, nil
	}
	if ownBody != nil {
		if err := applyBody(ctx, &combatTx{q: q}, cs[i], *ownBody, true); err != nil {
			return nil, err
		}
	}
	touched, err := q.TouchEncounter(ctx, enc.ID)
	if err != nil {
		return nil, fmt.Errorf("touch the encounter: %w", err)
	}
	return &touched, nil
}

// endConcentrationOfDownCharacter ends the concentration of a character the master set to 0 hit
// points while the character is a combatant of the open combat: it is unconscious and stops
// concentrating with no save (SRD 5.1, "Duration"), the same end a damage to 0 has. The end is
// the damage's own (stopConcentrating), so the spell's effects, its creatures and the log line
// follow; no pending damage is behind it.
func (s *Service) endConcentrationOfDownCharacter(ctx context.Context, c *combatTx, characterID string, adjusted *playv1.CharacterVitals) error {
	if adjusted.GetHitPointsCurrent() > 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(cs, func(c playdb.Combatant) bool {
		return c.Kind == kindPlayer && c.CharacterID == characterID && c.ConcentrationSpell != nil
	})
	if i < 0 {
		return nil
	}
	return s.endConcentrationAtZero(ctx, c, cs[i], "")
}

// vitalsChange is a change of a character's vitals made outside the combat's write: the master's correction, with the states he
// named as ended, or a trap's damage.
type vitalsChange struct {
	actorUserID, characterID string
	endStates                []string
	before, after            *playv1.CharacterVitals
	// damage is what a damage settled outside the combat's write took (a trap's); 0 for any other change.
	damage int32
}

// followVitalsInCombat is what such a change leaves in the combat the character is in: the concentration a character at 0 hit
// points loses, the line of each state that ended (with the master's reason for the ones he named and the incapacitated one for
// the rest), and then settleAndTell. enc becomes the row as it is left. It says whether a cloud went away (MR-036).
func (s *Service) followVitalsInCombat(ctx context.Context, tx pgx.Tx, h *hints, q *playdb.Queries, session playdb.GameSession, change vitalsChange, enc *playdb.Encounter) (zonesEnded bool, err error) {
	c, err := s.settlingTx(ctx, combatTx{tx: tx, q: q, session: session, enc: *enc, now: s.now(), actorUserID: change.actorUserID, master: true, hints: h})
	if err != nil {
		return false, err
	}
	if err := s.wakeCharacter(ctx, c, change.characterID, change.damage); err != nil {
		return false, err
	}
	if err := s.endConcentrationOfDownCharacter(ctx, c, change.characterID, change.after); err != nil {
		return false, err
	}
	if err := s.followEndedStates(ctx, c, change.characterID, vitalsdiff.EndedBetween(change.before, change.after), func(key string) string {
		if slices.Contains(change.endStates, key) {
			return stateEndMaster
		}
		return stateEndIncapacitated
	}); err != nil {
		return false, err
	}
	if err := s.settleAndTell(ctx, c); err != nil {
		return false, err
	}
	*enc = c.enc
	return c.zonesMoved, nil // the fog is told after the commit
}

// settleAndTell is how a change of a combat made outside its write ends: what every change of a combat settles (the offers, the
// questions and the windows nobody can take any more), and what the streams are told of it.
func (s *Service) settleAndTell(ctx context.Context, c *combatTx) error {
	if err := s.settleChange(ctx, c); err != nil {
		return err
	}
	if err := flushZoneLines(ctx, c); err != nil { // what a replayed action left on the map's areas
		return err
	}
	if c.hints != nil {
		s.tellChange(c.hints, c.session.CampaignID, c)
	}
	return nil
}

// The payload of a character_vitals_adjusted event is package vitalsdiff's.
type vitalsNumbers = vitalsdiff.Numbers

var vitalsPayload = vitalsdiff.Payload

// PublishVitalsChanged sends a character's vitals as they are now, the way the
// master's correction does: to the master and to the player who plays the
// character, nobody else (RN-10). The characters module calls it after a
// level-up, which changes the maximum and the current hit points. A character
// that is not a living player character of the campaign, or vitals that cannot
// be read, send nothing. Call it after the commit.
func (s *Service) PublishVitalsChanged(ctx context.Context, campaignID, characterID string) {
	pctx, stop := afterCommit(ctx)
	defer stop()
	s.tellVitalsNow(pctx, s.sayNow, campaignID, characterID)
}

// tellVitalsNow is PublishVitalsChanged through say: the vitals as they stand, read now.
func (s *Service) tellVitalsNow(ctx context.Context, say sayFn, campaignID, characterID string) {
	v, err := s.vitals.GetVitals(ctx, campaignID, characterID)
	if err != nil {
		return
	}
	say(campaignID, vitalsHint(v))
}
