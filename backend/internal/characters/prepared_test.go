package characters

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// SetPreparedSpells (SRD 5.1: after a long rest a class that prepares changes its list, once).

const (
	spBless     = "spell:bless"
	spCure      = "spell:cure-wounds"
	spWord      = "spell:healing-word"
	spDetect    = "spell:detect-magic"
	spAid       = "spell:aid"
	spPrayer    = "spell:prayer-of-healing"
	spBolt      = "spell:guiding-bolt"
	spShieldF   = "spell:shield-of-faith"
	spSanctuary = "spell:sanctuary"
	spMissile   = "spell:magic-missile"
)

// prepareHost is the play module's side of the call: whether the character is in a combat, and the history lines.
type prepareHost struct {
	CreatureHost
	mu       sync.Mutex
	inCombat bool
	events   []string
}

func (p *prepareHost) CharacterInCombat(context.Context, pgx.Tx, string, string) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.inCombat, nil
}

func (p *prepareHost) AppendEvent(_ context.Context, _ pgx.Tx, _, kind, _ string, payload []byte, _ time.Time) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, kind+" "+string(payload))
	return true, nil
}

type prepareTable struct {
	h                  *harness
	host               *prepareHost
	master, dona, caio *user
	campaign           string
	pc                 *charactersv1.Character
}

// newPrepareTable is a locked level 3 cleric with no domain (so Bless is not always prepared) and six spells prepared,
// which is all it may (level 3 + Wisdom 3).
func newPrepareTable(t *testing.T) *prepareTable {
	t.Helper()
	tb := &prepareTable{h: newHarness(t), host: &prepareHost{}}
	tb.master, tb.dona, tb.caio = tb.h.newUser("Mestre"), tb.h.newUser("Dona"), tb.h.newUser("Outra")
	tb.campaign = tb.h.newCampaign(tb.master, "Mirathel", tb.dona, tb.caio)
	sheet := prepareSheet("class:cleric", "subclass:life", 3, []string{spCure, spBless, spWord, spDetect, spAid, spPrayer}, nil)
	pc := tb.dona.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Brisa", sheet)
	pc, err := tb.master.update(t, pc, "Brisa", prepareSheet("class:cleric", "", 3, []string{spCure, spBless, spWord, spDetect, spAid, spPrayer}, nil))
	if err != nil {
		t.Fatalf("the master takes the domain out: %v", err)
	}
	tb.h.lockSheets(tb.campaign)
	tb.pc = tb.dona.get(t, tb.campaign, pc.GetId())
	tb.h.svc.SetCreatureHost(tb.host)
	return tb
}

func prepareSheet(class, subclass string, level int32, prepared, known []string) *charactersv1.CharacterSheet {
	cl := &charactersv1.ClassLevel{ClassKey: class, Level: level}
	if subclass != "" {
		cl.Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: subclass}
	}
	return &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 13, Intelligence: 16, Wisdom: 16, Charisma: 8},
		RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{cl},
		Background: &charactersv1.FullSheet_BackgroundKey{BackgroundKey: "background:acolyte"}, Languages: testLanguages,
		PreparedSpellKeys: prepared, KnownSpellKeys: known,
	}}}
}

// with is the list with the entry out replaced by in.
func with(list []string, out, in string) []string {
	got := slices.Clone(list)
	got[slices.Index(got, out)] = in
	return got
}

