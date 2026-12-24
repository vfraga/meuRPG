package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
)

// A rider's one window that holds nothing, opened by the master's late answer to a kept save, takes a second cause. A cause that holds
// makes the window hold; its answer is then everybody's to read (MEURPG_TEST_DATABASE_URL).

// riderSaves is the rider's face in an area on its mount: it stands in the mount's space, so the area reaches it too, and
// shows it to the players: these tests are about the mount's save, so the master hides the rider again (hideGoblin).
const riderSaves = 20

// quietRiderFight is the quiet fight against a hidden vampire that carries a Goblin the players do not see.
func quietRiderFight(t *testing.T, cloudPuts string) (*armed, *cx) {
	t.Helper()
	a, e := quietFightWith(t, vampireKey, cloudPuts, []string{"Draco"}, "Draco")
	a.setHidden(t, e, "Goblin")
	return a, &cx{armed: a, e: a.get(t, a.master)}
}

// drop empties the queue of faces, so that the next roll takes the next face queued.
func (r *scriptedRoller) drop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.faces = nil
}

func (a *armed) seatGoblinOnDraco(t *testing.T) {
	t.Helper()
	a.execSQL(t, `UPDATE combatants SET mounted_on_id = $1 WHERE id = $2`, a.id(t, "Draco"), a.id(t, "Goblin"))
}

func (a *armed) hideGoblin(t *testing.T) {
	t.Helper()
	a.setHidden(t, a.get(t, a.master), "Goblin")
}

// showGoblin lets the players see the rider, which leaves the window as it was opened.
func (a *armed) showGoblin(t *testing.T) {
	t.Helper()
	if _, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: a.campaignID, EncounterId: a.get(t, a.master).GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey(), Hidden: false,
	})); err != nil {
		t.Fatalf("SetCombatantHidden(Goblin) error = %v", err)
	}
}

// wantWait checks whether the players read that the table waits.
func (a *armed) wantWait(t *testing.T, what string, want bool) {
	t.Helper()
	for _, u := range []*user{a.ana, a.caio, a.bia} {
		if got := a.get(t, u).GetReactionWait(); (got != nil) != want {
			t.Errorf("%s: a player reads the wait %v, want one = %v", what, got, want)
		}
	}
}

// wantSaveHolds checks the one open save of a rider in the store: whether it holds. Encounter.mount_save does not say it,
// and the save is no window of the API's list.
func (a *armed) wantSaveHolds(t *testing.T, what string, want bool) {
	t.Helper()
	n := a.count(t, `SELECT count(*) FROM reaction_windows WHERE kind = 'mount_save' AND status = 'open'`)
	quiet := a.count(t, `SELECT count(*) FROM reaction_windows WHERE kind = 'mount_save' AND status = 'open' AND COALESCE((trigger->>'quiet')::bool, false)`)
	if n != 1 || (quiet == 0) != want {
		t.Errorf("%s: %d open saves of which %d hold nothing, want one that holds = %v", what, n, quiet, want)
	}
}

// heardTheCombatChanged runs the write and checks a player's stream heard that the combat changed.
func (a *armed) heardTheCombatChanged(t *testing.T, write func()) {
	t.Helper()
	w := a.ana.watch(t, a.campaignID)
	w.ready(t)
	write()
	if heard := a.streamHeard(t, w); !slices.ContainsFunc(heard, func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetEncounterChanged() != nil }) {
		t.Errorf("the player heard %v, want the combat changed", heard)
	}
}

