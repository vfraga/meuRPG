package play

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The undo of the master's answer to a kept save (MEURPG_TEST_DATABASE_URL).

// blueDragon has Legendary Resistance and takes the damage of fire.
const blueDragon = "monster:adult-blue-dragon"

// fireballWithItsRoll casts Fireball on the hidden Draco and on a Goblin, rolls the Goblin's damage, which is the area's
// one roll, and returns the window of Draco's failed save.
func fireballWithItsRoll(t *testing.T, a *armed) *playv1.ReactionWindow {
	t.Helper()
	a.h.roller.queue(1, 1)
	if _, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", fireball, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(10, 5)}
	}); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	pending := a.mustOptions(t, a.master, a.get(t, a.master), "Pensantus").GetPendingDamages()
	if len(pending) != 1 {
		t.Fatalf("pending damages = %v, want the Goblin's", pending)
	}
	a.h.roller.queue(3, 3, 3, 3, 3, 3, 3, 3)
	a.mustDamage(t, a.master, a.get(t, a.master), pending[0].GetId(), inAppDamage)
	return a.windowOf(t, a.master, resistKind)
}

// withoutWindowRows leaves out of a difference the rows of the reaction windows: the undo of a cast closes its window and
// keeps the row.
func withoutWindowRows(diff []string) []string {
	return slices.DeleteFunc(diff, func(l string) bool { return strings.Contains(l, "db/reaction_windows[") })
}

// The undo of the answer puts everything back as before it, and the cast undone after that leaves the combat as before
// the cast.
func TestUndoOfTheAnswerToAKeptSave(t *testing.T) {
	t.Parallel()
	cloud := func(t *testing.T, a *armed) *playv1.ReactionWindow {
		t.Helper()
		return cloudAt(t, a, 10, 5, 1, 1)
	}
	hands := func(t *testing.T, a *armed) *playv1.ReactionWindow {
		t.Helper()
		return quietWindow(t, a, 1)
	}
	for _, tc := range []keptSaveUndo{
		{"let pass with the roll of the area made", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN, fireballWithItsRoll, true, nil},
		{"used with the roll of the area made", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN, fireballWithItsRoll, true, []string{"Draco"}},
		{"used", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN, hands, false, []string{"Draco"}},
		{"an effect held by concentration", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN, cloud, false, nil},
		{"a creature that appears", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_REVEAL, hands, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.run(t)
		})
	}
}

// keptSaveUndo is one answer to a kept save that is undone, and then its cast.
type keptSaveUndo struct {
	name   string
	rule   campaignsv1.HiddenAreaHitRule
	cast   func(*testing.T, *armed) *playv1.ReactionWindow
	rolled bool // the cast left a damage roll of its own, which is undone before it
	resist []string
}

