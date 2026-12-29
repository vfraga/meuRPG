package play

import (
	"cmp"
	"sync"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The undo of a Counterspell and the road back of a held action: a press takes back the answer with what its release
// did, and the action is held again; the next one takes the held action whole. These tests need the database.

// heldMissile is the Mago Sombrio's Magic Missile at Toren, with a slot of the level, held for Pensantus.
func heldMissile(level int32) func(*testing.T, *armed, *playv1.Encounter) {
	return func(t *testing.T, a *armed, e *playv1.Encounter) {
		t.Helper()
		if _, err := a.cast(t, a.master, e, "Mago Sombrio", magicMissileSpell, slotOfLevel(level), []*playv1.SpellTarget{darts(a, t, "Toren", level+2)}, noCastRoll); err != nil {
			t.Fatalf("CastSpell(the Mago Sombrio) error = %v", err)
		}
	}
}

// mageTurnFight is the fight with the Mage, on Pensantus's turn.
func mageTurnFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := mageFight(t)
	a.pensantusTurn(t, e)
	return a, e
}

func heldOwnMissile(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.castMissile(t, e); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
}

// pressUndo is one "Desfazer" as the screen makes it: the log names the event, and exactly one line of the master's
// offers it (its own line, or the newest one when it has none).
func pressUndo(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	log := a.log(t, a.master, e)
	id := log.GetUndoableEventId()
	var offered []string
	shown := false
	for _, en := range a.logEntries(t, a.master, e) {
		shown = shown || en.GetId() == id
		if en.GetUndoable() {
			offered = append(offered, en.GetId())
		}
	}
	if id == "" || len(offered) != 1 || (shown && offered[0] != id) {
		t.Fatalf("the log names %q and offers the undo on the lines %v, want one line, the event's own when it has one", id, offered)
	}
	if err := a.undo(t, a.master, e, id); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
}

// anEarlierLine puts a line of the master's in the log before the fight's first action.
func anEarlierLine(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.adjustHP(t, e, "Toren", damageHP(1)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
}

func wantSamePicture(t *testing.T, w *undoWatch, when string, want []string) {
	t.Helper()
	if d := difference(want, w.picture(t)); len(d) != 0 {
		t.Errorf("%s: the difference = %q, want none", when, d)
	}
}

func TestTheUndoOfACounterspellHoldsTheActionAgain(t *testing.T) {
	t.Parallel()
	byAna := func(a *armed) *user { return a.ana }
	byMaster := func(a *armed) *user { return a.master }
	for _, tt := range []struct {
		name   string
		fight  func(*testing.T) (*armed, *playv1.Encounter)
		cast   func(*testing.T, *armed, *playv1.Encounter)
		who    func(*armed) *user
		answer func(*playv1.AnswerReactionRequest)
	}{
		{"by a player, no check", counterFight, heldMissile(1), byAna, useAnswer(3)},
		{"by an NPC, no check", mageTurnFight, heldOwnMissile, byMaster, useAnswer(3)},
		{"the check made", counterFight, heldMissile(4), byAna, counterspellTypedAnswer(12)},
		{"the check failed", counterFight, heldMissile(4), byAna, counterspellTypedAnswer(9)},
		{"passed by a player", counterFight, heldMissile(1), byAna, passAnswer},
		{"passed by the master for an NPC", mageTurnFight, heldOwnMissile, byMaster, passAnswer},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, e := tt.fight(t)
			anEarlierLine(t, a, e)
			w := newUndoWatch(t, a)
			before := w.picture(t)
			tt.cast(t, a, e)
			asked := w.picture(t)
			window := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId()
			for range 2 { // answered, taken back, answered again, taken back again
				a.mustAnswer(t, tt.who(a), e, window, tt.answer)
				pressUndo(t, a, e)
				wantSamePicture(t, w, "the answer taken back", asked)
			}
			pressUndo(t, a, e)
			wantSamePicture(t, w, "the held cast taken back", before)
		})
	}
}

