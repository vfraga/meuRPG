package play

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/latejoin"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/seat"
)

// The master corrects an initiative in a running combat (#1668). A total that would take a combatant across the turn
// waits on its row (initiative_next) until the round changes, so nobody acts twice or never.

const eventInitiativeCorrected = "initiative_corrected"

// The totals a correction takes.
const (
	minCorrectedTotal = 1
	maxCorrectedTotal = 99
)

// movedWith are the combatants the correction of target moves: itself, or the creatures of its summon.
func movedWith(cs []playdb.Combatant, target playdb.Combatant) map[string]bool {
	out := map[string]bool{target.ID: true}
	for _, o := range cs {
		if isCreature(target) && target.SummonGroupID != nil && isCreature(o) && conv.OrZero(o.SummonGroupID) == *target.SummonGroupID {
			out[o.ID] = true
		}
	}
	return out
}

// corrected is o with the total in force, last among those tied with it. A ridden mount keeps it for when the ride ends,
// and then stands first among those tied (placedAfter).
func corrected(o playdb.Combatant, total int32) playdb.Combatant {
	o.InitiativeNext, o.InitiativeCorrected = nil, new(true) // the d20 stays stored: the view withholds it
	o.OrderIndex += maxCombatants
	var p priorInit
	if json.Unmarshal(o.MountPriorInit, &p) != nil { // not ridden
		o.Initiative, o.TieOrdered = &total, false
		return o
	}
	p.Initiative, p.Tie, p.After = &total, false, ""
	o.MountPriorInit, _ = json.Marshal(p) // numbers and an id: it cannot fail
	return o
}

// withTotals is the order with the totals of totalOf in force (nil: none), the commanded creatures following their
// owners and the controlled mounts their riders.
func withTotals(cs []playdb.Combatant, totalOf func(playdb.Combatant) *int32) []playdb.Combatant {
	out := slices.Clone(cs)
	for i, o := range out {
		if total := totalOf(o); total != nil {
			out[i] = corrected(o, *total)
		}
	}
	for i, o := range out {
		if lead := leadOf(out, o); lead != nil {
			out[i].Initiative, out[i].InitiativeFace = lead.Initiative, lead.InitiativeFace
			out[i].InitiativeBonus, out[i].TieOrdered = lead.InitiativeBonus, lead.TieOrdered
		}
	}
	out = orderCombatants(out)
	for i := range out {
		out[i].OrderIndex = int32(i) // at most 40
	}
	return out
}

// leadOf is the one o takes its initiative from: the rider of a controlled mount or the owner of a commanded creature; nil
// for one with a place of its own.
func leadOf(cs []playdb.Combatant, o playdb.Combatant) *playdb.Combatant {
	if rider := riderJoined(cs, o); rider != nil {
		return rider
	}
	if at := seat.Owner(cs, seatOf, seatOf(o)); at >= 0 {
		return &cs[at]
	}
	return nil
}

// waitsForRound says a combatant has a total waiting for the round to change.
func waitsForRound(o playdb.Combatant) bool { return o.InitiativeNext != nil }

// nextRound is the order of the next round: the waiting totals in force.
func nextRound(cs []playdb.Combatant) []playdb.Combatant {
	if !slices.ContainsFunc(cs, waitsForRound) {
		return cs
	}
	return withTotals(cs, func(o playdb.Combatant) *int32 { return o.InitiativeNext })
}

// nextRoundIDs is Encounter.next_round_ids: the combatants of read, a copy of the combat, in the next round's order with
// only the waiting totals that the copy carries in force, so nothing of another total is told (RN-10, RN-20).
func (d *encounterData) nextRoundIDs(read []*playv1.Combatant) (out []string) {
	waiting := make(map[string]*int32, len(read)) // every combatant of the copy, most with nil
	for _, p := range read {
		waiting[p.GetId()] = p.InitiativeNext
	}
	cs := slices.Clone(d.cs)
	for i := range cs {
		cs[i].InitiativeNext = waiting[cs[i].ID]
	}
	if !slices.ContainsFunc(cs, waitsForRound) {
		return nil
	}
	for _, o := range nextRound(cs) {
		if _, read := waiting[o.ID]; read {
			out = append(out, o.ID)
		}
	}
	return out
}

