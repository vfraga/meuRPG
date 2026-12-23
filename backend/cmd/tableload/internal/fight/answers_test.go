package fight

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/script"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

func (s *server) RollAttack(_ context.Context, r *connect.Request[playv1.RollAttackRequest]) (*connect.Response[playv1.RollAttackResponse], error) {
	s.note(who(r.Header()), "RollAttack "+r.Msg.GetAttackerId())
	s.mu.Lock()
	defer s.mu.Unlock()
	res := &playv1.RollAttackResponse{}
	switch {
	case r.Msg.GetOpportunityOfferId() == "" && len(s.pending) > 0:
		return nil, connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("an offer's damage waits"))
	case s.lucky:
		s.lucky = false
		s.held = lucky()
		res.HeldRollOffer = s.held
	case r.Msg.GetOpportunityOfferId() != "":
		s.encounter.OpportunityOffers = nil
		s.pending = append(s.pending, &playv1.PendingDamage{
			Id: "d", AttackerId: r.Msg.GetAttackerId(), TargetId: r.Msg.GetTargetId(), Status: playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL,
		})
		if s.movers == nil {
			s.movers = map[string]string{}
		}
		s.movers["d"] = r.Msg.GetTargetId()
	}
	return connect.NewResponse(res), nil
}

func lucky() *playv1.HeldRollOffer {
	return &playv1.HeldRollOffer{HoldId: "h", CombatantId: "pc", CharacterId: "char", Question: &playv1.HeldRollOffer_Lucky{Lucky: &playv1.LuckyQuestion{}}}
}

func (s *server) RollDamage(_ context.Context, r *connect.Request[playv1.RollDamageRequest]) (*connect.Response[playv1.RollDamageResponse], error) {
	s.note(who(r.Header()), "RollDamage")
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.pending {
		if d.GetId() == r.Msg.GetPendingDamageId() {
			if who(r.Header()) != "master" && s.unseen[d.GetTargetId()] {
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("combatant not found"))
			}
			d.Status = playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED
			return connect.NewResponse(&playv1.RollDamageResponse{PendingDamage: d}), nil
		}
	}
	return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("no damage"))
}

func (s *server) ApplyPendingDamage(_ context.Context, r *connect.Request[playv1.ApplyPendingDamageRequest]) (*connect.Response[playv1.ApplyPendingDamageResponse], error) {
	s.note(who(r.Header()), "ApplyPendingDamage")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending = slices.DeleteFunc(s.pending, func(d *playv1.PendingDamage) bool { return d.GetId() == r.Msg.GetPendingDamageId() })
	return connect.NewResponse(&playv1.ApplyPendingDamageResponse{}), nil
}

func (s *server) AnswerHeldRoll(_ context.Context, r *connect.Request[playv1.AnswerHeldRollRequest]) (*connect.Response[playv1.AnswerHeldRollResponse], error) {
	s.note(who(r.Header()), fmt.Sprintf("AnswerHeldRoll %v", r.Msg.GetLucky().GetReroll()))
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.held != nil {
		s.saved(s.held.GetCombatantId()) // the death save's roll goes on
	}
	s.held = nil
	return connect.NewResponse(&playv1.AnswerHeldRollResponse{}), nil
}

func (s *server) ListHeldRolls(context.Context, *connect.Request[playv1.ListHeldRollsRequest]) (*connect.Response[playv1.ListHeldRollsResponse], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := &playv1.ListHeldRollsResponse{}
	if s.held != nil {
		res.Offers = []*playv1.HeldRollOffer{s.held}
	}
	return connect.NewResponse(res), nil
}

func (s *server) SubmitInitiative(_ context.Context, r *connect.Request[playv1.SubmitInitiativeRequest]) (*connect.Response[playv1.SubmitInitiativeResponse], error) {
	s.note(who(r.Header()), "SubmitInitiative "+r.Msg.GetCombatantId())
	s.mu.Lock()
	defer s.mu.Unlock()
	res := &playv1.SubmitInitiativeResponse{}
	if s.lucky {
		s.lucky = false
		s.held = lucky()
		res.HeldRollOffer = s.held
	}
	return connect.NewResponse(res), nil
}

