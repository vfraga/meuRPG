package play

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"uuid"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/platform/tablerules"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// Hidden creatures an area spell hits (RN-10, RN-20, table rule
// "Criaturas escondidas atingidas por uma área"). The SRD gives an area's effect to
// every creature in it and says nothing of what that does to hiding (its text on
// unseen creatures is about attacks), so the table decides, in campaign_table_rules:
//
//   - reveal (the default): the creature appears to the players, as when the master
//     reveals it;
//   - keep_hidden: it takes the effect and stays hidden;
//   - ask: every area spell a player casts holds the turn (hidden_reveals) until the
//     master answers with ResolveHiddenReveal, a hidden creature in the area or not,
//     so that the wait tells nothing. The master's own spell asks nothing when the request
//     carries his choice (CastSpellRequest.reveal_hidden).
//
// Until a creature is revealed nothing a player receives names or counts it: the
// cast's answer, its line of the log, the stream. The pending question is the
// master's alone, and the hold on the turn reads the same to a player as any other
// wait for the master.

// errOnlyMasterReveals is the refusal of a player who sends what only the master
// may: the same for every request, so that it tells nothing of what is open.
func errOnlyMasterReveals() error {
	return connect.NewError(connect.CodePermissionDenied, errors.New("only the master decides whether hidden creatures are revealed"))
}

// revealDecision says what a cast does to the hidden creatures it hit: reveal them,
// or ask the master. Neither means they stay hidden. The master's own choice wins;
// without it the table's rule decides, and a rule that asks makes the cast hold the
// turn, whoever casts.
func revealDecision(rule tablerules.HiddenAreaHitRule, choice *bool) (reveal, ask bool) {
	if choice != nil {
		return *choice, false
	}
	switch rule {
	case tablerules.HiddenAreaHitsKeepHidden:
		return false, false
	case tablerules.HiddenAreaHitsAsk:
		return false, true
	}
	return true, false
}

// settleHidden is what a placed cast does to the hiding of the hidden creatures it
// hit: it marks them in the cast's event (the players' view never lists them) and
// reveals them, keeps them or opens the master's question. It runs inside the cast's
// transaction, before the cast's own event is written.
func (s *Service) settleHidden(ctx context.Context, c *combatTx, m authz.Membership, v combatViewer, plan areaPlan, spellKey string, choice *bool, waiting []string, made *actionEvent) error {
	hit := markHiddenHits(plan, made)
	if !v.master {
		choice = nil // a player never chooses (a request that tried was refused at its start)
	}
	reveal, ask := revealDecision(c.rules.HiddenAreaHits, choice)
	if ask { // the question lists a hidden creature whose save waits quietly too
		hit = append(hit, waiting...)
	}
	// Under "Perguntar a cada vez" a player's area spell holds the turn whether or
	// not it hit a hidden creature: a wait only when one was there would tell the
	// player that one was (RN-10). The master answers with one tap. His own cast
	// has nothing to ask him.
	if len(hit) == 0 && (!ask || v.master) {
		return nil
	}
	switch {
	case ask:
		return s.openRevealQuestion(ctx, c, plan, spellKey, hit, made)
	case reveal:
		return s.revealHit(ctx, c, m, hit, made)
	}
	return nil
}

// revealHit reveals the hidden creatures the cast hit, but those whose save waits: they appear with its answer. The
// cast's undo hides them again and takes these lines back with it.
func (s *Service) revealHit(ctx context.Context, c *combatTx, m authz.Membership, hit []string, made *actionEvent) error {
	now := slices.DeleteFunc(slices.Clone(hit), func(id string) bool {
		return slices.ContainsFunc(made.Hits, func(h castHit) bool { return h.Target == id && h.waits })
	})
	lines, err := s.revealCombatants(ctx, c, m, now)
	if err != nil {
		return err
	}
	if made.RevealLines = lines; len(now) == len(hit) {
		made.RevealedHits = true
	} else {
		made.Revealed = now
	}
	return nil
}

// markHiddenHits marks, in the cast's event, the hits on creatures that were hidden when it
// was cast, and returns their ids.
func markHiddenHits(plan areaPlan, made *actionEvent) []string {
	var hit []string
	for i := range made.Hits {
		if j := slices.IndexFunc(plan.targets, func(t areaTarget) bool { return t.who.ID == made.Hits[i].Target }); j >= 0 && plan.targets[j].who.Hidden {
			made.Hits[i].HiddenAtCast = true
			hit = append(hit, made.Hits[i].Target)
		}
	}
	return hit
}

