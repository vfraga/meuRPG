package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The save of an effect whose row gives it a condition (Fear: only who does not see the caster
// repeats it) may be left unrolled by whoever rolls it: the player of who saves too.

const fearEffect = "spell:fear"

func skipSave(r *playv1.RollEffectSaveRequest) {
	r.Roll = &playv1.RollEffectSaveRequest_Skip{Skip: true}
}

// endOfTurnSave has the effect on the combatant and ends its turn, which asks the save.
func endOfTurnSave(t *testing.T, key, on string, edit func(*playv1.AddLastingEffectRequest)) (*armed, *playv1.Encounter, *playv1.ReactionWindow) {
	t.Helper()
	a := newCasters(t)
	e := a.closeFight(t)
	rounds := a.rounds(t, 10, on)
	a.mustAddEffect(t, e, key, []string{on}, func(r *playv1.AddLastingEffectRequest) {
		rounds(r)
		if edit != nil {
			edit(r)
		}
	})
	a.passTo(t, e, on)
	if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatalf("the save of %s is not asked of %s", key, on)
	}
	return a, e, w
}

func wantSaveSkipped(t *testing.T, a *armed, e *playv1.Encounter, reader *user, on, key string) {
	t.Helper()
	if cardOf(t, byLabel(t, a.get(t, a.master), on), key) == nil {
		t.Error("the skipped save ended the effect")
	}
	if a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE) != nil {
		t.Error("the window is still open after the skip")
	}
	for _, l := range logEntries(a.log(t, reader, e)) {
		if l.GetEffect().GetChange() == playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_SAVE_SKIPPED {
			return
		}
	}
	t.Error("the log has no line for the skipped save")
}

func TestThePlayerLeavesTheSaveOfFearUnrolled(t *testing.T) {
	t.Parallel()
	a, e, w := endOfTurnSave(t, fearEffect, "Toren", nil)
	res, err := a.rollEffectSave(t, a.caio, e, w.GetId(), skipSave)
	if err != nil {
		t.Fatalf("RollEffectSave(skip) error = %v", err)
	}
	if r := res.GetResult(); !r.GetSkipped() || r.GetSaved() || r.GetD20() != 0 || r.Dc != nil || r.GetEffectEnded() {
		t.Errorf("the player's skipped result = %v, want skipped with no d20, no DC and the effect kept", r)
	}
	wantSaveSkipped(t, a, e, a.caio, "Toren", fearEffect)
}

func TestTheMasterLeavesTheSaveOfFearUnrolledForACreature(t *testing.T) {
	t.Parallel()
	a, e, w := endOfTurnSave(t, fearEffect, "Goblin", nil)
	res, err := a.rollEffectSave(t, a.master, e, w.GetId(), skipSave)
	if err != nil || !res.GetResult().GetSkipped() {
		t.Fatalf("RollEffectSave(skip) = %v, %v; want skipped", res, err)
	}
	wantSaveSkipped(t, a, e, a.master, "Goblin", fearEffect)
}

// The refusal of a skip is the one of a window the player may not answer, so it tells nothing.
func TestAPlayerMayNotSkipASaveTheRuleDoesNotLetThem(t *testing.T) {
	t.Parallel()
	hidden := func(r *playv1.AddLastingEffectRequest) { r.PlayerVisible = new(false) }
	for _, tc := range []struct {
		name, key string
		edit      func(*playv1.AddLastingEffectRequest)
		stranger  bool
	}{
		{"an effect with no note", holdPerson, nil, false},
		{"Fear the master hides", fearEffect, hidden, false},
		{"a stranger on Fear", fearEffect, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e, w := endOfTurnSave(t, tc.key, "Toren", tc.edit)
			who := a.caio
			if tc.stranger {
				who = a.ana
			}
			_, err := a.rollEffectSave(t, who, e, w.GetId(), skipSave)
			wantEffectSaveRefusal(t, tc.name, err, connect.CodePermissionDenied, "you cannot answer this reaction")
			if a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE) == nil {
				t.Error("the refused skip closed the window")
			}
		})
	}
}

func TestAPlayerMayNotSkipASaveOfFearLeftToTheMaster(t *testing.T) {
	t.Parallel()
	a, e, w := endOfTurnSave(t, fearEffect, "Toren", nil)
	if _, err := a.rollEffectSave(t, a.caio, e, w.GetId(), func(r *playv1.RollEffectSaveRequest) {
		r.Roll = &playv1.RollEffectSaveRequest_DelegateToMaster{DelegateToMaster: true}
	}); err != nil {
		t.Fatalf("RollEffectSave(delegate) error = %v", err)
	}
	for who, want := range map[*user]bool{a.master: true, a.caio: false} {
		p := a.windowOf(t, who, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE).GetEffectSave()
		if p.GetSkippable() != want || p.GetSkipByRule() != want {
			t.Errorf("a handed save: skippable, skip_by_rule = %v, %v; want both %v (master %v)", p.GetSkippable(), p.GetSkipByRule(), want, who == a.master)
		}
	}
	_, err := a.rollEffectSave(t, a.caio, e, w.GetId(), skipSave)
	wantEffectSaveRefusal(t, "a skip of a handed save", err, connect.CodePermissionDenied, "you cannot answer this reaction")
}