func (s *server) CastSpell(_ context.Context, r *connect.Request[playv1.CastSpellRequest]) (*connect.Response[playv1.CastSpellResponse], error) {
	s.note(who(r.Header()), "CastSpell "+r.Msg.GetCasterId())
	s.mu.Lock()
	defer s.mu.Unlock()
	res := &playv1.CastSpellResponse{}
	if s.lucky {
		s.lucky = false
		s.held = lucky()
		res.HeldRollOffer = s.held
	}
	return connect.NewResponse(res), nil
}

func (s *server) ResolveConcentrationSave(_ context.Context, r *connect.Request[playv1.ResolveConcentrationSaveRequest]) (*connect.Response[playv1.ResolveConcentrationSaveResponse], error) {
	s.note(who(r.Header()), "ResolveConcentrationSave")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.encounter.ReactionWindows = nil
	res := &playv1.ResolveConcentrationSaveResponse{}
	if s.lucky {
		s.lucky = false
		s.held = lucky()
		res.HeldRollOffer = s.held
	}
	return connect.NewResponse(res), nil
}

// position is where a call came among the calls, or -1.
func (s *server) position(call string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Index(s.calls, call)
}

func (f *fight) unplanned() string {
	var out []string
	for what, n := range f.stats.Unplanned {
		out = append(out, fmt.Sprintf("%d %s", n, what))
	}
	slices.Sort(out)
	return strings.Join(out, "; ")
}

func TestAnOfferTakenByAPlayerLeavesNoDamageWaiting(t *testing.T) {
	s := &server{
		encounter: combat("npc", pc(20), npc()),
		offer:     &playv1.OpportunityOffer{Id: "o", MoverId: "npc", ReactorId: "pc", Attacks: []*playv1.OpportunityAttack{{Key: "w"}}},
		armed:     true,
	}
	f := newFightOn(t, s)
	if err := f.turn(t.Context(), script.Turn{TakeOpportunity: true}); err != nil {
		t.Fatal(err)
	}
	applied, attacked := s.position("master ApplyPendingDamage"), s.position("master RollAttack npc")
	if !s.did("player RollDamage") || applied < 0 || attacked < applied || f.stats.Turns != 1 || f.unplanned() != "" {
		t.Errorf("turns %d, unplanned %q, calls %v", f.stats.Turns, f.unplanned(), s.calls)
	}
}

func TestAnOfferTakenByACreatureLeavesNoDamageWaiting(t *testing.T) {
	s := &server{
		encounter: combat("pc", pc(20), npc()),
		offer:     &playv1.OpportunityOffer{Id: "o", MoverId: "pc", ReactorId: "npc", Attacks: []*playv1.OpportunityAttack{{Key: "w"}}},
		armed:     true,
	}
	f := newFightOn(t, s)
	if err := f.turn(t.Context(), script.Turn{TakeOpportunity: true}); err != nil {
		t.Fatal(err)
	}
	applied, attacked := s.position("master ApplyPendingDamage"), s.position("player RollAttack pc")
	if !s.did("master RollDamage") || applied < 0 || attacked < applied || f.stats.Turns != 1 || f.unplanned() != "" {
		t.Errorf("turns %d, unplanned %q, calls %v", f.stats.Turns, f.unplanned(), s.calls)
	}
}

func TestAHeldAttackIsAnsweredBeforeItCounts(t *testing.T) {
	for _, reroll := range []bool{true, false} {
		s := &server{encounter: combat("pc", pc(20), npc()), armed: true, lucky: true}
		f := newFightOn(t, s)
		if err := f.turn(t.Context(), script.Turn{Reroll: reroll}); err != nil {
			t.Fatal(err)
		}
		answer := fmt.Sprintf("player AnswerHeldRoll %v", reroll)
		if !s.did(answer) || s.position(answer) > s.position("player EndTurn") || f.stats.Attacks != 1 || f.unplanned() != "" {
			t.Errorf("attacks %d, unplanned %q, calls %v", f.stats.Attacks, f.unplanned(), s.calls)
		}
	}
}

