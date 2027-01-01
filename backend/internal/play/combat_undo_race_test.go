package play

import (
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/dbtest"
)

// The master's undo beside another call, the two let go at once: every write takes the session's row first, so the end is
// one of the two orders, whole. Each row runs some rounds, each in a fight of its own, and logs which order each took.
// These tests need the database; nothing reads a PostgreSQL view, so they run on CockroachDB too.

const undoRaceRounds = 10

// undoRace is one round of a row: the two calls, and the check of the end, which says which order the round took.
type undoRace struct {
	undo, other func() error
	check       func(t *testing.T, undoErr, otherErr error) string
}

func (r undoRace) run() (undoErr, otherErr error) {
	start := dbtest.NewBarrier(2)
	var wg sync.WaitGroup
	wg.Go(func() {
		start.Wait()
		undoErr = r.undo()
	})
	wg.Go(func() {
		start.Wait()
		otherErr = r.other()
	})
	wg.Wait()
	return undoErr, otherErr
}

func TestTheMastersUndoBesideAnotherCallEndsInOneOfTheTwoOrders(t *testing.T) {
	t.Parallel()
	for name, build := range map[string]func(t *testing.T) undoRace{
		"two undos under two keys":                   twoUndosOfTwoKeys,
		"the undo of a turn's end and an action":     undoOfAnEndBesideTheNextAction,
		"the same undo sent twice":                   oneUndoSentTwice,
		"the undo of a pass and the answer":          undoOfAPassBesideTheAnswer,
		"the undo of a damage and the concentration": undoOfADamageBesideTheSave,
		"the undo of a damage and the server's pass": undoOfADamageBesideThePass,
		"the undo of a walk and the area's save":     undoOfAWalkBesideTheSave,
		"the undo of a potion and the master's edit": func(t *testing.T) undoRace {
			t.Helper()
			return undoOfAPotionBesideAnEdit(t, true)
		},
		"the undo of a potion and the player's edit": func(t *testing.T) undoRace {
			t.Helper()
			return undoOfAPotionBesideAnEdit(t, false)
		},
		"the undo of a Rebuke's save and a correction": undoOfARebukeBesideACorrection,
		"a removal and a player's answer":              removalBesideTheAnswer,
		"the undo of a removal and a player's answer":  undoOfARemovalBesideTheAnswer,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			orders := map[string]int{}
			for i := range undoRaceRounds {
				t.Run(strconv.Itoa(i), func(t *testing.T) {
					dbtest.PoolSize(t, 2)
					r := build(t)
					undoErr, otherErr := r.run()
					orders[r.check(t, undoErr, otherErr)]++
				})
			}
			t.Logf("the orders over %d rounds: %v", undoRaceRounds, orders)
		})
	}
}

// The master takes back the end of Toren's turn while Ana takes Pensantus's first action.
func undoOfAnEndBesideTheNextAction(t *testing.T) undoRace {
	t.Helper()
	a, e := turnsFight(t)
	w := newUndoWatch(t, a)
	before := w.picture(t)
	a.mustEndTurn(t, a.master, e)
	end := a.log(t, a.master, e).GetUndoableEventId()
	return undoRace{
		undo: func() error { return a.undo(t, a.master, e, end) },
		other: func() error {
			_, err := a.action(t, a.ana, e, "Pensantus", "standard:dodge")
			return err
		},
		check: func(t *testing.T, undoErr, actErr error) string {
			t.Helper()
			if (undoErr == nil) == (actErr == nil) {
				t.Fatalf("the undo = %v and the action = %v, want exactly one applied", undoErr, actErr)
			}
			if undoErr == nil {
				wantSamePicture(t, w, before)
				return "the undo first"
			}
			wantCode(t, "the late undo", undoErr, connect.CodeAborted)
			if got := current(a.get(t, a.master)); got != "Pensantus" {
				t.Errorf("current = %q, want Pensantus's turn to stand", got)
			}
			return "the action first"
		},
	}
}

// wantSamePicture fails unless the combat reads as it did in want.
func wantSamePicture(t *testing.T, w *undoWatch, want []string) {
	t.Helper()
	if d := difference(want, w.picture(t)); len(d) != 0 {
		t.Errorf("the difference from the expected end = %q, want none", d)
	}
}

// twoDamages leaves the Goblin with two damages to undo, and returns the fight as it is between them.
func twoDamages(t *testing.T) (a *armed, e *playv1.Encounter, w *undoWatch, between []string, older, newer string) {
	t.Helper()
	a, e = reactorFight(t, pactWarlock)
	w = newUndoWatch(t, a)
	older = a.damageTheGoblin(t, e)
	between = w.picture(t)
	newer = a.damageTheGoblin(t, e)
	return a, e, w, between, older, newer
}

