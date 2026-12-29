package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/latejoin"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// The master's "Desfazer" (MR-012, MR-014): one step back, a compensating
// event. Only the very last change of the session can be undone, and only
// when it is one of the actions below: a later change that is not one (a turn passing)
// leaves nothing to undo. The walk passes over some (chainRules), and a correction of the
// vitals among them refuses the undo of what names the character (refuseCorrected). The master's confirming a death
// is not one of them: the character is dead in the characters module. The events keep what was before
// (actionEvent: Before, ActionBefore...), and the undo writes it back.

// undoableKinds are the events UndoLastAction can take back.
var undoableKinds = []string{
	eventAttackRolled, eventDamageRolled, eventDamageApplied, eventDamageDiscarded, eventActionTaken, eventHitPointsAdjusted,
	eventSpellCast, eventReactionUsed, eventReactionDeclined, eventDeathSaveRolled, eventConditionsSet,
	eventCombatantMoved, eventTrapTriggered, eventWildShapeStarted, eventWildShapeEnded, eventFamiliarSight,
	eventHideResolved, // only the master's reveal of a hider (undoableHideResolved)
	eventLegendarySpent, eventGearSwapped, eventFeatureUsed, eventCombatantMounted, eventCombatantDismounted,
	eventActionReadied, eventReadiedFired,
	eventFavorGranted, eventFavorPassed, eventFavorAskRefused, eventFavorPassCanceled,
	eventConcentrationSaveAsked, eventConcentrationSaveRolled,
	eventCombatantsAdded, eventInitiativeSubmitted, // only the ones of a running fight (lateUndoable)
	eventLegendarySaveAnswered,
	eventZoneMoved, // by hand only: the drift of an area keeps nothing to put back (chainAction)
	eventZoneMembersSet,
	eventHitRider,         // only the answer to a feature's offer (undoableRiderAnswer)
	eventConsumableUsed,   // one used in a running combat (lateUndoable)
	eventReactionAnswered, // a Hellish Rebuke's, and a pass's or a Counterspell's on a held action (startsAction)
}

// leavesHPAlone are the undoable kinds that keep no holds: their undo writes no hit points, but for the temporary ones the
// effect of a feature's answer gave (featureEffectBack). An asked concentration save is not one: a failed one can clear
// temporary hit points (Heroism's), which its undo gives back.
var leavesHPAlone = []string{
	eventAttackRolled, eventDamageDiscarded, eventReactionDeclined, eventConditionsSet,
	eventCombatantMoved, eventFamiliarSight, eventHideResolved, eventLegendarySpent, eventGearSwapped, eventCombatantMounted, eventCombatantDismounted,
	eventActionReadied, eventReadiedFired,
	eventFavorGranted, eventFavorPassed, eventFavorAskRefused, eventFavorPassCanceled,
	eventHitRider,
	eventCombatantsAdded, eventInitiativeSubmitted,
}

// recentEvents is how many of the session's latest events the search for the
// last action reads: each undo leaves two rows behind, so this allows dozens.
const recentEvents = 100

// lastAction finds the event an undo would take back among the session's
// latest events, newest first: the first one an undo did not take back
// already, if it belongs to this combat and is an action. Anything else
// being the last change leaves nothing to undo.
func lastAction(recent []playdb.ListRecentSessionEventsRow, encounterID string) (playdb.ListRecentSessionEventsRow, bool) {
	undone := map[string]bool{}
	for _, e := range recent {
		if e.Kind == eventActionUndone {
			markUndone(undone, e.Payload)
			continue
		}
		if undone[e.ID] {
			continue
		}
		switch chainVerdictOf(chainEvent{recent: recent, row: e, encounterID: encounterID, undone: undone}) {
		case chainSkip:
			continue
		case chainTake:
			return e, true
		}
		return playdb.ListRecentSessionEventsRow{}, false
	}
	return playdb.ListRecentSessionEventsRow{}, false
}

// markUndone notes the events an undo event took back, from its payload: the one it
// names and the older ones it took back with it (UndoneAlso).
func markUndone(undone map[string]bool, payload []byte) {
	if ev, err := readEvent(payload); err == nil {
		undone[ev.Undone] = true
		for _, id := range ev.UndoneAlso {
			undone[id] = true
		}
	}
}

// chainVerdict is what one rule of the walk says of the event it looks at.
type chainVerdict int

const (
	// chainGoOn: the rule has nothing to say, the next one looks.
	chainGoOn chainVerdict = iota
	// chainSkip: the event never closes the undo chain, the walk goes on past it.
	chainSkip
	// chainClose: the event is the last change and nothing an undo can take back.
	chainClose
	// chainTake: the event is the action to undo.
	chainTake
)

// chainEvent is the event the walk looks at, with what the rules read of it.
type chainEvent struct {
	recent      []playdb.ListRecentSessionEventsRow
	row         playdb.ListRecentSessionEventsRow
	encounterID string
	undone      map[string]bool // the events newer than row that an undo took back
}

// payload reads the event; ok is false for a payload that is not one.
func (c chainEvent) payload() (ev actionEvent, ok bool) {
	ev, err := readEvent(c.row.Payload)
	return ev, err == nil
}

// chainRules are the rules of the walk, in the order they look at an event: the first
// that says something decides. The last one always does.
var chainRules = []func(c chainEvent) chainVerdict{
	chainCreatures,
	chainAmmunition,
	chainCastZoneCatch,
	chainConcentrationEnd,
	chainReadiedDefeat,
	chainReadied,
	chainStateEndedByVitals,
	chainOffer,
	chainMoveCompanions,
	chainPuzzle,
	chainFavor,
	chainTrapOutside,
	chainShapeAndSight,
	chainHeld,
	chainProtection,
	chainResistance,
	chainReminder,
	chainSwitch,
	chainHeldFall,
	chainRevive,
	chainHideDecision,
	chainForcedFall,
	chainAction,
}

// chainVerdictOf runs the rules on an event. An action is taken only if what it released can be too.
func chainVerdictOf(c chainEvent) chainVerdict {
	for _, rule := range chainRules {
		switch v := rule(c); v {
		case chainGoOn:
		case chainTake:
			return releasedVerdict(c)
		default:
			return v
		}
	}
	return chainClose
}

// chainAmmunition: the piece of ammunition a shot took is written before the attack's own event, which is what an undo
// acts on: the line stays in the log, and it never closes the undo chain.
func chainAmmunition(c chainEvent) chainVerdict {
	if c.row.Kind == eventAmmunitionSpent {
		return chainSkip
	}
	return chainGoOn
}