func (tc keptSaveUndo) run(t *testing.T) {
	t.Helper()
	a, _ := quietFightAgainst(t, blueDragon, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	a.setRules(t, func(r *campaignsv1.TableRules) { r.HiddenAreaHits = tc.rule })
	watch := newUndoWatch(t, a)
	beforeCast := watch.picture(t)
	w := tc.cast(t, a)

	watch.run(t, "the answer", nil, func() { a.mustResist(t, w, tc.resist...) })

	if got := a.resistSpentBy(t, "Draco"); got != 0 {
		t.Errorf("uses spent after the undo = %d, want 0", got)
	}
	if a.windowOf(t, a.master, resistKind) == nil {
		t.Fatal("the window did not open again")
	}
	if tc.rolled {
		a.undoLast(t, a.get(t, a.master))
	}
	a.undoLast(t, a.get(t, a.master)) // the cast, with the window open again
	if diff := withoutWindowRows(difference(beforeCast, watch.picture(t))); len(diff) != 0 {
		t.Errorf("after the undo of the cast the combat differs by\n%s", strings.Join(diff, "\n"))
	}
	if n := a.count(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`); n != 0 {
		t.Errorf("open windows = %d, want 0", n)
	}
}

// The cast undone with its window never answered.
func TestUndoOfACastWithAKeptSave(t *testing.T) {
	t.Parallel()
	a, _ := quietFight(t, []string{"Draco"}, "Draco")
	watch := newUndoWatch(t, a)
	before := watch.picture(t)
	quietWindow(t, a, 1)
	a.undoLast(t, a.get(t, a.master))
	if diff := withoutWindowRows(difference(before, watch.picture(t))); len(diff) != 0 {
		t.Errorf("after the undo of the cast the combat differs by\n%s", strings.Join(diff, "\n"))
	}
}

// The window that opens again is answered the other way, and the caster's player reads the same before the answer, after
// it and after its undo. The same undo sent twice is made once.
func TestUndoOfTheAnswerThenTheOtherAnswer(t *testing.T) {
	t.Parallel()
	a, e := quietFight(t, []string{"Draco"}, "Draco")
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	w := quietWindow(t, a, 1)
	read := func() []proto.Message {
		t.Helper()
		combat := a.get(t, a.ana)
		combat.Revision = 0 // every action of the combat moves it on
		return []proto.Message{a.log(t, a.ana, e), combat, a.mustOptions(t, a.ana, a.get(t, a.ana), "Pensantus")}
	}
	same := func(when string, want []proto.Message) {
		t.Helper()
		for i, got := range read() {
			if !proto.Equal(want[i], got) {
				t.Errorf("%s the player's read %d changed:\n%v\n%v", when, i, want[i], got)
			}
		}
	}
	before := read()
	a.mustResist(t, w, "Draco")
	same("after the answer", before)

	req := &playv1.UndoLastActionRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(),
		ExpectedEventId: a.log(t, a.master, e).GetUndoableEventId(),
	}
	for range 2 {
		if _, err := a.master.combat.UndoLastAction(t.Context(), connect.NewRequest(req)); err != nil {
			t.Fatalf("UndoLastAction() error = %v", err)
		}
	}
	same("after the undo", before)
	if _, found := a.damageTo(t, "Draco"); found {
		t.Error("Draco's damage waits after the undo")
	}

	again := a.windowOf(t, a.master, resistKind)
	if offers := again.GetLegendaryResistance().GetOffers(); len(offers) != 1 || offers[0].GetUsesLeft() != 3 {
		t.Fatalf("the offers = %v, want Draco's with 3 uses", offers)
	}
	a.mustResist(t, again)
	if half, found := a.damageTo(t, "Draco"); !found || half {
		t.Errorf("after the pass: damage found %v half %v, want the whole damage", found, half)
	}
}

// The save that the answer's damage asks goes with the answer when it is undone. Once that save is answered, it closes
// the undo, as any saving throw does.
func TestUndoOfTheAnswerWithItsConcentrationSave(t *testing.T) {
	t.Parallel()
	for _, answered := range []bool{false, true} {
		t.Run(fmt.Sprintf("answered=%v", answered), func(t *testing.T) {
			t.Parallel()
			undoWithAConcentrationSave(t, answered)
		})
	}
}

// undoWithAConcentrationSave answers a kept save on a creature that concentrates and undoes the answer, after the save
// the damage asks was answered or not.
func undoWithAConcentrationSave(t *testing.T, answered bool) {
	t.Helper()
	a, e := quietFightAgainst(t, blueDragon, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	a.concentrate(t, "Draco", webSpell)
	a.mustResist(t, fireballWithItsRoll(t, a))
	save := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	if save == nil || !save.GetHoldsNothing() {
		t.Fatalf("window = %v, want a concentration save that holds nothing", save)
	}
	undo := &playv1.UndoLastActionRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey()}
	undo.ExpectedEventId = a.log(t, a.master, e).GetUndoableEventId()
	if answered {
		if _, err := a.resolveConcentration(t, a.master, e, save.GetId(), concentrationFace(20)); err != nil {
			t.Fatalf("ResolveConcentrationSave() error = %v", err)
		}
		if _, err := a.master.combat.UndoLastAction(t.Context(), connect.NewRequest(undo)); err == nil {
			t.Error("UndoLastAction() after the save = nil, want a refusal")
		}
		return
	}
	if _, err := a.master.combat.UndoLastAction(t.Context(), connect.NewRequest(undo)); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	if got := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE); got != nil {
		t.Errorf("the save stays after the undo: %v", got)
	}
	a.mustResist(t, a.windowOf(t, a.master, resistKind))
	if again := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE); again == nil || !again.GetHoldsNothing() {
		t.Errorf("window = %v after answering again, want one that holds nothing", again)
	}
}

// The undo of the answer puts the creature a kept save pushed back on its square.
func TestUndoOfTheAnswerPutsThePushedCreatureBack(t *testing.T) {
	t.Parallel()
	a, _ := quietFightAgainst(t, vampireKey, []string{"Draco"}, "Draco")
	caster := byLabel(t, a.get(t, a.master), "Pensantus")
	a.put(t, "Draco", caster.GetCol()+1, caster.GetRow())
	a.h.roller.queue(1, 1, 1, 1)
	if _, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", thunderwave, slotOfLevel(1), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Direction{Direction: toward(1, 0)}
	}); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	w := a.windowOf(t, a.master, resistKind)
	square := func() [2]int32 {
		t.Helper()
		c := byLabel(t, a.get(t, a.master), "Draco")
		return [2]int32{c.GetCol(), c.GetRow()}
	}
	before := square()
	watch := newUndoWatch(t, a)
	watch.run(t, "the answer that pushes", nil, func() {
		a.mustResist(t, w)
		if square() == before {
			t.Fatal("Draco was not pushed")
		}
	})
	if got := square(); got != before {
		t.Errorf("Draco stands on %v after the undo, want %v", got, before)
	}
}

// A creature that left the combat after the answer: the answer is not undone, and no window is left open.
func TestUndoOfTheAnswerAfterTheCreatureLeft(t *testing.T) {
	t.Parallel()
	a, e := quietFight(t, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	a.mustResist(t, fireballWithItsRoll(t, a)) // a creature leaves with no damage of its own to settle
	undo := &playv1.UndoLastActionRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), ExpectedEventId: a.log(t, a.master, e).GetUndoableEventId(),
	}
	a.removeReactionCombatant(t, e, "Draco")
	if _, err := a.master.combat.UndoLastAction(t.Context(), connect.NewRequest(undo)); err == nil {
		t.Error("UndoLastAction() = nil, want a refusal")
	}
	if n := a.count(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`); n != 0 {
		t.Errorf("open windows = %d, want 0", n)
	}
}

// A save asked from a kept save's damage holds nothing and keeps no landing: a later cast is undone with it open.
func TestUndoOfALaterCastWithTheAnswersSaveOpen(t *testing.T) {
	t.Parallel()
	a, _ := quietFightAgainst(t, blueDragon, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	a.concentrate(t, "Draco", webSpell)
	a.mustResist(t, fireballWithItsRoll(t, a))
	a.endTurnsUntil(t, "Pensantus", 2)
	a.h.roller.queue(20, 20, 20)
	if _, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", charmCloud, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(2, 2)}
	}); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	a.undoLast(t, a.get(t, a.master))
	if a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE) == nil {
		t.Error("the concentration save closed with the undo of another cast")
	}
}