// A held action never answered is taken whole, and then what came before it.
func TestAHeldActionIsTakenWholeAndThenWhatCameBefore(t *testing.T) {
	t.Parallel()
	for _, answered := range []bool{false, true} {
		a, e := counterFight(t)
		hp := byLabel(t, a.get(t, a.master), "Mago Sombrio").GetHitPointsCurrent()
		if _, err := a.adjustHP(t, e, "Mago Sombrio", damageHP(1)); err != nil {
			t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
		}
		heldMissile(1)(t, a, e)
		if answered {
			a.mustAnswer(t, a.ana, e, a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId(), passAnswer)
			pressUndo(t, a, e)
		}
		pressUndo(t, a, e)
		if n := a.countOf(t, `SELECT count(*) FROM reaction_holds WHERE encounter_id = $1`, e.GetId()); n != 0 {
			t.Errorf("answered %v: %d hold(s) left, want none", answered, n)
		}
		if n := a.countOf(t, `SELECT count(*) FROM reaction_windows WHERE encounter_id = $1`, e.GetId()); n != 0 {
			t.Errorf("answered %v: %d window(s) left, want none", answered, n)
		}
		pressUndo(t, a, e)
		if got := byLabel(t, a.get(t, a.master), "Mago Sombrio").GetHitPointsCurrent(); got != hp {
			t.Errorf("answered %v: hit points = %d, want %d", answered, got, hp)
		}
	}
}

// twoMagesFight has two Mages that may counter Pensantus's cast.
func twoMagesFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newCasters(t)
	e := a.monsterSetup(t, false)
	a.h.roller.queue(1, 1)
	a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) { r.CreatureKey, r.Count = mageKey, 2 })
	for label, sq := range map[string][2]int32{"Toren": {6, 5}, "Pensantus": {5, 5}, "Brisa": {5, 6}, "Goblin": {12, 8}, "Mago 1": {7, 5}, "Mago 2": {7, 6}} {
		if _, err := a.master.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(), Col: sq[0], Row: sq[1],
		})); err != nil {
			t.Fatalf("MoveCombatant(%s) error = %v", label, err)
		}
	}
	for _, shown := range []string{"Mago 1", "Mago 2", "Goblin"} {
		if _, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, shown), IdempotencyKey: newKey(), Hidden: false,
		})); err != nil {
			t.Fatalf("SetCombatantHidden(%s) error = %v", shown, err)
		}
	}
	e = a.begin(t, e)
	a.pensantusTurn(t, e)
	return a, e
}

func TestEachPressTakesOneCounterspellAnswerOfAHeldActionNewestFirst(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		answers []func(*playv1.AnswerReactionRequest) // in the windows' order
	}{
		{"one passes, the other counters", []func(*playv1.AnswerReactionRequest){passAnswer, useAnswer(3)}},
		{"both pass", []func(*playv1.AnswerReactionRequest){passAnswer, passAnswer}},
		{"the first counters and closes the other", []func(*playv1.AnswerReactionRequest){useAnswer(3)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, e := twoMagesFight(t)
			anEarlierLine(t, a, e)
			w := newUndoWatch(t, a)
			before := w.picture(t)
			heldOwnMissile(t, a, e)
			var at [][]string
			for _, answer := range tt.answers {
				at = append(at, w.picture(t))
				a.mustAnswer(t, a.master, e, a.windows(t, a.master)[0].GetId(), answer)
			}
			for i := len(at) - 1; i >= 0; i-- {
				pressUndo(t, a, e)
				wantSamePicture(t, w, "an answer taken back", at[i])
			}
			pressUndo(t, a, e)
			wantSamePicture(t, w, "the held cast taken back", before)
		})
	}
}

// A rogue of level 20 who is also a wizard: the failed check asks for Stroke of Luck, and the undo gives the use back.
// CreateCharacter refuses the multiclass, so the sheet is the rogue's rewritten.
func TestTheUndoOfACounterspellWithStrokeOfLuckGivesTheUseBack(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		scores := &rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 10}
		a.toren = a.caio.hero(t, a.campaignID, "Pipo", "class:rogue", "race:human", 20, scores, []string{rapier}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, scores, []string{battleaxe}, nil)
		a.bri = a.bia.hero(t, a.campaignID, "Orla", "class:fighter", "race:human", 2, scores, []string{battleaxe}, nil)
		if _, err := a.h.pool.Exec(t.Context(), `
			UPDATE characters SET sheet = sheet || jsonb_build_object('full', (sheet -> 'full')
				|| jsonb_build_object(
					'classes', (sheet #> '{full,classes}') || '[{"level": 5, "class_key": "class:wizard"}]'::jsonb,
					'known_spell_keys', '["spell:counterspell"]'::jsonb,
					'prepared_spell_keys', '["spell:counterspell"]'::jsonb))
			WHERE id = $1`, a.toren.GetId()); err != nil {
			t.Fatalf("make the multiclass sheet: %v", err)
		}
	})
	id := a.master.bossCaster(t, a.campaignID, "Mago Sombrio", 7, []string{fireBolt}, []string{magicMissileSpell, "spell:fireball"}, []string{magicMissileSpell, "spell:fireball"})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: id}}, npcRolls: []int{20}, reveal: []string{"Mago Sombrio"},
		at:      map[string][2]int32{"Mago Sombrio": {2, 5}, "Pipo": {5, 5}, "Toren": {6, 5}, "Orla": {5, 6}},
		players: map[string]int32{"Pipo": 10, "Toren": 9, "Orla": 8},
	})
	anEarlierLine(t, a, e)
	w := newUndoWatch(t, a)
	heldMissile(4)(t, a, e)
	asked := w.picture(t)
	held := a.mustAnswer(t, a.caio, e, a.windowOf(t, a.caio, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId(), counterspellTypedAnswer(9))
	if _, err := a.answerHeldRoll(t, a.caio, held.GetHeldRollOffer().GetHoldId(), strokeAnswer(true)); err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	pressUndo(t, a, e)
	if used := a.strokeUsed(t); used != 0 {
		t.Errorf("stroke_of_luck used = %d, want the use back", used)
	}
	wantSamePicture(t, w, "the answer taken back", asked)
}