// chainCreatures: the creatures a cast or a concentration's end made or dismissed (written before the change's own event,
// which an undo acts on) and a changed prepared list (the sheet's, no action of the combat) never close the undo chain.
func chainCreatures(c chainEvent) chainVerdict {
	if c.row.Kind == eventCreatureSummoned || c.row.Kind == eventCreatureDismissed || c.row.Kind == eventCharacterSpellsPrepared {
		return chainSkip
	}
	return chainGoOn
}

// chainStateEndedByVitals: a table state that ended at 0 hit points or by the master's
// correction is written before the change's own event. The line stays in the log (the
// state is off, and an undo of the hit points does not turn it on), and it never closes the
// undo chain.
func chainStateEndedByVitals(c chainEvent) chainVerdict {
	if c.row.Kind != eventStateChanged {
		return chainGoOn
	}
	if ev, ok := c.payload(); ok && ev.StateKind == stateTable && !ev.StateStarted && (ev.StateReason == stateEndIncapacitated || ev.StateReason == stateEndMaster) {
		return chainSkip
	}
	return chainGoOn
}

// zoneDamageLine says the event is a zone's damage line written before its roll (catchWithoutSave): no linked damage, not one.
func zoneDamageLine(kind string, ev actionEvent) bool {
	return kind == eventZoneTriggered && ev.Pending != "" && ev.Lasting != nil && ev.Lasting.Change == "damage"
}

// chainCastZoneCatch: a creature caught by a zone at the cast (Grease, Entangle) is written after the cast's own
// event, which is what an undo acts on: the line stays, what it changed goes with the cast, and it never closes
// the undo chain. The same holds for the answer of a player's character to that catch, for the lines of the catches of
// an action or a move of an area by hand, and of the answers to their saves, with the effects an answer put on or ended,
// which go with it, and for the line of a
// damage that asked no save (zoneDamageLine): it goes with the movement that opened it. The "revealed" line of a
// creature an area made appear never closes the chain either; it is undone with the change it belongs to.
func chainCastZoneCatch(c chainEvent) chainVerdict {
	if c.row.Kind == eventCombatantHiddenSet { // the line of an area's reveal, written beside the change that made it
		if ev, ok := c.payload(); ok && ev.ByArea {
			return chainSkip
		}
	}
	if !slices.Contains([]string{eventZoneTriggered, eventLastingSaved, eventLastingAdded, eventLastingEnded}, c.row.Kind) {
		return chainGoOn
	}
	if ev, ok := c.payload(); ok && (ev.ByZoneMove || zoneDamageLine(c.row.Kind, ev) || (ev.Lasting != nil && ev.Lasting.Reason == zoneWhyCast)) {
		return chainSkip
	}
	return chainGoOn
}

// chainConcentrationEnd: the marked line of an ended concentration (concentrationEnd) is written
// before the event of what caused it, never closes the chain, and goes with it when that is
// undone.
func chainConcentrationEnd(c chainEvent) chainVerdict {
	if ev, ok := c.payload(); ok && ev.Reaction != nil && ev.Reaction.Kind == concentrationEnd {
		return chainSkip
	}
	return chainGoOn
}

// chainOffer: the offers a move made are written before the move's own event, the same
// way: the undo acts on the move. One the master made by hand (a combat without a grid)
// is no part of a move: it closes the chain, and the master withdraws it instead.
func chainOffer(c chainEvent) chainVerdict {
	if c.row.Kind != eventOpportunityOffered {
		return chainGoOn
	}
	if ev, ok := c.payload(); ok && ev.ByHand {
		return chainClose
	}
	return chainSkip
}

// chainMoveCompanions: a door a move opened is written before the move's own event too.
// An undo of the move leaves the door open (a door opened stays opened), and the line
// stays: it never closes the chain either.
func chainMoveCompanions(c chainEvent) chainVerdict {
	if c.row.Kind == eventDoorOpened || c.row.Kind == eventHideEnded {
		return chainSkip
	}
	return chainGoOn
}

// chainPuzzle: a puzzle shown, solved, reset or closed is no action of the combat
// (MR-038), and the clue a solve gave is written just before the solve's own event:
// neither closes the chain.
func chainPuzzle(c chainEvent) chainVerdict {
	if strings.HasPrefix(c.row.Kind, "puzzle_") || clueOfASolve(c.recent, c.row) {
		return chainSkip
	}
	return chainGoOn
}

// chainFavor: a favor event written outside this combat (or one that is no answer: the ask, the prompt) is no action of the combat, as
// a puzzle isn't, and never closes the chain. A grant, an accepted pass or an answer to one written in this combat is its action.
func chainFavor(c chainEvent) chainVerdict {
	if strings.HasPrefix(c.row.Kind, "favor_") {
		if slices.Contains(favorUndoKinds, c.row.Kind) && c.row.EncounterID != nil && *c.row.EncounterID == c.encounterID {
			return chainGoOn
		}
		return chainSkip
	}
	return chainGoOn
}

// chainTrapOutside: what the traps did that is not this combat's never closes the chain:
// a trap noticed after a move (the knowledge stays after an undo), a firing, a search or
// a disarm outside a combat or in another one, and the master settling a trap damage that
// has no combat (MR-035).
func chainTrapOutside(c chainEvent) chainVerdict {
	if trapOutsideTheChain(c.row, c.encounterID) {
		return chainSkip
	}
	return chainGoOn
}

// chainShapeAndSight: a form that ended because the beast fell, and a sight that ended at
// a turn start or by the player's hand, are no action to undo: the first is part of the
// damage that did it (written before it), the others change nothing an undo can put back.
func chainShapeAndSight(c chainEvent) chainVerdict {
	if c.row.Kind != eventWildShapeEnded && c.row.Kind != eventFamiliarSight {
		return chainGoOn
	}
	ev, ok := c.payload()
	if ok && c.row.Kind == eventWildShapeEnded && endsBySelf(ev.Reason) {
		return chainSkip
	}
	if !ok || (c.row.Kind == eventFamiliarSight && ev.Sight != "start") {
		return chainClose
	}
	return chainGoOn
}

