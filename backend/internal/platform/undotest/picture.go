package undotest

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
)

// UUIDText matches a UUID written in a text.
var UUIDText = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

var (
	// droppedKey is a field no undo can put back and no player reads as state: the time of the last
	// write, the counters of corrections and the counter of a session's hints, which go up on every write.
	droppedKey = regexp.MustCompile(`^(updated_at|updatedAt|(layers_)?revision.*|touched|hint_seq|lastSeq|sessionSeq)$`)
	// timeKey is a field that holds a time: a picture keeps only whether it has one.
	timeKey = regexp.MustCompile(`(_at|[a-z]At|^at)$`)
	idName  = regexp.MustCompile(`#[0-9]+`)
)

// Names gives each UUID a short name, the order it was first seen in. The same Names serves every
// picture of one fight, so that a row put back with another ID shows as a different row.
type Names struct {
	mu  sync.Mutex
	ids map[string]string
}

// NewNames is an empty set of names.
func NewNames() *Names { return &Names{ids: map[string]string{}} }

// Name is the name of a UUID.
func (n *Names) Name(id string) string {
	n.mu.Lock()
	defer n.mu.Unlock()
	if name, ok := n.ids[id]; ok {
		return name
	}
	name := fmt.Sprintf("#%d", len(n.ids)+1)
	n.ids[id] = name
	return name
}

// Mask writes the name of every UUID of s in its place.
func (n *Names) Mask(s string) string { return UUIDText.ReplaceAllStringFunc(s, n.Name) }

// anonymous writes every UUID the same, to put the rows in an order that does not depend on the IDs
// the database drew.
func anonymous(s string) string { return UUIDText.ReplaceAllString(s, "<id>") }

// Lines is a picture as text. State has one "path=value" line for each leaf, a time reading "set"
// or "null". Times has the exact value of each time that has one.
//
// ByID names an item of a list by its ID instead of its place, with one line more for the order, so
// that an item more or less does not move every item after it.
type Lines struct {
	State []string
	Times []string
	ByID  bool
}

// Flatten adds a decoded JSON value under prefix, writing each string with mask.
func (l *Lines) Flatten(mask func(string) string, prefix string, v any) {
	(&flattener{mask: mask, out: l}).value(prefix, v)
}

// flattener is one walk of a decoded JSON value. noTimes leaves the times out altogether.
type flattener struct {
	mask    func(string) string
	out     *Lines
	noTimes bool
}

func (f *flattener) add(line string) { f.out.State = append(f.out.State, line) }

func (f *flattener) value(prefix string, v any) {
	switch x := v.(type) {
	case map[string]any:
		f.object(prefix, x)
	case []any:
		f.list(prefix, x)
	case string:
		f.add(prefix + "=" + f.mask(x))
	default:
		f.add(fmt.Sprintf("%s=%v", prefix, x))
	}
}

func (f *flattener) list(prefix string, x []any) {
	if len(x) == 0 {
		f.add(prefix + "=[]")
		return
	}
	ids := make([]string, 0, len(x))
	for i, e := range x {
		key := fmt.Sprint(i)
		if id := itemID(e); f.out.ByID && id != "" {
			key = f.mask(id)
			ids = append(ids, key)
		}
		f.value(prefix+"["+key+"]", e)
	}
	if len(ids) > 0 {
		f.add(prefix + ".order=" + strings.Join(ids, ","))
	}
}

// itemID is the ID of an item of a list, or "".
func itemID(v any) string {
	item, _ := v.(map[string]any)
	id, _ := item["id"].(string)
	return id
}

func (f *flattener) object(prefix string, x map[string]any) {
	keys := make([]string, 0, len(x))
	for k := range x {
		if !droppedKey.MatchString(k) && (!f.noTimes || !timeKey.MatchString(k)) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		// The database numbers a reaction window, and the numbers differ between two runs of the same
		// actions: the number reads as a time does.
		numbered := k == "seq" && strings.HasPrefix(prefix, "db/reaction_windows[")
		if numbered || timeKey.MatchString(k) {
			f.time(prefix+"."+k, x[k])
			continue
		}
		f.value(prefix+"."+k, x[k])
	}
	if len(keys) == 0 {
		f.add(prefix + "={}")
	}
}

func (f *flattener) time(path string, v any) {
	if v == nil {
		f.add(path + "=null")
		return
	}
	f.add(path + "=set")
	f.out.Times = append(f.out.Times, fmt.Sprintf("%s=%v", path, v))
}

// Queryer is what reads the rows of a table: a pool, a connection or a transaction.
type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// tableRow is a row and the text that orders it among the rows of its table.
type tableRow struct {
	row  map[string]any
	sort string // the content with every ID written the same
	text string // the content of a row whose key it is, or ""
}

