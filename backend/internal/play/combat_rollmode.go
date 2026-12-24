package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/platform/names"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// Changing the mode of a roll (PM-06a, decisions 11 and 12). The server suggests
// the mode its sources make (combat_advantage.go). A player rolls the suggestion, or
// disadvantage with no one's leave; a mode better for them than the suggestion
// (advantage the server did not suggest, or normal where it suggested disadvantage)
// needs the master, who decides what circumstances do to a roll (SRD 5.1, "Advantage
// and Disadvantage"): the player asks with RequestRollMode and rolls the master's
// answer. The master sets any mode. Every change carries a reason of 1 to 120
// characters, kept in combat_reasons or roll_mode_requests (free text never goes in
// the event, docs/privacy.md) and written in the log.

// maxReasonLength is the longest reason of a change of mode or of a removed extra.
const maxReasonLength = 120

// cleanReason checks a reason: one line of 1 to 120 characters.
func cleanReason(raw string) (string, error) {
	reason, err := names.Clean(raw, maxReasonLength)
	if err != nil {
		return "", connect.NewError(connect.CodeInvalidArgument, errors.New("the reason must be 1 to 120 characters on one line"))
	}
	return reason, nil
}

// modeAsk is what the caller of a roll asks for besides the suggestion.
type modeAsk struct {
	want      playv1.RollMode
	reason    string
	requestID string
	// dry works the mode out without writing (the roll may wait for a Bardic Inspiration die or
	// a Lucky answer and be settled later: keepReason writes it if it goes on); trusted takes the
	// mode a held roll was made with, which was checked when it was held, even if the
	// circumstances changed meanwhile.
	dry, trusted bool
}

// modeChoice is the mode a roll has once the caller's ask is settled.
type modeChoice struct {
	Mode, Suggested combat.RollMode
	// ReasonID is the combat_reasons row of a change nobody had to approve;
	// RequestID the answered request the roll used. Both empty for the suggestion.
	ReasonID, RequestID string
	// ByMaster says the master set the mode (or answered the request).
	ByMaster bool
	// Reason is the text, for the answer to the master and to the roller's player.
	Reason string
}

// changed says the mode is not the suggestion.
func (m modeChoice) changed() bool { return m.Mode != m.Suggested }

// chooseMode settles the mode of a roll inside its transaction. truth is the mode
// the sources make. It writes the reason of a free change and closes the combatant's
// open requests.
func (s *Service) chooseMode(ctx context.Context, c *combatTx, v combatViewer, attacker, target playdb.Combatant, attackKey string, truth combat.RollMode, ask modeAsk) (modeChoice, error) {
	out := modeChoice{Mode: truth, Suggested: truth, ByMaster: v.master}
	if ask.requestID != "" {
		return useModeRequest(ctx, c, attacker, target, attackKey, ask.requestID, out)
	}
	want, asked := advantage.ModeFromProto(ask.want)
	if !asked || want == truth {
		return out, nil
	}
	var reason string
	if !ask.trusted || ask.reason != "" {
		var err error
		if reason, err = cleanReason(ask.reason); err != nil {
			return out, err
		}
	}
	if !ask.trusted && !v.master && want.Better(truth) {
		return out, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ROLL_MODE_NEEDS_APPROVAL, "a better mode needs the master's approval")
	}
	out.Mode, out.Reason = want, reason
	if ask.dry {
		return out, nil
	}
	return s.keepReason(ctx, c, out)
}

// useModeRequest takes the mode of the master's answer to a request, for the
// attack the request was made for.
func useModeRequest(ctx context.Context, c *combatTx, attacker, target playdb.Combatant, attackKey, requestID string, out modeChoice) (modeChoice, error) {
	req, err := findRollModeRequest(ctx, c, requestID)
	if err != nil {
		return out, err
	}
	if req.CombatantID != attacker.ID || req.TargetID != target.ID || req.AttackKey != attackKey {
		return out, connect.NewError(connect.CodeInvalidArgument, errors.New("roll_mode_request_id is for another attack"))
	}
	switch req.Status {
	case "pending":
		return out, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ROLL_MODE_REQUEST_PENDING, "the master has not answered yet")
	case "closed":
		return out, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ROLL_MODE_REQUEST_CLOSED, "the request is closed")
	}
	out.Mode, out.Reason, out.RequestID, out.ByMaster = advantage.ModeOfKey(conv.OrZero(req.DecidedMode)), req.Reason, req.ID, true
	// The master decided: the mode may differ from today's suggestion (a condition
	// changed meanwhile), and the player rolls what he answered.
	return out, nil
}

