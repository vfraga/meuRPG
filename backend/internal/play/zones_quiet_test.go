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

// The quiet zone save: a creature with Legendary Resistance that the player of the zone's owner does not see at the catch.
// The master's question holds nothing, and its answer lands what the catch asked. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

// noWait fails when somebody reads a wait, or a player a window.
func (c *cave) noWait(t *testing.T) {
	t.Helper()
	for _, u := range []*user{c.master, c.ana, c.caio, c.bia} {
		if wait := c.get(t, u).GetReactionWait(); wait != nil {
			t.Errorf("a wait %v, want none", wait)
		}
	}
	for _, u := range []*user{c.ana, c.caio, c.bia} {
		if got := c.windows(t, u); len(got) != 0 {
			t.Errorf("a player reads the windows %v", got)
		}
	}
}

// hiddenLichInMoonbeam is lichInMoonbeam with the lich hidden from the start.
func (c *cave) hiddenLichInMoonbeam(t *testing.T) (*playv1.Encounter, *playv1.ReactionWindow) {
	t.Helper()
	e := c.lichFight(t)
	c.setHidden(t, e, "Lich")
	c.mustCastArea(t, c.caio, "Toren", moonbeamKey, slotOfLevel(2), at(8, 7), nil)
	c.declineCounterspell(t)
	c.endTurnsUntilAsked(t, e)
	w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil || !w.GetHoldsNothing() {
		t.Fatalf("the master's window = %v, want the hidden lich's save, holding nothing", w)
	}
	return e, w
}

func TestAQuietZoneSaveHoldsNothingAndLandsWithTheAnswer(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		face  int32
		use   bool
		hp    int32
		spent int
	}{
		{"the failed save", 1, false, 135 - 10, 0},
		{"the passed save", 20, false, 135 - 5, 0},
		{"the failed save with the trait", 1, true, 135 - 5, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := druidCave(t)
			e, w := c.hiddenLichInMoonbeam(t)
			c.noWait(t)
			if _, err := c.endTurnRaw(t, c.master, e, true); err != nil {
				t.Fatalf("EndTurn() with the window open error = %v", err)
			}
			c.h.roller.queue(5, 5)
			if _, err := c.answerBoss(t, w, tc.face, tc.use); err != nil {
				t.Fatalf("RollEffectSave() error = %v", err)
			}
			if cur, _, _ := c.hp(t, "Lich"); cur != tc.hp {
				t.Errorf("the lich's hit points = %d, want %d", cur, tc.hp)
			}
			if got := c.lichSpent(t); got != tc.spent {
				t.Errorf("uses spent = %d, want %d", got, tc.spent)
			}
		})
	}
}

func (c *cave) endZone(t *testing.T, zoneID string) {
	t.Helper()
	e := c.get(t, c.master)
	if _, err := c.master.combat.EndSpellZone(t.Context(), connect.NewRequest(&playv1.EndSpellZoneRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), ZoneId: zoneID, IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndSpellZone() error = %v", err)
	}
}

func TestAQuietZoneSaveOutlivesItsZone(t *testing.T) {
	t.Parallel()
	c := druidCave(t)
	_, w := c.hiddenLichInMoonbeam(t)
	c.endZone(t, w.GetEffectSave().GetZoneId())
	left := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if left == nil || left.GetEffectSave().GetSourceNamePt() == "" {
		t.Fatalf("the window after the zone ended = %v, want the save still asked by name", left)
	}
	c.execSQL(t, `UPDATE combatants SET concentration_spell = 'spell:web' WHERE id = $1`, c.id(t, "Lich"))
	c.h.roller.queue(5, 5)
	if _, err := c.answerBoss(t, left, 1, false); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	if cur, _, _ := c.hp(t, "Lich"); cur != 135-10 {
		t.Errorf("the lich's hit points = %d, want 125", cur)
	}
	if w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE); w == nil || !w.GetHoldsNothing() {
		t.Errorf("the lich's concentration save = %v, want one that holds nothing", w)
	}
}