func TestThePromptSaysWhoMayLeaveTheSaveUnrolled(t *testing.T) {
	t.Parallel()
	hidden := func(r *playv1.AddLastingEffectRequest) { r.PlayerVisible = new(false) }
	for _, tc := range []struct {
		name, key      string
		edit           func(*playv1.AddLastingEffectRequest)
		master, player [2]bool // skippable, skip_by_rule
	}{
		{"Fear", fearEffect, nil, [2]bool{true, true}, [2]bool{true, true}},
		{"Hold Person", holdPerson, nil, [2]bool{true, false}, [2]bool{false, false}},
		{"Fear the master hides", fearEffect, hidden, [2]bool{true, true}, [2]bool{false, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _, _ := endOfTurnSave(t, tc.key, "Toren", tc.edit)
			for who, want := range map[*user][2]bool{a.master: tc.master, a.caio: tc.player} {
				p := a.windowOf(t, who, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE).GetEffectSave()
				if got := [2]bool{p.GetSkippable(), p.GetSkipByRule()}; got != want {
					t.Errorf("skippable, skip_by_rule = %v, want %v (master %v)", got, want, who == a.master)
				}
			}
		})
	}
}

// The undo takes a player's skip back as it does the master's.
func TestTheUndoTreatsAPlayersSkipAsTheMasters(t *testing.T) {
	t.Parallel()
	after := func(byPlayer bool) (undone, open bool) {
		a, e, w := endOfTurnSave(t, fearEffect, "Toren", nil)
		who := a.master
		if byPlayer {
			who = a.caio
		}
		if _, err := a.rollEffectSave(t, who, e, w.GetId(), skipSave); err != nil {
			t.Fatalf("RollEffectSave(skip) error = %v", err)
		}
		err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId())
		return err == nil, a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE) != nil
	}
	masterUndone, masterOpen := after(false)
	playerUndone, playerOpen := after(true)
	if masterUndone != playerUndone || masterOpen != playerOpen {
		t.Errorf("after the player's skip: undone %v, window open %v; after the master's: %v, %v", playerUndone, playerOpen, masterUndone, masterOpen)
	}
}

// fearHold is effectHold with Fear: Toren's player rolls the save and the roll waits for a question.
func fearHold(t *testing.T, die, spent bool) *savedHold {
	t.Helper()
	a := fighterTable(t, "race:halfling")
	a.setRules(t, showSaveDC)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, fearEffect, []string{"Toren"}, a.rounds(t, 10, "Toren"))
	a.passTo(t, e, "Toren")
	if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	w := a.windowOf(t, a.caio, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	f := favorFightOf(t, a, e)
	// The halfling is Brave, so the save against being frightened takes two typed d20.
	face, second := int32(1), int32(1)
	if die {
		a.giveCombatantDie(t, "Toren", e)
		face, second = 3, 2
	}
	if _, err := a.rollEffectSave(t, a.caio, e, w.GetId(), func(r *playv1.RollEffectSaveRequest) {
		effectSaveFace(face)(r)
		r.SecondD20Face = &second
	}); err != nil {
		t.Fatalf("RollEffectSave(%d, %d) error = %v", face, second, err)
	}
	h := &savedHold{f: f, kind: string(heldEffectSave), who: "Toren", spent: spent, hasDie: die}
	h.keep(t, "Toren", a.toren.GetId())
	return h
}

// A d20 that waits for its question is not thrown away by a skip, which is refused with that question's reason, as a roll is.
func TestAPlayersSkipDoesNotThrowAwayAHeldD20(t *testing.T) {
	t.Parallel()
	for _, k := range heldSaveKinds {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			h := fearHold(t, k.die, k.spent)
			w := h.f.windowOf(t, h.f.caio, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
			_, err := h.f.rollEffectSave(t, h.f.caio, h.f.e, w.GetId(), skipSave)
			want := playv1.ResourceBlockedReason_RESOURCE_BLOCKED_REASON_LUCKY_PENDING
			if k.die {
				want = playv1.ResourceBlockedReason_RESOURCE_BLOCKED_REASON_INSPIRATION_PENDING
			}
			wantCode(t, "a skip over a held d20", err, connect.CodeFailedPrecondition)
			wantResourceBlocked(t, err, want)
			if !h.f.holdExists(t, h.id) {
				t.Error("the held roll went with the refused skip")
			}
		})
	}
}