// A pass that lets a held action go on is undone, and the action is held again.
func TestAPassThatLetsAHeldActionGoOnIsUndoneAndTheActionIsHeldAgain(t *testing.T) {
	t.Parallel()
	damageRoll := func(build func(*testing.T, *armed) *charactersv1.Character, key string, roll func(*playv1.RollAttackRequest)) func(*testing.T) (*armed, *playv1.Encounter, func()) {
		return func(t *testing.T) (*armed, *playv1.Encounter, func()) {
			t.Helper()
			a, e := reactorFight(t, build)
			hit := a.mustAttack(t, a.master, e, "Goblin", key, "Reator", roll)
			return a, e, func() { a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(6)) }
		}
	}
	for _, tt := range []struct {
		name string
		kind playv1.ReactionKind
		// hold makes the fight ready and returns what makes the held call.
		hold func(*testing.T) (*armed, *playv1.Encounter, func())
		who  func(*armed) *user
	}{
		{"Uncanny Dodge", playv1.ReactionKind_REACTION_KIND_UNCANNY_DODGE, damageRoll(rogueFive, sword, d20(15)), func(a *armed) *user { return a.ana }},
		{"Deflect Missiles", playv1.ReactionKind_REACTION_KIND_DEFLECT_MISSILES, damageRoll(monkThree, shortBow, disadvantage(15)), func(a *armed) *user { return a.ana }},
		{"Protection", playv1.ReactionKind_REACTION_KIND_PROTECTION, func(t *testing.T) (*armed, *playv1.Encounter, func()) {
			t.Helper()
			a, e := bearerFight(t)
			return a, e, func() { a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(15)) }
		}, func(a *armed) *user { return a.caio }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, e, hold := tt.hold(t)
			w := newUndoWatch(t, a)
			before := w.picture(t)
			hold()
			asked := w.picture(t)
			for range 2 {
				a.mustAnswer(t, tt.who(a), e, a.windowOf(t, tt.who(a), tt.kind).GetId(), passAnswer)
				pressUndo(t, a, e)
				wantSamePicture(t, w, "the pass taken back", asked)
			}
			pressUndo(t, a, e)
			wantSamePicture(t, w, "the held roll taken back", before)
		})
	}
}

// The answers with no undo of their own that release a held action close the chain, as before.
func TestAUseThatReleasesAHeldActionAndHasNoUndoLeavesNothingToUndo(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		build func(*testing.T, *armed) *charactersv1.Character
		key   string
		roll  func(*playv1.RollAttackRequest)
		kind  playv1.ReactionKind
		die   int
		keep  bool // the second step of Deflect Missiles
	}{
		"Uncanny Dodge":                  {rogueFive, sword, d20(15), playv1.ReactionKind_REACTION_KIND_UNCANNY_DODGE, 0, false},
		"Deflect Missiles":               {monkThree, shortBow, disadvantage(15), playv1.ReactionKind_REACTION_KIND_DEFLECT_MISSILES, 1, false},
		"Deflect Missiles, missile kept": {monkThree, shortBow, disadvantage(15), playv1.ReactionKind_REACTION_KIND_DEFLECT_MISSILES, 10, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := reactorFight(t, tt.build)
			hit := a.mustAttack(t, a.master, e, "Goblin", tt.key, "Reator", tt.roll)
			a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(6))
			if tt.die > 0 {
				a.h.roller.queue(tt.die)
			}
			use := useAnswer(0)
			if tt.die > 0 {
				use = func(r *playv1.AnswerReactionRequest) {
					useAnswer(0)(r)
					r.Roll = &playv1.AnswerReactionRequest_RollInApp{RollInApp: true}
				}
			}
			window := a.windowOf(t, a.ana, tt.kind).GetId()
			a.mustAnswer(t, a.ana, e, window, use)
			if tt.keep {
				a.mustAnswer(t, a.ana, e, window, passAnswer)
			}
			if id := a.log(t, a.master, e).GetUndoableEventId(); id != "" {
				t.Errorf("the log offers the undo of %s, want nothing", id)
			}
		})
	}
}