// wantOneStepBack checks that the newer damage alone was taken back.
func wantOneStepBack(t *testing.T, a *armed, e *playv1.Encounter, w *undoWatch, between []string, older string) {
	t.Helper()
	if got := a.log(t, a.master, e).GetUndoableEventId(); got != older {
		t.Errorf("the undoable event = %q, want the older damage %q", got, older)
	}
	wantSamePicture(t, w, between)
}

func twoUndosOfTwoKeys(t *testing.T) undoRace {
	t.Helper()
	a, e, w, between, older, newer := twoDamages(t)
	undo := func() error { return a.undo(t, a.master, e, newer) }
	return undoRace{undo: undo, other: undo, check: func(t *testing.T, first, second error) string {
		t.Helper()
		order, lost := "the first call won", second
		if first != nil {
			order, lost = "the second call won", first
		}
		if (first == nil) == (second == nil) || connect.CodeOf(lost) != connect.CodeAborted {
			t.Fatalf("the undos = %v and %v, want one applied and one aborted", first, second)
		}
		wantOneStepBack(t, a, e, w, between, older)
		return order
	}}
}

func oneUndoSentTwice(t *testing.T) undoRace {
	t.Helper()
	a, e, w, between, older, newer := twoDamages(t)
	req := &playv1.UndoLastActionRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), ExpectedEventId: newer, IdempotencyKey: newKey()}
	undo := func() error {
		_, err := a.master.combat.UndoLastAction(t.Context(), connect.NewRequest(req))
		return err
	}
	return undoRace{undo: undo, other: undo, check: func(t *testing.T, first, second error) string {
		t.Helper()
		if first != nil || second != nil {
			t.Fatalf("the undos = %v and %v, want both to succeed", first, second)
		}
		wantOneStepBack(t, a, e, w, between, older)
		return "one key, the orders read the same"
	}}
}

// The master passed Pensantus's Shield for Ana, who answers it while the master takes the pass back.
func undoOfAPassBesideTheAnswer(t *testing.T) undoRace {
	t.Helper()
	a, e := casterFight(t)
	w := newUndoWatch(t, a)
	passer, window := shieldStrike(true)(t, a, e, func() {})
	asked := w.picture(t)
	a.mustAnswer(t, passer, e, window, passAnswer)
	pass := a.log(t, a.master, e).GetUndoableEventId()
	return undoRace{
		undo: func() error { return a.undo(t, a.master, e, pass) },
		other: func() error {
			_, err := a.answerReaction(t, a.ana, e, window, useAnswer(1))
			return err
		},
		check: func(t *testing.T, undoErr, answerErr error) string {
			t.Helper()
			if undoErr != nil {
				t.Fatalf("the undo of the pass = %v, want it applied", undoErr)
			}
			if answerErr != nil { // late: the pass still stood
				wantEncounterBlocked(t, answerErr, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_ALREADY_ANSWERED)
				wantSamePicture(t, w, asked)
				return "the answer first"
			}
			if ws, used := a.windows(t, a.master), usedSlots(a.vitals(t, a.pens), 1); len(ws) != 0 || used != 1 {
				t.Errorf("after the answer: windows %v and %d slots used, want none and 1", ws, used)
			}
			return "the undo first"
		},
	}
}

// The Goblin's damage asked Reator's concentration save; Ana answers it while the master takes the damage back.
func undoOfADamageBesideTheSave(t *testing.T) undoRace {
	t.Helper()
	a, e := reactorFight(t, pactWarlock)
	a.concentrate(t, "Reator", webSpell)
	newUndoWatch(t, a)
	full := a.vitals(t, a.pens).GetHitPointsCurrent()
	rebukeStrike(t, a, e, func() {})
	save := a.windowOf(t, a.ana, concentrationSaveKind)
	if save == nil {
		t.Fatal("the damage asks no concentration save")
	}
	damage := a.log(t, a.master, e).GetUndoableEventId()
	hurt := a.vitals(t, a.pens).GetHitPointsCurrent()
	return undoRace{
		undo: func() error { return a.undo(t, a.master, e, damage) },
		other: func() error {
			_, err := a.resolveConcentration(t, a.ana, e, save.GetId(), concentrationFace(20))
			return err
		},
		check: func(t *testing.T, undoErr, saveErr error) string {
			t.Helper()
			order, wantHP, rebuke := "the save first", hurt, true
			if saveErr != nil { // late: the damage that asked it is gone
				wantEncounterBlocked(t, saveErr, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN_TO_ANSWER)
				order, wantHP, rebuke = "the undo first", full, false
				if undoErr != nil {
					t.Fatalf("the undo = %v, want it applied", undoErr)
				}
			} else if connect.CodeOf(undoErr) != connect.CodeAborted {
				t.Fatalf("the undo after the save = %v, want aborted", undoErr)
			}
			if hp := a.vitals(t, a.pens).GetHitPointsCurrent(); hp != wantHP {
				t.Errorf("%s: Reator has %d hit points, want %d", order, hp, wantHP)
			}
			asks := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_HELLISH_REBUKE) != nil
			if a.windowOf(t, a.master, concentrationSaveKind) != nil || asks != rebuke {
				t.Errorf("%s: windows = %v, want no save and a Rebuke = %v", order, a.windows(t, a.master), rebuke)
			}
			if a.concentrationAs(t, a.master, "Reator") == "" {
				t.Errorf("%s: Reator lost the concentration", order)
			}
			return order
		},
	}
}

