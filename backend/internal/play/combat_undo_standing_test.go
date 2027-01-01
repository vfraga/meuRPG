package play

import (
	"encoding/json"
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// A character named only by an event that went back with the action refuses the undo after the master adjusted it.
func TestRefuseCorrectedReadsEveryEventThatGoesBack(t *testing.T) {
	t.Parallel()
	body := func(ev actionEvent) []byte {
		p, err := json.Marshal(ev)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	character, who := "character", "combatant"
	last := playdb.ListRecentSessionEventsRow{ID: "last", Kind: eventDamageRolled, Payload: body(actionEvent{})}
	recent := []playdb.ListRecentSessionEventsRow{
		{ID: "fix", Kind: eventCharacterVitalsAdjusted, CharacterID: &character},
		last,
		{ID: "part", Kind: eventTrapTriggered, Payload: body(actionEvent{Target: who})},
	}
	cs := []playdb.Combatant{{ID: who, CharacterID: character, Kind: kindPlayer}}
	for name, went := range map[string][]string{"it went back": {"part"}, "it stays": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run := &undoRun{alsoUndone: went}
			if err := run.refuseCorrected(t.Context(), nil, cs, recent, last); (err != nil) != (went != nil) {
				t.Errorf("refuseCorrected() = %v with %v gone back", err, went)
			}
		})
	}
}

// The lines of a walk that an undo took back say nothing of an older walk: a correction of a character that only they name does
// not refuse its undo. The Goblin walks into Pensantus's web, the ogre into Toren's Moonbeam, and the ogre's walk is undone.
func TestUndoReadsNoLineOfAWalkUndoneAlready(t *testing.T) {
	t.Parallel()
	c := newCaveOf(t, 9, []string{webKey}, func(a *armed) *charactersv1.Character {
		return a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 3, abilities(12, 12, 14, 16, 10), nil, nil, nil, []string{moonbeamKey})
	})
	e := c.zoneFight(t)
	c.mustCastArea(t, c.caio, "Toren", moonbeamKey, slotOfLevel(2), at(10, 7), nil)
	c.passTo(t, e, "Pensantus")
	c.mustCastArea(t, c.ana, "Pensantus", webKey, slotOfLevel(2), at(16, 7), nil)
	c.h.roller.queue(1)
	c.mustMove(t, c.master, "Goblin", 16, 7)
	c.h.roller.queue(1, 5, 5)
	c.mustMove(t, c.master, "Ogro", 10, 7)
	if len(c.zoneLines(t, c.master, webKey)) == 0 || len(c.zoneLines(t, c.master, moonbeamKey)) == 0 {
		t.Fatal("want a line of the web's catch and one of the Moonbeam's")
	}
	c.undoLast(t)
	c.correct(t, c.toren, hpIs(3))
	c.undoLast(t)
	if got := c.who(t, c.master, "Goblin"); got.GetCol() != 20 || len(c.zoneLines(t, c.master, webKey)) != 0 {
		t.Errorf("after the undo the Goblin stands on column %d, want 20 and no line of the web", got.GetCol())
	}
}

// playersReadNoCheck says, each time it is asked, that no player reads of the master's check: no window, no undo, and the
// kinds of lines it read the first time.
func (a *armed) playersReadNoCheck(t *testing.T, e *playv1.Encounter) func(when string) {
	t.Helper()
	kinds := map[*user][]playv1.CombatLogKind{}
	return func(when string) {
		t.Helper()
		for _, u := range []*user{a.caio, a.ana, a.bia} {
			var got []playv1.CombatLogKind
			for _, en := range a.logEntries(t, u, e) {
				got = append(got, en.GetKind())
			}
			if kinds[u] == nil {
				kinds[u] = got
			}
			if id := a.log(t, u, e).GetUndoableEventId(); id != "" || len(a.windows(t, u)) != 0 || !slices.Equal(got, kinds[u]) {
				t.Errorf("%s: a player reads the lines %v (want %v), the windows %v and the undo of %q", when, got, kinds[u], a.windows(t, u), id)
			}
		}
	}
}

// With "Sempre" the master's "Sem reação" on a hit is a step, as a Shield let pass is: the first undo asks him again, and the
// second takes back the attack. The players read nothing of the check at any point.
func TestThePassOfTheMastersCheckOnAHitIsUndoneBeforeTheAttack(t *testing.T) {
	t.Parallel()
	const check = playv1.ReactionKind_REACTION_KIND_MASTER_CHECK
	fight := func(t *testing.T) (*armed, *playv1.Encounter, *undoWatch, []string) {
		t.Helper()
		a := newCasters(t)
		a.setRules(t, enemyReactionsAlways)
		e := a.threeAndAGoblin(t)
		w := newUndoWatch(t, a)
		before := w.picture(t)
		a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(15))
		a.mustAnswer(t, a.master, e, a.windowOf(t, a.master, check).GetId(), passAnswer) // on the roll: it lets the attack go on
		return a, e, w, before
	}
	a, e, w, before := fight(t)
	window := a.windowOf(t, a.master, check).GetId()
	asked := w.picture(t)
	unread := a.playersReadNoCheck(t, e)
	unread("before the answer")
	key := newKey()
	pass := func(r *playv1.AnswerReactionRequest) {
		passAnswer(r)
		r.IdempotencyKey = key
	}
	page := a.joined(t, a.caio)
	a.mustAnswer(t, a.master, e, window, pass)
	sawChange(t, page)
	events := a.countOf(t, `SELECT count(*) FROM session_events`)
	a.mustAnswer(t, a.master, e, window, pass)
	if got := a.countOf(t, `SELECT count(*) FROM session_events`); got != events {
		t.Errorf("the same key again wrote %d events, want none", got-events)
	}
	unread("after the answer")
	page = a.joined(t, a.caio)
	a.undoLast(t, e)
	sawChange(t, page)
	if d := difference(asked, w.picture(t)); len(d) != 0 {
		t.Errorf("after the undo of the pass, the difference from the open question = %q, want none", d)
	}
	unread("after the undo")
	a.undoLast(t, e)
	twin, te, tw, was := fight(t)
	twin.undoLast(t, te)
	if got, want := difference(before, w.picture(t)), difference(was, tw.picture(t)); !slices.Equal(acrossFights(got), acrossFights(want)) {
		t.Errorf("after the second undo, the difference from before the attack = %q, want %q", got, want)
	}
	if n := a.countOf(t, `SELECT count(*) FROM pending_damages`); n != 0 {
		t.Errorf("pending damages after the second undo = %d, want 0", n)
	}
}

// The master's check on a cast holds the cast: letting it pass leaves nothing to undo.
func TestThePassOfTheMastersCheckOnACastStillClosesTheChain(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	a.setRules(t, enemyReactionsAlways)
	e := a.threeAndAGoblin(t)
	a.pensantusTurn(t, e)
	if _, err := a.cast(t, a.ana, e, "Pensantus", magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Goblin", 3)}, noCastRoll); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	a.mustAnswer(t, a.master, e, a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_MASTER_CHECK).GetId(), passAnswer)
	if id := a.log(t, a.master, e).GetUndoableEventId(); id != "" {
		t.Errorf("the log offers the undo of %s after the check on a cast, want nothing", id)
	}
}