// openRevealQuestion opens the master's question about the hidden creatures the cast hit,
// with the area of the cast, and holds the turn until he answers.
func (s *Service) openRevealQuestion(ctx context.Context, c *combatTx, plan areaPlan, spellKey string, hit []string, made *actionEvent) error {
	seq, err := c.q.NextHiddenRevealSeq(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("number the hidden reveal: %w", err)
	}
	flat := make([]int32, 0, 2*len(plan.squares))
	for _, sq := range plan.squares {
		flat = append(flat, clamp32(sq.Col, 0, 1<<30), clamp32(sq.Row, 0, 1<<30))
	}
	q, err := c.q.InsertHiddenReveal(ctx, playdb.InsertHiddenRevealParams{
		EncounterID: c.enc.ID, CasterID: made.Actor, SpellKey: spellKey, CombatantIds: append([]string{}, hit...),
		OriginCol: clamp32(plan.origin.Col, 0, 1<<30), OriginRow: clamp32(plan.origin.Row, 0, 1<<30), Squares: flat, Seq: seq, CreatedAt: c.now,
	})
	if err != nil {
		return fmt.Errorf("open the hidden reveal: %w", err)
	}
	made.PendingReveal = q.ID
	return nil
}

// revealCombatants makes hidden creatures appear to the players, with the line of
// the log an area's reveal has ("foi revelado"), and returns the lines' IDs. A creature
// that is not hidden any more, or left the combat, is left alone.
func (s *Service) revealCombatants(ctx context.Context, c *combatTx, m authz.Membership, ids []string) ([]string, error) {
	cs, err := c.q.ListCombatants(ctx, c.enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the combatants: %w", err)
	}
	var lines []string
	for _, id := range ids {
		i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == id })
		if i < 0 || !cs[i].Hidden {
			continue
		}
		if err := c.q.SetCombatantHidden(ctx, playdb.SetCombatantHiddenParams{ID: id, Hidden: false}); err != nil {
			return nil, fmt.Errorf("reveal the combatant: %w", err)
		}
		line, err := insertEventID(ctx, c, eventCombatantHiddenSet, &m.UserID, nil, actionEvent{Round: c.enc.Round, Actor: id, ByArea: true})
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}

// mustNotHold refuses what the turn cannot do while a question waits for the
// master: it is the same for everybody, the master's turn passing included. The
// reason is the one a wait for the master has (HIDDEN_REVEAL_PENDING); what the
// player's screen says is "Esperando o mestre" and nothing of why.
func (s *Service) mustNotHold(ctx context.Context, c *combatTx) error {
	if c.enc.ID == "" || c.enc.Status != statusActive {
		return nil
	}
	pending, err := c.q.ListPendingHiddenReveals(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the hidden reveals: %w", err)
	}
	if len(pending) > 0 {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_HIDDEN_REVEAL_PENDING, "the turn waits for the master")
	}
	return nil
}

// revealCall is what ResolveHiddenReveal reads from its request, checked.
type revealCall struct {
	m           authz.Membership
	key         string
	encounterID string
	askID       string
	// answer is the state the question takes; other is the state that refuses it.
	answer, other string
}