// The Goblin's damage asked Ana's Hellish Rebuke; her time is over, and the server passes it while the master takes the
// damage back.
func undoOfADamageBesideThePass(t *testing.T) undoRace {
	t.Helper()
	a, e := reactorFight(t, pactWarlock)
	full := a.vitals(t, a.pens).GetHitPointsCurrent()
	rebukeStrike(t, a, e, func() {})
	damage := a.log(t, a.master, e).GetUndoableEventId()
	hurt := a.vitals(t, a.pens).GetHitPointsCurrent()
	logged := loudLog(a.h)
	gate := &passGate{s: a.h.svc, campaignID: a.campaignID, since: a.h.clock.Now()}
	a.h.clock.advance(time.Minute)
	return undoRace{
		undo: func() error { return a.undo(t, a.master, e, damage) },
		other: func() error {
			gate.look(t.Context())
			return nil
		},
		check: func(t *testing.T, undoErr, _ error) string {
			t.Helper()
			order, wantHP, wantPasses := "the undo first", full, 0
			if undoErr != nil {
				wantCode(t, "the late undo", undoErr, connect.CodeAborted)
				order, wantHP, wantPasses = "the pass first", hurt, 1
			}
			passes := a.countOf(t, `SELECT count(*) FROM session_events WHERE kind = $1`, eventReactionDeclined)
			if hp := a.vitals(t, a.pens).GetHitPointsCurrent(); hp != wantHP || passes != wantPasses {
				t.Errorf("%s: Reator has %d hit points and %d passes are written, want %d and %d", order, hp, passes, wantHP, wantPasses)
			}
			if n := a.unpassed(t); n != 0 {
				t.Errorf("%s: %d wait(s) left, want none", order, n)
			}
			if got := logged(); got != "" {
				t.Errorf("%s: logged above DEBUG:\n%s", order, got)
			}
			return order
		},
	}
}

// Toren walked into the web; his player rolls the save while the master takes the walk back. The answer goes with the walk.
func undoOfAWalkBesideTheSave(t *testing.T) undoRace {
	t.Helper()
	c, start := webWalkCave(t)
	c.thinWeb(t)
	c.passTo(t, start, "Toren")
	w := newUndoWatch(t, c.armed)
	before := w.picture(t)
	c.walk(t, c.caio, "Toren", 17, 7)
	save := c.torenSave(t)
	if save == nil {
		t.Fatal("the walk asks no save")
	}
	e := c.get(t, c.master)
	walk := c.log(t, c.master, e).GetUndoableEventId()
	return undoRace{
		undo: func() error { return c.undo(t, c.master, e, walk) },
		other: func() error {
			_, err := c.rollEffectSave(t, c.caio, e, save.GetId(), effectSaveFace(1))
			return err
		},
		check: func(t *testing.T, undoErr, saveErr error) string {
			t.Helper()
			if undoErr != nil {
				t.Fatalf("the undo of the walk = %v, want it applied", undoErr)
			}
			order := "the save first"
			if saveErr != nil { // late: the question went with the walk
				order = "the undo first"
				wantCode(t, "the late save", saveErr, connect.CodePermissionDenied)
			}
			after := w.picture(t)
			if left := withoutAnsweredWindows(difference(before, after), after); len(left) != 0 {
				t.Errorf("%s: the difference from before the walk = %q, want none", order, left)
			}
			if ws := c.windows(t, c.master); len(ws) != 0 {
				t.Errorf("%s: the master reads the questions %v", order, ws)
			}
			return order
		},
	}
}