// RowLines adds the rows of a table, every column, to out. A row with an id is named by it, one of
// character_vitals by its character, and any other by its content without the times. The rows are
// read in the order of their content, so that the names the IDs get do not depend on the order the
// database answered in.
func RowLines(ctx context.Context, q Queryer, names *Names, table string, out *Lines) error {
	all, err := readRows(ctx, q, table)
	if err != nil {
		return err
	}
	for _, r := range all {
		key, row, ok := rowKey(names, table, r)
		if !ok {
			continue
		}
		if r.noID() {
			out.State = append(out.State, "db/"+key+"={}")
			if len(row) == 0 {
				continue
			}
		}
		out.Flatten(names.Mask, "db/"+key, row)
	}
	return nil
}

// noID says the row's key is its content, so that its presence is a line of its own.
func (r tableRow) noID() bool { return r.text != "" }

func readRows(ctx context.Context, q Queryer, table string) ([]tableRow, error) {
	rows, err := q.Query(ctx, "SELECT row_to_json(t)::text FROM "+pgx.Identifier{table}.Sanitize()+" t")
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", table, err)
	}
	texts, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", table, err)
	}
	all := make([]tableRow, len(texts))
	for i, raw := range texts {
		if err := json.Unmarshal([]byte(raw), &all[i].row); err != nil {
			return nil, fmt.Errorf("decode %s: %w", table, err)
		}
		var key Lines
		(&flattener{mask: anonymous, out: &key, noTimes: true}).value("", all[i].row)
		all[i].sort = strings.Join(key.State, ",")
		if id, _ := all[i].row["id"].(string); id == "" && table != "character_vitals" {
			var text Lines
			(&flattener{mask: func(s string) string { return s }, out: &text, noTimes: true}).value("", all[i].row)
			all[i].text = strings.Join(text.State, ",")
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].sort < all[j].sort })
	return all, nil
}

// rowKey is the name of a row and what is left of it to write under the name. ok is false for a row
// that says nothing.
func rowKey(names *Names, table string, r tableRow) (key string, row map[string]any, ok bool) {
	if id, _ := r.row["id"].(string); id != "" {
		delete(r.row, "id")
		return table + "[" + names.Name(id) + "]", r.row, true
	}
	if table == "character_vitals" {
		// One row for each character, made when a spell or a resource first spends something.
		// A row of zeros with no current hit points, which are full then, says what no row says: it is
		// no state. A current of 0 is one.
		owner, _ := r.row["character_id"].(string)
		delete(r.row, "character_id")
		return table + "[" + names.Name(owner) + "]", r.row, r.row["hit_points_current"] != nil || !emptyRow(r.row)
	}
	// The key says the content already; only the times are not in it.
	times := map[string]any{}
	for k, v := range r.row {
		if timeKey.MatchString(k) && !droppedKey.MatchString(k) {
			times[k] = v
		}
	}
	return table + "[" + names.Mask(r.text) + "]", times, true
}

// emptyRow says a row holds nothing but zeros, empty lists and NULLs, its times apart.
func emptyRow(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case map[string]any:
		for k, e := range x {
			if !droppedKey.MatchString(k) && !timeKey.MatchString(k) && !emptyRow(e) {
				return false
			}
		}
		return true
	case []any:
		return !slices.ContainsFunc(x, func(e any) bool { return !emptyRow(e) })
	case string:
		return x == ""
	case bool:
		return !x
	case float64:
		return x == 0
	}
	return false
}

// Difference lists what is only in one of two pictures: "- line" for the first, "+ line" for the
// second.
func Difference(before, after []string) []string {
	count := map[string]int{}
	for _, l := range before {
		count[l]++
	}
	for _, l := range after {
		count[l]--
	}
	var out []string
	for l, n := range count {
		for ; n > 0; n-- {
			out = append(out, "- "+l)
		}
		for ; n < 0; n++ {
			out = append(out, "+ "+l)
		}
	}
	sort.Strings(out)
	return out
}

// Unnumbered writes the names of the IDs without their numbers, which depend on the order the
// picture met them in: an expected difference says "a row", not which one.
func Unnumbered(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = idName.ReplaceAllString(l, "#")
	}
	sort.Strings(out)
	return out
}

// PathOf is the path of a line or of a difference's line: the text before the first "=" that is
// outside brackets, since the key of a row without an id holds its content.
func PathOf(line string) string {
	line = strings.TrimPrefix(strings.TrimPrefix(line, "- "), "+ ")
	depth := 0
	for i, r := range line {
		switch r {
		case '[':
			depth++
		case ']':
			depth--
		case '=':
			if depth <= 0 {
				return line[:i]
			}
		}
	}
	return line
}
