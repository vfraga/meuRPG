package undotest

import (
	"slices"
	"testing"
)

func TestFlattenKeepsOnlyWhetherATimeIsSet(t *testing.T) {
	t.Parallel()
	var got Lines
	got.Flatten(func(s string) string { return s }, "r", map[string]any{
		"created_at": "2026-01-02T03:04:05Z", "answered_at": nil, "startedAt": "x",
		"updated_at": "y", "revision": 3.0, "touched": true, "name": "a", "list": []any{},
	})
	want := []string{"r.answered_at=null", "r.created_at=set", "r.list=[]", "r.name=a", "r.startedAt=set"}
	if !slices.Equal(got.State, want) {
		t.Errorf("State = %v, want %v", got.State, want)
	}
	wantTimes := []string{"r.created_at=2026-01-02T03:04:05Z", "r.startedAt=x"}
	if !slices.Equal(got.Times, wantTimes) {
		t.Errorf("Times = %v, want %v", got.Times, wantTimes)
	}
}

func TestFlattenReadsTheNumberOfAReactionWindowAsATime(t *testing.T) {
	t.Parallel()
	var l Lines
	keep := func(s string) string { return s }
	l.Flatten(keep, "db/reaction_windows[#1]", map[string]any{"seq": 17})
	l.Flatten(keep, "db/turns[#1]", map[string]any{"seq": 2})
	if want := []string{"db/reaction_windows[#1].seq=set", "db/turns[#1].seq=2"}; !slices.Equal(l.State, want) {
		t.Errorf("State = %v, want %v", l.State, want)
	}
	if want := []string{"db/reaction_windows[#1].seq=17"}; !slices.Equal(l.Times, want) {
		t.Errorf("Times = %v, want %v", l.Times, want)
	}
}

func TestFlattenByIDNamesTheItemsOfAList(t *testing.T) {
	t.Parallel()
	got := Lines{ByID: true}
	got.Flatten(func(s string) string { return s }, "r", map[string]any{
		"list": []any{map[string]any{"id": "b", "n": 1.0}, map[string]any{"id": "a"}}, "plain": []any{2.0},
	})
	want := []string{"r.list[b].id=b", "r.list[b].n=1", "r.list[a].id=a", "r.list.order=b,a", "r.plain[0]=2"}
	if !slices.Equal(got.State, want) {
		t.Errorf("State = %v, want %v", got.State, want)
	}
}

func TestRowKeyOfARowWithoutAnIDLeavesTheTimesOut(t *testing.T) {
	t.Parallel()
	key, row, ok := rowKey(NewNames(), "t", tableRow{row: map[string]any{"a": 1.0, "set_at": "x"}, text: ".a=1"})
	if !ok || key != "t[.a=1]" || len(row) != 1 || row["set_at"] != "x" {
		t.Errorf("rowKey() = %q, %v, %v; want t[.a=1] with its time alone", key, row, ok)
	}
}

func TestRowKeyOfVitalsIsAStateWithHitPoints(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		current any
		used    float64
		want    bool
	}{
		"full and nothing used": {nil, 0, false},
		"0 hit points":          {0.0, 0, true},
		"7 hit points":          {7.0, 0, true},
		"full and a die used":   {nil, 1, true},
	} {
		row := map[string]any{"character_id": "c", "hit_points_current": tc.current, "hit_points_temporary": 0.0, "hit_dice_used": tc.used, "spell_slots_used": []any{}}
		if _, _, ok := rowKey(NewNames(), "character_vitals", tableRow{row: row}); ok != tc.want {
			t.Errorf("%s: rowKey() ok = %v, want %v", name, ok, tc.want)
		}
	}
}

func TestPathOf(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		"- db/a[#1].x=1":             "db/a[#1].x",
		"+ db/a[.x=1,.y[0]=2]={}":    "db/a[.x=1,.y[0]=2]",
		"+ db/a[.x=1].set_at=set":    "db/a[.x=1].set_at",
		"master/log.rounds[0].k=a=b": "master/log.rounds[0].k",
	} {
		if got := PathOf(line); got != want {
			t.Errorf("PathOf(%q) = %q, want %q", line, got, want)
		}
	}
}