// correctedOrder is the combat after the master corrects the total of id, and whether the total waits for the round:
// it is worth at once when the combatant stays on its side of the turn. The total it has takes a waiting one back.
// What was in force stays as it was, for a total that waits and for one taken back.
func correctedOrder(cs []playdb.Combatant, id string, total int32) (after []playdb.Combatant, waits bool) {
	target, _ := combatantByID(cs, id)
	moved := movedWith(cs, target)
	var next *int32 // what waits on the moved ones: nothing when the total is the one they have
	if total != conv.OrZero(target.Initiative) {
		now := withTotals(cs, func(o playdb.Combatant) *int32 {
			if !moved[o.ID] {
				return nil
			}
			return &total
		})
		mine, turn, _ := latejoin.InTurns(groupRuns(cs), id, inTurnsRow)
		newMine, newTurn, _ := latejoin.InTurns(groupRuns(now), id, inTurnsRow)
		if turn < 0 || mine != turn && cmp.Compare(mine, turn) == cmp.Compare(newMine, newTurn) {
			return now, false
		}
		next = &total
	}
	after = slices.Clone(cs)
	for i := range after {
		if moved[after[i].ID] {
			after[i].InitiativeNext = next
		}
	}
	return after, next != nil
}

// saveTotals writes the initiative columns of every combatant of after, which is in order.
func saveTotals(ctx context.Context, c *combatTx, after []playdb.Combatant) error {
	for i, o := range after {
		if err := c.q.SetCombatantTotal(ctx, playdb.SetCombatantTotalParams{
			ID: o.ID, Initiative: o.Initiative, InitiativeFace: o.InitiativeFace, InitiativeBonus: o.InitiativeBonus, TieOrdered: o.TieOrdered,
			OrderIndex: int32(i), MountPriorInit: o.MountPriorInit, InitiativeNext: o.InitiativeNext, InitiativeCorrected: o.InitiativeCorrected,
		}); err != nil {
			return fmt.Errorf("save the corrected initiative: %w", err)
		}
	}
	return nil
}

// saveNextRound puts the waiting totals in force, as the round changes.
func saveNextRound(ctx context.Context, c *combatTx) error {
	cs, err := listCombatants(ctx, c)
	if err != nil || !slices.ContainsFunc(cs, waitsForRound) {
		return err
	}
	return saveTotals(ctx, c, nextRound(cs))
}

// mayCorrect says whether the combatant takes a correction of its own.
func mayCorrect(cs []playdb.Combatant, o playdb.Combatant) error {
	switch {
	case o.ActsOnOwnerBonus || leadOf(cs, o) != nil: // a commanded creature whose owner is gone too
		return connect.NewError(connect.CodeInvalidArgument, errors.New("the combatant follows another's initiative"))
	case o.Defeated:
		return connect.NewError(connect.CodeInvalidArgument, errors.New("a defeated combatant has no turn"))
	case o.Initiative == nil:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_INITIATIVE_MISSING, "the combatant has no initiative yet")
	}
	return nil
}

// countsAsFresh says the target has not acted, for the dialog: its first turn is in the next round by its mark, or it is
// no player's character and came after the fight began (whether it has played since is not read).
func countsAsFresh(ctx context.Context, c *combatTx, cs []playdb.Combatant, target playdb.Combatant) (bool, error) {
	if target.Kind != kindPlayer && latejoin.CameLate(target.CreatedAt, c.enc.StartedAt) {
		return true, nil
	}
	marks, err := firstTurnMarks(ctx, c.q, c.enc, cs)
	if err != nil {
		return false, err
	}
	return (&encounterData{enc: c.enc, cs: cs, marks: marks}).firstTurn(target.ID) == playv1.FirstTurn_FIRST_TURN_NEXT_ROUND, nil
}

// correctionOf is what the correction of the target to total does, and the combatants as it leaves them.
func correctionOf(ctx context.Context, c *combatTx, cs []playdb.Combatant, target playdb.Combatant, total int32) (*playv1.InitiativeCorrection, []playdb.Combatant, error) {
	fresh, err := countsAsFresh(ctx, c, cs, target)
	if err != nil {
		return nil, nil, err
	}
	after, waits := correctedOrder(cs, target.ID, total)
	mine, turn, _ := latejoin.InTurns(groupRuns(cs), target.ID, inTurnsRow)
	onNow := inTurn(c.enc, target)
	out := &playv1.InitiativeCorrection{Change: playv1.InitiativeCorrection_CHANGE_CORRECTS, Acted: mine < turn && !fresh, FirstNextRound: fresh && !onNow && mine <= turn}
	switch same := total == conv.OrZero(target.Initiative); {
	case same && target.InitiativeNext != nil:
		out.Change = playv1.InitiativeCorrection_CHANGE_TAKES_BACK
	case same:
		out.Change = playv1.InitiativeCorrection_CHANGE_SAME
	case target.InitiativeNext != nil && total == *target.InitiativeNext:
		out.Change = playv1.InitiativeCorrection_CHANGE_SAME_AS_WAITING
	}
	shown := after
	if waits {
		shown = nextRound(after)
		out.FromRound = c.enc.Round + 1
		switch {
		case onNow:
			out.Reason = playv1.InitiativeCorrection_REASON_ON_TURN
		case out.Acted:
			out.Reason = playv1.InitiativeCorrection_REASON_ACTED
		case mine > turn:
			out.Reason = playv1.InitiativeCorrection_REASON_PLACE_PASSED
		}
	}
	placeIn(out, shown, movedWith(cs, target), target.ID)
	return out, after, nil
}