// An effect whose save the damage asks is asked once for the two damage types of one answer, and the undo of the answer
// takes the question back.
func TestUndoOfTheAnswerTakesBackItsSaveOnDamage(t *testing.T) {
	t.Parallel()
	a, e := quietFightAgainst(t, vampireKey, []string{"Draco"}, "Draco")
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	a.mustAddEffect(t, e, "spell:hideous-laughter", []string{"Draco"}, a.rounds(t, 10, "Pensantus"))
	w := areaAt(t, a, "spell:ice-storm", 4)
	a.h.roller.queue(3, 3)
	a.rollGoblins(t, "damage-type:bludgeoning", inAppDamage)
	a.h.roller.queue(3, 3, 3, 3)
	a.rollGoblins(t, "damage-type:cold", inAppDamage)
	saves := func() int {
		t.Helper()
		return a.count(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open' AND kind = 'effect_save'`)
	}
	a.mustResist(t, w)
	if got := saves(); got != 1 {
		t.Errorf("open saves after the answer = %d, want 1", got)
	}
	a.undoLast(t, a.get(t, a.master))
	if got := saves(); got != 0 {
		t.Errorf("open saves after the undo = %d, want 0", got)
	}
	a.mustResist(t, a.windowOf(t, a.master, resistKind))
	if got := saves(); got != 1 {
		t.Errorf("open saves after answering again = %d, want 1", got)
	}
}

// An answer whose damage takes a hidden creature to 0 hit points tells who was held by its concentration, and so does its undo.
func TestAQuietAnswerThatEndsAConcentrationTellsWhoWasHeld(t *testing.T) {
	t.Parallel()
	a, e := quietFightAgainst(t, blueDragon, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	a.execSQL(t, `UPDATE combatants SET hp_current = 1, concentration_spell = 'spell:hold-person' WHERE id = $1`, a.id(t, "Draco"))
	a.execSQL(t, `INSERT INTO combatant_states (encounter_id, combatant_id, kind, started_round, created_at, group_id, source_key, source_kind, duration_kind, concentration, source_id)
		SELECT encounter_id, id, 'effect', 1, now(), gen_random_uuid(), 'spell:hold-person', 'spell', 'concentration', true, $2 FROM combatants WHERE id = $1`,
		a.id(t, "Pensantus"), a.id(t, "Draco"))
	w := fireballWithItsRoll(t, a)
	held := func() int {
		t.Helper()
		return a.count(t, `SELECT count(*) FROM combatant_states WHERE source_id = $1 AND concentration`, a.id(t, "Draco"))
	}
	told := func(step string, run func()) {
		t.Helper()
		player := a.bia.watch(t, a.campaignID)
		player.ready(t)
		run()
		a.master.markCurrentMap(t, a.campaignID, a.mapID, player)
		if !slices.ContainsFunc(player.beforeMarker(t), func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetEncounterChanged() != nil }) {
			t.Errorf("%s: a player is not told the combat changed", step)
		}
	}
	told("the answer", func() { a.mustResist(t, w) })
	if n := held(); n != 0 {
		t.Fatalf("effects held after the answer = %d, want 0", n)
	}
	told("its undo", func() { a.undoLast(t, e) })
	if n := held(); n != 1 {
		t.Errorf("effects held after the undo = %d, want 1", n)
	}
}

// A creature that left the combat before the answer is not among those told as held: with everything the answer changes on
// hidden creatures, no player hears of it.
func TestAQuietAnswerAfterAHiddenCreatureLeftTellsNoPlayer(t *testing.T) {
	t.Parallel()
	a, _ := quietFightAgainst(t, vampireKey, []string{"Draco", "Dragão", "Goblin"}, "Draco", "Dragão")
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	a.put(t, "Dragão", 10, 7)
	a.put(t, "Toren", 11, 5)
	a.execSQL(t, `UPDATE combatants SET hp_current = 1, concentration_spell = 'spell:hold-person' WHERE id = $1`, a.id(t, "Dragão"))
	a.execSQL(t, `INSERT INTO combatant_states (encounter_id, combatant_id, kind, started_round, created_at, group_id, source_key, source_kind, duration_kind, concentration, source_id)
		SELECT encounter_id, id, 'effect', 1, now(), gen_random_uuid(), 'spell:hold-person', 'spell', 'concentration', true, $2 FROM combatants WHERE id = $1`,
		a.id(t, "Goblin"), a.id(t, "Dragão"))
	a.h.roller.queue(1, 1, 1)
	if _, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", fireball, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(10, 5)}
	}); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	pending := a.mustOptions(t, a.master, a.get(t, a.master), "Pensantus").GetPendingDamages()
	if len(pending) != 1 {
		t.Fatalf("pending damages = %v, want Toren's", pending)
	}
	a.h.roller.queue(3, 3, 3, 3, 3, 3, 3, 3)
	a.mustDamage(t, a.master, a.get(t, a.master), pending[0].GetId(), inAppDamage)
	if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: a.get(t, a.master).GetId(), CombatantId: a.id(t, "Draco"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("RemoveCombatant(Draco) error = %v", err)
	}
	player := a.bia.watch(t, a.campaignID)
	player.ready(t)
	a.mustResist(t, a.windowOf(t, a.master, resistKind))
	if n := a.count(t, `SELECT count(*) FROM combatant_states WHERE source_id = $1 AND concentration`, a.id(t, "Dragão")); n != 0 {
		t.Fatalf("effects held after the answer = %d, want 0: the concentration did not end", n)
	}
	for _, ev := range a.streamHeard(t, player) {
		if ev.GetEncounterChanged() != nil || ev.GetCombatLogChanged() != nil {
			t.Errorf("a player heard %v of an answer that changed hidden creatures alone", ev)
		}
	}
}
