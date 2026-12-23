package play

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/undotest"
)

// The undo property (the master's Desfazer, takeBack): take a
// picture of everything the master and the players read and of the rows the combat
// keeps, do the action, undo it, take the picture again. A put-back that is exact
// leaves no difference. Where today's undo does not restore something exactly, the
// scenario names the difference it leaves (undoDelta), so that the code can be
// reorganized without moving it: the test fails if the difference grows, shrinks or
// changes.

// uuidText matches a UUID written in a text.
var uuidText = undotest.UUIDText

// undoWatch takes the pictures of one test's combat: the rows of undotest.Read and what the
// master and the players read. Its names of the IDs are the same in every picture.
type undoWatch struct {
	a     *armed
	names *undotest.Names
}

// newUndoWatch starts watching a fight. Every character's vitals get a row of their
// own first (a correction to the hit points they have), because the first spell or
// damage makes one and a character with no row reads the same as one with a full one.
func newUndoWatch(t *testing.T, a *armed) *undoWatch {
	t.Helper()
	for _, c := range []*charactersv1.Character{a.toren, a.pens, a.bri} {
		if c != nil {
			a.correct(t, c, hpIs(a.vitals(t, c).GetHitPointsCurrent()))
		}
	}
	return &undoWatch{a: a, names: undotest.NewNames()}
}

// protoLines is a message as the lines of its JSON.
func (w *undoWatch) protoLines(t *testing.T, section string, m proto.Message) []string {
	t.Helper()
	raw, err := protojson.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal(%s) error = %v", section, err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", section, err)
	}
	var out undotest.Lines
	out.Flatten(w.names.Mask, section, v)
	return out.State
}

// logLines is a combat log as one line for each entry: what it is, who did it to
// whom, and whether the master can undo it. The entries are made of events that
// never change, so their detail is not what an undo can get wrong.
func (w *undoWatch) logLines(who string, l *playv1.ListCombatLogResponse) []string {
	out := []string{who + "/log.undoable=" + w.names.Mask(l.GetUndoableEventId())}
	for _, r := range l.GetRounds() {
		for _, e := range r.GetEntries() {
			kind := strings.TrimPrefix(e.GetKind().String(), "COMBAT_LOG_KIND_")
			text := fmt.Sprintf("%s/log R%d %s id=%s", who, r.GetRound(), kind, w.names.Name(e.GetId()))
			if e.GetActorLabel() != "" || e.GetTargetLabel() != "" {
				text += fmt.Sprintf(" %s>%s", e.GetActorLabel(), e.GetTargetLabel())
			}
			if e.GetKey() != "" {
				text += " key=" + e.GetKey()
			}
			if e.GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_UNSPECIFIED {
				text += " outcome=" + e.GetOutcome().String()
			}
			if e.GetUndoable() {
				text += " undoable"
			}
			if e.GetHidden() {
				text += " hidden"
			}
			if d := e.GetDamage(); d != nil {
				text += fmt.Sprintf(" damage=%d/%v/%v", d.GetAmount(), d.GetStatus(), d.GetTargetDefeated())
			}
			if f := e.GetEffect(); f != nil {
				text += fmt.Sprintf(" effect=%v/%s", f.GetChange(), f.GetReason())
			}
			out = append(out, text)
		}
	}
	return out
}

// picture is everything the master and the three players read, and the rows.
func (w *undoWatch) picture(t *testing.T) []string {
	t.Helper()
	a := w.a
	var out []string
	enc := a.get(t, a.master)
	out = append(out, w.protoLines(t, "master/combat", enc)...)
	out = append(out, w.logLines("master", a.log(t, a.master, enc))...)
	for _, p := range []struct {
		name string
		u    *user
	}{{"caio", a.caio}, {"ana", a.ana}, {"bia", a.bia}} {
		out = append(out, w.protoLines(t, p.name+"/combat", a.get(t, p.u))...)
		out = append(out, w.logLines(p.name, a.log(t, p.u, enc))...)
	}
	for _, c := range []*charactersv1.Character{a.toren, a.pens, a.bri} {
		if c != nil {
			out = append(out, w.protoLines(t, "vitals/"+c.GetName(), a.vitals(t, c))...)
		}
	}
	var rows undotest.Lines
	for _, table := range undotest.Read {
		if err := undotest.RowLines(t.Context(), a.h.pool, w.names, table, &rows); err != nil {
			t.Fatal(err)
		}
	}
	return append(out, rows.State...)
}

// difference is undotest.Difference without the times of a row that only one of the pictures has:
// the row's other lines already say it came or went.
func difference(before, after []string) []string {
	first, second := pictureRows(before), pictureRows(after)
	return slices.DeleteFunc(undotest.Difference(before, after), func(l string) bool {
		if !strings.HasSuffix(l, "=set") && !strings.HasSuffix(l, "=null") {
			return false
		}
		row := pictureRow(undotest.PathOf(l))
		return row != "" && first[row] != second[row]
	})
}

// pictureRow is the table and key of a path of a row ("db/table[key]"), or "".
func pictureRow(path string) string {
	if !strings.HasPrefix(path, "db/") {
		return ""
	}
	end := strings.LastIndex(path, "].")
	if end < 0 {
		return ""
	}
	return path[:end+1]
}

func pictureRows(picture []string) map[string]bool {
	out := map[string]bool{}
	for _, l := range picture {
		if row := pictureRow(undotest.PathOf(l)); row != "" {
			out[row] = true
		}
	}
	return out
}

var unnumbered = undotest.Unnumbered

// undoDelta is what an undo leaves different from before the action, in
// difference's form; nil is an exact put-back.
type undoDelta []string

// deltaOf is the delta of the lines (a "path=value" or a line of the log), parted by " | " or a new
// line, under one path, for each of the readers (ana, bia, caio, master, vitals) or for the database
// (db). A reader named twice has the lines twice: "db db" is two rows alike.
func deltaOf(sign, readers, path, lines string) undoDelta {
	var out undoDelta
	for _, reader := range strings.Fields(readers) {
		for _, row := range strings.Split(strings.TrimSpace(lines), "\n") {
			for _, l := range strings.Split(strings.TrimSpace(row), " | ") {
				out = append(out, sign+" "+reader+"/"+path+l)
			}
		}
	}
	return out
}

// run does the action, checks it changed something the master can read, takes it
// back with the master's Desfazer and requires the difference from before to be
// exactly want.
func (w *undoWatch) run(t *testing.T, name string, want undoDelta, do func()) {
	t.Helper()
	a := w.a
	before := w.picture(t)
	do()
	e := a.get(t, a.master)
	id := a.log(t, a.master, e).GetUndoableEventId()
	if id == "" {
		t.Fatalf("%s: nothing to undo after it", name)
	}
	if len(difference(before, w.picture(t))) == 0 {
		t.Fatalf("%s changed nothing", name)
	}
	if err := a.undo(t, a.master, e, id); err != nil {
		t.Fatalf("%s: UndoLastAction() error = %v", name, err)
	}
	got := difference(before, w.picture(t))
	wantSorted := slices.Clone([]string(want))
	sort.Strings(wantSorted)
	if !slices.Equal(unnumbered(got), unnumbered(wantSorted)) {
		t.Errorf("%s: after the undo the combat differs from before the action by\n%s\nwant\n%s", name, strings.Join(got, "\n"), strings.Join(wantSorted, "\n"))
	}
}