// Toren drank a potion; his sheet is saved, under the revision read before, while the master takes the use back. The sheet
// is locked in a session (RN-01), so the player's save is always refused and only the master's can go through.
func undoOfAPotionBesideAnEdit(t *testing.T, byMaster bool) undoRace {
	t.Helper()
	const renamed = "Toren Ferreiro"
	f := newPotionFight(t, potionCommon)
	f.hurt(t, f.toren, 1)
	f.mustUse(t, f.caio, f.toren, potionCommon)
	use := f.lastEventID(t, f.e)
	editor := f.caio
	if byMaster {
		editor = f.master
	}
	sheet := f.sheetOf(t, f.toren)
	edit := &charactersv1.UpdateCharacterRequest{
		CampaignId: f.campaignID, CharacterId: f.toren.GetId(), Revision: sheet.GetRevision(), Name: renamed, Sheet: sheet.GetSheet(),
	}
	return undoRace{
		undo: func() error { return f.undo(t, f.master, f.e, use) },
		other: func() error {
			_, err := editor.characters.UpdateCharacter(t.Context(), connect.NewRequest(edit))
			return err
		},
		check: func(t *testing.T, undoErr, editErr error) string {
			t.Helper()
			if undoErr != nil {
				t.Fatalf("the undo of the use = %v, want it applied", undoErr)
			}
			order := wantEditRefusal(t, byMaster, editErr)
			hp, items := f.vitals(t, f.toren).GetHitPointsCurrent(), f.magicItems(t, f.toren)
			if hp != 1 || len(items) != 1 || !f.holds(t, f.toren, potionCommon) {
				t.Errorf("%s: %d hit points and the sheet %v, want 1 and the potion once", order, hp, items)
			}
			if got := f.sheetOf(t, f.toren).GetName(); (got == renamed) != (editErr == nil) {
				t.Errorf("%s: the name = %q after the edit = %v", order, got, editErr)
			}
			return order
		},
	}
}

// wantEditRefusal checks what the edit that lost may answer, and says the order.
func wantEditRefusal(t *testing.T, byMaster bool, editErr error) string {
	t.Helper()
	if !byMaster {
		wantCode(t, "the player's edit", editErr, connect.CodeFailedPrecondition)
		return "refused in either order"
	}
	if editErr == nil {
		return "the edit first"
	}
	wantCode(t, "the edit of a sheet the undo changed", editErr, connect.CodeAborted)
	return "the undo first"
}

// sheetOf is the character as the master reads it now.
func (s *stocked) sheetOf(t *testing.T, c *charactersv1.Character) *charactersv1.Character {
	t.Helper()
	res, err := s.master.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: s.campaignID, CharacterId: c.GetId()}))
	if err != nil {
		t.Fatalf("GetCharacter() error = %v", err)
	}
	return res.Msg.GetCharacter()
}

// The master typed the Goblin's save against the Rebuke, and takes it back while correcting the Goblin's hit points.
func undoOfARebukeBesideACorrection(t *testing.T) undoRace {
	t.Helper()
	a, e := rebukeCast(t)
	window := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_HELLISH_REBUKE).GetId()
	full, _, _ := a.hp(t, "Goblin")
	a.h.roller.queue(1, 1, 1)
	a.mustAnswer(t, a.master, e, window, typedAnswer(1))
	burnt, _, _ := a.hp(t, "Goblin")
	save := a.log(t, a.master, e).GetUndoableEventId()
	correction := &playv1.AdjustCombatantHitPointsRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey()}
	damageHP(1)(correction)
	return undoRace{
		undo: func() error { return a.undo(t, a.master, e, save) },
		other: func() error {
			_, err := a.master.combat.AdjustCombatantHitPoints(t.Context(), connect.NewRequest(correction))
			return err
		},
		check: func(t *testing.T, undoErr, adjustErr error) string {
			t.Helper()
			if adjustErr != nil {
				t.Fatalf("the correction = %v, want it applied", adjustErr)
			}
			order, wantHP, wantFires := "the undo first", full-1, 0
			if undoErr != nil {
				wantCode(t, "the late undo", undoErr, connect.CodeAborted)
				order, wantHP, wantFires = "the correction first", burnt-1, 1
			}
			fires := a.countOf(t, `SELECT count(*) FROM pending_damages WHERE encounter_id = $1 AND attack_key = $2`, e.GetId(), spellHellishRebuke)
			if hp, _, _ := a.hp(t, "Goblin"); hp != wantHP || fires != wantFires {
				t.Errorf("%s: the Goblin has %d hit points and %d fires, want %d and %d", order, hp, fires, wantHP, wantFires)
			}
			asks := slices.ContainsFunc(a.windows(t, a.master), func(w *playv1.ReactionWindow) bool {
				return w.GetKind() == playv1.ReactionKind_REACTION_KIND_HELLISH_REBUKE && w.GetSecondStep()
			})
			if asks != (undoErr == nil) {
				t.Errorf("%s: the Goblin's save asked = %v", order, asks)
			}
			return order
		},
	}
}