// keepReason writes the reason of a free change of mode (one nobody had to approve) in
// combat_reasons, once: chooseMode does it, unless its roll could wait for a question (dry); then
// the roll does it when it goes on after all (a lucky attacker's d20 that shows no 1). A choice with
// no reason, a reason already written, or the master's answer to a request writes nothing.
func (s *Service) keepReason(ctx context.Context, c *combatTx, out modeChoice) (modeChoice, error) {
	if out.Reason == "" || out.ReasonID != "" || out.RequestID != "" || !out.changed() {
		return out, nil
	}
	row, err := c.q.InsertCombatReason(ctx, playdb.InsertCombatReasonParams{EncounterID: c.enc.ID, Kind: "roll_mode", Reason: out.Reason, CreatedAt: c.now})
	if err != nil {
		return out, fmt.Errorf("keep the reason of the mode: %w", err)
	}
	out.ReasonID = row.ID
	return out, nil
}

// attackModeInputs gathers what the mode of an attack needs inside a change.
type attackModeInputs struct {
	cs     []playdb.Combatant
	states map[string][]playdb.CombatantState
	hiding []playdb.CombatHiding
	helps  []playdb.CombatHelp
	// surprised are the combatants surprised now.
	surprised []string
	// down are the player's characters at 0 hit points (unconscious for the attack rules).
	down []string
	// sun is the combat's sunlight.
	sun sunlight
}

// readModeInputs reads the combat's states in the transaction.
func (s *Service) readModeInputs(ctx context.Context, c *combatTx, cs []playdb.Combatant, v *combatViewer) (attackModeInputs, error) {
	rows, err := c.q.ListCombatantStates(ctx, c.enc.ID)
	if err != nil {
		return attackModeInputs{}, fmt.Errorf("list the states: %w", err)
	}
	hiding, helps, err := s.contestFacts(ctx, c.q, c.enc, cs)
	if err != nil {
		return attackModeInputs{}, err
	}
	surprised, err := s.surprisedFacts(ctx, c.tx, c.session.CampaignID, c.q, c.enc, cs)
	if err != nil {
		return attackModeInputs{}, err
	}
	down, err := s.downCharacters(ctx, c.tx, c.session.CampaignID, cs)
	if err != nil {
		return attackModeInputs{}, err
	}
	sun, err := s.sunlightOf(ctx, c.q, c.enc, cs)
	if err != nil {
		return attackModeInputs{}, err
	}
	return attackModeInputs{cs: cs, states: withAuras(statesOf(rows), cs, v, downSet(down)), hiding: hiding, helps: helps, surprised: surprised, down: down, sun: sun}, nil
}

// facts is the combat as the advantage rules read it.
func (in attackModeInputs) facts(enc playdb.Encounter, sight *fogSight) modeFacts {
	return modeFacts{cs: in.cs, states: in.states, theatre: isTheatre(enc), sight: sight, hiding: in.hiding, helps: in.helps, enc: enc, surprised: in.surprised, down: in.down, sun: in.sun}
}

// rollModeAsk is a RequestRollMode call once its fields are checked.
type rollModeAsk struct {
	key, encID, attackerID, targetID, attackKey, reason string
	want                                                combat.RollMode
}

// maxAttackKeyLength is the longest attack key a request may name, the same as any action key's: the key of an added
// attack of a creature of the table names the creature and the attack, past 150 characters.
const maxAttackKeyLength = maxActionKeyLen