func TestMountedCombat_ACauseThatHoldsMakesTheRidersQuietSaveHold(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		target  string
		outcome playv1.ShoveOutcome
	}{
		{"the mount pushed", "Draco", playv1.ShoveOutcome_SHOVE_OUTCOME_PUSH},
		{"the rider knocked prone, which changes nothing else of the save", "Goblin", playv1.ShoveOutcome_SHOVE_OUTCOME_PRONE},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, c := quietRiderFight(t, "condition:charmed")
			caster := byLabel(t, a.get(t, a.master), "Pensantus")
			a.put(t, "Draco", caster.GetCol()+1, caster.GetRow())
			a.seatGoblinOnDraco(t)
			a.h.roller.queue(1, riderSaves, 1, 1)
			if _, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", thunderwave, slotOfLevel(1), nil, func(r *playv1.CastSpellRequest) {
				r.Area = &playv1.CastSpellRequest_Direction{Direction: toward(1, 0)}
			}); err != nil {
				t.Fatalf("CastSpell() error = %v", err)
			}
			a.hideGoblin(t)
			a.mustResist(t, a.windowOf(t, a.master, resistKind)) // the failed save stands: the mount is pushed
			a.showGoblin(t)
			a.wantWait(t, "after the answer", false)
			a.wantSaveHolds(t, "after the answer", false)
			if w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_UNSPECIFIED); w != nil || a.mountSaveOf(t, a.master) == nil {
				t.Errorf("the master reads the window %v and the save %v, want the save alone", w, a.mountSaveOf(t, a.master))
			}

			mount := byLabel(t, a.get(t, a.master), "Draco")
			a.passTo(t, a.get(t, a.master), "Toren")
			a.put(t, "Toren", mount.GetCol()-1, mount.GetRow())
			c.refresh(t)
			a.h.roller.drop() // the cast's damage is not rolled yet: its faces are still queued
			a.h.roller.queue(18)
			started := c.mustStart(t, a.caio, func(r *playv1.StartContestRequest) {
				r.InitiatorId, r.TargetId, r.Purpose = c.id(t, "Toren"), c.id(t, tc.target), playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE
			})
			view := c.mustRespond(t, a.master, started.GetContest().GetId(), playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, 2).GetContest()
			a.heardTheCombatChanged(t, func() { c.mustShove(t, a.caio, view.GetId(), tc.outcome) })
			a.wantWait(t, "after the second cause", true)
			a.wantSaveHolds(t, "after the second cause", true)

			e := a.get(t, a.master)
			before := len(logEntries(a.log(t, a.ana, e)))
			if _, err := a.master.combat.RollMountSave(t.Context(), connect.NewRequest(&playv1.RollMountSaveRequest{
				CampaignId: a.campaignID, EncounterId: e.GetId(), RiderId: a.id(t, "Goblin"), IdempotencyKey: newKey(),
				Roll: &playv1.RollMountSaveRequest_D20Face{D20Face: 1},
			})); err != nil {
				t.Fatalf("RollMountSave() error = %v", err)
			}
			if got := len(logEntries(a.log(t, a.ana, e))); got <= before {
				t.Errorf("a player's log = %d entries, want more than %d: the answer is everybody's to read", got, before)
			}
		})
	}
}

func TestMountedCombat_ACauseThatHoldsMakesTheRidersQuietDismountHold(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		cause    func(t *testing.T, a *armed)
		undoable bool
	}{
		{"the mount defeated", func(t *testing.T, a *armed) {
			t.Helper()
			a.heardTheCombatChanged(t, func() {
				if _, err := a.adjustHP(t, a.get(t, a.master), "Draco", damageHP(500)); err != nil {
					t.Fatalf("AdjustCombatantHitPoints(Draco) error = %v", err)
				}
			})
		}, true},
		{"the mount knocked prone again", func(t *testing.T, a *armed) {
			t.Helper()
			a.askDismount(t, "Goblin", mountCauseMountProne)
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _ := quietRiderFight(t, condProne)
			a.seatGoblinOnDraco(t)
			asked := cloudAt(t, a, 10, 5, 1, riderSaves)
			a.hideGoblin(t)
			a.mustResist(t, asked) // the failed save stands: the mount falls prone
			a.showGoblin(t)
			a.wantWait(t, "after the answer", false)
			if w := a.windowOf(t, a.master, reactionDismount); w == nil || !w.GetHoldsNothing() {
				t.Fatalf("window = %v, want a dismount that holds nothing", w)
			}

			tc.cause(t, a)
			a.wantWait(t, "after the second cause", true)
			w := a.windowOf(t, a.master, reactionDismount)
			if w == nil || w.GetHoldsNothing() {
				t.Fatalf("window = %v, want a dismount that holds", w)
			}
			if tc.undoable {
				w = a.undoneAndCausedAgain(t, tc.cause)
			}
			a.passForEverybodyToRead(t, w.GetId())
		})
	}
}