// placeIn says where id stands in the order cs: between whom, with whom it shares the total and how many move.
func placeIn(out *playv1.InitiativeCorrection, cs []playdb.Combatant, moved map[string]bool, id string) {
	at := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == id })
	stands := func(o playdb.Combatant) bool {
		return leadOf(cs, o) == nil && !moved[o.ID]
	}
	for i, o := range cs {
		if moved[o.ID] && !o.Defeated {
			out.Together++
		}
		switch {
		case !stands(o):
			continue
		case i < at:
			out.AfterId = o.ID
		case out.BeforeId == "":
			out.BeforeId = o.ID
		}
		if !o.Defeated && conv.OrZero(o.Initiative) == conv.OrZero(cs[at].Initiative) {
			out.SharesIds = append(out.SharesIds, o.ID)
		}
	}
}

// CorrectInitiative implements playv1connect.CombatServiceHandler.
func (s *Service) CorrectInitiative(
	ctx context.Context,
	req *connect.Request[playv1.CorrectInitiativeRequest],
) (*connect.Response[playv1.CorrectInitiativeResponse], error) {
	m, key, encounterID, err := masterCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId())
	if err != nil {
		return nil, err
	}
	combatantID, err := parseCombatID(req.Msg.GetCombatantId(), "combatant")
	if err != nil {
		return nil, err
	}
	if total := req.Msg.GetTotal(); req.Msg.Total != nil && (total < minCorrectedTotal || total > maxCorrectedTotal) {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("total must be %d to %d", minCorrectedTotal, maxCorrectedTotal))
	}
	var answer *playv1.InitiativeCorrection
	var target playdb.Combatant
	w := combatWrite{m: m, key: key, hash: idem.Hash(req.Msg), kind: eventInitiativeCorrected, encounterID: encounterID}
	res, err := s.write(ctx, w, func(c *combatTx) (ev any, err error) {
		answer, target, ev, err = correctionWrite(ctx, c, viewerOf(m), combatantID, req.Msg)
		return ev, err
	})
	if err != nil {
		return nil, s.dbError(ctx, "correct an initiative", err)
	}
	if req.Msg.GetDryRun() {
		return connect.NewResponse(&playv1.CorrectInitiativeResponse{Correction: answer}), nil
	}
	// The line of an NPC or of a hidden one is the master's alone, and so is the hint of an NPC whose order stays as it is.
	npc := target.Kind == kindNPC
	quiet := target.Hidden || npc && (answer.GetFromRound() > 0 || answer.GetChange() == playv1.InitiativeCorrection_CHANGE_TAKES_BACK)
	out, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		if quiet {
			s.publishEncounterChangedToMaster(ctx, m.CampaignID, d.enc)
		} else {
			s.publishEncounterChanged(ctx, m.CampaignID, d.enc)
		}
		s.publishLogChanged(ctx, m.CampaignID, d.enc.ID, !npc && !target.Hidden)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.CorrectInitiativeResponse{Encounter: out, Correction: answer}), nil
}

