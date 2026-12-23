package play

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/reflect/protoreflect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/undotest"
)

// The random player of the undo plays fights of random characters and creatures, undoes what it
// does and writes what the undo watch saw to a file, one JSON object a line. It is switched on by
// the environment variable MEURPG_UNDO_PLAYER, the path of that file. A difference the watch finds
// fails nothing: it is read from the file.

const (
	undoPlayerEnv  = "MEURPG_UNDO_PLAYER"
	undoSeedsEnv   = "MEURPG_UNDO_PLAYER_SEEDS" // "1-40" or "7"; "1" when unset
	undoStepsEnv   = "MEURPG_UNDO_PLAYER_STEPS" // 60 when unset
	undoFightEnv   = "MEURPG_UNDO_PLAYER_FIGHT" // a fight's name; all of them when unset
	undoMaxPicks   = 2                          // tries of a source
	undoMaxTries   = 40                         // options tried in a step, over all its actions
	undoMaxRevives = 5
)

func TestUndoRandomPlayer(t *testing.T) {
	t.Parallel()
	file := os.Getenv(undoPlayerEnv)
	if file == "" {
		t.Logf("set %s to the file to write (%s, %s and %s narrow the run)", undoPlayerEnv, undoSeedsEnv, undoStepsEnv, undoFightEnv)
		return
	}
	seeds, err := undoSeeds(os.Getenv(undoSeedsEnv))
	if err != nil {
		t.Fatal(err)
	}
	steps := 60
	if v := os.Getenv(undoStepsEnv); v != "" {
		if steps, err = strconv.Atoi(v); err != nil {
			t.Fatalf("%s: %v", undoStepsEnv, err)
		}
	}
	out := &undoOut{file: file}
	only := os.Getenv(undoFightEnv)
	for _, f := range undoFights() {
		if only != "" && only != f.name {
			continue
		}
		for _, seed := range seeds {
			t.Run(fmt.Sprintf("%s/%d", f.name, seed), func(t *testing.T) {
				t.Parallel()
				p := newUndoPlayer(t, f, seed, out)
				p.play(steps)
				p.finish()
			})
		}
	}
}

// undoSeeds reads "7" or "1-40"; an empty text is seed 1.
func undoSeeds(text string) ([]uint64, error) {
	if text == "" {
		return []uint64{1}, nil
	}
	lo, hi, ranged := strings.Cut(text, "-")
	if !ranged {
		hi = lo
	}
	first, err1 := strconv.ParseUint(lo, 10, 32)
	last, err2 := strconv.ParseUint(hi, 10, 32)
	if err1 != nil || err2 != nil || last < first {
		return nil, fmt.Errorf("%s: %q is not a seed nor a range", undoSeedsEnv, text)
	}
	var out []uint64
	for s := first; s <= last; s++ {
		out = append(out, s)
	}
	return out, nil
}

// undoDice is a seeded generator: the same seed gives the same numbers.
type undoDice struct{ src *rand.PCG }

// undoRand is the only source of chance of a fight: the seed and the fight's name choose it.
func undoRand(seed uint64, fight string) undoDice {
	h := fnv.New64a()
	_, _ = h.Write([]byte(fight))
	return undoDice{src: rand.NewPCG(seed, h.Sum64())}
}

// IntN is a number from 0 to n-1, n above 0.
func (d undoDice) IntN(n int) int {
	if n <= 0 {
		return 0
	}
	v := d.src.Uint64() % uint64(n)
	if v > math.MaxInt32 {
		return 0
	}
	return int(v)
}

// toInt32 is n as an int32, held within its range.
func toInt32(n int) int32 {
	if n < math.MinInt32 {
		return math.MinInt32
	}
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(n)
}

// Float64 is a number from 0 to 1, without 1.
func (d undoDice) Float64() float64 { return float64(d.src.Uint64()>>11) / (1 << 53) }

// Shuffle puts n items in a random order.
func (d undoDice) Shuffle(n int, swap func(i, j int)) {
	for i := n - 1; i > 0; i-- {
		swap(i, d.IntN(i+1))
	}
}

// split is another generator, seeded by this one.
func (d undoDice) split() undoDice { return undoDice{src: rand.NewPCG(d.src.Uint64(), d.src.Uint64())} }

var digitsText = regexp.MustCompile(`[0-9]+`)

