package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The quiet save: a creature with Legendary Resistance that the caster's player does not see. Its passed save lands with
// the cast, and its failed one waits in a window of the master's that holds nothing. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

const charmCloud = "spell:nuvem-de-encanto@mesa"

// quietFight is resistFight with Pensantus at wizard level 7, with Fireball, the table's charm cloud and Ice Storm, and the
// dragons the test names hidden.
func quietFight(t *testing.T, hidden []string, dragons ...string) (*armed, *playv1.Encounter) {
	t.Helper()
	return quietFightAgainst(t, adultRedDragon, hidden, dragons...)
}

// quietFightAgainst is quietFight with the creature of the key in place of the dragon.
func quietFightAgainst(t *testing.T, creature string, hidden []string, dragons ...string) (*armed, *playv1.Encounter) {
	t.Helper()
	return quietFightWith(t, creature, "condition:charmed", hidden, dragons...)
}

// quietFightWith is quietFightAgainst whose table cloud puts the condition on who fails its save.
func quietFightWith(t *testing.T, creature, cloudPuts string, hidden []string, dragons ...string) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		createCharmCloud(t, a, cloudPuts)
		spells := []string{magicMissileSpell, burningHands, fireball, charmCloud, "spell:ice-storm", thunderwave}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil,
			[]string{cureWounds})
	})
	a, e := resistFightIn(t, a, creature, dragons...)
	for _, name := range hidden {
		a.setHidden(t, e, name)
	}
	combat := a.get(t, a.master)
	return a, combat
}

// createCharmCloud makes a spell of the table: a sphere at a point, Wisdom or the condition (charmed, but for the tests that need
// another), held by concentration for a minute.
func createCharmCloud(t *testing.T, a *armed, condition string) {
	t.Helper()
	sp := tableSpell("Nuvem de Encanto", 3, "class:wizard", rulesv1.SpellRangeKind_SPELL_RANGE_KIND_RANGED,
		&rulesv1.TableSpellTarget{Kind: rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_AREA, Shape: rulesv1.TableAreaShape_TABLE_AREA_SHAPE_SPHERE, SizeFt: 10})
	sp.Concentration = true
	sp.Duration = &rulesv1.TableSpellDuration{Kind: rulesv1.SpellDurationKind_SPELL_DURATION_KIND_TIMED, Amount: 1, Unit: rulesv1.SpellDurationUnit_SPELL_DURATION_UNIT_MINUTE, UpTo: true}
	sp.Save = &rulesv1.SpellSave{Ability: rulesv1.Ability_ABILITY_WISDOM, OnSuccess: rulesv1.SpellSaveSuccess_SPELL_SAVE_SUCCESS_NONE}
	sp.Effect = &rulesv1.TableSpellEffect{
		Applies: rulesv1.TableEffectApplies_TABLE_EFFECT_APPLIES_FAILED_SAVE, Conditions: []string{condition},
		Visibility: rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_PUBLIC,
	}
	if _, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
		CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableSpell{TableSpell: sp},
	})); err != nil {
		t.Fatalf("CreateTableEntry() error = %v", err)
	}
}

func (a *armed) setHidden(t *testing.T, e *playv1.Encounter, label string) {
	t.Helper()
	if _, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(), Hidden: true,
	})); err != nil {
		t.Fatalf("SetCombatantHidden(%s) error = %v", label, err)
	}
}

// quietWindow casts Burning Hands at the hidden Draco, whose Dexterity save rolls the face, and returns the master's window.
func quietWindow(t *testing.T, a *armed, face int) *playv1.ReactionWindow {
	t.Helper()
	a.h.roller.queue(face)
	res, err := a.holdAt(t, "Draco")
	if err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	if res.GetCast() == nil {
		t.Fatal("the cast waits, want it made at once")
	}
	return a.windowOf(t, a.master, resistKind)
}

