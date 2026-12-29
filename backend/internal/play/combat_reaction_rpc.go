package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// answered is what answering a window did.
type answered struct {
	ev     actionEvent
	vitals []*playv1.CharacterVitals
	result *playv1.ReactionResult
	// kind is the session event kind when it is not reaction_answered (a Shield
	// that was used keeps reaction_used, and a pass the undo opens again is reaction_declined).
	kind string
	// held is the question a roll of the answer waits on (the Counterspell's check): the answer is not made yet.
	held *playv1.HeldRollOffer
	// publish tells the streams in the place of the usual hints, when the answer has its own.
	publish func(ctx context.Context, d *encounterData)
	// fill completes the result with what the replay of the held action made (what a
	// roll became), after the commit.
	fill func()
}

// answerInput is what AnswerReaction reads of its request before it touches anything.
type answerInput struct {
	key    string
	encID  string
	winID  string
	choice playv1.ReactionChoice
}

// parseAnswerInput reads the caller and the request of AnswerReaction. The refusals come
// in this order: the member, the key, the combat, the window, the answer.
func parseAnswerInput(ctx context.Context, msg *playv1.AnswerReactionRequest) (authz.Membership, answerInput, error) {
	m, err := heldMember(ctx, msg.GetCampaignId()) // a held roll's answer runs this again as the roller
	if err != nil {
		return m, answerInput{}, err
	}
	key, encID, err := parseCall(msg.GetIdempotencyKey(), msg.GetEncounterId())
	if err != nil {
		return m, answerInput{}, err
	}
	winID, err := parseCombatID(msg.GetWindowId(), "window")
	if err != nil {
		return m, answerInput{}, err
	}
	choice := msg.GetAnswer()
	if choice != playv1.ReactionChoice_REACTION_CHOICE_USE && choice != playv1.ReactionChoice_REACTION_CHOICE_PASS {
		return m, answerInput{}, connect.NewError(connect.CodeInvalidArgument, errors.New("answer must be USE or PASS"))
	}
	if choice == playv1.ReactionChoice_REACTION_CHOICE_PASS && len(msg.GetTargets()) > 0 { // whatever the window
		return m, answerInput{}, badTargets(targetsNotUsed)
	}
	if choice == playv1.ReactionChoice_REACTION_CHOICE_PASS {
		if err := diceNotUsed(msg); err != nil {
			return m, answerInput{}, err
		}
	}
	return m, answerInput{key: key, encID: encID, winID: winID, choice: choice}, nil
}

// AnswerReaction implements playv1connect.CombatServiceHandler.
func (s *Service) AnswerReaction(
	ctx context.Context,
	req *connect.Request[playv1.AnswerReactionRequest],
) (*connect.Response[playv1.AnswerReactionResponse], error) {
	if err := refuseConfirmed(ctx, req.Msg); err != nil {
		return nil, err
	}
	m, in, err := parseAnswerInput(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	// An opportunity attack's offer is a window too: "Deixar passar" turns it down; the
	// attack itself is RollAttack's (opportunity_offer_id).
	if _, err := s.queries.GetOpportunityOffer(ctx, playdb.GetOpportunityOfferParams{EncounterID: in.encID, ID: in.winID}); err == nil {
		return s.answerOpportunityOffer(ctx, m, in, req.Msg)
	}
	// A readied action's window runs the held action in its own change (ready_answer.go).
	if out, handled, err := s.answerReadied(ctx, m, in, req.Msg); handled {
		return out, err
	}

	// A feature's window runs the feature in its own change (feature_window_answer.go).
	if out, handled, err := s.answerFeature(ctx, m, in, req.Msg); handled {
		return out, err
	}

	altKind := eventReactionUsed // a retry finds its answer's own kind
	if in.choice == playv1.ReactionChoice_REACTION_CHOICE_PASS {
		altKind = eventReactionDeclined
	}
	var got answered
	res, err := s.write(ctx, combatWrite{m: m, key: in.key, hash: idem.Hash(req.Msg), kind: eventReactionAnswered, altKind: altKind, encounterID: in.encID, sameHeld: retryOfHeld(req.Msg)}, func(c *combatTx) (any, error) {
		got = answered{}
		return s.answerWindow(ctx, c, m, in, req.Msg, &got)
	})
	if err != nil {
		return nil, s.dbError(ctx, "answer a reaction", err)
	}
	if got.held != nil { // the d20 is kept for a question: only the held roll was written
		enc, err := s.finish(ctx, m, res, s.changed(m.CampaignID))
		if err != nil {
			return nil, err
		}
		return connect.NewResponse(&playv1.AnswerReactionResponse{Encounter: enc, HeldRollOffer: got.held}), nil
	}
	ev, err := resultEvent(res, got.ev)
	if err != nil {
		return nil, s.dbError(ctx, "read the answer", err)
	}
	out, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		s.publishAnswer(ctx, m.CampaignID, d, ev, got, res.pushed)
	})
	if err != nil {
		return nil, err
	}
	if got.fill != nil {
		got.fill()
	}
	return connect.NewResponse(&playv1.AnswerReactionResponse{Encounter: out, Result: got.result}), nil
}