// parseRollModeAsk checks the fields of a request, in the order of the proto.
func parseRollModeAsk(msg *playv1.RequestRollModeRequest) (rollModeAsk, error) {
	var in rollModeAsk
	var err error
	if in.key, in.encID, err = parseCall(msg.GetIdempotencyKey(), msg.GetEncounterId()); err != nil {
		return in, err
	}
	if in.attackerID, err = parseCombatID(msg.GetAttackerId(), "combatant"); err != nil {
		return in, err
	}
	if in.targetID, err = parseCombatID(msg.GetTargetId(), "combatant"); err != nil {
		return in, err
	}
	in.attackKey = msg.GetAttackKey()
	if in.attackKey == "" || len(in.attackKey) > maxAttackKeyLength {
		return in, connect.NewError(connect.CodeInvalidArgument, errors.New("attack_key must name one of the attacker's attacks"))
	}
	var ok bool
	if in.want, ok = advantage.ModeFromProto(msg.GetRollMode()); !ok {
		return in, connect.NewError(connect.CodeInvalidArgument, errors.New("roll_mode must be set"))
	}
	in.reason, err = cleanReason(msg.GetReason())
	return in, err
}

// RequestRollMode implements playv1connect.CombatServiceHandler.
func (s *Service) RequestRollMode(
	ctx context.Context,
	req *connect.Request[playv1.RequestRollModeRequest],
) (*connect.Response[playv1.RequestRollModeResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	if m.Role == authz.RoleMaster {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("the master sets the mode on the roll"))
	}
	in, err := parseRollModeAsk(req.Msg)
	if err != nil {
		return nil, err
	}

	var made actionEvent
	res, err := s.write(ctx, combatWrite{m: m, key: in.key, hash: idem.Hash(req.Msg), kind: eventRollModeRequested, encounterID: in.encID}, func(c *combatTx) (any, error) {
		var err error
		made, err = s.storeRollModeRequest(ctx, c, m, in)
		if err != nil {
			return nil, err
		}
		return made, nil
	})
	if err != nil {
		return nil, s.dbError(ctx, "ask for a roll mode", err)
	}
	ev, err := resultEvent(res, made)
	if err != nil {
		return nil, s.dbError(ctx, "read the request", err)
	}
	out, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		s.publishEncounterChanged(ctx, m.CampaignID, d.enc)
	})
	if err != nil {
		return nil, err
	}
	resp := &playv1.RequestRollModeResponse{Encounter: out}
	for _, r := range out.GetRollModeRequests() {
		if r.GetId() == ev.RequestID {
			resp.Request = r
		}
	}
	return connect.NewResponse(resp), nil
}

// askedAttack is the two sides of a request and the attack it names.
type askedAttack struct {
	attacker, target playdb.Combatant
	viewer           combatViewer
	cs               []playdb.Combatant
	sheet            link.Sheet
	attack           link.Attack
}

// resolveAskedAttack finds who asks, against whom and with which attack, and
// checks that it is the moment of that attack (mustAskNow).
func (s *Service) resolveAskedAttack(ctx context.Context, c *combatTx, m authz.Membership, in rollModeAsk) (askedAttack, error) {
	var out askedAttack
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return out, err
	}
	out.cs = cs
	out.viewer = c.viewer(m, cs)
	if out.attacker, err = findCombatant(cs, in.attackerID, out.viewer); err != nil {
		return out, err
	}
	if err := out.viewer.mayAct(out.attacker); err != nil {
		return out, err
	}
	if out.target, err = findCombatant(cs, in.targetID, out.viewer); err != nil {
		return out, err
	}
	if err := s.mustAskNow(ctx, c, out.viewer, cs, out.attacker, out.target); err != nil {
		return out, err
	}
	if out.sheet, err = s.sheetOf(ctx, c.tx, m.CampaignID, out.attacker); err != nil {
		return out, err
	}
	i := slices.IndexFunc(out.sheet.Attacks, func(a link.Attack) bool { return a.Key == in.attackKey })
	if i < 0 {
		return out, connect.NewError(connect.CodeInvalidArgument, errors.New("attack_key is not one of the attacker's attacks"))
	}
	out.attack = out.sheet.Attacks[i]
	return out, mustHaveAttackLeft(out.attacker, out.sheet, out.attack)
}

