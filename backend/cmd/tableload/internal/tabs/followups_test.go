package tabs_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/tabs"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// later waits out every debounce and slow read of these tests.
func later() {
	time.Sleep(5 * time.Second)
	synctest.Wait()
}

func activeCopy() tabs.Copy {
	return tabs.Copy{EncounterID: "e", Revision: 1, Active: true, Own: "mine", Current: "theirs", MapID: "m"}
}

func expect(t *testing.T, p *page, want map[tabs.Read]int) {
	t.Helper()
	for read, n := range want {
		if got := p.count(read); got != n {
			t.Errorf("%s read %d times, want %d", read, got, n)
		}
	}
}

func TestAPlayersCombatReadFollowsUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{copy: activeCopy()}
		s, _, stop := start(t, p)
		defer stop()
		send(s, changed(2))
		later()
		// The turn's options are asked at once and again when the gear is in.
		expect(t, p, map[tabs.Read]int{tabs.Encounter: 1, tabs.TurnOptions: 2, tabs.Gear: 1, tabs.Contest: 1, tabs.Log: 1, tabs.Effects: 0, tabs.Surprise: 0})
	})
}

func TestTheMastersCombatReadFollowsUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := activeCopy()
		c.Own = ""
		p := &page{copy: c}
		s, _, stop := startWith(t, tabs.Config{Page: p, Master: true})
		defer stop()
		send(s, changed(2))
		later()
		expect(t, p, map[tabs.Read]int{tabs.TurnOptions: 1, tabs.Gear: 0, tabs.Contest: 1, tabs.Log: 1, tabs.Effects: 1})
	})
}

func TestSetupReadsTheSurpriseSuggestion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{copy: tabs.Copy{EncounterID: "e", Revision: 1, Setup: true}}
		s, _, stop := startWith(t, tabs.Config{Page: p, Master: true})
		defer stop()
		send(s, changed(2))
		later()
		expect(t, p, map[tabs.Read]int{tabs.Surprise: 1, tabs.TurnOptions: 0, tabs.Log: 0, tabs.Contest: 0})
	})
}

func TestTheFirstVisionComesAfterTheSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{slow: map[tabs.Read]time.Duration{tabs.LiveSession: time.Second}}
		s, _, stop := start(t, p)
		defer stop()
		send(s, ready(1))
		time.Sleep(900 * time.Millisecond)
		synctest.Wait()
		expect(t, p, map[tabs.Read]int{tabs.Vision: 0})
		later()
		expect(t, p, map[tabs.Read]int{tabs.Vision: 1})
	})
}

func TestReadsInTheAirAreCoalesced(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{copy: tabs.Copy{MapID: "m"}, slow: map[tabs.Read]time.Duration{tabs.Favor: time.Second, tabs.Dark: time.Second}}
		s, _, stop := startWith(t, tabs.Config{Page: p, Master: true})
		defer stop()
		for range 4 {
			send(s, vitals())
			send(s, changed(0))
			time.Sleep(150 * time.Millisecond)
		}
		later()
		// One in the air and one more.
		expect(t, p, map[tabs.Read]int{tabs.Favor: 2, tabs.Dark: 2})
	})
}

func TestTheMastersCountsWaitForTheBurstToEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{}
		s, _, stop := startWith(t, tabs.Config{Page: p, Master: true})
		defer stop()
		for range 3 {
			send(s, vitals())
			time.Sleep(100 * time.Millisecond)
		}
		later()
		expect(t, p, map[tabs.Read]int{tabs.Counts: 1})
	})
}

func TestAHeartbeatReadsOnlyWhatThePageReads(t *testing.T) {
	for _, master := range []bool{true, false} {
		synctest.Test(t, func(t *testing.T) {
			p := &page{}
			s, _, stop := startWith(t, tabs.Config{Page: p, Master: master})
			defer stop()
			send(s, ready(1))
			later()
			p.forget()
			send(s, beat(2))
			later()
			want := map[tabs.Read]int{tabs.LiveSession: 1, tabs.HeldRolls: 1, tabs.Revivify: 0, tabs.Casts: 0, tabs.GroupCheck: 0, tabs.Open: 0}
			if master {
				want[tabs.HeldRolls], want[tabs.Revivify] = 0, 1
			}
			expect(t, p, want)
		})
	}
}

func TestAFullLogHintReadsTheWholeLog(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{copy: activeCopy()}
		s, _, stop := start(t, p)
		defer stop()
		send(s, &msg{Event: &playv1.WatchGameSessionResponse_CombatLogChanged_{CombatLogChanged: &playv1.WatchGameSessionResponse_CombatLogChanged{Full: true}}})
		later()
		if p.full != 1 {
			t.Errorf("whole log asked %d times", p.full)
		}
		expect(t, p, map[tabs.Read]int{tabs.Log: 1})
	})
}

func TestATabOpensItsStreamAfterItsDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, _, stop := startWith(t, tabs.Config{Page: &page{}, Delay: 10 * time.Second})
		defer stop()
		if s.opened() != 0 {
			t.Fatal("the stream opened at once")
		}
		time.Sleep(10*time.Second + time.Millisecond)
		synctest.Wait()
		if s.opened() != 1 {
			t.Errorf("streams = %d", s.opened())
		}
	})
}

func vitals() *msg {
	return &msg{Event: &playv1.WatchGameSessionResponse_VitalsChanged_{VitalsChanged: &playv1.WatchGameSessionResponse_VitalsChanged{Vitals: &playv1.CharacterVitals{CharacterId: "c"}}}}
}

func TestTheMasterReadsItsOwnVisionToo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &page{copy: activeCopy()}
		s, _, stop := startWith(t, tabs.Config{Page: p, Master: true})
		defer stop()
		send(s, &msg{Event: &playv1.WatchGameSessionResponse_TokenMoved_{TokenMoved: &playv1.WatchGameSessionResponse_TokenMoved{MapId: "m", CharacterId: "c"}}})
		later()
		expect(t, p, map[tabs.Read]int{tabs.Vision: 1, tabs.Dark: 1, tabs.Counts: 1})
	})
}