// A held cast whose target left is dropped by the pass: the undo takes the pass back and the cast waits again.
func TestAHeldActionThatWasDroppedIsHeldAgain(t *testing.T) {
	t.Parallel()
	a, e := mageTurnFight(t)
	anEarlierLine(t, a, e)
	w := newUndoWatch(t, a)
	heldOwnMissile(t, a, e)
	if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("RemoveCombatant(Goblin) error = %v", err)
	}
	asked := w.picture(t)
	a.mustAnswer(t, a.master, e, a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId(), passAnswer)
	if n := a.countOf(t, `SELECT count(*) FROM reaction_holds WHERE encounter_id = $1 AND state = 'dropped'`, e.GetId()); n != 1 {
		t.Fatalf("%d dropped hold(s), want one", n)
	}
	pressUndo(t, a, e)
	wantSamePicture(t, w, "the pass taken back", asked)
}

// An answer that stays beside the action it released comes with it: the action is taken alone, and the hold is not
// offered after it.
func TestAHeldActionReleasedByAnAnswerThatStaysWithItIsNotOfferedAgain(t *testing.T) {
	t.Parallel()
	for name, run := range map[string]func(*testing.T) (*armed, *playv1.Encounter, string, func()){
		"Protection": func(t *testing.T) (*armed, *playv1.Encounter, string, func()) {
			t.Helper()
			a, e := bearerFight(t)
			return a, e, "Goblin", func() {
				protectedShieldStrike(t, a, e, func() {})
			}
		},
		"Legendary Resistance": func(t *testing.T) (*armed, *playv1.Encounter, string, func()) {
			t.Helper()
			a, e := resistFight(t, "Draco")
			return a, e, "Goblin", func() {
				a.h.roller.queue(1)
				if _, err := a.holdAt(t, "Draco"); err != nil {
					t.Fatalf("CastSpell() error = %v", err)
				}
				a.mustAnswer(t, a.master, e, a.windowOf(t, a.master, resistKind).GetId(), passAnswer)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, other, strike := run(t)
			hp := byLabel(t, a.get(t, a.master), other).GetHitPointsCurrent()
			if _, err := a.adjustHP(t, e, other, damageHP(1)); err != nil {
				t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
			}
			strike()
			pressUndo(t, a, e) // the released action alone
			pressUndo(t, a, e) // then what came before the hold
			if got := byLabel(t, a.get(t, a.master), other).GetHitPointsCurrent(); got != hp {
				t.Errorf("hit points = %d, want %d", got, hp)
			}
		})
	}
}

func TestTheUndoOfACounterspellPassIsRefusedWhenHitPointsChangedSince(t *testing.T) {
	t.Parallel()
	const aid = "spell:aid"
	party := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 3, abilities(10, 14, 12, 10, 8), nil, []string{fireBolt}, []string{magicMissileSpell}, []string{magicMissileSpell})
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3, abilities(10, 16, 14, 16, 8), []string{maceKey}, []string{sacredFlame}, nil, []string{aid})
	})
	a, e := monsterFightOn(t, party, mageKey, "Mago")
	a.put(t, "Goblin", 6, 6)
	a.passTo(t, e, "Brisa")
	if _, err := a.cast(t, a.bia, e, "Brisa", aid, slotOfLevel(2), a.at(t, "Goblin"), noCastRoll); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	a.mustAnswer(t, a.master, e, a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId(), passAnswer)
	a.execSQL(t, `UPDATE combatants SET hp_current = hp_current - 1 WHERE id = $1`, a.id(t, "Goblin"))
	err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId())
	wantBlockedBy(t, "the undo of the pass", err, blockedUndoTargetChanged)
}