// storeRollModeRequest checks a request against the suggestion, closes the
// attacker's earlier requests and keeps the new one.
func (s *Service) storeRollModeRequest(ctx context.Context, c *combatTx, m authz.Membership, in rollModeAsk) (actionEvent, error) {
	var zero actionEvent
	ask, err := s.resolveAskedAttack(ctx, c, m, in)
	if err != nil {
		return zero, err
	}
	viewer := viewerOf(m)
	modeInputs, err := s.readModeInputs(ctx, c, ask.cs, &viewer)
	if err != nil {
		return zero, err
	}
	names, err := s.namerFor(ctx, c.tx, m.CampaignID)
	if err != nil {
		return zero, err
	}
	facts, err := s.perceiving(ctx, c, modeInputs.facts(c.enc, c.sight), ask.attacker, ask.target, ask.sheet.Senses)
	if err != nil {
		return zero, err
	}
	ownTurn := actsNow(c.enc, ask.attacker) && !isChainFamiliar(ask.attacker) // the familiar attacks with its reaction
	truth := facts.attackMode(ask.attacker, ask.target, ask.sheet.Traits, shapeOfAttack(ask.attack), ownTurn, ask.viewer, names)
	if !in.want.Better(truth.Mode) {
		return zero, connect.NewError(connect.CodeInvalidArgument, errors.New("roll_mode must be better than the suggestion: roll the suggested mode, or disadvantage, without asking"))
	}
	if _, err := c.q.CloseRollModeRequestsOf(ctx, playdb.CloseRollModeRequestsOfParams{CombatantID: ask.attacker.ID, AnsweredAt: &c.now}); err != nil {
		return zero, fmt.Errorf("close the earlier requests: %w", err)
	}
	row, err := c.q.InsertRollModeRequest(ctx, playdb.InsertRollModeRequestParams{
		EncounterID: c.enc.ID, CombatantID: ask.attacker.ID, TargetID: ask.target.ID, AttackKey: in.attackKey,
		SuggestedMode: advantage.ModeKey(truth.Mode), RequestedMode: advantage.ModeKey(in.want), Reason: in.reason, CreatedAt: c.now,
	})
	if err != nil {
		return zero, fmt.Errorf("keep the request: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return zero, err
	}
	c.characterID = &ask.attacker.CharacterID
	return actionEvent{
		Round: c.enc.Round, Secret: secretOf(ask.attacker, ask.target), Actor: ask.attacker.ID, Target: ask.target.ID, Key: in.attackKey,
		RequestID: row.ID, RollMode: advantage.ModeKey(in.want), SuggestedMode: advantage.ModeKey(truth.Mode),
	}, nil
}

// findRollModeRequest reads a request of the combat, or says it is not found.
func findRollModeRequest(ctx context.Context, c *combatTx, id string) (playdb.RollModeRequest, error) {
	row, err := c.q.GetRollModeRequest(ctx, playdb.GetRollModeRequestParams{EncounterID: c.enc.ID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return row, connect.NewError(connect.CodeNotFound, errors.New("roll mode request not found"))
	}
	if err != nil {
		return row, fmt.Errorf("find the roll mode request: %w", err)
	}
	return row, nil
}

// AnswerRollModeRequest implements playv1connect.CombatServiceHandler.
func (s *Service) AnswerRollModeRequest(
	ctx context.Context,
	req *connect.Request[playv1.AnswerRollModeRequestRequest],
) (*connect.Response[playv1.AnswerRollModeRequestResponse], error) {
	m, key, encID, err := masterCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId())
	if err != nil {
		return nil, err
	}
	reqID, err := parseCombatID(req.Msg.GetRequestId(), "roll mode request")
	if err != nil {
		return nil, err
	}
	decided, ok := advantage.ModeFromProto(req.Msg.GetDecidedMode())
	if !ok {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("decided_mode must be set"))
	}

	res, err := s.write(ctx, combatWrite{m: m, key: key, hash: idem.Hash(req.Msg), kind: eventRollModeAnswered, encounterID: encID}, func(c *combatTx) (any, error) {
		return s.answerRollMode(ctx, c, reqID, decided)
	})
	if err != nil {
		return nil, s.dbError(ctx, "answer a roll mode request", err)
	}
	out, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		s.publishEncounterChanged(ctx, m.CampaignID, d.enc)
		s.publishLogChanged(ctx, m.CampaignID, d.enc.ID, true)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.AnswerRollModeRequestResponse{Encounter: out}), nil
}