func (a *armed) mustResist(t *testing.T, w *playv1.ReactionWindow, labels ...string) {
	t.Helper()
	if _, err := a.resistUse(t, a.master, a.get(t, a.master), w, labels...); err != nil {
		t.Fatalf("AnswerReaction() error = %v", err)
	}
}

func (a *armed) conditionsOf(t *testing.T, label string) []string {
	t.Helper()
	return byLabel(t, a.get(t, a.master), label).GetConditions()
}

func TestQuietSave_APassedSaveLandsWithTheCast(t *testing.T) {
	t.Parallel()
	a, _ := quietFight(t, []string{"Draco"}, "Draco")
	if w := quietWindow(t, a, 15); w != nil {
		t.Errorf("a passed save opened %v, want no window", w)
	}
	if half, found := a.damageTo(t, "Draco"); !found || !half {
		t.Errorf("Draco's damage: found %v half %v, want half damage waiting", found, half)
	}
}

func TestQuietSave_AFailedSaveHoldsNothing(t *testing.T) {
	t.Parallel()
	a, e := quietFight(t, []string{"Draco"}, "Draco")
	w := quietWindow(t, a, 1)
	offers := w.GetLegendaryResistance().GetOffers()
	if len(offers) != 1 || offers[0].GetD20() != 1 || offers[0].GetTotal() != 7 || offers[0].GetUsesLeft() != 3 {
		t.Fatalf("the offers = %v, want Draco's 1 with 3 uses", offers)
	}
	if _, found := a.damageTo(t, "Draco"); found || usedSlots(a.vitals(t, a.pens), 1) != 1 {
		t.Errorf("after the cast: damage %v, slots %d; want none and 1", found, usedSlots(a.vitals(t, a.pens), 1))
	}
	for _, u := range []*user{a.ana, a.caio, a.bia} {
		if got := a.windows(t, u); len(got) != 0 {
			t.Errorf("a player reads the windows %v", got)
		}
	}
	for _, u := range []*user{a.master, a.ana} {
		if wait := a.get(t, u).GetReactionWait(); wait != nil {
			t.Errorf("a wait %v, want none", wait)
		}
	}
	// The caster ends the turn and the next one acts with the window open.
	a.mustEndTurn(t, a.ana, e)
	a.mustEndTurn(t, a.master, e)
	a.mustResist(t, w, "Draco")
	if half, found := a.damageTo(t, "Draco"); !found || !half {
		t.Errorf("after the use: damage found %v half %v, want half", found, half)
	}
	if got := a.resistSpentBy(t, "Draco"); got != 1 {
		t.Errorf("uses spent = %d, want 1", got)
	}
	if a.windowOf(t, a.master, resistKind) != nil {
		t.Error("the window stays after its answer")
	}
}

func TestQuietSave_APassLandsTheKeptFailure(t *testing.T) {
	t.Parallel()
	a, _ := quietFight(t, []string{"Draco"}, "Draco")
	a.mustResist(t, quietWindow(t, a, 1))
	if half, found := a.damageTo(t, "Draco"); !found || half {
		t.Errorf("after the pass: damage found %v half %v, want the whole damage", found, half)
	}
	if got := a.resistSpentBy(t, "Draco"); got != 0 {
		t.Errorf("uses spent = %d, want 0", got)
	}
}

// cloudAt casts the charm cloud on the square, the saves rolling the faces, and returns the master's window.
func cloudAt(t *testing.T, a *armed, col, row int32, faces ...int) *playv1.ReactionWindow {
	t.Helper()
	a.h.roller.queue(faces...)
	if _, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", charmCloud, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(col, row)}
	}); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	w := a.windowOf(t, a.master, resistKind)
	if w == nil {
		t.Fatal("no window for the failed save")
	}
	return w
}

// endTurnsUntil ends turns, as the master, until the combatant is on turn in the round or a later one.
func (a *armed) endTurnsUntil(t *testing.T, label string, round int32) {
	t.Helper()
	for range 80 {
		e := a.get(t, a.master)
		if e.GetRound() >= round && e.GetCurrentCombatantId() == byLabel(t, e, label).GetId() {
			return
		}
		a.mustEndTurn(t, a.master, e)
	}
	t.Fatalf("%s's turn of round %d did not come", label, round)
}

