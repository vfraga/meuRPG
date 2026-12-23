// Package fight plays the load test's fight on a prepared table, with two tabs
// open for each of the seven.
package fight

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/page"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/report"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/script"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/table"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/tabs"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	"github.com/PuraFome/meuRPG/backend/internal/platform/safego"
)

const (
	tabsEach     = 2
	retries      = 3
	retryAfter   = 500 * time.Millisecond
	closeTimeout = 30 * time.Second
	// endHints is what the streams are given to hear that the session ended.
	endHints = 2 * time.Second
	// People roll their initiative over some seconds, and the master begins
	// after a moment.
	minInitiativeWait = 500 * time.Millisecond
	maxInitiativeWait = 4 * time.Second
	// openWait is how long the fight waits for every tab to open.
	openWait = time.Minute
)

type fight struct {
	t       *table.Table
	script  *script.Script
	stats   report.Fight
	enc     *playv1.Encounter
	clients map[*table.Person]playv1connect.CombatServiceClient
	// reroll says what a halfling does with a 1: roll it again or keep it.
	reroll bool
	// opens says when each of n tabs opens, and openWait how long all of them
	// are waited for.
	opens    func(n int) []time.Duration
	openWait time.Duration
}

// Play plays turns until the duration is over, ends the combat and the session,
// and closes every tab.
func Play(ctx context.Context, t *table.Table, duration time.Duration) (report.Fight, error) {
	f := newFight(t, script.New(t.Plan.Seed))
	stopTabs, err := f.openTabs(ctx)
	if err == nil {
		err = f.fight(ctx, duration)
	}

	closing, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeTimeout)
	defer cancel()
	err = errors.Join(err, f.end(closing), t.Close(closing))
	wait(closing, endHints)
	seen := stopTabs()
	f.stats.Hints, f.stats.Reopened = seen.Hints, seen.Reopened
	return f.stats, err
}

// newFight is a fight on the table that has not started.
func newFight(t *table.Table, s *script.Script) *fight {
	f := &fight{t: t, script: s, clients: map[*table.Person]playv1connect.CombatServiceClient{}}
	f.stats.Unplanned = map[string]int{}
	f.opens = func(n int) []time.Duration { return script.Opens(t.Plan.Seed, n) }
	f.openWait = openWait
	for _, p := range append([]*table.Person{t.Master}, t.Players...) {
		f.clients[p] = playv1connect.NewCombatServiceClient(p.HTTP, t.BaseURL, connect.WithProtoJSON())
	}
	return f
}

// openTabs opens the tabs, each at its own moment of a heartbeat, and returns
// when all are open; the returned function closes them all, also after an error.
func (f *fight) openTabs(ctx context.Context) (func() tabs.Stats, error) {
	ctx, cancel := context.WithCancel(ctx)
	var all []*tabs.Tab
	var done []chan struct{}
	people := append([]*table.Person{f.t.Master}, f.t.Players...)
	opens := f.opens(len(people) * tabsEach)
	for i, person := range people {
		character := ""
		if i > 0 {
			character = f.t.CharacterIDs[i-1]
		}
		for range tabsEach {
			p := page.New(person, f.t.BaseURL, f.t.CampaignID, character, f.t.CharacterIDs)
			tab := tabs.New(tabs.Config{Master: i == 0, Page: p, Open: p.Watch, Delay: opens[len(all)]})
			closed := make(chan struct{})
			safego.Go(nil, "tab", func() { defer close(closed); tab.Run(ctx) }, func() {})
			all, done = append(all, tab), append(done, closed)
		}
	}
	stop := func() tabs.Stats {
		cancel()
		var sum tabs.Stats
		for i, tab := range all {
			<-done[i]
			s := tab.Stats()
			sum.Hints, sum.Reopened = sum.Hints+s.Hints, sum.Reopened+s.Reopened
		}
		return sum
	}
	deadline := time.NewTimer(f.openWait)
	defer deadline.Stop()
	for i, tab := range all {
		select {
		case <-tab.Ready():
		case <-done[i]: // its stream was refused; the report says how
		case <-ctx.Done():
		case <-deadline.C:
			return stop, fmt.Errorf("the tabs did not all open in %s", f.openWait)
		}
	}
	return stop, nil
}