func (tb *prepareTable) set(u *user, c *charactersv1.Character, keys []string) (*charactersv1.Character, error) {
	res, err := u.api.SetPreparedSpells(context.Background(), connect.NewRequest(&charactersv1.SetPreparedSpellsRequest{
		CampaignId: tb.campaign, CharacterId: c.GetId(), PreparedSpellKeys: keys, Revision: c.GetRevision(),
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetCharacter(), nil
}

func (tb *prepareTable) rest(t *testing.T, kind playv1.RestKind) {
	t.Helper()
	takeRest(t, tb.h, tb.campaign, kind)
}

func (tb *prepareTable) open(t *testing.T, id string) bool {
	t.Helper()
	var open bool
	if err := tb.h.pool.QueryRow(t.Context(), `SELECT COALESCE((SELECT prepare_open FROM character_vitals WHERE character_id = $1), false)`, id).Scan(&open); err != nil {
		t.Fatalf("read the window: %v", err)
	}
	return open
}

func (tb *prepareTable) prepared(t *testing.T) []string {
	t.Helper()
	return tb.dona.get(t, tb.campaign, tb.pc.GetId()).GetSheet().GetFull().GetPreparedSpellKeys()
}

func (tb *prepareTable) list() []string { return tb.pc.GetSheet().GetFull().GetPreparedSpellKeys() }

func wantBlocked(t *testing.T, call string, err error, reason charactersv1.CharacterBlockedReason) {
	t.Helper()
	if got := blocked(t, call, err).GetReason(); got != reason {
		t.Errorf("%s reason = %v, want %v", call, got, reason)
	}
}

const (
	needsLongRest = charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_PREPARE_NEEDS_LONG_REST
	inCombatNow   = charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_PREPARE_IN_COMBAT
)

func TestPreparedSpellsNeedALongRestAndOneSaveSpendsIt(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	next := with(tb.list(), spBless, spShieldF)

	_, err := tb.set(tb.dona, tb.pc, next)
	wantBlocked(t, "with no rest", err, needsLongRest)
	tb.rest(t, playv1.RestKind_REST_KIND_SHORT)
	_, err = tb.set(tb.dona, tb.pc, next)
	wantBlocked(t, "after a short rest", err, needsLongRest)
	if tb.open(t, tb.pc.GetId()) || tb.dona.get(t, tb.campaign, tb.pc.GetId()).GetCanPrepareSpells() {
		t.Error("a short rest opened the window")
	}

	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	tb.rest(t, playv1.RestKind_REST_KIND_SHORT)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	cur := tb.dona.get(t, tb.campaign, tb.pc.GetId())
	if !tb.open(t, tb.pc.GetId()) || !cur.GetCanPrepareSpells() {
		t.Fatal("the long rests left the window closed")
	}
	got, err := tb.set(tb.dona, cur, next)
	if err != nil {
		t.Fatalf("the owner in the window: %v", err)
	}
	if got.GetRevision() != cur.GetRevision()+1 || !slices.Equal(got.GetSheet().GetFull().GetPreparedSpellKeys(), next) || got.GetCanPrepareSpells() {
		t.Errorf("revision %d, list %v, may prepare %v; want the next revision, %v and false", got.GetRevision(), got.GetSheet().GetFull().GetPreparedSpellKeys(), got.GetCanPrepareSpells(), next)
	}
	_, err = tb.set(tb.dona, got, tb.list())
	wantBlocked(t, "a second change", err, needsLongRest)
	if !slices.Equal(tb.prepared(t), next) {
		t.Errorf("the refused change was kept: %v", tb.prepared(t))
	}
}

func TestTheSameListClosesTheWindowWithNoRevisionAndNoEvent(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	same := slices.Clone(tb.list())
	slices.Reverse(same)
	got, err := tb.set(tb.dona, tb.pc, same)
	if err != nil {
		t.Fatalf("the same list: %v", err)
	}
	if got.GetRevision() != tb.pc.GetRevision() || tb.open(t, tb.pc.GetId()) || len(tb.host.events) != 0 {
		t.Errorf("revision %d, open %v, events %v; want the revision kept, closed and no event", got.GetRevision(), tb.open(t, tb.pc.GetId()), tb.host.events)
	}
}

func TestPreparingIsCheckedAsTheSheetChecksIt(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	for name, keys := range map[string][]string{
		"over the count":  append(slices.Clone(tb.list()), spBolt),
		"an unknown key":  with(tb.list(), spBless, "spell:nada"),
		"a cantrip":       with(tb.list(), spBless, "spell:sacred-flame"),
		"too high a slot": with(tb.list(), spBless, "spell:revivify"),
		"off the list":    with(tb.list(), spBless, spMissile),
		"repeated":        with(tb.list(), spBless, spCure),
		"not a spell key": with(tb.list(), spBless, "item:rope"),
	} {
		_, err := tb.set(tb.dona, tb.pc, keys)
		wantCode(t, name, err, connect.CodeInvalidArgument)
		if field := invalidField(t, name, err); !strings.HasPrefix(field, "prepared_spell_keys") {
			t.Errorf("%s field = %q, want prepared_spell_keys", name, field)
		}
	}
	if !slices.Equal(tb.prepared(t), tb.list()) || !tb.open(t, tb.pc.GetId()) {
		t.Fatal("a refused change was kept or spent the window")
	}
	if _, err := tb.set(tb.dona, tb.pc, tb.list()[:2]); err != nil {
		t.Errorf("fewer than the count: %v", err)
	}
}

func TestPreparingRefusesAStaleRevision(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	old := &charactersv1.Character{Id: tb.pc.GetId(), Revision: tb.pc.GetRevision() - 1}
	_, err := tb.set(tb.dona, old, with(tb.list(), spBless, spShieldF))
	wantCode(t, "a stale revision", err, connect.CodeAborted)
	_, err = tb.set(tb.dona, &charactersv1.Character{Id: tb.pc.GetId()}, tb.list())
	wantCode(t, "no revision", err, connect.CodeInvalidArgument)
	if !slices.Equal(tb.prepared(t), tb.list()) || !tb.open(t, tb.pc.GetId()) {
		t.Error("a stale call was kept or spent the window")
	}
}

func TestPreparingWhoMayAskAndWhen(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	_, err := tb.set(tb.caio, tb.pc, tb.list())
	wantCode(t, "another player", err, connect.CodeNotFound)

	cur := tb.master.get(t, tb.campaign, tb.pc.GetId())
	if !cur.GetCanPrepareSpells() {
		t.Error("the master may prepare with no rest")
	}
	tb.host.inCombat = true
	_, err = tb.set(tb.master, cur, with(tb.list(), spBless, spShieldF))
	if err != nil {
		t.Fatalf("the master in a combat with no rest: %v", err)
	}
	tb.host.inCombat = false
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	tb.host.inCombat = true
	cur = tb.dona.get(t, tb.campaign, tb.pc.GetId())
	if cur.GetCanPrepareSpells() {
		t.Error("the owner in a combat may not prepare")
	}
	_, err = tb.set(tb.dona, cur, tb.list())
	wantBlocked(t, "the owner in a combat", err, inCombatNow)
	got, err := tb.set(tb.master, cur, tb.list())
	if err != nil || !tb.open(t, tb.pc.GetId()) {
		t.Fatalf("the master spends no window of the owner: err %v, open %v", err, tb.open(t, tb.pc.GetId()))
	}
	tb.host.inCombat = false
	if _, err = tb.set(tb.dona, got, with(tb.list(), spBless, spShieldF)); err != nil {
		t.Errorf("the owner after the combat: %v", err)
	}
}

func TestADeadCharacterPreparesNothing(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	tb.h.svc.SetCreatureHost(nil)
	dead := tb.master.markDead(t, tb.pc)
	for name, u := range map[string]*user{"the owner": tb.dona, "the master": tb.master} {
		c := u.get(t, tb.campaign, dead.GetId())
		if c.GetCanPrepareSpells() {
			t.Errorf("%s may prepare for a dead character", name)
		}
		_, err := tb.set(u, c, tb.list())
		wantBlocked(t, name, err, charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_CHARACTER_DEAD)
	}
}

func TestASheetWithNothingToPrepare(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	tb.h.svc.SetCreatureHost(nil)
	npc := tb.master.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_STORY, "Bandido", basicSheet())
	fighter := tb.caio.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Toren",
		choiceSheet("race:human", "", "class:fighter", "", 1, "feature:fighter-fighting-style-defense"))
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	for name, c := range map[string]*charactersv1.Character{"a basic sheet": npc, "a class that does not prepare": fighter} {
		cur := tb.master.get(t, tb.campaign, c.GetId())
		_, err := tb.set(tb.master, cur, nil)
		wantCode(t, name, err, connect.CodeInvalidArgument)
		if cur.GetCanPrepareSpells() {
			t.Errorf("%s: can_prepare_spells = true", name)
		}
	}
	if tb.open(t, fighter.GetId()) {
		t.Error("the long rest opened a window for a class that does not prepare")
	}
}

func TestAWizardPreparesFromTheGrimoire(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.h.svc.SetCreatureHost(nil)
	wizard := tb.caio.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus",
		prepareSheet("class:wizard", "subclass:evocation", 3, []string{spMissile}, []string{spMissile, "spell:shield"}))
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	cur := tb.caio.get(t, tb.campaign, wizard.GetId())
	_, err := tb.set(tb.caio, cur, []string{spMissile, "spell:sleep"})
	wantCode(t, "a spell outside the grimoire", err, connect.CodeInvalidArgument)
	if _, err := tb.set(tb.caio, cur, []string{"spell:shield"}); err != nil {
		t.Errorf("a spell of the grimoire: %v", err)
	}
}