// answerRollMode records the master's answer. The same answer again writes
// nothing (a nil result).
func (s *Service) answerRollMode(ctx context.Context, c *combatTx, reqID string, decided combat.RollMode) (any, error) {
	row, err := findRollModeRequest(ctx, c, reqID)
	if err != nil {
		return nil, err
	}
	switch {
	case row.Status == "closed":
		return nil, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ROLL_MODE_REQUEST_CLOSED, "the request is closed")
	case row.Status == "answered" && advantage.ModeOfKey(conv.OrZero(row.DecidedMode)) != decided:
		return nil, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ROLL_MODE_REQUEST_CLOSED, "the request is answered already")
	case row.Status == "answered":
		return nil, nil // the same answer again: nothing differs
	}
	mode := advantage.ModeKey(decided)
	if _, err := c.q.AnswerRollModeRequest(ctx, playdb.AnswerRollModeRequestParams{ID: row.ID, DecidedMode: &mode, AnsweredAt: &c.now}); err != nil {
		return nil, fmt.Errorf("answer the roll mode request: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	attacker, _ := findCombatant(cs, row.CombatantID, combatViewer{master: true})
	target, _ := findCombatant(cs, row.TargetID, combatViewer{master: true})
	c.characterID = &attacker.CharacterID
	return actionEvent{
		Round: c.enc.Round, Secret: secretOf(attacker, target), Actor: attacker.ID, Target: target.ID, Key: row.AttackKey,
		RequestID: row.ID, RollMode: mode, SuggestedMode: row.SuggestedMode, Requested: row.RequestedMode,
	}, nil
}

// CancelRollModeRequest implements playv1connect.CombatServiceHandler.
func (s *Service) CancelRollModeRequest(
	ctx context.Context,
	req *connect.Request[playv1.CancelRollModeRequestRequest],
) (*connect.Response[playv1.CancelRollModeRequestResponse], error) {
	m, key, encID, err := memberCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId())
	if err != nil {
		return nil, err
	}
	reqID, err := parseCombatID(req.Msg.GetRequestId(), "roll mode request")
	if err != nil {
		return nil, err
	}
	res, err := s.write(ctx, combatWrite{m: m, key: key, hash: idem.Hash(req.Msg), kind: eventRollModeAnswered, encounterID: encID}, func(c *combatTx) (any, error) {
		return s.cancelRollMode(ctx, c, m, reqID)
	})
	if err != nil {
		return nil, s.dbError(ctx, "cancel a roll mode request", err)
	}
	out, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		s.publishEncounterChanged(ctx, m.CampaignID, d.enc)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.CancelRollModeRequestResponse{Encounter: out}), nil
}

