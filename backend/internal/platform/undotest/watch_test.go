package undotest

import (
	"net/http"
	"slices"
	"testing"
)

func TestWatched(t *testing.T) {
	t.Parallel()
	for procedure, want := range map[string]bool{
		"/meurpg.play.v1.CombatService/TakeAction":     true,
		"/meurpg.play.v1.CombatService/UndoLastAction": true,
		"/meurpg.play.v1.CombatService/GetEncounter":   false,
		"/meurpg.play.v1.CombatService/ListCombatLog":  false,
		"/meurpg.play.v1.CombatService/PreviewMove":    false,
		"/meurpg.play.v1.PlayService/WatchSession":     false,
	} {
		if got := watched(http.MethodPost, procedure); got != want {
			t.Errorf("watched(POST, %s) = %v, want %v", procedure, got, want)
		}
	}
	if watched(http.MethodGet, "/meurpg.play.v1.CombatService/TakeAction") {
		t.Error("watched(GET) = true, want false")
	}
}

func TestSplitTakesOutWhatMovedBetween(t *testing.T) {
	t.Parallel()
	diff := []string{"+ a.x=2", "+ a.y=2", "- a.x=1", "- a.y=1"}
	kept, between := split(diff, []string{"+ a.y=3", "- a.y=2"})
	if want := []string{"+ a.x=2", "- a.x=1"}; !slices.Equal(kept, want) {
		t.Errorf("kept = %v, want %v", kept, want)
	}
	if want := []string{"+ a.y=2", "- a.y=1"}; !slices.Equal(between, want) {
		t.Errorf("between = %v, want %v", between, want)
	}
}

func TestCompareDoesNotJudgeABrokenPicture(t *testing.T) {
	t.Parallel()
	action := &call{before: &picture{}, after: &picture{}}
	undo := &call{before: &picture{}, after: &picture{broken: "connect"}}
	var rec Record
	compare(&rec, action, undo)
	if rec.Result != ResultBroken || rec.Reason != "connect" {
		t.Errorf("compare() = %+v, want a broken picture and its reason", rec)
	}
	undo.after = &picture{}
	if compare(&rec, action, undo); rec.Result != ResultCompared {
		t.Errorf("compare() = %+v, want compared", rec)
	}
}

func TestRecordLine(t *testing.T) {
	t.Parallel()
	got, err := Record{Test: "TestX", Result: ResultReplayed}.line()
	if err != nil {
		t.Fatalf("line() error = %v", err)
	}
	if want := "{\"test\":\"TestX\",\"result\":\"replayed\"}\n"; string(got) != want {
		t.Errorf("line() = %q, want %q", got, want)
	}
}