func (a *armed) stopConcentration(t *testing.T) {
	t.Helper()
	if _, err := a.conditions(t, a.master, a.get(t, a.master), "Pensantus", nil, false, true); err != nil {
		t.Fatalf("end the concentration: %v", err)
	}
}

// The cloud leaves a condition and is held by concentration: the answer lands it only while the caster
// concentrates on that cast.
func TestQuietSave_AConditionLandsWhileTheConcentrationLasts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		before func(t *testing.T, a *armed)
		resist bool
		want   bool
	}{
		{"let pass", func(*testing.T, *armed) {}, false, true},
		{"used", func(*testing.T, *armed) {}, true, false},
		{"concentration ended", func(t *testing.T, a *armed) {
			t.Helper()
			a.stopConcentration(t)
		}, false, false},
		{"ended and brought back by an undo", func(t *testing.T, a *armed) {
			t.Helper()
			a.stopConcentration(t)
			a.undoLast(t, a.get(t, a.master))
		}, false, true},
		{"ended and the same spell cast again", func(t *testing.T, a *armed) {
			t.Helper()
			a.stopConcentration(t)
			a.endTurnsUntil(t, "Pensantus", 2)
			cloudAt(t, a, 10, 5, 15)
		}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _ := quietFight(t, []string{"Draco"}, "Draco")
			w := cloudAt(t, a, 10, 5, 1)
			if got := a.conditionsOf(t, "Draco"); len(got) != 0 {
				t.Errorf("conditions before the answer = %v", got)
			}
			tc.before(t, a)
			if tc.resist {
				a.mustResist(t, w, "Draco")
			} else {
				a.mustResist(t, w)
			}
			if got := slices.Contains(a.conditionsOf(t, "Draco"), "condition:charmed"); got != tc.want {
				t.Errorf("Draco charmed = %v, want %v", got, tc.want)
			}
		})
	}
}

// What the answer reveals is told even when the caster no longer concentrates, so nothing of the spell lands after it.
func TestQuietSave_WhatTheAnswerRevealsIsToldWithTheConcentrationEnded(t *testing.T) {
	t.Parallel()
	a, _ := quietFight(t, []string{"Draco"}, "Draco")
	w := cloudAt(t, a, 10, 5, 1)
	a.stopConcentration(t)
	player := a.bia.watch(t, a.campaignID)
	player.ready(t)
	a.mustResist(t, w)
	a.master.markCurrentMap(t, a.campaignID, a.mapID, player)
	if !slices.ContainsFunc(player.beforeMarker(t), func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetCombatLogChanged() != nil }) {
		t.Error("a player is not told of the line of the creature that appeared")
	}
	if byLabel(t, a.get(t, a.master), "Draco").GetHidden() {
		t.Error("Draco stays hidden")
	}
}