func wait(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// send calls, retries what the page retries (aborted and unavailable) with the
// same request, and counts any other refusal by its reason.
func send[Q, A any](ctx context.Context, f *fight, what string, call func(context.Context, *connect.Request[Q]) (*connect.Response[A], error), q *Q) (*A, error) {
	return sendExpecting(ctx, f, 0, what, call, q)
}

// sendExpecting is send for a call the server may refuse with a code the
// caller handles: that refusal is not counted. No code is 0.
func sendExpecting[Q, A any](ctx context.Context, f *fight, expected connect.Code, what string, call func(context.Context, *connect.Request[Q]) (*connect.Response[A], error), q *Q) (*A, error) {
	for attempt := 0; ; attempt++ {
		res, err := call(ctx, connect.NewRequest(q))
		if err == nil {
			return res.Msg, nil
		}
		code := connect.CodeOf(err)
		if (code == connect.CodeAborted || code == connect.CodeUnavailable) && attempt < retries {
			f.stats.Retried++
			wait(ctx, retryAfter)
			continue
		}
		if ctx.Err() == nil && code != expected {
			f.stats.Unplanned[what+" "+code.String()+": "+message(err)]++
		}
		return nil, fmt.Errorf("%s: %w", what, err)
	}
}

func message(err error) string {
	var refused *connect.Error
	if errors.As(err, &refused) {
		return refused.Message()
	}
	return err.Error()
}

func (f *fight) master() playv1connect.CombatServiceClient { return f.clients[f.t.Master] }

// person is who plays a combatant: its player, or the master.
func (f *fight) person(c *playv1.Combatant) *table.Person {
	for i, id := range f.t.CharacterIDs {
		if c.GetCharacterId() == id {
			return f.t.Players[i]
		}
	}
	return f.t.Master
}

func (f *fight) combatant(id string) *playv1.Combatant {
	for _, c := range f.enc.GetCombatants() {
		if c.GetId() == id {
			return c
		}
	}
	return nil
}

// start opens the combat with everyone in it, rolls initiative and begins.
func (f *fight) start(ctx context.Context) error {
	var npcs []*playv1.Participant
	for _, id := range f.t.NPCIDs {
		npcs = append(npcs, &playv1.Participant{CharacterId: id, Count: 1})
	}
	started, err := send(ctx, f, "StartEncounter", f.master().StartEncounter, &playv1.StartEncounterRequest{
		CampaignId: f.t.CampaignID, IdempotencyKey: uuid.NewString(), Name: "Emboscada", Participants: npcs,
	})
	if err != nil {
		return err
	}
	f.enc = started.GetEncounter()
	f.reroll = f.script.Coin()
	if err := f.initiative(ctx, f.enc.GetCombatants()); err != nil {
		return err
	}
	// What a player's answer holds is their view: the order is the master's.
	f.read(ctx)
	if err := f.reveal(ctx); err != nil {
		return err
	}
	if err := f.breakTies(ctx); err != nil {
		return err
	}
	wait(ctx, f.script.Pause(minInitiativeWait, maxInitiativeWait))
	begun, err := send(ctx, f, "BeginCombat", f.master().BeginCombat, &playv1.BeginCombatRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		return err
	}
	f.enc = begun.GetEncounter()
	return nil
}

// initiative has everyone roll, one after another, each in their own time.
func (f *fight) initiative(ctx context.Context, all []*playv1.Combatant) error {
	for i, c := range all {
		if i > 0 {
			wait(ctx, f.script.Pause(minInitiativeWait, maxInitiativeWait))
		}
		res, err := send(ctx, f, "SubmitInitiative", f.clients[f.person(c)].SubmitInitiative, &playv1.SubmitInitiativeRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: c.GetId(), IdempotencyKey: uuid.NewString(),
			Roll: &playv1.SubmitInitiativeRequest_RollInApp{RollInApp: true},
		})
		if err != nil {
			return err
		}
		f.held(ctx, res.GetHeldRollOffer()) // or the initiative stays unset
	}
	return nil
}

// reveal shows the party the creatures, which join a combat hidden.
func (f *fight) reveal(ctx context.Context) error {
	for _, c := range f.enc.GetCombatants() {
		if !c.GetHidden() {
			continue
		}
		if _, err := send(ctx, f, "SetCombatantHidden", f.master().SetCombatantHidden, &playv1.SetCombatantHiddenRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantId: c.GetId(), IdempotencyKey: uuid.NewString(),
		}); err != nil {
			return err
		}
	}
	return nil
}

// breakTies keeps the order the server shows, one tie at a time: the call takes
// only combatants with the same total and bonus.
func (f *fight) breakTies(ctx context.Context) error {
	type score struct{ total, bonus int32 }
	var scores []score
	groups := map[score][]string{}
	for _, c := range f.enc.GetCombatants() {
		if !c.GetTieUnresolved() {
			continue
		}
		k := score{total: c.GetInitiative(), bonus: c.GetInitiativeBonus()}
		if groups[k] == nil {
			scores = append(scores, k)
		}
		groups[k] = append(groups[k], c.GetId())
	}
	for _, k := range scores {
		if _, err := send(ctx, f, "SetInitiativeOrder", f.master().SetInitiativeOrder, &playv1.SetInitiativeOrderRequest{
			CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), CombatantIds: groups[k], IdempotencyKey: uuid.NewString(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (f *fight) fight(ctx context.Context, duration time.Duration) error {
	deadline := time.Now().Add(duration)
	if err := f.start(ctx); err != nil {
		return err
	}
	for time.Now().Before(deadline) && ctx.Err() == nil {
		if err := f.turn(ctx, f.script.Next()); err != nil && ctx.Err() == nil {
			return err
		}
	}
	return nil
}

func (f *fight) end(ctx context.Context) error {
	if f.enc.GetId() == "" {
		return nil
	}
	_, err := send(ctx, f, "EndEncounter", f.master().EndEncounter, &playv1.EndEncounterRequest{
		CampaignId: f.t.CampaignID, EncounterId: f.enc.GetId(), IdempotencyKey: uuid.NewString(),
	})
	return err
}