// chainHeld: the event that stands for a held action (combat_reaction_hold.go) is an action of its own once nothing of it
// stands: never released, or the answer that released it was taken back. While that answer stands, the released action
// was undone alone and the hold is passed over.
func chainHeld(c chainEvent) chainVerdict {
	ev, ok := c.payload()
	if !ok || ev.Reaction == nil || !ev.Reaction.Hold {
		return chainGoOn
	}
	if slices.ContainsFunc(c.recent, func(e playdb.ListRecentSessionEventsRow) bool {
		a, err := readEvent(e.Payload)
		return err == nil && a.Reaction != nil && a.Reaction.Released != "" && a.Reaction.Group == ev.Reaction.Group && !c.undone[e.ID]
	}) {
		return chainSkip
	}
	return chainGoOn
}

// chainProtection: a Protection that was used is written beside the attack roll it released and
// never closes the chain: the undo acts on the attack and gives the reaction back (ProtectedBy).
func chainProtection(c chainEvent) chainVerdict {
	if ev, ok := c.payload(); ok && ev.Reaction != nil && ev.Reaction.Kind == string(reaction.ProtectionKind) && ev.Reaction.Used {
		return chainSkip
	}
	return chainGoOn
}

// switchKinds are the master's switches: how a monster's Parry is decided, the sunlight, who reads the name of a
// concentration, who stands beside a combatant in a combat without a map, a cover, a creature hidden or shown and
// a correction of vitals. Calling the switch again changes it
// back, so the undo passes over them.
var switchKinds = []string{eventMonsterReactionSet, eventSunlightSet, eventConcentrationNameSet, eventBesideSet, eventCoverSet, eventCombatantHiddenSet, eventCharacterVitalsAdjusted}

// chainSwitch: a switch never closes the chain: the undo goes on to the action before it.
func chainSwitch(c chainEvent) chainVerdict {
	if slices.Contains(switchKinds, c.row.Kind) {
		return chainSkip
	}
	return chainGoOn
}

// chainResistance: the master's answer to a Legendary Resistance window is written beside the cast it released
// and never closes the chain: the undo acts on the cast and gives the uses back (resistedBack).
func chainResistance(c chainEvent) chainVerdict {
	if ev, ok := c.payload(); ok && c.row.Kind == eventReactionAnswered && ev.Reaction != nil && ev.Reaction.Kind == string(reaction.LegendaryResistance) {
		return chainSkip
	}
	return chainGoOn
}

// chainHeldFall: a fall whose damage waited for a Feather Fall landed by itself: the hit
// points it took were not written with the firing, so the firing is no longer undoable.
func chainHeldFall(c chainEvent) chainVerdict {
	if c.row.Kind != eventTrapTriggered {
		return chainGoOn
	}
	if ev, ok := c.payload(); ok && ev.Trap != nil && ev.Trap.Held {
		return chainClose
	}
	return chainGoOn
}

// chainRevive: a Revivify cast is not undone: the creature lives again in the characters
// module, as after the master's Reviver, and the diamonds are spent. It closes the chain.
func chainRevive(c chainEvent) chainVerdict {
	if c.row.Kind != eventSpellCast {
		return chainGoOn
	}
	if ev, ok := c.payload(); ok && ev.FxKind == rules.SpellKindRevive {
		return chainClose
	}
	return chainGoOn
}

// chainHideDecision: the master's decision on a hide attempt is not undone, his reveal of
// a hider is. Of the answers to a hit's offers, only a feature's is.
func chainHideDecision(c chainEvent) chainVerdict {
	if c.row.Kind == eventHideResolved && !undoableHideResolved(c.row.Payload) {
		return chainClose
	}
	if c.row.Kind == eventHitRider && !undoableRiderAnswer(c.row.Payload) {
		return chainClose
	}
	return chainGoOn
}

// chainForcedFall: an action whose change threw a rider at 0 hit points off its mount (the fall is written before the action's own
// event, with no window: openMountSave) is no action an undo can take back, as the push whose save was answered is not. The change's own
// events are the ones between the action's and the previous action's: the walk reads them all. A fall marked Apart is of no
// action's change. Nor is an answer to a save or a pass whose change passed a held turn (its rows before it have no key).
func chainForcedFall(c chainEvent) chainVerdict {
	if !slices.Contains(undoableKinds, c.row.Kind) {
		return chainGoOn
	}
	i := slices.IndexFunc(c.recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == c.row.ID })
	if i < 0 {
		return chainGoOn
	}
	answer := slices.Contains([]string{eventConcentrationSaveRolled, eventReactionDeclined, eventReactionUsed, eventReactionAnswered}, c.row.Kind)
	for _, e := range c.recent[i+1:] {
		answer = answer && e.IdempotencyKey == nil // still in the answer's own change
		if answer && e.Kind == eventTurnEnded {
			return chainClose
		}
		if startsAction(e) {
			break // the previous action's event: what is older is not this change's
		}
		if e.Kind != eventRiderThrown {
			continue
		}
		if ev, err := readEvent(e.Payload); err == nil && ev.Reaction != nil && ev.Reaction.Window == "" && !ev.Reaction.Apart {
			return chainClose
		}
	}
	return chainGoOn
}

// chainAction: the action of this combat an undo can take back, or the end of the chain.
func chainAction(c chainEvent) chainVerdict {
	e := c.row
	if !startsAction(e) || e.EncounterID == nil || *e.EncounterID != c.encounterID {
		return chainClose
	}
	// A move written before the undo knew moves says where it came from
	// nowhere: there is nothing to put back.
	if e.Kind == eventCombatantMoved {
		if ev, ok := c.payload(); !ok || ev.From == nil {
			return chainClose
		}
	}
	if e.Kind == eventZoneMoved || e.Kind == eventZoneMembersSet {
		if ev, ok := c.payload(); !ok || ev.ZoneMove == nil {
			return chainClose
		}
	}
	if ev, ok := c.payload(); !lateUndoable(c) || ok && ev.AreaLost { // what its areas did was not kept
		return chainClose
	}
	return chainTake
}

// lateUndoable says an addition, an initiative or a use of a consumable is one the undo can take back: the entry of a
// player's character into a running fight, a roll made in one (#1625) and a use in a running combat. Any other event of
// the kinds passes as it is.
func lateUndoable(c chainEvent) bool {
	if c.row.Kind == eventConsumableUsed { // one in a combat in setup keeps no hit points, and closes the chain
		ev, ok := c.payload()
		return ok && ev.HPKept
	}
	if c.row.Kind != eventCombatantsAdded && c.row.Kind != eventInitiativeSubmitted {
		return true
	}
	ev, ok := c.payload()
	return ok && (ev.LateJoin != nil || ev.LateRoll != nil)
}