// An effect of a kept save runs from the cast: answered two rounds later, it ends with the other target's.
func TestQuietSave_TheEffectEndsWithTheOtherTargets(t *testing.T) {
	t.Parallel()
	a, _ := quietFight(t, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	w := cloudAt(t, a, 10, 5, 1, 1)
	a.endTurnsUntil(t, "Toren", 3)
	a.mustResist(t, w)
	const effects = `FROM combatant_states WHERE kind = 'effect' AND source_key = 'spell:nuvem-de-encanto@mesa'`
	if n := a.count(t, `SELECT count(*) `+effects); n != 2 {
		t.Fatalf("effects = %d, want the Goblin's and Draco's", n)
	}
	if n := a.count(t, `SELECT count(DISTINCT (ends_round, ends_combatant_id, ends_phase, started_round)) `+effects); n != 1 {
		t.Errorf("distinct ends = %d, want both effects to end together", n)
	}
}

func TestQuietSave_NothingLandsOnAFallenCreature(t *testing.T) {
	t.Parallel()
	a, _ := quietFight(t, []string{"Draco"}, "Draco")
	w := quietWindow(t, a, 1)
	a.execSQL(t, `UPDATE combatants SET defeated = true WHERE id = $1`, a.id(t, "Draco"))
	a.mustResist(t, w)
	if n := a.count(t, `SELECT count(*) FROM pending_damages`); n != 0 {
		t.Errorf("pending damages = %d, want 0", n)
	}
}

// The answer joins the line of its cast: the master reads the target there, and the caster's player's log stays as it was
// while the creature is hidden.
func TestQuietSave_TheAnswerJoinsTheLineOfItsCast(t *testing.T) {
	t.Parallel()
	a, e := quietFight(t, []string{"Draco"}, "Draco")
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	w := quietWindow(t, a, 1)
	before := a.log(t, a.ana, e)
	a.mustResist(t, w, "Draco")
	if after := a.log(t, a.ana, e); !proto.Equal(before, after) {
		t.Errorf("the player's log changed:\n%v\n%v", before, after)
	}
	line := func() *playv1.CombatLogSpellTarget {
		t.Helper()
		targets := spellEntry(t, a.log(t, a.master, e)).GetSpell().GetTargets()
		if len(targets) != 1 || targets[0].GetTargetId() != a.id(t, "Draco") {
			t.Fatalf("the master's targets = %v, want Draco", targets)
		}
		return targets[0]
	}
	got := line()
	if !got.GetSave().GetResisted() || got.GetDamage().GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
		t.Errorf("the line = %v, want the resisted save and damage to roll", got)
	}
	pending := a.mustOptions(t, a.master, a.get(t, a.master), "Pensantus").GetPendingDamages()
	if len(pending) != 1 {
		t.Fatalf("pending damages = %v, want Draco's", pending)
	}
	a.h.roller.queue(3, 3, 3)
	a.mustDamage(t, a.master, a.get(t, a.master), pending[0].GetId(), inAppDamage)
	if status := line().GetDamage().GetStatus(); status == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
		t.Errorf("the damage after its roll = %v", status)
	}
}

// One Fireball on a dragon the caster sees and one it does not: the cast waits for the seen one, and the quiet window
// opens when the cast lands.
func TestQuietSave_ASeenAndAnUnseenCreatureInOneCast(t *testing.T) {
	t.Parallel()
	a, _ := quietFight(t, []string{"Draco"}, "Draco", "Ignis")
	a.put(t, "Ignis", 8, 1)
	a.h.roller.queue(1, 1)
	res, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", fireball, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(10, 4)}
	})
	if err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	if res.GetCast() != nil {
		t.Fatal("the cast was made, want it held for the seen dragon")
	}
	w := a.windowOf(t, a.master, resistKind)
	if offers := w.GetLegendaryResistance().GetOffers(); len(offers) != 1 || offers[0].GetCombatantId() != a.id(t, "Ignis") {
		t.Fatalf("the held cast offers %v, want Ignis alone", offers)
	}
	a.mustResist(t, w)
	if _, found := a.damageTo(t, "Ignis"); !found {
		t.Error("Ignis has no damage after the answer")
	}
	quiet := a.windowOf(t, a.master, resistKind)
	if offers := quiet.GetLegendaryResistance().GetOffers(); len(offers) != 1 || offers[0].GetCombatantId() != a.id(t, "Draco") {
		t.Fatalf("after the cast landed the window offers %v, want Draco alone", offers)
	}
	if wait := a.get(t, a.ana).GetReactionWait(); wait != nil {
		t.Errorf("a wait %v, want none", wait)
	}
}