// passForEverybodyToRead lets the dismount window pass and checks a player reads it in the log.
func (a *armed) passForEverybodyToRead(t *testing.T, window string) {
	t.Helper()
	e := a.get(t, a.master)
	before := len(logEntries(a.log(t, a.ana, e)))
	a.mustAnswer(t, a.master, e, window, passAnswer)
	if got := len(logEntries(a.log(t, a.ana, e))); got <= before {
		t.Errorf("a player's log = %d entries, want more than %d: the answer is everybody's to read", got, before)
	}
}

// The defeat that opened a window is found again after every change: it is no second cause.
func TestMountedCombat_TheDefeatOfAMountIsOneCauseOfItsDismount(t *testing.T) {
	t.Parallel()
	c, _ := defeatedMount(t)
	c.markOpenWindowsQuiet(t)
	c.touchCombat(t)
	if w := c.windowOf(t, c.master, reactionDismount); w == nil || !w.GetHoldsNothing() {
		t.Errorf("window = %v after another change, want one that holds nothing", w)
	}
}

// undoneAndCausedAgain takes the second cause back, after which the dismount holds nothing and the defeat is not counted
// any more, and causes it again.
func (a *armed) undoneAndCausedAgain(t *testing.T, cause func(*testing.T, *armed)) *playv1.ReactionWindow {
	t.Helper()
	e := a.get(t, a.master)
	if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	a.wantWait(t, "after the undo", false)
	if w := a.windowOf(t, a.master, reactionDismount); w == nil || !w.GetHoldsNothing() {
		t.Fatalf("window = %v after the undo, want a dismount that holds nothing", w)
	}
	cause(t, a)
	a.wantWait(t, "after the second cause again", true)
	return a.windowOf(t, a.master, reactionDismount)
}

// defeatByLateAnswer defeats the mount in a change that runs as the master's late answer to a kept save of the caster does.
func (a *armed) defeatByLateAnswer(t *testing.T, mount, caster string) {
	t.Helper()
	m := authz.Membership{CampaignID: a.campaignID, UserID: a.master.id, Role: authz.RoleMaster}
	encounterID, mountID, casterID := a.get(t, a.master).GetId(), a.id(t, mount), a.id(t, caster)
	_, err := a.h.svc.write(t.Context(), combatWrite{m: m, key: newKey(), kind: eventConditionsSet, encounterID: encounterID}, func(cx *combatTx) (any, error) {
		cx.lateAnswer, cx.roller = true, casterID
		_, err := cx.tx.Exec(t.Context(), `UPDATE combatants SET defeated = true, hp_current = 0 WHERE id = $1`, mountID)
		return actionEvent{Round: cx.enc.Round}, err
	})
	if err != nil {
		t.Fatalf("write() error = %v", err)
	}
}

// A defeat by a late answer with the rider unseen holds nothing and is counted once; once the mount stands again, its next
// defeat is a new cause.
func TestMountedCombat_AQuietDefeatIsCountedUntilTheMountStandsAgain(t *testing.T) {
	t.Parallel()
	a, _ := quietRiderFight(t, condProne)
	a.seatGoblinOnDraco(t)
	asked := cloudAt(t, a, 10, 5, 1, riderSaves)
	a.hideGoblin(t)
	a.mustResist(t, asked)
	wantQuiet := func(what string, quiet bool) {
		t.Helper()
		if w := a.windowOf(t, a.master, reactionDismount); w == nil || w.GetHoldsNothing() != quiet {
			t.Fatalf("%s: window = %v, want a dismount that holds nothing = %v", what, w, quiet)
		}
	}
	a.defeatByLateAnswer(t, "Draco", "Pensantus")
	wantQuiet("after the defeat", true)
	a.showGoblin(t)
	wantQuiet("after another change", true)
	for _, edit := range []func(*playv1.AdjustCombatantHitPointsRequest){healHP(10), damageHP(500)} {
		if _, err := a.adjustHP(t, a.get(t, a.master), "Draco", edit); err != nil {
			t.Fatalf("AdjustCombatantHitPoints(Draco) error = %v", err)
		}
	}
	wantQuiet("after the mount stood and fell again", false)
}

