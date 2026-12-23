package play

import (
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	"github.com/PuraFome/meuRPG/backend/internal/platform/undotest"
)

func TestUndoWatchPicturesOfAStillFightAreEqual(t *testing.T) {
	t.Parallel()
	a, _ := rollsTable(t)
	watch := undotest.NewWatch(t, a.h.pool, a.h.http.Handler())

	first, broken := watch.Picture()
	second, again := watch.Picture()
	if broken != "" || again != "" {
		t.Fatalf("a picture is not whole: %q, %q", broken, again)
	}
	if diff := undotest.Difference(first, second); len(diff) != 0 {
		t.Errorf("two pictures of a still fight differ by\n%s", strings.Join(diff, "\n"))
	}
	if all := strings.Join(first, "\n"); strings.Contains(all, "=error ") {
		t.Errorf("a read of the picture is refused:\n%s", all)
	}
	for _, section := range []string{"db/combatants[", "master/combat.", "player1/log.", "master/live.", "master/turn."} {
		if !strings.Contains(strings.Join(first, "\n"), section) {
			t.Errorf("the picture has no %s", section)
		}
	}
}

func TestUndoWatchReportsWhatIsLeft(t *testing.T) {
	t.Parallel()
	a, e := rollsTable(t)
	brisa := a.id(t, "Brisa")
	// An undo that leaves a column changed: the watch must name it.
	leaky := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.h.http.Handler().ServeHTTP(w, r)
		if path.Base(r.URL.Path) != "UndoLastAction" {
			return
		}
		if _, err := a.h.pool.Exec(r.Context(), "UPDATE combatants SET movement_used_ft = movement_used_ft + 5 WHERE id = $1", brisa); err != nil {
			t.Errorf("change the column: %v", err)
		}
	})
	watch := undotest.NewWatch(t, a.h.pool, leaky)
	server := httptest.NewServer(watch)
	t.Cleanup(server.Close)
	through := func(u *user) *user {
		v := *u
		v.combat = playv1connect.NewCombatServiceClient(&http.Client{Transport: userTransport{userID: u.id, next: server.Client().Transport}}, server.URL)
		return &v
	}

	if _, err := a.action(t, through(a.bia), e, "Brisa", "feature:rage"); err != nil {
		t.Fatalf("TakeAction(Rage) error = %v", err)
	}
	now := a.get(t, a.master)
	if err := a.undo(t, through(a.master), now, a.log(t, a.master, now).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}

	rec, ok := watch.Last()
	if !ok || rec.Result != undotest.ResultCompared {
		t.Fatalf("Last() = %+v, %v; want a compared record", rec, ok)
	}
	if !strings.HasSuffix(rec.Procedure, "/TakeAction") {
		t.Errorf("Procedure = %q, want TakeAction", rec.Procedure)
	}
	if !strings.Contains(strings.Join(rec.Diff, "\n"), "movement_used_ft=5") {
		t.Errorf("Diff = %v, want the column the undo left changed", rec.Diff)
	}
}

// A row of a table with no id is seen when it comes, by the scenarios' comparison and the watch's.
func TestUndoPicturesSeeARowWithoutAnID(t *testing.T) {
	t.Parallel()
	a, e := rollsTable(t)
	scenario := newUndoWatch(t, a)
	watch := undotest.NewWatch(t, a.h.pool, a.h.http.Handler())
	before := scenario.picture(t)
	watched, _ := watch.Picture()
	if _, err := a.h.pool.Exec(t.Context(), "INSERT INTO combat_surprised (combatant_id, encounter_id, created_at) VALUES ($1, $2, now())", a.id(t, "Brisa"), e.GetId()); err != nil {
		t.Fatalf("insert the row: %v", err)
	}
	after, _ := watch.Picture()
	for name, diff := range map[string][]string{"scenario": difference(before, scenario.picture(t)), "watch": undotest.Difference(watched, after)} {
		if !strings.Contains(strings.Join(diff, "\n"), "+ db/combat_surprised[") {
			t.Errorf("%s: the difference does not name the new row: %v", name, diff)
		}
	}
}