// publishAnswer tells the streams of an answered window: the answer's own hints, else the usual ones.
func (s *Service) publishAnswer(ctx context.Context, campaignID string, d *encounterData, ev actionEvent, got answered, pushed []*forcedMove) {
	if got.publish != nil {
		got.publish(ctx, d)
		return
	}
	s.publishEncounterChanged(ctx, campaignID, d.enc)
	s.publishLogChanged(ctx, campaignID, d.enc.ID, !ev.Secret && !ev.otherSideHidden(nil))
	for _, v := range got.vitals {
		s.publishVitals(ctx, campaignID, v)
	}
	s.publishPushed(ctx, campaignID, d, pushed)
}

// answerOpportunityOffer answers the window that is an opportunity-attack offer: only
// "Deixar passar" is made here.
func (s *Service) answerOpportunityOffer(ctx context.Context, m authz.Membership, in answerInput, msg *playv1.AnswerReactionRequest) (*connect.Response[playv1.AnswerReactionResponse], error) {
	if in.choice == playv1.ReactionChoice_REACTION_CHOICE_USE {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("an opportunity attack is made with RollAttack and opportunity_offer_id"))
	}
	out, err := s.answerOffer(ctx, m, msg.GetEncounterId(), in.winID, msg.GetIdempotencyKey(), offerDeclined)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.AnswerReactionResponse{Encounter: out, Result: &playv1.ReactionResult{Kind: playv1.ReactionKind_REACTION_KIND_OPPORTUNITY, ByMaster: m.Role == authz.RoleMaster}}), nil
}

// answerWindow is the write of AnswerReaction: the window's kind picks who answers it.
func (s *Service) answerWindow(ctx context.Context, c *combatTx, m authz.Membership, in answerInput, msg *playv1.AnswerReactionRequest, got *answered) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	w, reactor, err := s.windowToAnswer(ctx, c, m, in.winID)
	if err != nil {
		return nil, err
	}
	if err := fieldsNotUsed(msg); err != nil { // a READIED window never gets here
		return nil, err
	}
	use := in.choice == playv1.ReactionChoice_REACTION_CHOICE_USE
	c.unheard = windowTriggerOf(w).Quiet       // before the answer writes any event
	c.warn.Confirm(msg.GetConfirmedRules()...) // the reactions ask with settleRules, after their checks
	switch reaction.Kind(w.Kind) {
	case reaction.Contest:
		return nil, errContestWindow()
	case reaction.Shield:
		err = s.answerShield(ctx, c, w, reactor, use, msg, got)
	case reaction.MasterCheck:
		err = s.answerMasterCheck(ctx, c, m, w, use, got)
	case reaction.Concentration:
		err = s.answerConcentration(ctx, c, m, w, reactor, use, got)
	case reaction.EffectSave:
		err = errEffectSaveWindow()
	case reaction.LegendaryResistance:
		err = s.answerLegendaryResistance(ctx, c, m, w, use, msg.GetCreatureIds(), got)
	case reaction.ParryKind:
		err = s.answerParry(ctx, c, w, reactor, use, got)
	default:
		err = s.answerMore(ctx, c, m, w, reactor, use, msg, got)
	}
	if err != nil {
		return nil, err
	}
	if got.held != nil {
		return nil, nil
	}
	s.hushWindowAnswer(c, w, got)
	if got.kind != "" {
		c.kind = got.kind
	}
	if err := errors.Join(touch(ctx, c), keepOtherSide(ctx, c, w, &got.ev)); err != nil {
		return nil, err
	}
	got.ev.Round = c.enc.Round
	return got.ev, nil
}