// linesBeforeEvent are the events older than last, as latejoin reads them.
func linesBeforeEvent(recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow) []latejoin.Line {
	at := slices.IndexFunc(recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == last.ID })
	var out []latejoin.Line
	for _, row := range recent[at+1:] {
		if ev, err := readEvent(row.Payload); err == nil {
			out = append(out, latejoin.Line{ID: row.ID, Actor: ev.Actor, Joined: ev.Joined})
		}
	}
	return out
}

// firingBefore lists the older events of the firing that last (a trap_triggered
// event) is a part of, newest first, ending with the event that holds the firing
// itself: a firing whose creatures did not fit one event is written as several,
// back to back (trapFireEvent.Part). Nothing when last is not a part.
func firingBefore(recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow) []playdb.ListRecentSessionEventsRow {
	at := slices.IndexFunc(recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == last.ID })
	if ev, err := readEvent(last.Payload); at < 0 || err != nil || ev.Trap == nil || !ev.Trap.Part {
		return nil
	}
	var out []playdb.ListRecentSessionEventsRow
	for _, e := range recent[at+1:] {
		ev, err := readEvent(e.Payload)
		if e.Kind != eventTrapTriggered || err != nil || ev.Trap == nil {
			break
		}
		out = append(out, e)
		if !ev.Trap.Part {
			break
		}
	}
	return out
}

// undoRequest is what UndoLastAction reads of its request, checked.
type undoRequest struct {
	m        authz.Membership
	key      string
	encID    string
	expected string // the event the master saw as the last action
}

// undoRequestOf checks the request in the order the handler refuses it: the
// master's role, the key, the combat, the event the master expects.
func undoRequestOf(ctx context.Context, msg *playv1.UndoLastActionRequest) (undoRequest, error) {
	m, key, encID, err := masterCall(ctx, msg.GetCampaignId(), msg.GetIdempotencyKey(), msg.GetEncounterId())
	if err != nil {
		return undoRequest{}, err
	}
	expected, err := parseKey(msg.GetExpectedEventId())
	if err != nil {
		return undoRequest{}, connect.NewError(connect.CodeInvalidArgument, errors.New("expected_event_id must be a UUID"))
	}
	return undoRequest{m: m, key: key, encID: encID, expected: expected}, nil
}

// undoRun is what one try of the undo leaves for what is told after the commit.
type undoRun struct {
	made       actionEvent
	vitals     []*playv1.CharacterVitals // the characters' vitals put back, if any
	undoneMove *actionEvent              // the move that was taken back, for the fog
	snapBack   *grid.Square              // where a creature stood before the undo put it back: the mover of the 0 hit points rule, or the creature a move dragged
	snapped    string                    // and who it is
	unpushed   []*forcedMove             // the creatures a cast pushed that the undo put back
	rearmed    *trapFireEvent            // the trap an undone firing armed again
	alsoUndone []string                  // the older parts of a firing that went with it
	back       []byte                    // the stored payloads of the events that went back with the action
	gearOwner  string                    // the owner of the character whose swap was undone: his log changed
	answer     *actionEvent              // the answer to a kept save that was taken back, for who is told
	heldBy     []string                  // who a concentration that came back with that undo holds, and whose it is
	read       endReaders                // who reads the difference the undo makes
	rider      *actionEvent              // the answer to a feature's offer that was taken back, for who is told
}