// answeredAHeldRoll plays one turn whose first roll of a player is held, and
// expects the answer and no refusal.
func answeredAHeldRoll(t *testing.T, s *server, turn script.Turn, rolled string) *fight {
	t.Helper()
	s.lucky = true
	f := newFightOn(t, s)
	if err := f.turn(t.Context(), turn); err != nil {
		t.Fatal(err)
	}
	at, answer := s.position(rolled), s.position("player AnswerHeldRoll false")
	if at < 0 || answer < at || f.unplanned() != "" {
		t.Errorf("unplanned %q, calls %v", f.unplanned(), s.calls)
	}
	return f
}

func TestAHeldDeathSaveIsAnswered(t *testing.T) {
	down := pc(0)
	down.DeathSaveDue = true
	answeredAHeldRoll(t, &server{encounter: combat("pc", down, npc())}, script.Turn{}, "player RollDeathSave")
}

func TestAHeldConcentrationSaveIsAnswered(t *testing.T) {
	e := combat("npc", pc(20), npc())
	e.ReactionWindows = []*playv1.ReactionWindow{{
		Id: "w", ReactorId: "pc", Status: playv1.ReactionWindowStatus_REACTION_WINDOW_STATUS_OPEN,
		Prompt: &playv1.ReactionWindow_ConcentrationSave{ConcentrationSave: &playv1.ConcentrationSavePrompt{}},
	}}
	s := &server{encounter: e, offer: &playv1.OpportunityOffer{}}
	answeredAHeldRoll(t, s, script.Turn{}, "player ResolveConcentrationSave")
}

func TestAHeldSpellIsAnsweredBeforeItCounts(t *testing.T) {
	s := &server{encounter: combat("pc", pc(20), npc()), casts: true}
	f := answeredAHeldRoll(t, s, script.Turn{Cast: true}, "player CastSpell pc")
	if f.stats.Spells != 1 {
		t.Errorf("spells = %d", f.stats.Spells)
	}
}

func TestAHeldOpportunityAttackIsAnswered(t *testing.T) {
	s := &server{
		encounter: combat("npc", pc(20), npc()),
		offer:     &playv1.OpportunityOffer{Id: "o", MoverId: "npc", ReactorId: "pc", Attacks: []*playv1.OpportunityAttack{{Key: "w"}}},
	}
	f := answeredAHeldRoll(t, s, script.Turn{TakeOpportunity: true}, "player RollAttack pc")
	if f.stats.Attacks != 1 {
		t.Errorf("attacks = %d", f.stats.Attacks)
	}
}

// An offer taken by a player who no longer sees the mover where it ended: the
// damage is the master's to roll.
func TestAnOfferTakenOnATargetOutOfSightIsRolledByTheMaster(t *testing.T) {
	s := &server{
		encounter: combat("npc", pc(20), npc()),
		offer:     &playv1.OpportunityOffer{Id: "o", MoverId: "npc", ReactorId: "pc", Attacks: []*playv1.OpportunityAttack{{Key: "w"}}},
		armed:     true,
		unseen:    map[string]bool{"npc": true},
	}
	f := newFightOn(t, s)
	if err := f.turn(t.Context(), script.Turn{TakeOpportunity: true}); err != nil {
		t.Fatal(err)
	}
	s.encounter.CurrentCombatantId = "pc"
	f.read(t.Context())
	err := f.endTurn(t.Context(), f.combatant("pc"))
	if err != nil || !s.did("master RollDamage") || len(s.pending) != 0 || f.stats.Turns != 2 || f.unplanned() != "" {
		t.Errorf("err %v, turns %d, unplanned %q, calls %v", err, f.stats.Turns, f.unplanned(), s.calls)
	}
}