// keepOtherSide keeps with a reaction's event that the other side was hidden then, for the log and its hint (RN-10).
// The answer to a window of a held action keeps the hold's group, and is noted for the release that may follow it.
func keepOtherSide(ctx context.Context, c *combatTx, w playdb.ReactionWindow, ev *actionEvent) error {
	if w.HoldID != nil && ev.Reaction != nil {
		ev.Reaction.Group = w.GroupID
		c.answered = append(c.answered, answeredRef{window: w.ID, ev: ev.Reaction})
	}
	cs, err := listCombatants(ctx, c)
	other, _ := combatantByID(cs, windowTriggerOf(w).Actor)
	ev.AttackerHidden = ev.AttackerHidden || other.Hidden
	return err
}

// MarkReactionRolling implements playv1connect.CombatServiceHandler. The reactor's player sets the
// window's `rolling` mark for the master's clock, or takes it off with `clear`. The master, without `clear`, on an open
// READIED window of a player's character, only begins the wait (`rolling` stays the player's own mark). Neither writes anything else: no session
// event, no log line (the closure returns no payload), so nothing is logged or bumped, and a retry or a second tab only
// sets or clears the same mark again. A mark that changes nothing writes and tells nothing; one that does tells the master
// and the reactor's player alone: no other player reads the wait.
func (s *Service) MarkReactionRolling(
	ctx context.Context,
	req *connect.Request[playv1.MarkReactionRollingRequest],
) (*connect.Response[playv1.MarkReactionRollingResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	encID, err := parseCombatID(req.Msg.GetEncounterId(), "encounter")
	if err != nil {
		return nil, err
	}
	winID, err := parseCombatID(req.Msg.GetWindowId(), "window")
	if err != nil {
		return nil, err
	}
	if _, known := playv1.ReactionBusy_name[int32(req.Msg.GetBusy())]; !known {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("busy is not a ReactionBusy"))
	}
	var changed bool
	var reactorUser string
	// The window's own id is the key: no event is written, so it is never looked up as one.
	res, err := s.write(ctx, combatWrite{m: m, key: winID, kind: eventReactionAnswered, encounterID: encID}, func(c *combatTx) (any, error) {
		var err error
		changed, reactorUser, err = s.markRolling(ctx, c, m, winID, req.Msg.GetClear(), req.Msg.GetBusy())
		return nil, err
	})
	if err != nil {
		return nil, s.dbError(ctx, "mark a reaction as being rolled", err)
	}
	out, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		if !changed {
			return
		}
		say, msg := s.sayOf(ctx), encounterChangedMessage(d.enc)
		mine := msg // the reactor's player reads the blind copy on a fog map, as every player does
		if blind := s.playersHintOf(ctx, m.CampaignID, d.enc); blind != nil {
			mine = blind
		}
		say(m.CampaignID, live.Event{Audience: live.Audience{Master: true}, Message: msg})
		say(m.CampaignID, live.Event{Audience: live.Audience{UserID: reactorUser}, Message: mine})
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.MarkReactionRollingResponse{Encounter: out}), nil
}