// undoMask writes a refusal's message without the things that differ from case to case: IDs,
// the labels of the combatants and numbers.
func undoMask(msg string, labels []string) string {
	msg = undotest.UUIDText.ReplaceAllString(msg, "<id>")
	sorted := slices.Clone(labels)
	slices.SortFunc(sorted, func(a, b string) int { return len(b) - len(a) })
	for _, l := range sorted {
		if l != "" {
			msg = strings.ReplaceAll(msg, l, "<label>")
		}
	}
	return digitsText.ReplaceAllString(msg, "N")
}

// undoRefusal names a refused pick by its source, the connect code and the reason the server
// gives, else its masked message.
func undoRefusal(source string, err error, labels []string) string {
	reason := ""
	var ce *connect.Error
	if errors.As(err, &ce) {
		reason = detailsReason(ce)
		if reason == "" {
			reason = undoMask(ce.Message(), labels)
		}
	} else {
		reason = undoMask(err.Error(), labels)
	}
	return fmt.Sprintf("%s | %s | %s", source, connect.CodeOf(err), reason)
}

// detailsReason is the enum in the "reason" or "code" field of the first detail that has one.
func detailsReason(ce *connect.Error) string {
	for _, d := range ce.Details() {
		msg, err := d.Value()
		if err != nil {
			continue
		}
		m := msg.ProtoReflect()
		for _, name := range []protoreflect.Name{"reason", "code"} {
			fd := m.Descriptor().Fields().ByName(name)
			if fd == nil || fd.Kind() != protoreflect.EnumKind {
				continue
			}
			if v := fd.Enum().Values().ByNumber(m.Get(fd).Enum()); v != nil {
				return string(v.Name())
			}
		}
	}
	return ""
}

// undoOut is the file the fights of a run write to.
type undoOut struct {
	mu   sync.Mutex
	file string
}

func (o *undoOut) write(t *testing.T, v any) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Errorf("write a line: %v", err)
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	f, err := os.OpenFile(o.file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Errorf("open the lines: %v", err)
		return
	}
	_, err = f.Write(append(raw, '\n'))
	if err := errors.Join(err, f.Close()); err != nil {
		t.Errorf("write a line: %v", err)
	}
}

// undoStats is what the footer of a fight counts.
type undoStats struct {
	steps, actions, forGood, gaveUp, revives, redraws int
	made, compared, refused                           int
	notJudged                                         map[string]int // by the result of the record
	byKind                                            map[string]int
	refusals                                          map[string]int
	ended                                             string // why the fight ended before its last step
}

func newUndoStats() undoStats {
	s := undoStats{notJudged: map[string]int{}, byKind: map[string]int{}, refusals: map[string]int{}}
	for _, k := range undoableKinds {
		s.byKind[k] = 0
	}
	return s
}

// undoPlayer is one fight of one seed.
type undoPlayer struct {
	t     *testing.T
	a     *armed
	fight string
	seed  uint64
	rng   undoDice
	watch *undotest.Watch
	out   *undoOut

	heroes []*undoHero
	owners map[string]*user // character ID -> its player
	// theatre fights have no map.
	theatre  bool
	prepared map[string]string // a spell each class always takes
	subclass map[string]string // a subclass of the table, by class

	e       *playv1.Encounter // as the master reads it
	opts    map[string]*playv1.GetTurnOptionsResponse
	holders map[string]bool // the characters that hold an Inspiration
	step    int
	tries   int // of the step
	sum     hash.Hash
	st      undoStats
}

// undoStep is the line of a step.
type undoStep struct {
	Type   string `json:"type"`
	Fight  string `json:"fight"`
	Seed   uint64 `json:"seed"`
	N      int    `json:"n"`
	Source string `json:"source"`
	Pick   string `json:"pick"`
	Result string `json:"result"`
	Faces  int    `json:"faces"`
}

// undoLine is the line of an undo: what the watch recorded.
type undoLine struct {
	Type  string `json:"type"`
	Fight string `json:"fight"`
	Seed  uint64 `json:"seed"`
	N     int    `json:"n"`
	Asked string `json:"asked"` // the kind of the event the undo named: a refused undo has no other
	undotest.Record
}

func (p *undoPlayer) writeStep(source, pick, result string, faces int) {
	line := undoStep{Type: "step", Fight: p.fight, Seed: p.seed, N: p.step, Source: source, Pick: pick, Result: result, Faces: faces}
	_, _ = fmt.Fprintf(p.sum, "%d|%s|%s|%s|%d\n", line.N, line.Source, line.Pick, line.Result, line.Faces)
	p.out.write(p.t, line)
}