// hideVampire starts the fight with the vampire in it, on Pensantus's turn, and hides it.
func (c *cave) hideVampire(t *testing.T) *playv1.Encounter {
	t.Helper()
	e := c.bossFight(t, vampireKey, "Vampiro")
	c.passTo(t, e, "Pensantus")
	c.setHidden(t, e, "Vampiro")
	return e
}

// greaseOnVampire casts Grease over the hidden vampire and returns the master's window.
func (c *cave) greaseOnVampire(t *testing.T) *playv1.ReactionWindow {
	t.Helper()
	c.mustCastArea(t, c.ana, "Pensantus", greaseKey, slotOfLevel(1), at(8, 7), nil)
	w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil || !w.GetHoldsNothing() {
		t.Fatalf("the master's window = %v, want the vampire's save, holding nothing", w)
	}
	return w
}

func TestAQuietGreaseSaveAtTheCast(t *testing.T) {
	t.Parallel()
	c := greaseCave(t)
	c.hideVampire(t)
	w := c.greaseOnVampire(t)
	c.noWait(t)
	if c.isProne(t, "Vampiro") {
		t.Error("the vampire fell before the answer")
	}
	c.endZone(t, w.GetEffectSave().GetZoneId())
	if _, err := c.answerBoss(t, w, 1, false); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	if !c.isProne(t, "Vampiro") {
		t.Error("the vampire stands after its failed save")
	}
}

// The cast undone, with the window never answered and after its answer, leaves the combat as before the cast.
func TestTheUndoOfACastWithAQuietZoneSave(t *testing.T) {
	t.Parallel()
	for _, answered := range []bool{false, true} {
		t.Run(fmt.Sprintf("answered=%v", answered), func(t *testing.T) {
			t.Parallel()
			undoGrease(t, answered)
		})
	}
}

func undoGrease(t *testing.T, answered bool) {
	t.Helper()
	c := greaseCave(t)
	c.hideVampire(t)
	watch := newUndoWatch(t, c.armed)
	before := watch.picture(t)
	w := c.greaseOnVampire(t)
	if answered {
		if _, err := c.answerBoss(t, w, 1, true); err != nil {
			t.Fatalf("RollEffectSave() error = %v", err)
		}
	}
	c.undoLast(t)
	diff := slices.DeleteFunc(withoutWindowRows(difference(before, watch.picture(t))), func(l string) bool {
		return strings.Contains(l, "+ master/log") && strings.Contains(l, "_SAVED/zone_cast") // the line of an answered save stays (undo_known_extra_test.go)
	})
	if len(diff) != 0 {
		t.Errorf("after the undo of the cast the combat differs by\n%s", strings.Join(diff, "\n"))
	}
	if left := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE); left != nil {
		t.Errorf("the window stays after the undo of the cast: %v", left)
	}
}

func TestAQuietRestraintClosesWithItsArea(t *testing.T) {
	t.Parallel()
	c := greaseCave(t)
	c.hideVampire(t)
	c.mustMove(t, c.master, "Pensantus", 18, 7)
	c.mustCastArea(t, c.ana, "Pensantus", webKey, slotOfLevel(2), at(18, 3), nil)
	c.mustMove(t, c.master, "Vampiro", 18, 3) // it enters: who is inside at the cast has the spell's effect instead
	w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil || !w.GetHoldsNothing() {
		t.Fatalf("the master's window = %v, want the vampire's save in the web, holding nothing", w)
	}
	c.endZone(t, w.GetEffectSave().GetZoneId())
	if left := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE); left != nil {
		t.Errorf("the window stays after the web ended: %v", left)
	}
}

// Under the rule that reveals, the creature an area catches at the cast appears when its save is answered, and the undo
// of the cast hides it again.
func TestAQuietZoneSaveAtTheCastRevealsWithTheAnswer(t *testing.T) {
	t.Parallel()
	c := greaseCave(t)
	c.hideVampire(t)
	hidden := func() bool {
		t.Helper()
		return byLabel(t, c.get(t, c.master), "Vampiro").GetHidden()
	}
	w := c.greaseOnVampire(t)
	if !hidden() {
		t.Error("the vampire appeared at the cast")
	}
	if _, err := c.answerBoss(t, w, 1, false); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	if hidden() {
		t.Error("the vampire is hidden after the answer")
	}
	c.undoLast(t)
	if !hidden() {
		t.Error("the vampire is shown after the undo of the cast")
	}
}