// markRolling is the write of MarkReactionRolling: the mark on, or off when asked to. The mark is the reactor
// player's own: the master reads it, never sets it or takes it off. The master's call on an open READIED window of a
// player's character only begins the wait, once, and leaves the mark as it is. It returns no payload: the change is kept
// and nothing is written to the log; changed says the call was a change (one already as asked writes nothing: a retry
// or a second tab only sets or clears the same mark), busy is what the player is busy with (unspecified is the map), and reactorUser is the reactor's player, who is told with the master.
func (s *Service) markRolling(ctx context.Context, c *combatTx, m authz.Membership, winID string, off bool, busy playv1.ReactionBusy) (changed bool, reactorUser string, err error) {
	if err := notEnded(c.enc); err != nil {
		return false, "", err
	}
	master := m.Role == authz.RoleMaster
	if master && off {
		return false, "", errWindowDenied()
	}
	w, reactor, err := s.windowToAnswer(ctx, c, m, winID)
	if err != nil {
		return false, "", err
	}
	if master && !waitsForItsPlayer(w, reactor) {
		return false, "", errWindowDenied()
	}
	reactorUser = conv.OrZero(reactor.UserID)
	t := windowTriggerOf(w)
	if reaction.Kind(w.Kind) != reaction.Readied {
		busy = playv1.ReactionBusy_REACTION_BUSY_UNSPECIFIED // the mark of any other window is a die
	}
	if master {
		changed = beginWait(&t, c.now)
	} else {
		changed = setMark(&t, off, busy, c.now)
	}
	if !changed {
		return false, reactorUser, nil
	}
	if err := setWindowTrigger(ctx, c.q, w.ID, t); err != nil {
		return false, "", err
	}
	return true, reactorUser, touch(ctx, c)
}

// waitsForItsPlayer says the window is a READIED window of a player's character: the only one the master's call begins the wait of.
func waitsForItsPlayer(w playdb.ReactionWindow, reactor playdb.Combatant) bool {
	return reaction.Kind(w.Kind) == reaction.Readied && reactor.UserID != nil && !isCreature(reactor)
}

// beginWait is the master's call: it begins the wait, once, and leaves the mark the player's. It says whether t changed.
func beginWait(t *windowTrigger, now time.Time) bool {
	if t.WaitBegan != nil {
		return false
	}
	t.WaitBegan = &now
	return true
}

// setMark is the player's call: the mark on with what the player is busy with, or off with off; the first mark begins the wait
// and nothing after it moves it. It says whether t changed.
func setMark(t *windowTrigger, off bool, busy playv1.ReactionBusy, now time.Time) bool {
	if busy == playv1.ReactionBusy_REACTION_BUSY_UNSPECIFIED {
		busy = playv1.ReactionBusy_REACTION_BUSY_MAP
	}
	if t.Rolling == !off && (off || (t.WaitBegan != nil && busyOf(*t) == busy)) {
		return false
	}
	t.Rolling, t.Busy = !off, busy
	if off {
		t.Busy = playv1.ReactionBusy_REACTION_BUSY_UNSPECIFIED
	}
	if !off && t.WaitBegan == nil {
		t.WaitBegan = &now
	}
	return true
}

// setWindowTrigger writes the trigger of an open window and nothing else.
func setWindowTrigger(ctx context.Context, q *playdb.Queries, id string, t windowTrigger) error {
	return putTrigger(ctx, q, &playdb.ReactionWindow{ID: id}, t)
}

// putTrigger is setWindowTrigger that leaves in w the window as written.
func putTrigger(ctx context.Context, q *playdb.Queries, w *playdb.ReactionWindow, t windowTrigger) error {
	body, err := json.Marshal(t)
	if err != nil {
		return fmt.Errorf("encode the window's trigger: %w", err)
	}
	if *w, err = q.SetReactionWindowTrigger(ctx, playdb.SetReactionWindowTriggerParams{ID: w.ID, Trigger: body}); err != nil {
		return fmt.Errorf("write the window's trigger: %w", err)
	}
	return nil
}