// ResolveHiddenReveal implements playv1connect.CombatServiceHandler.
func (s *Service) ResolveHiddenReveal(
	ctx context.Context,
	req *connect.Request[playv1.ResolveHiddenRevealRequest],
) (*connect.Response[playv1.ResolveHiddenRevealResponse], error) {
	call, err := readRevealCall(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	var revealed []string
	res, err := s.write(ctx, combatWrite{m: call.m, key: call.key, hash: idem.Hash(req.Msg), kind: eventHiddenRevealAnswered, encounterID: call.encounterID}, func(c *combatTx) (any, error) {
		revealed = nil
		return s.revealWrite(ctx, c, call, &revealed)
	})
	if err != nil {
		return nil, s.dbError(ctx, "answer a hidden reveal", err)
	}
	out, err := s.finish(ctx, call.m, res, func(ctx context.Context, d *encounterData) {
		s.publishReveal(ctx, call.m.CampaignID, d, revealed)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.ResolveHiddenRevealResponse{Encounter: out}), nil
}

// readRevealCall reads the request in the order the answers are given: who may call, the
// master only, the key, the encounter, then the question.
func readRevealCall(ctx context.Context, req *playv1.ResolveHiddenRevealRequest) (revealCall, error) {
	m, err := authz.RequireCampaignMember(ctx, req.GetCampaignId())
	if err != nil {
		return revealCall{}, err
	}
	// Before the ids are looked at: a player gets this for any id, one that names an
	// open question and one that does not, or the answer would say whether a
	// player's spell hit a hidden creature (RN-10).
	if m.Role != authz.RoleMaster {
		return revealCall{}, errOnlyMasterReveals()
	}
	call := revealCall{m: m, answer: hiddenRevealKept, other: hiddenRevealRevealed}
	if call.key, err = parseKey(req.GetIdempotencyKey()); err != nil {
		return revealCall{}, err
	}
	if call.encounterID, err = parseCombatID(req.GetEncounterId(), "encounter"); err != nil {
		return revealCall{}, err
	}
	askID, err := uuid.Parse(req.GetPendingRevealId())
	if err != nil {
		return revealCall{}, connect.NewError(connect.CodeInvalidArgument, errors.New("pending_reveal_id must be a UUID"))
	}
	call.askID = askID.String()
	if req.GetReveal() {
		call.answer, call.other = hiddenRevealRevealed, hiddenRevealKept
	}
	return call, nil
}

// revealWrite is the transaction of ResolveHiddenReveal: the question must be the oldest
// open one, and the answer reveals the creatures or keeps them hidden. The same answer again
// changes nothing.
func (s *Service) revealWrite(ctx context.Context, c *combatTx, call revealCall, revealed *[]string) (any, error) {
	q, err := c.q.GetHiddenReveal(ctx, playdb.GetHiddenRevealParams{EncounterID: c.enc.ID, ID: call.askID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, errors.New("hidden reveal not found"))
		}
		return nil, fmt.Errorf("find the hidden reveal: %w", err)
	}
	if q.State == call.other {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the question was answered the other way already"))
	}
	made := actionEvent{Round: c.enc.Round, Actor: q.CasterID, PendingReveal: q.ID, NowHidden: call.answer == hiddenRevealKept}
	if q.State == call.answer { // the same answer again: nothing changes
		return made, nil
	}
	if err := mustBeTheOldestQuestion(ctx, c, q); err != nil {
		return nil, err
	}
	if call.answer == hiddenRevealRevealed {
		if _, err := s.revealCombatants(ctx, c, call.m, q.CombatantIds); err != nil {
			return nil, err
		}
		*revealed = q.CombatantIds
		made.Revealed = q.CombatantIds
	}
	if _, err := c.q.AnswerHiddenReveal(ctx, playdb.AnswerHiddenRevealParams{EncounterID: c.enc.ID, ID: q.ID, State: call.answer, AnsweredAt: &c.now}); err != nil {
		return nil, fmt.Errorf("answer the hidden reveal: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	return made, nil
}

// mustBeTheOldestQuestion refuses an answer to a question that is not the oldest one open.
func mustBeTheOldestQuestion(ctx context.Context, c *combatTx, q playdb.HiddenReveal) error {
	pending, err := c.q.ListPendingHiddenReveals(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the hidden reveals: %w", err)
	}
	if len(pending) == 0 || pending[0].ID != q.ID {
		return connect.NewError(connect.CodeFailedPrecondition, errors.New("answer the oldest question first"))
	}
	return nil
}

// publishReveal tells the streams a question was answered, and, when creatures appeared, the
// log and the turn.
func (s *Service) publishReveal(ctx context.Context, campaignID string, d *encounterData, revealed []string) {
	s.publishEncounterChanged(ctx, campaignID, d.enc)
	if len(revealed) == 0 {
		return
	}
	s.publishLogChanged(ctx, campaignID, d.enc.ID, true)
	if anyInTurn(d, revealed) {
		s.publishTurnChanged(ctx, campaignID, d)
	}
}

// anyInTurn says whether one of the combatants is in the group on turn.
func anyInTurn(d *encounterData, ids []string) bool {
	return slices.ContainsFunc(d.cs, func(o playdb.Combatant) bool { return slices.Contains(ids, o.ID) && inTurn(d.enc, o) })
}

// The states of a hidden reveal (hidden_reveals.state).
const (
	hiddenRevealPending  = "pending"
	hiddenRevealRevealed = "revealed"
	hiddenRevealKept     = "kept"
)

// hiddenRevealsView is the questions the viewer is told of: the master's all, in the
// order they are answered; a player's none, and nothing says there were any.
func (s *Service) hiddenRevealsView(ctx context.Context, d *encounterData, v combatViewer) ([]*playv1.HiddenRevealQuestion, bool, error) {
	if d.enc.Status != statusActive {
		return nil, false, nil
	}
	pending, err := s.queries.ListPendingHiddenReveals(ctx, d.enc.ID)
	if err != nil {
		return nil, false, s.dbError(ctx, "list the hidden reveals", err)
	}
	if !v.master {
		return nil, len(pending) > 0, nil
	}
	var out []*playv1.HiddenRevealQuestion
	for _, q := range pending {
		ids := slices.DeleteFunc(slices.Clone(q.CombatantIds), func(id string) bool {
			return !slices.ContainsFunc(d.cs, func(o playdb.Combatant) bool { return o.ID == id })
		})
		area := &playv1.SpellArea{Origin: &playv1.SpellOrigin{Col: q.OriginCol, Row: q.OriginRow}}
		for i := 0; i+1 < len(q.Squares); i += 2 {
			area.Squares = append(area.Squares, &playv1.SpellOrigin{Col: q.Squares[i], Row: q.Squares[i+1]})
		}
		out = append(out, &playv1.HiddenRevealQuestion{Id: q.ID, CasterId: q.CasterID, SpellKey: q.SpellKey, CombatantIds: ids, Area: area})
	}
	return out, len(out) > 0, nil
}

// publishHiddenHitPending tells the master a question waits: the master's stream
// alone, and it names nothing (he reads the question from the combat).
func (s *Service) publishHiddenHitPending(campaignID, encounterID, questionID string) {
	s.send(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: &playv1.WatchGameSessionResponse{
		Event: &playv1.WatchGameSessionResponse_HiddenHitPending_{
			HiddenHitPending: &playv1.WatchGameSessionResponse_HiddenHitPending{EncounterId: encounterID, PendingRevealId: questionID},
		},
	}})
}