// The master's choice on the cast, against the table's rule, is what the answer of the save follows.
func TestAQuietZoneSaveAtTheCastFollowsTheMastersChoice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		rule   campaignsv1.HiddenAreaHitRule
		reveal bool
	}{
		{"keep it hidden", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_REVEAL, false},
		{"reveal it", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := greaseCave(t)
			c.setRules(t, func(r *campaignsv1.TableRules) { r.HiddenAreaHits = tc.rule })
			c.hideVampire(t)
			c.mustCastArea(t, c.master, "Pensantus", greaseKey, slotOfLevel(1), at(8, 7), nil,
				func(r *playv1.CastSpellRequest) { r.RevealHidden = new(tc.reveal) })
			w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
			if w == nil || !w.GetHoldsNothing() {
				t.Fatalf("the master's window = %v, want the vampire's save, holding nothing", w)
			}
			if _, err := c.answerBoss(t, w, 1, false); err != nil {
				t.Fatalf("RollEffectSave() error = %v", err)
			}
			if got := byLabel(t, c.get(t, c.master), "Vampiro").GetHidden(); got == tc.reveal {
				t.Errorf("the vampire hidden after the answer = %v, want %v", got, !tc.reveal)
			}
		})
	}
}

// The action a failed save against Stinking Cloud takes is the one of the turn of the catch.
func TestAQuietStinkingCloudSaveTakesTheActionOfItsTurnAlone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		after bool
	}{{"answered on its turn", false}, {"answered after its turn", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stinkingCloudActionUsed(t, tc.after)
		})
	}
}

func stinkingCloudActionUsed(t *testing.T, after bool) {
	t.Helper()
	c := obscureCave(t)
	e := c.bossFight(t, blueDragon, "Draco")
	c.passTo(t, e, "Pensantus")
	c.setHidden(t, e, "Draco")
	c.mustCastArea(t, c.ana, "Pensantus", stinkingCloudKey, slotOfLevel(3), at(10, 7), nil)
	c.endTurnsUntilAsked(t, e)
	w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil || !w.GetHoldsNothing() {
		t.Fatalf("the master's window = %v, want the dragon's save, holding nothing", w)
	}
	if after {
		if _, err := c.endTurnRaw(t, c.master, e, false); err != nil { // endTurn skips the save
			t.Fatalf("EndTurn() error = %v", err)
		}
	}
	if _, err := c.answerBoss(t, w, 1, false); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	if got := byLabel(t, c.get(t, c.master), "Draco").GetActionUsed(); got == after {
		t.Errorf("action used = %v, want %v", got, !after)
	}
}

// A map with the fog, Toren in the room where the dragon enters the area and Pensantus back in the corridor: the logs of both around
// the answer.
func TestAQuietZoneSaveAnswerWithTheFog(t *testing.T) {
	t.Parallel()
	f := newFogCaveWith(t, newCaveWith(t, 5, []string{greaseKey}))
	e := f.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: f.ogre.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 20, "Toren": 10, "Brisa": 5}, reveal: []string{"Ogro"}, setup: true,
		at: map[string][2]int32{"Pensantus": {19, 3}, "Toren": {22, 2}, "Brisa": {1, 7}, "Ogro": {1, 8}},
	})
	f.h.roller.queue(1)
	f.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = vampireKey, 1, "Draco", new(false)
	})
	f.begin(t, f.get(t, f.master))
	f.mustCastArea(t, f.ana, "Pensantus", greaseKey, slotOfLevel(1), at(17, 3), nil)
	f.mustMove(t, f.master, "Pensantus", 12, 8)
	f.mustMove(t, f.master, "Draco", 17, 3)
	w := f.windowOf(t, f.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil || !w.GetHoldsNothing() {
		t.Fatalf("the master's window = %v, want the dragon's save, holding nothing", w)
	}
	before := f.log(t, f.ana, e)
	seen := f.log(t, f.caio, e)
	if _, err := f.answerBoss(t, w, 1, false); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	if got := f.logSince(t, f.caio, e, seen.GetLastSeq()); len(got.GetRounds()) == 0 {
		t.Error("Toren's player reads no new line")
	}
	if after := f.log(t, f.ana, e); !proto.Equal(before, after) {
		t.Errorf("the caster's player's log changed:\n%v\n%v", before, after)
	}
}