func TestAHeldInitiativeIsAnswered(t *testing.T) {
	s := &server{lucky: true}
	f := newFightOn(t, s)
	f.enc = combat("", pc(20))
	if err := f.initiative(t.Context(), f.enc.GetCombatants()); err != nil {
		t.Fatal(err)
	}
	if s.held != nil {
		t.Errorf("calls = %v", s.calls)
	}
}

func TestARefusedEndOfTurnSettlesEveryoneAndTriesAgain(t *testing.T) {
	other := npc()
	other.Id = "other"
	s := &server{encounter: combat("pc", pc(20), npc(), other)}
	s.pending = []*playv1.PendingDamage{{Id: "d", AttackerId: "other", Status: playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL}}
	s.held = lucky()
	s.movers = map[string]string{"d": "gone"} // an offer's, its mover's turn passed
	f := newFightOn(t, s)
	f.read(t.Context())
	if err := f.endTurn(t.Context(), f.combatant("pc")); err != nil {
		t.Fatal(err)
	}
	if f.stats.Turns != 1 || len(f.stats.Unplanned) != 2 {
		t.Errorf("turns %d, unplanned %q, calls %v", f.stats.Turns, f.unplanned(), s.calls)
	}
}

func (s *server) WatchGameSession(ctx context.Context, _ *connect.Request[playv1.WatchGameSessionRequest], stream *connect.ServerStream[playv1.WatchGameSessionResponse]) error {
	if s.watch == nil {
		<-ctx.Done()
		return nil
	}
	return s.watch(ctx, stream)
}

func sendReady(stream *connect.ServerStream[playv1.WatchGameSessionResponse]) error {
	return stream.Send(&playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_Ready_{Ready: &playv1.WatchGameSessionResponse_Ready{}}})
}

// atOnce opens every tab of the fight with no wait.
func atOnce(n int) []time.Duration { return make([]time.Duration, n) }

func TestTheFightStartsWhenEveryTabIsOpen(t *testing.T) {
	const late = 300 * time.Millisecond
	s := &server{watch: func(ctx context.Context, stream *connect.ServerStream[playv1.WatchGameSessionResponse]) error {
		if stream.Conn().RequestHeader().Get("X-Who") == "player" {
			time.Sleep(late)
		}
		if err := sendReady(stream); err != nil {
			return err
		}
		<-ctx.Done()
		return nil
	}}
	f := newFightOn(t, s)
	f.opens = atOnce
	start := time.Now()
	stop, err := f.openTabs(t.Context())
	defer stop()
	if err != nil || time.Since(start) < late {
		t.Errorf("opened after %s: %v", time.Since(start), err)
	}
}

func TestARunWhoseTabsNeverOpenEndsWithAnError(t *testing.T) {
	s := &server{}
	f := newFightOn(t, s)
	f.opens, f.openWait = atOnce, 200*time.Millisecond
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	stop, err := f.openTabs(ctx)
	defer stop()
	if err == nil || ctx.Err() != nil {
		t.Errorf("err = %v after %v", err, ctx.Err())
	}
}

func TestInitiativesAreRolledOverSomeSeconds(t *testing.T) {
	s := &server{}
	f := newFightOn(t, s)
	f.enc = combat("", pc(20), npc())
	start := time.Now()
	if err := f.initiative(t.Context(), f.enc.GetCombatants()); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took < minInitiativeWait {
		t.Errorf("both rolled within %s", took)
	}
}

func TestTheMoveGoesToTheSquareClosestToAFoe(t *testing.T) {
	s := &server{encounter: combat("pc", pc(20), npc())}
	s.reachable = []*playv1.ReachableSquare{{Col: 1}, {Col: 4}, {Col: 2}}
	f := newFightOn(t, s)
	f.read(t.Context())
	f.move(t.Context(), f.combatant("pc"), script.Turn{})
	if !slices.Equal(s.moved, []int32{4}) {
		t.Errorf("moved to %v", s.moved)
	}
}