func (p *undoPlayer) finish() {
	for _, k := range undoSortedKeys(p.st.refusals) {
		p.out.write(p.t, map[string]any{"type": "refused_picks", "fight": p.fight, "seed": p.seed, "reason": k, "count": p.st.refusals[k]})
	}
	sum := fmt.Sprintf("%x", p.sum.Sum(nil))
	p.out.write(p.t, map[string]any{
		"type": "footer", "fight": p.fight, "seed": p.seed, "steps": p.st.steps, "actions": p.st.actions, "for_good": p.st.forGood,
		"gave_up": p.st.gaveUp, "revives": p.st.revives, "ended": p.st.ended, "redraws": p.st.redraws,
		"undos_made": p.st.made, "undos_compared": p.st.compared, "undos_refused": p.st.refused, "undos_not_judged": p.st.notJudged,
		"undos_by_kind": p.st.byKind, "refused_picks": p.st.refusals, "sha256": sum,
	})
	p.t.Logf("%s seed %d: %d steps, %d actions, %d undos, sha256 %s", p.fight, p.seed, p.st.steps, p.st.actions, p.st.made, sum)
}

func undoSortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// refresh reads the fight again and forgets the options read before.
func (p *undoPlayer) refresh() bool {
	p.e = p.a.get(p.t, p.a.master)
	p.opts = map[string]*playv1.GetTurnOptionsResponse{}
	p.holders = map[string]bool{}
	res, err := p.a.master.favor.GetFavor(p.t.Context(), connect.NewRequest(&playv1.GetFavorRequest{CampaignId: p.a.campaignID}))
	if p.read("GetFavor", err) {
		for _, h := range res.Msg.GetHolders() {
			p.holders[h.GetCharacterId()] = true
		}
	}
	return p.e.GetStatus() == playv1.EncounterStatus_ENCOUNTER_STATUS_ACTIVE
}

func (p *undoPlayer) play(steps int) {
	p.sum = sha256.New()
	for n := 1; n <= steps; n++ {
		p.step, p.tries = n, 0
		if !p.refresh() {
			p.st.ended = "the combat ended"
			return
		}
		if !p.keepBothSidesStanding() {
			p.st.ended = "a side has nobody standing"
			return
		}
		p.st.steps++
		p.readAsPlayers()
		if p.rng.Float64() < 0.2 {
			p.chain()
		} else {
			p.single()
		}
	}
}

// readAsPlayers reads the fight as each player does, as their screens would.
func (p *undoPlayer) readAsPlayers() {
	for _, u := range []*user{p.a.caio, p.a.ana, p.a.bia} {
		_, err := u.combat.GetEncounter(p.t.Context(), connect.NewRequest(&playv1.GetEncounterRequest{CampaignId: p.a.campaignID}))
		p.read("GetEncounter", err)
	}
}

// keepBothSidesStanding heals one fallen creature of a side with nobody standing, at most
// undoMaxRevives times. It says whether the fight can go on.
func (p *undoPlayer) keepBothSidesStanding() bool {
	for _, foes := range []bool{false, true} {
		fallen := p.fallenIfNoneStands(foes)
		if fallen == nil {
			continue
		}
		if p.st.revives >= undoMaxRevives {
			return false
		}
		p.st.revives++
		pk := p.setHitPoints(fallen, "revive", fallen.GetHitPointsMax())
		if err := pk.do(); err != nil {
			p.refusedPick(pk, err)
			return false
		}
		p.writeStep(pk.source, pk.name, "for good", 0)
		p.refresh()
	}
	return true
}

// fallenIfNoneStands is a fallen combatant of the side when nobody of it stands, else nil.
func (p *undoPlayer) fallenIfNoneStands(foes bool) *playv1.Combatant {
	var fallen *playv1.Combatant
	for _, c := range p.combatants() {
		switch {
		case isFoe(c) != foes:
		case !c.GetDefeated() && c.GetHitPointsCurrent() > 0:
			return nil
		case fallen == nil:
			fallen = c
		}
	}
	return fallen
}

