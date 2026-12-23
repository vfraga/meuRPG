package page_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/page"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/table"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/tabs"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1/mapsv1connect"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
)

type server struct {
	playv1connect.UnimplementedCombatServiceHandler
	mapsv1connect.UnimplementedMapServiceHandler

	mu        sync.Mutex
	encounter *playv1.Encounter
	since     []int64
	as        []string
	hold      func() // while a log read is in the air
}

func (s *server) GetEncounter(context.Context, *connect.Request[playv1.GetEncounterRequest]) (*connect.Response[playv1.GetEncounterResponse], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return connect.NewResponse(&playv1.GetEncounterResponse{Encounter: s.encounter}), nil
}

func (s *server) ListCombatLog(_ context.Context, r *connect.Request[playv1.ListCombatLogRequest]) (*connect.Response[playv1.ListCombatLogResponse], error) {
	if s.hold != nil {
		s.hold()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.since = append(s.since, r.Msg.GetSinceSeq())
	return connect.NewResponse(&playv1.ListCombatLogResponse{LastSeq: 9}), nil
}

func (s *server) GetMapVision(_ context.Context, r *connect.Request[mapsv1.GetMapVisionRequest]) (*connect.Response[mapsv1.GetMapVisionResponse], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.as = append(s.as, r.Msg.GetAsCharacterId())
	return connect.NewResponse(&mapsv1.GetMapVisionResponse{}), nil
}

func start(t *testing.T, s *server, own string) *page.Page {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(playv1connect.NewCombatServiceHandler(s))
	mux.Handle(mapsv1connect.NewMapServiceHandler(s))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	person := table.NewPerson("Mesa", srv.URL, srv.Client())
	return page.New(person, srv.URL, "c", own, []string{"a", "b"})
}

func combat(revision int32, status playv1.EncounterStatus) *playv1.Encounter {
	return &playv1.Encounter{
		Id: "e", Revision: revision, Status: status, CurrentCombatantId: "n",
		Combatants: []*playv1.Combatant{{Id: "mine", CharacterId: "a"}, {Id: "n", CharacterId: "npc"}},
	}
}

func TestACombatReadFillsTheCopyAndDropsAnOlderOne(t *testing.T) {
	s := &server{encounter: combat(3, playv1.EncounterStatus_ENCOUNTER_STATUS_ACTIVE)}
	p := start(t, s, "a")
	if !p.Do(t.Context(), tabs.Encounter, "") {
		t.Fatal("the combat was not applied")
	}
	if c := p.Copy(); !c.Active || c.Setup || c.Own != "mine" || c.Current != "n" || c.Revision != 3 {
		t.Errorf("copy = %+v", c)
	}
	s.encounter = combat(2, playv1.EncounterStatus_ENCOUNTER_STATUS_ACTIVE)
	if p.Do(t.Context(), tabs.Encounter, "") {
		t.Error("an older combat was applied")
	}
}

func TestTheWholeLogIsReadWhenAsked(t *testing.T) {
	s := &server{encounter: combat(1, playv1.EncounterStatus_ENCOUNTER_STATUS_ACTIVE)}
	p := start(t, s, "a")
	p.Do(t.Context(), tabs.Encounter, "")
	p.Do(t.Context(), tabs.Log, "")
	p.Do(t.Context(), tabs.Log, "")
	p.FullLog()
	p.Do(t.Context(), tabs.Log, "")
	if !slices.Equal(s.since, []int64{0, 9, 0}) {
		t.Errorf("since = %v", s.since)
	}
}

func TestTheMasterCountsWhatEachCharacterSees(t *testing.T) {
	s := &server{}
	p := start(t, s, "")
	p.SetMap("m")
	p.Do(t.Context(), tabs.Counts, "")
	slices.Sort(s.as)
	if !slices.Equal(s.as, []string{"a", "b"}) {
		t.Errorf("read as %v", s.as)
	}
}

func TestALogReadBegunBeforeAFullLogDoesNotMoveThePositionBack(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	s := &server{encounter: combat(1, playv1.EncounterStatus_ENCOUNTER_STATUS_ACTIVE)}
	p := start(t, s, "a")
	p.Do(t.Context(), tabs.Encounter, "")
	s.hold = func() {
		close(entered)
		<-release
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.Do(t.Context(), tabs.Log, "")
	}()
	<-entered
	p.FullLog()
	close(release)
	<-done
	s.hold = nil
	p.Do(t.Context(), tabs.Log, "")
	if !slices.Equal(s.since, []int64{0, 0}) {
		t.Errorf("since = %v", s.since)
	}
}