// UndoLastAction implements playv1connect.CombatServiceHandler.
func (s *Service) UndoLastAction(
	ctx context.Context,
	req *connect.Request[playv1.UndoLastActionRequest],
) (*connect.Response[playv1.UndoLastActionResponse], error) {
	r, err := undoRequestOf(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	var run undoRun
	res, err := s.write(ctx, combatWrite{m: r.m, key: r.key, hash: idem.Hash(req.Msg), kind: eventActionUndone, encounterID: r.encID}, func(c *combatTx) (any, error) {
		return s.undoInTx(ctx, c, r.expected, &run)
	})
	if err != nil {
		return nil, s.dbError(ctx, "undo the last action", err)
	}
	ev, err := resultEvent(res, run.made)
	if err != nil {
		return nil, s.dbError(ctx, "read the undone action", err)
	}
	out, err := s.finish(ctx, r.m, res, func(ctx context.Context, d *encounterData) {
		s.publishUndoRun(ctx, r.m.CampaignID, d, ev, &run)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.UndoLastActionResponse{Encounter: out}), nil
}

// undoInTx is the undo inside its transaction: it finds the action the master expects
// to be the last, takes it back with what went with it, and returns the undo's event.
func (s *Service) undoInTx(ctx context.Context, c *combatTx, expected string, run *undoRun) (any, error) {
	*run = undoRun{}
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	recent, err := c.q.ListRecentSessionEvents(ctx, playdb.ListRecentSessionEventsParams{GameSessionID: c.session.ID, Limit: recentEvents})
	if err != nil {
		return nil, fmt.Errorf("read the latest events: %w", err)
	}
	last, ok := lastAction(recent, c.enc.ID)
	if !ok {
		return nil, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOTHING_TO_UNDO, "there is no action to undo")
	}
	if last.ID != expected {
		return nil, connect.NewError(connect.CodeAborted, errors.New("another action is the last now"))
	}
	ev, err := readEvent(last.Payload)
	if err != nil {
		return nil, err
	}
	cs, err := listCombatants(ctx, c) // before the undo removes a combatant
	if err != nil {
		return nil, err
	}
	if err := s.takeBackAction(ctx, c, run, recent, last, ev); err != nil {
		return nil, err
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	// The undo is told to the players who were told of the action it takes back,
	// and counts for them alone.
	run.made = actionEvent{Round: c.enc.Round, Secret: ev.Secret, Fogged: ev.Fogged, SeenBy: ev.SeenBy, Actor: ev.Actor, Target: ev.Target, Undone: last.ID, UndoneKind: last.Kind, UndoneAlso: run.alsoUndone}
	return run.made, run.refuseCorrected(cs, recent, last)
}

// takeBackAction takes one action back with what went with it: the check that its target is as it left it, the
// action's own put-back, the lines it wrote, and the companions of its kind. The master's undo and the take-out of
// a part of a group (combat_group_sum.go) both run it, so what depends on a damage is put back by the same code.
func (s *Service) takeBackAction(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, ev actionEvent) error {
	// Before the action is put back: the areas' answers and catches, and the hit points it left must still be there.
	err := s.zoneResistsBack(ctx, c, run, recent, last, ev)
	if err != nil {
		return err
	}
	run.notePushes(last.Kind, &ev)
	if id := creatureToPutBack(ev); id != "" {
		if err := run.noteSnapBack(ctx, c, id); err != nil {
			return err
		}
	}
	if c.endedAir, err = airOfFormsEnded(recent, last); err != nil { // putShape reads it
		return err
	}
	var answered []string // the creatures of a kept save's answer, whose concentration may come back
	if last.Kind == eventLegendarySaveAnswered {
		answered = hitIDs(ev.Hits)
	}
	readers, err := s.undoReaders(ctx, c, last.Kind, ev.Actor)
	if err != nil {
		return err
	}
	was, err := listCombatants(ctx, c) // where each stood, for the areas that follow a caster
	if err != nil {
		return err
	}
	run.heldBy, err = whoWasHeld(ctx, c, answered, func() error {
		vitals, err := s.takeBackOf(ctx, c, run, recent, last, ev)
		if err != nil {
			return err
		}
		run.vitals = append(run.vitals, vitals...)
		if err := putAirBack(ctx, c, ev.AirBefore); err != nil { // after the forms are back
			return err
		}
		// What the action ended or revealed is as it was (takeBack): the lines it wrote
		// about it go too.
		run.alsoUndone = append(run.alsoUndone, ev.linesBefore()...)
		if err := quietAgain(ctx, c, ev.MadeHold); err != nil {
			return err
		}
		return s.takeBackAround(ctx, c, run, recent, last, ev, was)
	})
	if err != nil {
		return err
	}
	run.read, err = readers()
	return err
}

// notePushes remembers the creatures the action pushed and, of the answer to a hit's offer, the answer itself.
func (u *undoRun) notePushes(kind string, ev *actionEvent) {
	u.unpushed = append(u.unpushed, pushesOf(ev.Hits)...)
	if kind == eventHitRider {
		u.rider = ev
	}
	if ev.Rider != nil && ev.Rider.Pushed != nil {
		u.unpushed = append(u.unpushed, ev.Rider.Pushed)
	}
}

// undoReaders reads the combat before the undo, and returns what says, after it, who reads the difference.
func (s *Service) undoReaders(ctx context.Context, c *combatTx, kind, actor string) (func() (endReaders, error), error) {
	if kind != eventConcentrationSaveAsked {
		actor = "" // only the caster of an asked save is left out: publishUndone tells of its line
	}
	was, err := s.readUndoState(ctx, c)
	return func() (endReaders, error) {
		is, err := s.readUndoState(ctx, c)
		if err != nil {
			return endReaders{}, err
		}
		is.undo = kind != eventConcentrationSaveAsked // the undo of an asked save asks every area
		read, err := s.changedReaders(ctx, c, was, is, actor)
		read.own = append(read.own, turnReaders(c.enc, was, is, actor)...)
		return read, err
	}, err
}

// takeBackOf takes the action back by its kind, after what it released, which is newer: a held action, a favor event and a
// gear swap have their own, the others go through takeBack.
func (s *Service) takeBackOf(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, ev actionEvent) ([]*playv1.CharacterVitals, error) {
	if err := s.releaseBack(ctx, c, run, recent, ev); err != nil {
		return nil, err
	}
	switch {
	case ev.Reaction != nil && ev.Reaction.Hold: // nothing of it happened: its request and its windows go
		return nil, c.q.DeleteReactionHoldOfGroup(ctx, playdb.DeleteReactionHoldOfGroupParams{EncounterID: c.enc.ID, GroupID: ev.Reaction.Group})
	case slices.Contains(favorUndoKinds, last.Kind):
		return s.takeBackFavor(ctx, c, last.Kind, last.Payload, ev)
	case last.Kind == eventGearSwapped: // the swap is the characters module's too: the sheet goes back with the economy
		return nil, s.takeBackGearSwap(ctx, c, run, last.Payload)
	case last.Kind == eventConsumableUsed: // and so is the unit of a consumable
		return s.takeBackConsumable(ctx, c, last, ev)
	}
	return s.takeBack(ctx, c, last.Kind, ev)
}

// noteSnapBack remembers where the creature the undo puts back stands now, if it is
// placed: the fog follows it when the undo moves it.
func (u *undoRun) noteSnapBack(ctx context.Context, c *combatTx, id string) error {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	if t, ok := combatantByID(cs, id); ok && placed(t) {
		sq := squareOfCombatant(t)
		u.snapBack, u.snapped = &sq, id
	}
	return nil
}

// takeBackAround takes back what goes with the action (takeBackCompanions) and makes a held spell the action broke
// wait again (brokenReadiedBack).
func (s *Service) takeBackAround(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, ev actionEvent, was []playdb.Combatant) error {
	if err := s.takeBackZoneMoveCompanions(ctx, c, run, recent, last, ev); err != nil {
		return err
	}
	if err := s.takeBackCompanions(ctx, c, run, recent, last, ev); err != nil {
		return err
	}
	if err := relabelBack(ctx, c, ev.Relabeled); err != nil { // after the companions: the action's changes are the oldest
		return err
	}
	if err := relabel(ctx, c); err != nil { // once, after every label went back: no two copies share one
		return err
	}
	if err := s.brokenReadiedBack(ctx, c, run, recent, last); err != nil {
		return err
	}
	// An area that follows a caster the undo moved goes back with it, and catches nobody.
	zs, errZones := listZones(ctx, c)
	cs, err := listCombatants(ctx, c)
	for _, who := range cs {
		old, _ := combatantByID(was, who.ID) // one with no square then, or not there, has moved
		if err == nil && placed(who) && (!placed(old) || spaceOf(cs, who) != spaceOf(was, old)) {
			err = s.followCaster(ctx, c, zs, who.ID, "", c.enc.Round, followResize)
		}
	}
	return errors.Join(errZones, err)
}

// takeBackCompanions takes back what goes with the action of its kind: the move for the
// fog, the concentration a damage ended, the other parts of a trap's firing.
func (s *Service) takeBackCompanions(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, ev actionEvent) error {
	if last.Kind == eventCombatantMoved || last.Kind == eventCombatantMounted || last.Kind == eventCombatantDismounted {
		run.undoneMove = &ev
	}
	if err := s.takeBackTeleport(ctx, c, run, recent, last, ev); err != nil {
		return err
	}
	switch last.Kind {
	case eventCombatantsAdded:
		run.alsoUndone = append(run.alsoUndone, ev.LateJoin.Lines(linesBeforeEvent(recent, last))...)
	case eventLegendarySaveAnswered:
		return s.takeBackAnswerCompanions(ctx, c, run, recent, last, ev)
	case eventDamageRolled, eventDamageApplied:
		if err := s.takeBackEndedConcentration(ctx, c, run, recent, last, pendingsOf(ev)...); err != nil {
			return err
		}
		if err := s.takeBackDrain(ctx, c, run, recent, last, ev.Pending); err != nil {
			return err
		}
	case eventHitPointsAdjusted:
		if err := s.takeBackEndedConcentration(ctx, c, run, recent, last, ev.Actor); err != nil {
			return err
		}
	}
	if last.Kind == eventTrapTriggered {
		return s.takeBackFiring(ctx, c, run, recent, last, ev)
	}
	return nil
}

// takeBackEndedConcentration takes back the concentration the change ended (at 0 hit
// points), written just before the change's own event and grouped by group (the pending damage,
// or the combatant whose hit points the master adjusted).
func (s *Service) takeBackEndedConcentration(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, groups ...string) error {
	at := slices.IndexFunc(recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == last.ID })
	for _, older := range recent[at+1:] {
		// What else the change ended (the readied actions, a sleep) is written after it (settleChange), the lines of the effects a
		// second concentration ended stand between the two concentrations' events, and the lines the action names go already.
		if older.Kind == eventReadiedLost || older.Kind == eventLastingEnded || older.Kind == eventLastingAdded || slices.Contains(run.alsoUndone, older.ID) {
			continue
		}
		pe, ok := concentrationEndOf(older, groups...)
		if !ok {
			break
		}
		if err := s.takeBackOlder(ctx, c, run, older, pe); err != nil {
			return err
		}
	}
	return nil
}

// concentrationEndOf reads the event of a concentration that ended at 0 hit points because
// of the change with the group id; ok is false for any other event.
func concentrationEndOf(row playdb.ListRecentSessionEventsRow, groups ...string) (ev actionEvent, ok bool) {
	ev, err := readEvent(row.Payload)
	if err != nil {
		return ev, false
	}
	return ev, ev.Reaction != nil && ev.Reaction.Kind == concentrationEnd && slices.Contains(groups, ev.Reaction.Group)
}

// takeBackDrain takes back the heal a drain spell's damage gave its caster.
// The heal is found by its link to the pending damage, whatever else the landing wrote.
// A heal an earlier undo took back is skipped.
// The caster's hit points are as they were, and the line goes. A heal that gave the caster nothing
// keeps no hit points to put back: its line goes with the damage all the same.
func (s *Service) takeBackDrain(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, pending string) error {
	at := slices.IndexFunc(recent, func(e playdb.ListRecentSessionEventsRow) bool { return e.ID == last.ID })
	undone := map[string]bool{}
	for _, older := range recent[at+1:] {
		if older.Kind == eventActionUndone {
			markUndone(undone, older.Payload)
			continue
		}
		pe, ok := drainOf(older, pending)
		if !ok || undone[older.ID] {
			continue
		}
		if err := s.putBackDrained(ctx, c, run, pe); err != nil {
			return err
		}
		run.alsoUndone, run.back = append(append(run.alsoUndone, older.ID), pe.linesBefore()...), append(run.back, older.Payload...)
		return nil // a landing wrote one heal: older ones were taken back already
	}
	return nil
}

// putBackDrained gives a drain spell's caster the hit points it had before the heal, if the heal kept them.
func (s *Service) putBackDrained(ctx context.Context, c *combatTx, run *undoRun, heal actionEvent) error {
	if heal.Before == nil {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	u := &undoer{s: s, c: c, cs: cs}
	if who, ok := u.find(heal.Actor); ok {
		if err := u.putCreatureOrVitals(ctx, who, *heal.Before, heal.DeathBefore); err != nil {
			return err
		}
	}
	run.vitals = append(run.vitals, u.vitals...)
	return nil
}

// drainOf reads the event of the heal a drain spell's damage with the pending id gave; ok is false for any other event.
func drainOf(row playdb.ListRecentSessionEventsRow, pending string) (ev actionEvent, ok bool) {
	ev, err := readEvent(row.Payload)
	if err != nil {
		return ev, false
	}
	return ev, pending != "" && ev.DrainOf == pending
}

// takeBackFiring takes a firing written as several events back whole.
func (s *Service) takeBackFiring(ctx context.Context, c *combatTx, run *undoRun, recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow, ev actionEvent) error {
	run.rearmed = ev.Trap
	for _, older := range firingBefore(recent, last) {
		pe, err := readEvent(older.Payload)
		if err != nil {
			return err
		}
		if err := s.takeBackOlder(ctx, c, run, older, pe); err != nil {
			return err
		}
	}
	return nil
}

// takeBackOlder takes back one older event that goes with the undone action, and keeps
// the vitals it restored and the lines it wrote.
func (s *Service) takeBackOlder(ctx context.Context, c *combatTx, run *undoRun, older playdb.ListRecentSessionEventsRow, pe actionEvent) error {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	// A concentration that is back already (endedConcentrationsBack) is not given twice: its line only leaves the log.
	if who, ok := combatantByID(cs, pe.Actor); !ok || who.ConcentrationSpell == nil || pe.Reaction == nil || pe.Reaction.Kind != concentrationEnd {
		more, err := s.takeBack(ctx, c, older.Kind, pe)
		if err != nil {
			return err
		}
		run.vitals = append(run.vitals, more...)
	}
	run.alsoUndone, run.back = append(append(run.alsoUndone, older.ID), pe.linesBefore()...), append(run.back, older.Payload...)
	return nil
}

// publishUndoRun tells what the undo changed after the commit: the combat, the log, the
// fog around the combatants that went back, the vitals put back and the trap armed again.
func (s *Service) publishUndoRun(ctx context.Context, campaignID string, d *encounterData, ev actionEvent, run *undoRun) {
	if slices.Contains(favorUndoKinds, ev.UndoneKind) { // told to the master and the owners of the Inspiration alone
		s.publishFavorUndo(ctx, campaignID, d.enc, ev)
		for _, vit := range run.vitals {
			s.publishVitals(ctx, campaignID, vit)
		}
		return
	}
	switch {
	case run.answer != nil:
		s.publishAnswerUndone(ctx, campaignID, d, *run.answer, run.heldBy, run.read)
	case run.rider != nil: // told as the answer was (publishRiderAnswered)
		s.publishRiderAnswered(ctx, campaignID, d, run.rider)
		s.publishLogChange(ctx, campaignID, d.enc.ID, !ev.Secret, true)
	default:
		s.publishUndone(ctx, campaignID, d, ev, run.read)
		s.publishLogChange(ctx, campaignID, d.enc.ID, !ev.Secret, true) // the undo rewrote the log: full
	}
	if run.gearOwner != "" { // the swap's line was the owner's too
		s.publishGearLog(ctx, campaignID, d.enc.ID, run.gearOwner)
	}
	if run.undoneMove != nil { // the combatant is back where it was: the fog follows it
		s.followToSquare(ctx, campaignID, d, run.undoneMove.Actor, &grid.Square{Col: int(run.undoneMove.Col), Row: int(run.undoneMove.Row)})
	}
	if run.snapped != "" { // the mover is back where it was: the fog follows it
		s.followToSquare(ctx, campaignID, d, run.snapped, run.snapBack)
	}
	for _, m := range run.unpushed { // the pushed creatures are back where they were: the fog follows them
		if !m.NoMap {
			s.followToSquare(ctx, campaignID, d, m.Target, &grid.Square{Col: int(m.Col), Row: int(m.Row)})
		}
	}
	for _, vit := range run.vitals {
		s.publishVitals(ctx, campaignID, vit)
	}
	if run.rearmed != nil && s.traps != nil {
		s.traps.TrapChanged(ctx, campaignID, run.rearmed.MapID, run.rearmed.PointID) // players who saw it fire lose it again
	}
}

// followToSquare tells the fog that a combatant of the combat is back on a square.
func (s *Service) followToSquare(ctx context.Context, campaignID string, d *encounterData, combatantID string, sq *grid.Square) {
	if who, ok := combatantByID(d.cs, combatantID); ok {
		s.positionChanged(ctx, campaignID, d.enc, who, sq)
		s.publishRideAlong(ctx, campaignID, d, who, sq)
	}
}

// publishUndone tells the combat changed after an undo: the readers of the difference it makes (read) and those who were
// told of the action, everyone where the event is not one of a map with the fog, and there only those the event keeps as
// having seen it and the owners of the player characters and creatures in it, whose own sheet it changes (RN-10).
func (s *Service) publishUndone(ctx context.Context, campaignID string, d *encounterData, ev actionEvent, read endReaders) {
	// Told of no action: the master's text spend, an edit of an area no player was told of, an area
	// or a concentration save of a caster hidden now. The message carries no line: each player
	// reads the combat again as it is now.
	ofZone := ev.UndoneKind == eventZoneMoved || ev.UndoneKind == eventZoneMembersSet
	caster, ok := combatantByID(d.cs, ev.Actor)
	ofHidden := (ev.UndoneKind == eventConcentrationSaveAsked || ev.UndoneKind == eventConcentrationSaveRolled) && (!ok || caster.Hidden)
	f, err := s.fogSightOf(ctx, campaignID, d.enc)
	switch {
	case ofHidden || ev.UndoneKind == eventLegendarySpent || ofZone && ev.Secret:
	case err != nil || f == nil || !ev.Fogged:
		read.all = true
	default:
		read.tell(toldOfUndo(d, ev))
	}
	s.publishReaders(ctx, campaignID, d, read)
}

// toldOfUndo are the players who were told of the action on a fog map: who saw it, and the owners of the player
// characters and creatures in it unless its line was secret.
func toldOfUndo(d *encounterData, ev actionEvent) []string {
	told := slices.Clone(ev.SeenBy)
	if !ev.Secret {
		for _, id := range ev.combatantIDs() {
			if o, ok := combatantByID(d.cs, id); ok && o.Kind != kindNPC && o.UserID != nil {
				told = append(told, *o.UserID)
			}
		}
	}
	return told
}

// takeBack puts back what the event changed, inside the undo's transaction.
// It returns the vitals of the characters it restored. A combatant or a pending
// damage that is gone (its character was deleted meanwhile) is skipped: there
// is nothing left to put back on it. Each kind of event has its own function
// (undoers, combat_undo_kinds.go); this one reads what they all need and dispatches.
func (s *Service) takeBack(ctx context.Context, c *combatTx, kind string, ev actionEvent) ([]*playv1.CharacterVitals, error) {
	if err := closeDamageWindows(ctx, c, kind, ev); err != nil {
		return nil, err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	// What the action ended (an effect whose caster stopped concentrating, a spell it replaced)
	// comes back with its id and its clock, and what that left behind goes.
	if err := s.effectsBack(ctx, c, ev); err != nil {
		return nil, err
	}
	// The hiding an attack or a cast gave away, the Help it used and the effects its roll spent come back: after the
	// effects, so one the action both spent and replaced is unspent.
	if err := restoreContestState(ctx, c, ev); err != nil {
		return nil, err
	}
	undo, ok := undoers[kind]
	if !ok {
		return nil, fmt.Errorf("event kind %q cannot be undone", kind)
	}
	u := &undoer{s: s, c: c, cs: cs, holds: ev.Holds, kept: ev.HPKept}
	if err := u.undoWithTemp(ctx, kind, undo, ev); err != nil {
		return nil, err
	}
	// The kind's undo wrote conditions as they were read during the action: what the effects put back give is added again.
	if err := s.refreshRestored(ctx, c, ev.Restore); err != nil {
		return nil, err
	}
	if err := s.dropFormlessClocks(ctx, c, cs, ev.Restore); err != nil {
		return nil, err
	}
	if err := u.fallBack(ctx, ev.Fell); err != nil {
		return nil, err
	}
	// Last, so that nothing the undo works out again finds them concentrating while still incapacitated.
	if err := u.endedConcentrationsBack(ctx, ev); err != nil {
		return nil, err
	}
	// After every road that gives a concentration back: an area returns only with its own.
	if err := u.endedZonesBack(ctx, ev.EndedZones); err != nil {
		return nil, err
	}
	if err := u.readiedUseBack(ctx, kind, ev); err != nil {
		return nil, err
	}
	if err := giveHoldsBack(ctx, c, ev.EndedHolds); err != nil {
		return nil, err
	}
	// The kind's undo may have written a condition list kept before the restored effects were put back.
	if err := s.refreshRestored(ctx, c, ev.Restore); err != nil {
		return nil, err
	}
	return u.vitals, ownBack(ctx, c, ev.OwnBefore)
}

// undoWithTemp runs the undo of the kind and gives back the temporary hit points the action's
// ended effects took off. A damage ends the effects after it landed, so the temporary hit points
// come back first and the damage's own before overwrites them; any other action ends them before its
// own changes, so they come back last.
func (u *undoer) undoWithTemp(ctx context.Context, kind string, undo func(*undoer, context.Context, actionEvent) error, ev actionEvent) error {
	damage := kind == eventDamageRolled || kind == eventDamageApplied || kind == eventLegendarySaveAnswered || kind == eventReactionAnswered
	if damage {
		if err := u.tempBack(ctx, ev); err != nil {
			return err
		}
	}
	if err := undo(u, ctx, ev); err != nil {
		return err
	}
	if damage {
		return u.tempBack(ctx, actionEvent{TempCleared: ev.TempBeforeSecond})
	}
	return u.tempBack(ctx, ev)
}

// effectsBack puts back the effects the action ended (ev.Restore), then takes away what
// their end left behind (ev.FollowUps: Haste's lethargy), which never happened once the
// effects are back. A follow-up the action made and ended again is in both lists, and goes.
func (s *Service) effectsBack(ctx context.Context, c *combatTx, ev actionEvent) error {
	if err := reopenWindows(ctx, c, ev.ClosedWindows); err != nil { // the questions the action closed wait again
		return err
	}
	if err := s.restoreEffects(ctx, c, ev.Restore); err != nil {
		return err
	}
	if len(ev.FollowUps) == 0 {
		return nil
	}
	targets := make([]string, 0, len(ev.FollowUps))
	for _, f := range ev.FollowUps {
		if err := c.q.DeleteLastingEffect(ctx, f.ID); err != nil {
			return fmt.Errorf("take away what an ended effect left: %w", err)
		}
		targets = append(targets, f.Target)
	}
	slices.Sort(targets)
	return s.refreshCombatants(ctx, c, slices.Compact(targets)...)
}

// refreshRestored works out again what the restored effects leave on their targets.
func (s *Service) refreshRestored(ctx context.Context, c *combatTx, rows []playdb.CombatantState) error {
	if len(rows) == 0 {
		return nil
	}
	targets := make([]string, len(rows))
	for i, r := range rows {
		targets[i] = r.CombatantID
	}
	slices.Sort(targets)
	return s.refreshCombatants(ctx, c, slices.Compact(targets)...)
}

// closeDamageWindows closes the windows a damage opened (a concentration save, a
// Hellish Rebuke) when the damage is taken back: they were about it.
func closeDamageWindows(ctx context.Context, c *combatTx, kind string, ev actionEvent) error {
	if kind != eventDamageRolled && kind != eventDamageApplied && kind != eventLegendarySaveAnswered && kind != eventReactionAnswered {
		return nil
	}
	var pendings []string
	for _, roll := range append([]actionEvent{ev}, ev.Rolls...) { // an answer to a kept save holds its rolls
		pendings = append(pendings, roll.Pending)
		for _, h := range roll.Settled {
			pendings = append(pendings, h.Pending)
		}
	}
	for _, id := range pendings {
		if id == "" {
			continue
		}
		if err := c.q.CloseOpenReactionWindowsOfPending(ctx, playdb.CloseOpenReactionWindowsOfPendingParams{EncounterID: c.enc.ID, Pending: id, AnsweredAt: c.now}); err != nil {
			return fmt.Errorf("close the windows of a damage taken back: %w", err)
		}
	}
	return nil
}

// nonNil is the list, or an empty one: the conditions column is never NULL.
func nonNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// trapOutsideTheChain says an event is about traps and not this combat's: the undo
// goes past it. `trap_noticed` is always so (it is written after the move that caused
// it, with no combat); the others are when they belong to no combat or to another.
func trapOutsideTheChain(e playdb.ListRecentSessionEventsRow, encounterID string) bool {
	ours := e.EncounterID != nil && *e.EncounterID == encounterID
	switch e.Kind {
	case eventTrapNoticed:
		return true
	case eventTrapSearched, eventTrapTriggered, eventTrapDisarmed, eventTrapRevealed:
		return !ours
	case eventDamageApplied, eventDamageDiscarded:
		return e.EncounterID == nil // ApplyTrapDamage: a damage with no combat
	}
	return false
}

// clueOfASolve says whether the event is the `clue_revealed` that a solved puzzle's
// "Ao resolver" wrote: it comes right before the `puzzle_solved` of the same
// transaction (recent is newest first, so that one has the next number).
func clueOfASolve(recent []playdb.ListRecentSessionEventsRow, e playdb.ListRecentSessionEventsRow) bool {
	if e.Kind != eventClueRevealed {
		return false
	}
	return slices.ContainsFunc(recent, func(o playdb.ListRecentSessionEventsRow) bool {
		return o.Seq == e.Seq+1 && o.Kind == eventPuzzleSolved
	})
}

// nilIfEmpty is a text column's value: NULL for no text.
func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// airOfFormsEnded is where the combatants were whose form ended by itself inside the action taken back (the beast fell,
// the druid dropped or fell asleep): the wild_shape_ended events of its transaction, which carry no idempotency key and
// come before the action's own. recent is newest first.
func airOfFormsEnded(recent []playdb.ListRecentSessionEventsRow, last playdb.ListRecentSessionEventsRow) (map[string]bool, error) {
	air := map[string]bool{}
	for _, row := range recent {
		if row.Seq >= last.Seq {
			continue
		}
		if row.IdempotencyKey != nil {
			break
		}
		if row.Kind != eventWildShapeEnded {
			continue
		}
		var ended actionEvent
		if err := json.Unmarshal(row.Payload, &ended); err != nil {
			return nil, fmt.Errorf("read the form's end: %w", err)
		}
		if endsBySelf(ended.Reason) {
			maps.Copy(air, ended.AirBefore)
		}
	}
	return air, nil
}

// putAirBack puts the combatants whose form the action changed back in the air or on the ground.
func putAirBack(ctx context.Context, c *combatTx, air map[string]bool) error {
	for id, airborne := range air {
		if err := c.q.SetCombatantAirborne(ctx, playdb.SetCombatantAirborneParams{ID: id, Airborne: airborne}); err != nil {
			return fmt.Errorf("put back where the combatant was: %w", err)
		}
	}
	return nil
}