func TestAlwaysPreparedSpellsNeverCount(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.h.svc.SetCreatureHost(nil)
	six := []string{spWord, spDetect, spAid, spPrayer, spBolt, spShieldF}
	life := tb.caio.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Vida",
		prepareSheet("class:cleric", "subclass:life", 3, six, nil))
	cur := tb.master.get(t, tb.campaign, life.GetId())
	keys := append(slices.Clone(six), spBless, spCure)
	got, err := tb.set(tb.master, cur, keys)
	if err != nil {
		t.Fatalf("six picked and two of the domain: %v", err)
	}
	if !slices.Equal(got.GetSheet().GetFull().GetPreparedSpellKeys(), keys) {
		t.Errorf("stored %v, want as sent %v", got.GetSheet().GetFull().GetPreparedSpellKeys(), keys)
	}
}

func TestPreparingTwoRacingOnOneWindow(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	// Both send the stored list, which moves no revision: each call's revision is right when it runs, so only the
	// window decides between them.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = tb.set(tb.dona, tb.pc, tb.list())
		}()
	}
	wg.Wait()
	if errs[0] != nil {
		errs[0], errs[1] = errs[1], errs[0]
	}
	if errs[0] != nil {
		t.Fatalf("neither call went through: %v", errs)
	}
	wantBlocked(t, "the second call on one window", errs[1], needsLongRest)
}