// rebukeAsked is the reactor fight with the Goblin's damage on Reator applied and Ana's Hellish Rebuke against it asked.
func rebukeAsked(t *testing.T) (a *armed, e *playv1.Encounter, w *undoWatch, window string) {
	t.Helper()
	a, e = reactorFight(t, pactWarlock)
	w = newUndoWatch(t, a)
	_, window = rebukeStrike(t, a, e, func() {})
	return a, e, w, window
}

// wantNoServerError fails when a call that lost a race ends as a fault of the server.
func wantNoServerError(t *testing.T, call string, err error) {
	t.Helper()
	if code := connect.CodeOf(err); code == connect.CodeInternal || code == connect.CodeUnknown {
		t.Errorf("%s = %v, want a refusal", call, err)
	}
}

// wantGoblinBack checks the end of a round in which the Goblin is in the fight, on turn, and the question was answered.
func (a *armed) wantGoblinBack(t *testing.T, when string, hurt int32) {
	t.Helper()
	e := a.get(t, a.master)
	if !slices.Contains(labels(e), "Goblin") || current(e) != "Goblin" {
		t.Errorf("%s: combatants %v with %q on turn, want the Goblin back on turn", when, labels(e), current(e))
	}
	if hp, ws := a.vitals(t, a.pens).GetHitPointsCurrent(), a.windows(t, a.master); hp != hurt || len(ws) != 0 {
		t.Errorf("%s: Reator has %d hit points and the windows are %v, want %d and none", when, hp, ws, hurt)
	}
}

// The master takes the Goblin out while Ana passes her Rebuke against it, and then takes the removal back. The first call of
// the row is the removal.
func removalBesideTheAnswer(t *testing.T) undoRace {
	t.Helper()
	a, e, w, window := rebukeAsked(t)
	hurt := a.vitals(t, a.pens).GetHitPointsCurrent()
	asked := w.picture(t)
	req := &playv1.RemoveCombatantRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey()}
	return undoRace{
		undo: func() error {
			_, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(req))
			return err
		},
		other: func() error {
			_, err := a.answerReaction(t, a.ana, e, window, passAnswer)
			return err
		},
		check: func(t *testing.T, removeErr, answerErr error) string {
			t.Helper()
			if removeErr != nil {
				t.Fatalf("the removal = %v, want it applied", removeErr)
			}
			if got, ws := labels(a.get(t, a.master)), a.windows(t, a.master); slices.Contains(got, "Goblin") || len(ws) != 0 {
				t.Errorf("after the removal: combatants %v and windows %v, want no Goblin and no window", got, ws)
			}
			if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
				t.Fatalf("the undo of the removal = %v", err)
			}
			if answerErr != nil { // late: the question left with the Goblin, and comes back with it
				wantNoServerError(t, "the late answer", answerErr)
				wantSamePicture(t, w, asked)
				return "the removal first"
			}
			a.wantGoblinBack(t, "the answer first", hurt)
			return "the answer first"
		},
	}
}

// The master takes the removal of the Goblin back while Ana passes the Rebuke that the undo asks again.
func undoOfARemovalBesideTheAnswer(t *testing.T) undoRace {
	t.Helper()
	a, e, w, window := rebukeAsked(t)
	hurt := a.vitals(t, a.pens).GetHitPointsCurrent()
	asked := w.picture(t)
	a.mustRemove(t, e, "Goblin")
	removal := a.log(t, a.master, e).GetUndoableEventId()
	return undoRace{
		undo: func() error { return a.undo(t, a.master, e, removal) },
		other: func() error {
			_, err := a.answerReaction(t, a.ana, e, window, passAnswer)
			return err
		},
		check: func(t *testing.T, undoErr, answerErr error) string {
			t.Helper()
			if undoErr != nil {
				t.Fatalf("the undo of the removal = %v, want it applied", undoErr)
			}
			if answerErr != nil { // early: the question was still out of the fight
				wantNoServerError(t, "the early answer", answerErr)
				wantSamePicture(t, w, asked)
				return "the answer first"
			}
			a.wantGoblinBack(t, "the undo first", hurt)
			return "the undo first"
		},
	}
}