// twoCounterspellersFight has two players who may counter the Mago Sombrio's cast.
func twoCounterspellersFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 5, abilities(10, 14, 12, 10, 8), nil, []string{fireBolt}, []string{counterspellSpell}, []string{counterspellSpell})
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:wizard", "race:human", 5, abilities(10, 16, 14, 10, 8), nil, []string{fireBolt}, []string{counterspellSpell}, []string{counterspellSpell})
	})
	id := a.master.bossCaster(t, a.campaignID, "Mago Sombrio", 7, []string{fireBolt}, []string{magicMissileSpell}, []string{magicMissileSpell})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: id}}, npcRolls: []int{20}, reveal: []string{"Mago Sombrio"},
		at:      map[string][2]int32{"Mago Sombrio": {2, 5}, "Pensantus": {5, 5}, "Toren": {6, 5}, "Brisa": {5, 6}},
		players: map[string]int32{"Pensantus": 10, "Toren": 9, "Brisa": 8},
	})
	return a, e
}

// onePassedOfTwo is the cast both players may counter, with the window that is answered first passed; it returns the
// other player, their window and the undo's expected event.
func onePassedOfTwo(t *testing.T) (a *armed, e *playv1.Encounter, second *user, window, id string) {
	t.Helper()
	a, e = twoCounterspellersFight(t)
	anEarlierLine(t, a, e)
	heldMissile(1)(t, a, e)
	first, second := a.ana, a.bia
	w := a.windowOf(t, first, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	if w == nil || !w.GetAnswerNow() {
		first, second = a.bia, a.ana
		w = a.windowOf(t, first, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	}
	window = a.windowOf(t, second, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId()
	a.mustAnswer(t, first, e, w.GetId(), passAnswer)
	return a, e, second, window, a.log(t, a.master, e).GetUndoableEventId()
}

// atOnce runs the two calls together and returns what each one said.
func atOnce(first, second func() error) (firstErr, secondErr error) {
	var wg sync.WaitGroup
	wg.Go(func() { firstErr = first() })
	wg.Go(func() { secondErr = second() })
	wg.Wait()
	return firstErr, secondErr
}

// wantWaiting checks the action waits exactly while a window is open.
func wantWaiting(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	held := a.countOf(t, `SELECT count(*) FROM reaction_holds WHERE encounter_id = $1 AND state = 'held'`, e.GetId())
	open := a.countOf(t, `SELECT count(*) FROM reaction_windows WHERE encounter_id = $1 AND status = 'open'`, e.GetId())
	if (held == 1) != (open > 0) {
		t.Errorf("held actions = %d, open windows = %d: the action waits exactly while a window is open", held, open)
	}
}

func TestTheUndoOfACounterspellPassBesideTheOtherPlayersAnswer(t *testing.T) {
	t.Parallel()
	a, e, second, window, id := onePassedOfTwo(t)
	undoErr, answerErr := atOnce(
		func() error { return a.undo(t, a.master, e, id) },
		func() error { _, err := a.answerReaction(t, second, e, window, useAnswer(3)); return err },
	)
	if undoErr != nil && (answerErr != nil || connect.CodeOf(undoErr) != connect.CodeAborted) {
		t.Errorf("the undo = %v, the answer = %v; want the undo refused only as aborted, after the answer", undoErr, answerErr)
	}
	wantWaiting(t, a, e)
}

func TestTwoUndosAtOnceOfACounterspellPass(t *testing.T) {
	t.Parallel()
	a, e, _, _, id := onePassedOfTwo(t)
	undo := func() error { return a.undo(t, a.master, e, id) }
	one, other := atOnce(undo, undo)
	if (one == nil) == (other == nil) || connect.CodeOf(cmp.Or(one, other)) != connect.CodeAborted {
		t.Errorf("two undos: errors %v and %v, want one refused as aborted", one, other)
	}
	wantWaiting(t, a, e)
}

// Another player reads nothing of a hidden NPC's Counterspell, after it or after its undo (RN-10).
func TestAnotherPlayerReadsNothingOfAHiddenCounterspellAndItsUndo(t *testing.T) {
	t.Parallel()
	a, e := mageTurnFight(t)
	if _, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Mago"), IdempotencyKey: newKey(), Hidden: true,
	})); err != nil {
		t.Fatalf("SetCombatantHidden() error = %v", err)
	}
	heldOwnMissile(t, a, e)
	a.mustAnswer(t, a.master, e, a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL).GetId(), useAnswer(3))
	wantNothingOfAPass(t, a, e, "after the Counterspell")
	pressUndo(t, a, e)
	wantNothingOfAPass(t, a, e, "after its undo")
}