// twoDragons is bossFight with two vampires (a square each) of one initiative, both hidden on Pensantus's turn.
func (c *cave) twoDragons(t *testing.T) *playv1.Encounter {
	t.Helper()
	e := c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: c.ogre.GetId()}, {CharacterId: c.goblins.GetId()}},
		npcRolls: []int{2, 2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5},
		reveal:   []string{"Ogro", "Goblin"},
		at:       map[string][2]int32{"Toren": {5, 7}, "Pensantus": {12, 7}, "Brisa": {3, 7}, "Ogro": {16, 7}, "Goblin": {20, 7}},
		setup:    true,
	})
	c.h.roller.queue(3, 3)
	c.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = vampireKey, 2, "Draco", new(false)
	})
	c.begin(t, c.get(t, c.master))
	c.mustMove(t, c.master, "Draco 1", 8, 7)
	e = c.mustMove(t, c.master, "Draco 2", 10, 7)
	c.passTo(t, e, "Pensantus")
	c.setHidden(t, e, "Draco 1")
	c.setHidden(t, e, "Draco 2")
	return e
}

// A turn shared by two creatures is one turn: the first ends its part, and the second's failed save still takes its action.
func TestAQuietStinkingCloudSaveInASharedTurn(t *testing.T) {
	t.Parallel()
	c := obscureCave(t)
	e := c.twoDragons(t)
	c.mustCastArea(t, c.ana, "Pensantus", stinkingCloudKey, slotOfLevel(3), at(10, 7), nil)
	c.endTurnsUntilAsked(t, e)
	second := c.windowFor(t, "Draco 2")
	if second == nil || !second.GetHoldsNothing() {
		t.Fatalf("the second dragon's window = %v, want its save, holding nothing", second)
	}
	if _, err := c.endTurnRaw(t, c.master, c.get(t, c.master), false); err != nil { // endTurn skips the save
		t.Fatalf("EndTurn() error = %v", err)
	}
	if _, err := c.answerBoss(t, second, 1, false); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	if !byLabel(t, c.get(t, c.master), "Draco 2").GetActionUsed() {
		t.Error("the second dragon keeps its action")
	}
}

// A late answer that takes its creature to 0 hit points tells who was held by its concentration.
func TestAQuietZoneSaveAnswerThatEndsAConcentrationTellsWhoWasHeld(t *testing.T) {
	t.Parallel()
	c := druidCave(t)
	_, w := c.hiddenLichInMoonbeam(t)
	c.execSQL(t, `UPDATE combatants SET hp_current = 1, concentration_spell = 'spell:hold-person' WHERE id = $1`, c.id(t, "Lich"))
	c.execSQL(t, `INSERT INTO combatant_states (encounter_id, combatant_id, kind, started_round, created_at, group_id, source_key, source_kind, duration_kind, concentration, source_id)
		SELECT encounter_id, id, 'effect', 1, now(), gen_random_uuid(), 'spell:hold-person', 'spell', 'concentration', true, $2 FROM combatants WHERE id = $1`,
		c.id(t, "Pensantus"), c.id(t, "Lich"))
	held := c.ana.watch(t, c.campaignID)
	held.ready(t)
	c.h.roller.queue(5, 5)
	if _, err := c.answerBoss(t, w, 1, false); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	c.master.markCurrentMap(t, c.campaignID, c.mapID, held)
	if len(held.beforeMarker(t)) == 0 {
		t.Error("the held character's player is told nothing")
	}
}