// correctionWrite is the transaction of CorrectInitiative: the answer, the target as it was and the event to record. A dry
// run answers no event: nothing is written.
func correctionWrite(
	ctx context.Context, c *combatTx, v combatViewer, combatantID string, req *playv1.CorrectInitiativeRequest,
) (answer *playv1.InitiativeCorrection, target playdb.Combatant, ev any, err error) {
	if err := mustBeRunning(c); err != nil {
		return nil, target, nil, err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, target, nil, err
	}
	if target, err = findCombatant(cs, combatantID, v); err != nil {
		return nil, target, nil, err
	}
	if err := mayCorrect(cs, target); err != nil {
		return nil, target, nil, err
	}
	total := req.GetTotal()
	if req.Total == nil { // takes a waiting correction back
		if target.InitiativeNext == nil {
			return nil, target, nil, connect.NewError(connect.CodeAborted, errors.New("no correction waits"))
		}
		total = *target.Initiative
	}
	answer, after, err := correctionOf(ctx, c, cs, target, total)
	if err != nil || req.GetDryRun() {
		return answer, target, nil, err
	}
	switch change := answer.GetChange(); { // the write is the one the master confirmed, and it changes something
	case req.Total == nil:
	case !proto.Equal(answer, req.GetExpected()):
		return nil, target, nil, connect.NewError(connect.CodeAborted, errors.New("the correction does something else now: look again"))
	case change == playv1.InitiativeCorrection_CHANGE_SAME || change == playv1.InitiativeCorrection_CHANGE_SAME_AS_WAITING:
		return nil, target, nil, connect.NewError(connect.CodeInvalidArgument, errors.New("the combatant has this total already"))
	}
	if err := saveTotals(ctx, c, after); err != nil {
		return nil, target, nil, err
	}
	if err := touch(ctx, c); err != nil {
		return nil, target, nil, err
	}
	c.characterID = &target.CharacterID
	return answer, target, correctionEvent(c.enc.Round, cs, target, total, answer), nil
}

// correctionEvent is what the correction writes; cs are the combatants as they were, for the undo.
func correctionEvent(round int32, cs []playdb.Combatant, target playdb.Combatant, total int32, answer *playv1.InitiativeCorrection) actionEvent {
	line := &latejoin.Correction{From: *target.Initiative, To: total, Round: answer.GetFromRound(), Together: answer.GetTogether()}
	if answer.GetChange() == playv1.InitiativeCorrection_CHANGE_TAKES_BACK {
		line.To, line.TakenBack = *target.InitiativeNext, true // the total that waited
	}
	return actionEvent{
		Round: round, Actor: target.ID, Secret: target.Kind == kindNPC || target.Hidden,
		Kept: latejoin.Kept{LateRoll: &latejoin.Roll{Rows: initiativeRows(cs)}, Corrected: line},
	}
}

// quietCorrection says the undone event is a correction no player was told of.
func quietCorrection(d *encounterData, ev actionEvent) bool {
	who, _ := combatantByID(d.cs, ev.Actor)
	k := ev.Corrected
	return k != nil && (who.Hidden || ev.Secret && (k.Round > 0 || k.TakenBack))
}

// runsFight says the viewer corrects totals, rolls a hidden attacker as if it were seen and reads everybody who left: the master alone.
func (v combatViewer) runsFight() bool { return v.master }

// initiativeState puts on p, the copy of c its player or the master reads, where its first turn and its correction
// stand. A corrected total has no d20 behind it, so none is shown.
func (d *encounterData) initiativeState(p *playv1.Combatant, c playdb.Combatant, corrects bool) {
	p.FirstTurn = d.firstTurn(c.ID)
	lead := leadOf(d.cs, c)
	if cmp.Or(lead, &c).InitiativeCorrected != nil { // a correction has been in force
		p.InitiativeFace, p.InitiativeTreatedAs, p.InitiativeTreatedAsSource = nil, nil, ""
	}
	p.InitiativeCorrected = conv.OrZero(c.InitiativeCorrected) && !c.Defeated // no notice for a defeated one
	if c.InitiativeNext != nil && lead == nil {
		p.InitiativeNext, p.InitiativeNextRound, p.InitiativeCorrected = c.InitiativeNext, d.enc.Round+1, !c.Defeated
	}
	p.CanCorrectInitiative = corrects && d.enc.Status == statusActive && mayCorrect(d.cs, c) == nil
}

// saveOrder puts the combatants in the order ordered says, writing the
// places that changed, and returns the list with them set. before is the
// list as stored.
func saveOrder(ctx context.Context, q *playdb.Queries, before, ordered []playdb.Combatant) ([]playdb.Combatant, error) {
	stored := make(map[string]playdb.Combatant, len(before))
	for _, c := range before {
		stored[c.ID] = c
	}
	out := make([]playdb.Combatant, len(ordered))
	for i, c := range ordered {
		was := stored[c.ID]
		c.OrderIndex = int32(i) // at most 40
		if was.OrderIndex != c.OrderIndex || was.TieOrdered != c.TieOrdered {
			if err := q.SetCombatantOrder(ctx, playdb.SetCombatantOrderParams{ID: c.ID, OrderIndex: c.OrderIndex, TieOrdered: c.TieOrdered}); err != nil {
				return nil, fmt.Errorf("save the turn order: %w", err)
			}
		}
		out[i] = c
	}
	return out, nil
}