// answerShield answers a Shield window: "Usar Escudo Arcano" casts it, "Deixar
// passar" lets the hit go on.
func (s *Service) answerShield(ctx context.Context, c *combatTx, w playdb.ReactionWindow, reactor playdb.Combatant, use bool, req *playv1.AnswerReactionRequest, got *answered) error {
	if w.PendingDamageID == nil {
		return fmt.Errorf("the shield window %s holds no hit", w.ID)
	}
	p, err := c.q.GetPendingDamage(ctx, playdb.GetPendingDamageParams{EncounterID: c.enc.ID, ID: *w.PendingDamageID})
	if err != nil {
		return fmt.Errorf("find the pending damage: %w", err)
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	attacker, err := attackerOf(ctx, c, cs, p)
	if err != nil {
		return err
	}
	if !use {
		ev, err := s.passShield(ctx, c, w, p, reactor)
		got.ev, got.kind = ev, eventReactionDeclined
		got.result = &playv1.ReactionResult{Kind: playv1.ReactionKind_REACTION_KIND_SHIELD, ByMaster: c.master}
		return err
	}
	ev, vitals, err := s.useShield(ctx, c, w, p, attacker, reactor, req.GetSlot())
	if err != nil {
		return err
	}
	got.ev, got.kind = ev, eventReactionUsed
	if vitals != nil {
		got.vitals = append(got.vitals, vitals)
	}
	got.result = &playv1.ReactionResult{
		Kind: playv1.ReactionKind_REACTION_KIND_SHIELD, ByMaster: c.master, Used: true,
		Result: &playv1.ReactionResult_Shield{Shield: &playv1.ShieldResult{Stopped: ev.Stopped}},
	}
	return nil
}

// answerMasterCheck answers the master's check of the table rule "Sempre": only the
// master, and only "Sem reação" (an enemy that has a reaction has a window of its own).
func (s *Service) answerMasterCheck(ctx context.Context, c *combatTx, m authz.Membership, w playdb.ReactionWindow, use bool, got *answered) error {
	if m.Role != authz.RoleMaster {
		return errWindowDenied()
	}
	if use {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("an enemy that can react has its own window: answer that one"))
	}
	if _, err := s.closeWindow(ctx, c, w, windowAnswered, reaction.ReasonNone, windowOutcome{ByMaster: true}, ""); err != nil {
		return err
	}
	t := windowTriggerOf(w)
	got.ev = actionEvent{Round: c.enc.Round, Secret: true, Actor: t.Actor, Reaction: &reactionEvent{Kind: string(reaction.MasterCheck), Window: w.ID, ByMaster: true}}
	got.result = &playv1.ReactionResult{Kind: playv1.ReactionKind_REACTION_KIND_MASTER_CHECK, ByMaster: true}
	return nil
}

// answerConcentration is the master keeping a concentration without a roll through
// AnswerReaction; the saves themselves go through ResolveConcentrationSave.
func (s *Service) answerConcentration(_ context.Context, _ *combatTx, _ authz.Membership, _ playdb.ReactionWindow, _ playdb.Combatant, _ bool, _ *answered) error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New("a concentration save is answered with ResolveConcentrationSave"))
}

// errEffectSaveWindow is AnswerReaction on the saving throw an effect asks (RN-22): it
// is answered with RollEffectSave, never here.
func errEffectSaveWindow() error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New("an effect's saving throw is answered with RollEffectSave"))
}

// answerMore answers the reactions that are not Shield, the master's check or the
// concentration save.
func (s *Service) answerMore(ctx context.Context, c *combatTx, m authz.Membership, w playdb.ReactionWindow, reactor playdb.Combatant, use bool, req *playv1.AnswerReactionRequest, got *answered) error {
	switch reaction.Kind(w.Kind) {
	case reaction.CounterspellKind:
		return s.answerCounterspell(ctx, c, w, reactor, use, req, got)
	case reaction.UncannyDodgeKind:
		return s.answerUncannyDodge(ctx, c, w, reactor, use, got)
	case reaction.DeflectKind:
		return s.answerDeflect(ctx, c, w, reactor, use, req, got)
	case reaction.ManeuverReduceKind:
		return s.answerManeuverReduce(ctx, c, w, reactor, use, req, got)
	case reaction.ProtectionKind:
		return s.answerProtection(ctx, c, w, reactor, use, got)
	case reaction.CuttingWords:
		return s.answerCuttingWords(ctx, c, w, reactor, use, req, got)
	case reaction.HellishRebukeKind:
		return s.answerHellishRebuke(ctx, c, m, w, reactor, use, req, got)
	case reaction.FeatherFall:
		return s.answerFeatherFall(ctx, c, w, reactor, use, req, got)
	case reaction.SlowFall:
		return s.answerSlowFall(ctx, c, w, reactor, use, got)
	case reaction.Dismount:
		return s.answerDismount(ctx, c, w, reactor, use, got)
	}
	return connect.NewError(connect.CodeUnimplemented, fmt.Errorf("the reaction %s is not built yet", w.Kind))
}