// A rider's save that holds nothing is the master's alone: its player reads no Encounter.mount_save and is answered as with no
// save at all.
func TestMountedCombat_ARidersSaveThatHoldsNothingIsTheMastersAlone(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	c.mountedWave(t)
	c.wave(t)
	c.markOpenWindowsQuiet(t)
	if got := c.mountSaveOf(t, c.caio); got != nil {
		t.Errorf("the rider's player reads %v, want no save", got)
	}
	if got := c.mountSaveOf(t, c.master); got.GetRiderId() != c.id(t, "Toren") {
		t.Errorf("the master reads %v, want the save of Toren", got)
	}
	if _, err := c.rollSave(t, c.caio, "Toren", saveFace(20)); err == nil || err.Error() != errNotYourTurnToAnswer().Error() {
		t.Errorf("the rider's player rolls: %v, want %v", err, errNotYourTurnToAnswer())
	}
	c.execSQL(t, `UPDATE reaction_windows SET trigger = trigger - 'quiet' WHERE status = 'open'`)
	if got := c.mountSaveOf(t, c.caio); got.GetRiderId() != c.id(t, "Toren") {
		t.Errorf("the rider's player reads %v of a save that holds, want the save of Toren", got)
	}
}

// With two riders' saves open, the master reads the one that holds before one opened earlier that holds nothing.
func TestMountedCombat_TheMasterReadsTheSaveThatHoldsFirst(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	c.mountedWave(t)
	c.sitOn(t, "Brisa", "Capitão Goblin")
	c.askSave(t, "Toren", causePushed)
	c.markOpenWindowsQuiet(t)
	c.askSave(t, "Brisa", causePushed)
	if got := c.mountSaveOf(t, c.master); got.GetRiderId() != c.id(t, "Brisa") {
		t.Errorf("the master reads %v, want the save of Brisa, which holds", got)
	}
}

// The second cause may come from a cast held for Legendary Resistance and replayed: the event of the replayed cast keeps the
// window it made hold, so its undo makes it quiet again.
func TestMountedCombat_TheUndoOfAReplayedCastMakesTheRidersSaveQuietAgain(t *testing.T) {
	t.Parallel()
	a, _ := quietRiderFight(t, "condition:charmed")
	caster := byLabel(t, a.get(t, a.master), "Pensantus")
	a.put(t, "Draco", caster.GetCol()+1, caster.GetRow())
	a.seatGoblinOnDraco(t)
	push := func(hidden bool) {
		t.Helper()
		a.h.roller.drop()
		a.h.roller.queue(1, riderSaves, 1, 1)
		if _, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", thunderwave, slotOfLevel(1), nil, func(r *playv1.CastSpellRequest) {
			r.Area = &playv1.CastSpellRequest_Direction{Direction: toward(1, 0)}
		}); err != nil {
			t.Fatalf("CastSpell() error = %v", err)
		}
		if hidden {
			a.hideGoblin(t)
		}
		a.mustResist(t, a.windowOf(t, a.master, resistKind)) // the failed save stands
	}
	push(true)
	a.wantSaveHolds(t, "after the first cast", false)

	a.showGoblin(t)
	if _, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: a.campaignID, EncounterId: a.get(t, a.master).GetId(), CombatantId: a.id(t, "Draco"), IdempotencyKey: newKey(), Hidden: false,
	})); err != nil {
		t.Fatalf("SetCombatantHidden(Draco) error = %v", err)
	}
	a.passTo(t, a.get(t, a.master), "Toren")
	a.passTo(t, a.get(t, a.master), "Pensantus")
	mount := byLabel(t, a.get(t, a.master), "Draco")
	a.put(t, "Pensantus", mount.GetCol()-1, mount.GetRow())
	push(false)
	a.wantSaveHolds(t, "after the replayed cast", true)

	e := a.get(t, a.master)
	if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	a.wantSaveHolds(t, "after the undo", false)
}