// cancelRollMode takes a request back. One already closed writes nothing (a
// nil result).
func (s *Service) cancelRollMode(ctx context.Context, c *combatTx, m authz.Membership, reqID string) (any, error) {
	row, err := findRollModeRequest(ctx, c, reqID)
	if err != nil {
		return nil, err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	v := c.viewer(m, cs)
	attacker, err := findCombatant(cs, row.CombatantID, v)
	if err != nil {
		return nil, err
	}
	if err := v.mayAct(attacker); err != nil {
		return nil, err
	}
	if row.Status == "closed" {
		return nil, nil // taken back already
	}
	if err := c.q.CloseRollModeRequest(ctx, playdb.CloseRollModeRequestParams{ID: row.ID, AnsweredAt: &c.now}); err != nil {
		return nil, fmt.Errorf("close the roll mode request: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	c.characterID = &attacker.CharacterID
	return actionEvent{
		Round: c.enc.Round, Secret: attacker.Hidden, Actor: attacker.ID, Target: row.TargetID, Key: row.AttackKey,
		RequestID: row.ID, Canceled: true, SuggestedMode: row.SuggestedMode, Requested: row.RequestedMode,
	}, nil
}

// closeRequestsOf closes the open roll mode requests of a combatant: its turn
// ended, or its attack used one. It returns how many it closed.
func closeRequestsOf(ctx context.Context, c *combatTx, combatantID string) error {
	if _, err := c.q.CloseRollModeRequestsOf(ctx, playdb.CloseRollModeRequestsOfParams{CombatantID: combatantID, AnsweredAt: &c.now}); err != nil {
		return fmt.Errorf("close the roll mode requests: %w", err)
	}
	return nil
}

// rollModeRequestProto is a request as the caller reads it.
func rollModeRequestProto(r playdb.RollModeRequest, attackName string) *playv1.RollModeRequest {
	status := playv1.RollModeRequestStatus_ROLL_MODE_REQUEST_STATUS_PENDING
	switch r.Status {
	case "answered":
		status = playv1.RollModeRequestStatus_ROLL_MODE_REQUEST_STATUS_ANSWERED
	case "closed":
		status = playv1.RollModeRequestStatus_ROLL_MODE_REQUEST_STATUS_CLOSED
	}
	out := &playv1.RollModeRequest{
		Id: r.ID, CombatantId: r.CombatantID, TargetId: r.TargetID, AttackKey: r.AttackKey, AttackNamePt: attackName,
		SuggestedMode: advantage.ModeToProto[advantage.ModeOfKey(r.SuggestedMode)], RequestedMode: advantage.ModeToProto[advantage.ModeOfKey(r.RequestedMode)],
		Status: status, Reason: r.Reason, CreatedAt: timestampOrNil(&r.CreatedAt),
	}
	if r.DecidedMode != nil {
		out.DecidedMode = advantage.ModeToProto[advantage.ModeOfKey(*r.DecidedMode)]
	}
	return out
}

// diceRoll builds the API's DiceRoll.
func diceRoll(count, sides int32, faces []int32, modifier, total int32, physical bool) *playv1.DiceRoll {
	return &playv1.DiceRoll{DiceCount: count, DiceSides: sides, Faces: faces, Modifier: modifier, Total: total, Physical: physical}
}

// faces32 converts the faces a roll gave.
func faces32(faces []int) []int32 {
	out := make([]int32, len(faces))
	for i, f := range faces {
		out[i] = clamp32(f, 0, 1000)
	}
	return out
}

// rollInput is how the caller says a roll comes: rolled by the app, or a
// number typed from physical dice.
type rollInput struct {
	inApp bool
	typed int
	// dup is the typed d20 of the duplicates of Mirror Image and dupPin the one the server kept with a held roll; 0 for none.
	dup, dupPin   int
	dupPinReaders *playv1.DuplicateReaders // who reads the pinned face
	// typedFaces are the faces of a physical d20 pair (advantage or disadvantage,
	// d20_faces); typed alone is one face.
	typedFaces []int
	// rays are the physical d20s of each attack roll (ray) of a spell with several (ray_rolls), in the order of the rays:
	// one face, or the pair for advantage or disadvantage, each. ray is the 1-based entry being rolled, 0 for a roll of
	// the cast's own: it names the entry in the faces' refusals.
	rays [][]int
	ray  int
	// pool says typed is the sum of the physical dice of a spell's pool (not a
	// d20 face): CastSpell's pool_sum.
	pool bool
	// extraFaces are the faces of the physical dice an effect adds to the roll
	// (extra_die_faces: Bênção, Orientação).
	extraFaces []int32
}

// mustRollThisWay checks a player's way of rolling against the campaign's dice
// setting (RN-18): only a mode the master forced binds them (a typed value is
// refused when everybody rolls in the app, the app's roll when everybody rolls
// real dice); with "each player chooses" they pick on every roll, and their
// preference is only the default the screen offers. The master rolls either
// way, for anyone. Inside a change it reads the setting in the change's
// transaction (tx).
func (s *Service) mustRollThisWay(ctx context.Context, tx pgx.Tx, m authz.Membership, in rollInput) error {
	if m.Role == authz.RoleMaster {
		return nil
	}
	force, err := s.dice.ForcedDice(ctx, tx, m.CampaignID, m.UserID)
	if err != nil {
		return err
	}
	if force.refuses(in.inApp) {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WRONG_DICE_MODE, "this is not how the campaign has you roll your dice")
	}
	return nil
}

// downSet is the combatants of the list as a set, for aurasOf.
func downSet(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}