func TestPreparingWritesAHistoryLineWithNoSpellNames(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	if _, err := tb.set(tb.dona, tb.pc, []string{spShieldF, spSanctuary, spCure}); err != nil {
		t.Fatalf("SetPreparedSpells: %v", err)
	}
	if len(tb.host.events) != 1 {
		t.Fatalf("history = %v, want one line", tb.host.events)
	}
	kind, body, _ := strings.Cut(tb.host.events[0], " ")
	var got map[string]any
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("payload %q: %v", body, err)
	}
	if kind != "character_spells_prepared" || got["character_id"] != tb.pc.GetId() || got["in"] != 2.0 || got["out"] != 5.0 || len(got) != 3 {
		t.Errorf("event %s %v, want the character, 2 in and 5 out, and nothing else", kind, got)
	}
}

func TestReturningToTheReserveClosesTheWindowToPrepare(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	c := tb.master.reservedByMaster(t, tb.campaign, "Reserva")
	if _, err := tb.caio.claim(t, tb.master.link(t, c, 7)); err != nil {
		t.Fatalf("ClaimCharacter() error = %v", err)
	}
	if _, err := tb.h.pool.Exec(t.Context(), `INSERT INTO character_vitals (character_id, prepare_open, revision, updated_at)
		VALUES ($1, true, 1, now()) ON CONFLICT (character_id) DO UPDATE SET prepare_open = true`, c.GetId()); err != nil {
		t.Fatalf("open the window: %v", err)
	}
	if _, err := tb.master.returnToReserve(tb.campaign, c.GetId()); err != nil {
		t.Fatalf("ReturnCharacterToReserve() error = %v", err)
	}
	if tb.open(t, c.GetId()) {
		t.Error("the window stayed open for whoever claims the character next")
	}
}

func TestASheetThatNoLongerPreparesShowsNoWindow(t *testing.T) {
	t.Parallel()
	tb := newPrepareTable(t)
	tb.rest(t, playv1.RestKind_REST_KIND_LONG)
	cur := tb.master.get(t, tb.campaign, tb.pc.GetId())
	if _, err := tb.master.update(t, cur, "Brisa", choiceSheet("race:human", "", "class:fighter", "", 3, "feature:fighter-fighting-style-defense")); err != nil {
		t.Fatalf("the master makes a fighter: %v", err)
	}
	v, err := tb.h.svc.GetVitals(t.Context(), tb.campaign, tb.pc.GetId())
	if err != nil {
		t.Fatalf("GetVitals() error = %v", err)
	}
	if v.GetPrepareOpen() {
		t.Error("prepare_open = true for a sheet with no class that prepares")
	}
}