func TestQuietSave_TheHiddenAreaRuleIsApplied(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		rule       campaignsv1.HiddenAreaHitRule
		wantHidden bool
	}{
		{"reveal", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_REVEAL, false},
		{"keep hidden", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN, true},
		{"ask", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_ASK, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _ := quietFight(t, []string{"Draco"}, "Draco")
			a.setRules(t, func(r *campaignsv1.TableRules) { r.HiddenAreaHits = tc.rule })
			w := quietWindow(t, a, 1)
			if !byLabel(t, a.get(t, a.master), "Draco").GetHidden() {
				t.Error("Draco appeared before the answer")
			}
			questions := a.get(t, a.master).GetPendingHiddenReveals()
			if asks := tc.rule == campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_ASK; asks != (len(questions) == 1 && slices.Contains(questions[0].GetCombatantIds(), a.id(t, "Draco"))) {
				t.Errorf("the questions = %v, want one listing Draco: %v", questions, asks)
			}
			a.mustResist(t, w)
			if got := byLabel(t, a.get(t, a.master), "Draco").GetHidden(); got != tc.wantHidden {
				t.Errorf("Draco hidden after the answer = %v, want %v", got, tc.wantHidden)
			}
		})
	}
}

// A save that passed waits for nothing: the table's rule decides about its creature at the cast, as for any other.
func TestQuietSave_APassedSaveFollowsTheHiddenAreaRuleAtTheCast(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		rule       campaignsv1.HiddenAreaHitRule
		wantHidden bool
	}{
		{"reveal", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_REVEAL, false},
		{"keep hidden", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN, true},
		{"ask", campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_ASK, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _ := quietFight(t, []string{"Draco"}, "Draco")
			a.setRules(t, func(r *campaignsv1.TableRules) { r.HiddenAreaHits = tc.rule })
			if w := quietWindow(t, a, 15); w != nil {
				t.Errorf("a passed save opened %v, want no window", w)
			}
			if got := byLabel(t, a.get(t, a.master), "Draco").GetHidden(); got != tc.wantHidden {
				t.Errorf("Draco hidden after the cast = %v, want %v", got, tc.wantHidden)
			}
			questions := a.get(t, a.master).GetPendingHiddenReveals()
			if asks := tc.rule == campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_ASK; asks != (len(questions) == 1 && slices.Contains(questions[0].GetCombatantIds(), a.id(t, "Draco"))) {
				t.Errorf("the questions = %v, want one listing Draco: %v", questions, asks)
			}
		})
	}
}