func (p *undoPlayer) refusedPick(pk undoPick, err error) {
	code := connect.CodeOf(err)
	if code == connect.CodeInternal || code == connect.CodeUnknown {
		p.t.Errorf("%s seed %d step %d: %s: %v", p.fight, p.seed, p.step, pk.name, err)
	}
	reason := undoRefusal(pk.source, err, p.labels())
	p.st.refusals[reason]++
	p.out.write(p.t, map[string]any{"type": "refused_pick", "fight": p.fight, "seed": p.seed, "n": p.step, "pick": pk.name, "reason": reason})
}

func (p *undoPlayer) try(pk undoPick) bool {
	p.tries++
	if err := pk.do(); err != nil {
		p.refusedPick(pk, err)
		return false
	}
	p.st.actions++
	return true
}

// tryOf draws from the sources, by weight, until the app accepts a pick: two tries a source and, when none is accepted,
// the next source.
func (p *undoPlayer) tryOf(from []undoSource) (undoPick, bool) {
	for len(from) > 0 && p.tries < undoMaxTries {
		var src undoSource
		src, from = p.drawSource(from)
		for _, pk := range sample(p, src.picks(p), undoMaxPicks) {
			if p.tries >= undoMaxTries {
				return undoPick{}, false
			}
			if p.try(pk) {
				return pk, true
			}
		}
	}
	return undoPick{}, false
}

// act does one pick the app accepts, or ends the turn for good.
func (p *undoPlayer) act() (undoPick, bool) {
	p.refresh()
	if p.rng.Float64() < 0.75 {
		if pk, ok := p.tryOf(undoWaiting()); ok {
			return pk, true
		}
	}
	if pk, ok := p.tryOf(undoSources()); ok {
		return pk, true
	}
	p.st.gaveUp++
	if force := p.endTurnPick(true); !p.try(force) {
		return force, false
	}
	return undoPick{source: "gave up", name: "EndTurn for good"}, false
}

func (p *undoPlayer) eventIDs() map[string]bool {
	rows, err := p.a.h.pool.Query(p.t.Context(), "SELECT id::text FROM session_events")
	if err != nil {
		p.t.Fatalf("read the events: %v", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			p.t.Fatalf("read the events: %v", err)
		}
		out[id] = true
	}
	if err := rows.Err(); err != nil {
		p.t.Fatalf("read the events: %v", err)
	}
	return out
}

func (p *undoPlayer) eventKind(id string) string {
	var kind string
	if err := p.a.h.pool.QueryRow(p.t.Context(), "SELECT kind FROM session_events WHERE id = $1", id).Scan(&kind); err != nil {
		p.t.Fatalf("read the event %s: %v", id, err)
	}
	return kind
}

func (p *undoPlayer) newEvents(before map[string]bool) map[string]bool {
	out := map[string]bool{}
	for id := range p.eventIDs() {
		if !before[id] {
			out[id] = true
		}
	}
	return out
}

// undoMine undoes, as the master, while the log offers one of the events of mine. It returns how
// many undos the app accepted, and whether one was refused.
func (p *undoPlayer) undoMine(mine map[string]bool) (done int, refused bool) {
	for range 20 {
		log := p.a.log(p.t, p.a.master, p.e)
		id := log.GetUndoableEventId()
		if id == "" || !mine[id] {
			break
		}
		err := p.a.undo(p.t, p.a.master, p.e, id)
		p.noteUndo(id, err)
		if err != nil {
			return done, true
		}
		done++
	}
	return done, false
}

// noteUndo counts an undo by its result and writes it. A kind counts only the undos that were compared.
func (p *undoPlayer) noteUndo(id string, err error) {
	p.st.made++
	if code := connect.CodeOf(err); err != nil && (code == connect.CodeInternal || code == connect.CodeUnknown) {
		p.t.Errorf("%s seed %d step %d: UndoLastAction: %v", p.fight, p.seed, p.step, err)
	}
	kind := p.eventKind(id)
	rec, ok := p.watch.Last()
	if !ok {
		p.st.notJudged["no record"]++
		return
	}
	switch rec.Result {
	case undotest.ResultCompared:
		p.st.compared++
		p.st.byKind[kind]++
	case undotest.ResultRefused:
		p.st.refused++
	default:
		p.st.notJudged[rec.Result+": "+kind]++
	}
	p.out.write(p.t, undoLine{Type: "undo", Fight: p.fight, Seed: p.seed, N: p.step, Asked: kind, Record: rec})
}