func TestQuietSave_TheWindowClosesWithNothingLanded(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		end  func(t *testing.T, a *armed, e *playv1.Encounter)
	}{
		{"the creature left", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.removeReactionCombatant(t, e, "Draco")
		}},
		// A player's character cannot leave a running combat, so this caster is made an NPC first: the road out is the real one.
		{"the caster left", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.execSQL(t, `UPDATE combatants SET kind = 'npc', hp_max = 20, hp_current = 20, hp_temp = 0 WHERE id = $1`, a.id(t, "Pensantus"))
			a.removeReactionCombatant(t, e, "Pensantus")
			if n := a.count(t, `SELECT count(*) FROM combatants WHERE id = $1 AND hp_current < hp_max`, a.id(t, "Draco")); n != 0 || a.resistSpentBy(t, "Draco") != 0 {
				t.Errorf("Draco was hit (%d) or spent a use", n)
			}
		}},
		{"the combat ended", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.endCombat(t, e)
		}},
		{"the cast was undone", func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.undoLast(t, e)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := quietFight(t, []string{"Draco"}, "Draco")
			quietWindow(t, a, 1)
			tc.end(t, a, e)
			if n := a.count(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`); n != 0 {
				t.Errorf("open windows = %d, want 0", n)
			}
			if n := a.count(t, `SELECT count(*) FROM pending_damages`); n != 0 {
				t.Errorf("pending damages = %d, want 0", n)
			}
		})
	}
}

// A map with the fog: Toren stands in the room with the dragon and sees it, and Pensantus casts from the corridor, which
// does not. The save waits quietly by the caster's own sight, and no player reads a window or a wait.
func TestQuietSave_AnotherPlayerSeesTheCreature(t *testing.T) {
	t.Parallel()
	f := newFogCaveWith(t, newCaveWith(t, 5, []string{fireball}))
	e := f.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: f.ogre.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 20, "Toren": 10, "Brisa": 5}, reveal: []string{"Ogro"}, setup: true,
		at: map[string][2]int32{"Pensantus": {12, 8}, "Toren": {22, 2}, "Brisa": {1, 7}, "Ogro": {1, 8}},
	})
	f.h.roller.queue(1)
	f.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = adultRedDragon, 1, "Draco", new(false)
	})
	f.begin(t, f.get(t, f.master))
	f.put(t, "Draco", 17, 3)
	wantNPCs(t, "Toren's player", f.get(t, f.caio), "Draco")
	wantNPCs(t, "the caster's player", f.get(t, f.ana), "Ogro")

	f.h.roller.queue(1)
	res := f.mustCastArea(t, f.ana, "Pensantus", fireball, slotOfLevel(3), at(17, 7), nil)
	if res.GetCast() == nil {
		t.Fatal("the cast waits, want it made at once")
	}
	for _, u := range []*user{f.ana, f.caio, f.bia} {
		got := f.get(t, u)
		if len(got.GetReactionWindows()) != 0 || got.GetReactionWait() != nil {
			t.Errorf("a player reads the windows %v and the wait %v, want none", got.GetReactionWindows(), got.GetReactionWait())
		}
	}
	w := f.windowOf(t, f.master, resistKind)
	if w == nil {
		t.Fatal("no window for the failed save")
	}
	before := f.log(t, f.ana, e)
	seen := f.log(t, f.caio, e)
	f.mustResist(t, w, "Draco")
	// Each player reads the combat's log again from their own number.
	if got := f.logSince(t, f.caio, e, seen.GetLastSeq()); lineTargetOf(spellEntry(t, got).GetSpell().GetTargets(), f.id(t, "Draco")) < 0 {
		t.Errorf("the line Toren's player reads = %v, want Draco on it", got)
	}
	if got := f.logSince(t, f.ana, e, before.GetLastSeq()); len(got.GetRounds()) != 0 {
		t.Errorf("the caster's player reads %v since their number, want nothing", got.GetRounds())
	}
	if after := f.log(t, f.ana, e); !proto.Equal(before, after) {
		t.Errorf("the caster's player's log changed:\n%v\n%v", before, after)
	}
}

func (a *armed) logSince(t *testing.T, u *user, e *playv1.Encounter, since int64) *playv1.ListCombatLogResponse {
	t.Helper()
	res, err := u.combat.ListCombatLog(t.Context(), connect.NewRequest(&playv1.ListCombatLogRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), SinceSeq: since}))
	if err != nil {
		t.Fatalf("ListCombatLog() error = %v", err)
	}
	return res.Msg
}

// An effect of a kept save whose end has passed when it is answered lands on nobody.
func TestQuietSave_AnEffectWhoseEndPassedLandsNothing(t *testing.T) {
	t.Parallel()
	a, _ := quietFight(t, []string{"Draco"}, "Draco")
	w := cloudAt(t, a, 10, 5, 1)
	a.endTurnsUntil(t, "Pensantus", 12)
	if got := byLabel(t, a.get(t, a.master), "Pensantus").GetConcentrationSpell(); got != charmCloud {
		t.Fatalf("Pensantus concentrates on %q, want the cloud", got)
	}
	a.mustResist(t, w)
	if got := a.conditionsOf(t, "Draco"); len(got) != 0 {
		t.Errorf("Draco's conditions = %v, want none", got)
	}
}

// A creature the answer makes appear is asked the save its damage brings from an ordinary window.
func TestQuietSave_ACreatureThatAppearsGetsTheOrdinaryWindow(t *testing.T) {
	t.Parallel()
	a, _ := quietFightAgainst(t, blueDragon, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	a.concentrate(t, "Draco", webSpell)
	a.mustResist(t, fireballWithItsRoll(t, a))
	if w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE); w == nil || w.GetHoldsNothing() {
		t.Errorf("window = %v, want a concentration save that holds", w)
	}
}