// single is a step of one action: it is undone, and half of the times a pick is then done for
// good.
func (p *undoPlayer) single() {
	faces := p.a.h.roller.taken()
	mark := p.eventIDs()
	pk, ok := p.act()
	if !ok {
		p.writeStep(pk.source, pk.name, "gave up", p.a.h.roller.taken()-faces)
		return
	}
	mine := p.newEvents(mark)
	p.refresh()
	n, refused := p.undoMine(mine)
	if n == 0 && !refused {
		p.st.forGood++
		p.writeStep(pk.source, pk.name, "for good, not undoable", p.a.h.roller.taken()-faces)
		return
	}
	result := undoneText(n, refused)
	if p.rng.IntN(2) == 0 {
		result += ", " + p.redo(pk)
	}
	p.writeStep(pk.source, pk.name, result, p.a.h.roller.taken()-faces)
}

func undoneText(n int, refused bool) string {
	if refused {
		return fmt.Sprintf("undone %d, then refused", n)
	}
	return fmt.Sprintf("undone %d", n)
}

// redo does the same pick for good, else another.
func (p *undoPlayer) redo(pk undoPick) string {
	p.refresh()
	if p.try(pk) {
		return "redone"
	}
	other, ok := p.act()
	if !ok {
		return "redo gave up"
	}
	return "redone as " + other.name
}

// chain does two or three actions in a row and undoes them all, last first.
func (p *undoPlayer) chain() {
	faces := p.a.h.roller.taken()
	mark := p.eventIDs()
	var names []string
	for range 2 + p.rng.IntN(2) {
		pk, ok := p.act()
		if !ok {
			break
		}
		names = append(names, pk.name)
	}
	mine := p.newEvents(mark)
	p.refresh()
	n, refused := p.undoMine(mine)
	p.writeStep("chain", strings.Join(names, "; "), undoneText(n, refused), p.a.h.roller.taken()-faces)
}

func TestUndoPlayerReadsSeedsAndRanges(t *testing.T) {
	t.Parallel()
	for text, want := range map[string][]uint64{"": {1}, "7": {7}, "3-5": {3, 4, 5}} {
		if got, err := undoSeeds(text); err != nil || !slices.Equal(got, want) {
			t.Errorf("undoSeeds(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
	for _, bad := range []string{"x", "5-3", "1-", "-2"} {
		if _, err := undoSeeds(bad); err == nil {
			t.Errorf("undoSeeds(%q) took it", bad)
		}
	}
}

func TestUndoPlayerDrawsTheSameSheetsForTheSameSeed(t *testing.T) {
	t.Parallel()
	content, err := testRules()
	if err != nil {
		t.Fatalf("rules.LoadSRD() error = %v", err)
	}
	draw := func(seed uint64) string {
		p := &undoPlayer{t: t, rng: undoRand(seed, "magia"), a: &armed{h: &harness{content: content}}}
		var out []string
		for class := range undoClasses() {
			out = append(out, class)
		}
		slices.Sort(out)
		for i, class := range out {
			out[i] = prototext.Format(p.drawSheet(class, 5))
		}
		return strings.Join(out, "\n")
	}
	first, again := draw(1), draw(1)
	if first != again {
		t.Error("the same seed drew other sheets")
	}
	if first == draw(2) {
		t.Error("another seed drew the same sheets")
	}
}

func TestUndoPlayerMasksARefusal(t *testing.T) {
	t.Parallel()
	got := undoMask("Goblin 2 is 35 ft from Goblin, id 6f9619ff-8b86-d011-b42d-00c04fc964ff", []string{"Goblin", "Goblin 2"})
	if want := "<label> is N ft from <label>, id <id>"; got != want {
		t.Errorf("undoMask() = %q, want %q", got, want)
	}
	err := connect.NewError(connect.CodeFailedPrecondition, errors.New("blocked"))
	detail, derr := connect.NewErrorDetail(&playv1.EncounterBlocked{Reason: playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_AWAITING_REACTION})
	if derr != nil {
		t.Fatalf("NewErrorDetail() error = %v", derr)
	}
	err.AddDetail(detail)
	if got, want := undoRefusal("window", err, nil), "window | failed_precondition | ENCOUNTER_BLOCKED_REASON_NOT_AWAITING_REACTION"; got != want {
		t.Errorf("undoRefusal() = %q, want %q", got, want)
	}
}
