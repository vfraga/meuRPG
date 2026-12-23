package play

import (
	"testing"
	"time"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// A d20 already drawn and held for an answer stands: when its character comes to fail the save by itself, no other roll of
// the save records that failure, and the answer settles the d20.

const inspirationPending = playv1.ResourceBlockedReason_RESOURCE_BLOCKED_REASON_INSPIRATION_PENDING

// wantNoHoldOpen checks that no held roll waits for an answer.
func wantNoHoldOpen(t *testing.T, a *armed) {
	t.Helper()
	var n int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM inspiration_holds WHERE answer_key IS NULL`).Scan(&n); err != nil || n != 0 {
		t.Errorf("held rolls open = %d, %v, want none", n, err)
	}
}

// heldScene is a Dexterity save of a scene whose d20 waits for Toren's answer about a Bardic die, with Toren at 0 since.
type heldScene struct {
	a *armed
	// action is the held save, other a second save of the scene that fails by itself too.
	action, other, key string
	hold               string
	dice               int
}

func newHeldScene(t *testing.T) heldScene {
	t.Helper()
	a := newResourceTable(t)
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("GiveBardicInspirationOutside() error = %v", err)
	}
	point, actions := a.h.newScene(a.mapID, "A ponte", true, 1, sceneSpec{"save:dex", new(int32(1))}, sceneSpec{"save:str", new(int32(1))})
	a.openScene(t, point)
	h := heldScene{a: a, action: actions[0], other: actions[1], key: newKey()}
	a.h.roller.queue(7)
	res, err := h.roll(h.key)
	if err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("RollSceneCheck() = %v, %v; want the Bardic die question", res, err)
	}
	h.hold, h.dice = res.GetHeldRollOffer().GetHoldId(), a.h.roller.taken()
	a.correct(t, a.toren, hpIs(0))
	return h
}

func (h heldScene) roll(key string) (*playv1.RollSceneCheckResponse, error) {
	return sceneRollWith(h.a, h.a.caio, h.a.campaignID, h.action, key, &playv1.RollSceneCheckRequest{
		Roll: &playv1.RollSceneCheckRequest_RollInApp{RollInApp: true},
	})
}

func TestZeroHPAHeldSceneSaveRefusesAnotherRoll(t *testing.T) {
	t.Parallel()
	h := newHeldScene(t)
	_, err := h.roll(newKey())
	wantResourceBlocked(t, err, inspirationPending)
	if got := actionView(t, h.a, h.a.caio, h.action).GetAttemptsLeft(); got != 1 || h.a.h.roller.taken() != h.dice {
		t.Errorf("attempts left = %d, dice drawn = %d; want the attempt unspent and no die", got, h.a.h.roller.taken()-h.dice)
	}
}

func TestZeroHPAHeldSceneSaveIsAskedAgainToItsKey(t *testing.T) {
	t.Parallel()
	h := newHeldScene(t)
	res, err := h.roll(h.key)
	if err != nil || res.GetHeldRollOffer().GetHoldId() != h.hold || res.GetRoll() != nil {
		t.Errorf("the retry = %v, %v; want the question %s again", res, err, h.hold)
	}
	if h.a.h.roller.taken() != h.dice {
		t.Error("a die was drawn")
	}
}

func TestZeroHPTheAnswerSettlesAHeldSceneSave(t *testing.T) {
	t.Parallel()
	h := newHeldScene(t)
	// A retry and a new roll come before the answer; neither takes the held d20's place.
	_, _ = h.roll(h.key)
	_, _ = h.roll(newKey())
	if _, err := h.a.answerOutside(t, h.a.caio, h.hold, false, false, 0); err != nil {
		t.Fatalf("AnswerOutsideInspiration() error = %v", err)
	}
	if r := openRollOfToren(t, h.a, h.a.caio); r.GetAutoFailed() || r.GetRoll() == nil || h.a.h.roller.taken() != h.dice {
		t.Errorf("the roll = %v, want the held d20", r)
	}
	wantNoHoldOpen(t, h.a)
}

// heldGroup is a group Strength save whose d20 waits for Toren's answer about a Bardic die, with Toren at 0 since.
type heldGroup struct {
	a          *armed
	check, key string
	hold       string
	dice       int
}

func newHeldGroup(t *testing.T) heldGroup {
	t.Helper()
	a := newResourceTable(t)
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("GiveBardicInspirationOutside() error = %v", err)
	}
	h := heldGroup{a: a, check: strengthGroup(t, a).GetId(), key: newKey()}
	a.h.roller.queue(7)
	res, err := h.roll(t, h.key)
	if err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want the Bardic die question", res, err)
	}
	h.hold, h.dice = res.GetHeldRollOffer().GetHoldId(), a.h.roller.taken()
	a.correct(t, a.toren, hpIs(0))
	return h
}

func (h heldGroup) roll(t *testing.T, key string) (*playv1.RollGroupCheckResponse, error) {
	t.Helper()
	res, err := h.a.caio.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: h.a.campaignID, IdempotencyKey: key, GroupCheckId: h.check, Roll: rollIn(),
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg, nil
}

func (h heldGroup) masterRolls(t *testing.T) error {
	t.Helper()
	_, err := h.a.master.contests.RollForPlayer(t.Context(), connect.NewRequest(&playv1.RollForPlayerRequest{
		CampaignId: h.a.campaignID, IdempotencyKey: newKey(), GroupCheckId: h.check, CharacterId: h.a.toren.GetId(), Roll: rollIn(),
	}))
	return err
}

// wantUnanswered checks that Toren has not answered the check and no die was drawn since the held one.
func (h heldGroup) wantUnanswered(t *testing.T) {
	t.Helper()
	if m := memberOf(h.a.groupView(t, h.a.master), h.a.toren.GetId()); m.GetAnswered() || h.a.h.roller.taken() != h.dice {
		t.Errorf("Toren's row = %v with %d dice, want unanswered and none", m, h.a.h.roller.taken()-h.dice)
	}
}

func TestZeroHPAHeldGroupSaveRefusesTheMastersRoll(t *testing.T) {
	t.Parallel()
	h := newHeldGroup(t)
	wantResourceBlocked(t, h.masterRolls(t), inspirationPending)
	h.wantUnanswered(t)
}

func TestZeroHPAHeldGroupSaveRefusesAnotherRoll(t *testing.T) {
	t.Parallel()
	h := newHeldGroup(t)
	_, err := h.roll(t, newKey())
	wantResourceBlocked(t, err, inspirationPending)
	h.wantUnanswered(t)
}

func TestZeroHPAHeldGroupSaveIsAskedAgainToItsKey(t *testing.T) {
	t.Parallel()
	h := newHeldGroup(t)
	res, err := h.roll(t, h.key)
	if err != nil || res.GetHeldRollOffer().GetHoldId() != h.hold {
		t.Errorf("the retry = %v, %v; want the question %s again", res, err, h.hold)
	}
	h.wantUnanswered(t)
}

func TestZeroHPTheAnswerSettlesAHeldGroupSave(t *testing.T) {
	t.Parallel()
	h := newHeldGroup(t)
	// The master's roll and a new one come before the answer; neither takes the held d20's place.
	_ = h.masterRolls(t)
	_, _ = h.roll(t, newKey())
	if _, err := h.a.answerOutside(t, h.a.caio, h.hold, false, false, 0); err != nil {
		t.Fatalf("AnswerOutsideInspiration() error = %v", err)
	}
	r := memberOf(h.a.groupView(t, h.a.master), h.a.toren.GetId()).GetRoll()
	if r.GetAutoFailed() || len(r.GetFaces()) != 1 || r.GetFaces()[0] != 7 || h.a.h.roller.taken() != h.dice {
		t.Errorf("the roll = %v, want the held 7", r)
	}
	wantNoHoldOpen(t, h.a)
}

// An effect's save waiting on a Bardic die stands the same way.
func TestZeroHPAHeldEffectSaveStandsForACharacterAtZero(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	e := c.zoneFight(t)
	c.passTo(t, e, "Pensantus")
	c.mustMove(t, c.master, "Ogro", 20, 3)
	c.mustMove(t, c.master, "Brisa", 14, 7) // out of the web
	if _, err := c.castAt(t, c.ana, "Pensantus", webKey, 2, at(5, 7)); err != nil {
		t.Fatalf("CastSpell(Web) error = %v", err)
	}
	c.passRaw(t, "Toren")
	w := c.windowOf(t, c.caio, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatal("no save of the web for Toren")
	}
	c.execSQL(t, `UPDATE combatants SET inspiration_sides = 6, inspiration_expires_round = 100 WHERE id = $1`, c.id(t, "Toren"))
	inApp := func(r *playv1.RollEffectSaveRequest) {
		r.Roll = &playv1.RollEffectSaveRequest_RollInApp{RollInApp: true}
	}
	c.h.roller.queue(7)
	held, err := c.rollEffectSave(t, c.caio, e, w.GetId(), inApp)
	if err != nil || held.GetHeldRollOffer() == nil {
		t.Fatalf("RollEffectSave() = %v, %v; want the Bardic die question", held, err)
	}
	c.correct(t, c.toren, hpIs(0))
	for name, u := range map[string]*user{"the player": c.caio, "the master": c.master} {
		if p := c.windowOf(t, u, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE).GetEffectSave(); p == nil || p.GetAutoFail() {
			t.Errorf("%s reads the prompt %v, want no automatic failure", name, p)
		}
	}
	dice := c.h.roller.taken()
	_, err = c.rollEffectSave(t, c.master, e, w.GetId(), inApp)
	wantResourceBlocked(t, err, inspirationPending)
	answer, err := c.answerOutside(t, c.caio, held.GetHeldRollOffer().GetHoldId(), false, false, 0)
	if err != nil {
		t.Fatalf("AnswerOutsideInspiration() error = %v", err)
	}
	if r := answer.GetEffectSave().GetResult(); r.GetD20() != 7 || r.GetAutoFail() {
		t.Errorf("the result = %v, want the held 7 and no automatic failure", r)
	}
	if c.h.roller.taken() != dice {
		t.Error("a die was drawn")
	}
	wantNoHoldOpen(t, c.armed)
}

// A mount save waiting on a Bardic die stands the same way.
func TestZeroHPAHeldMountSaveStandsForACharacterAtZero(t *testing.T) {
	t.Parallel()
	c := riddenCave(t)
	c.askSave(t, "Toren", causePushed)
	c.execSQL(t, `UPDATE combatants SET inspiration_sides = 6, inspiration_expires_round = 100 WHERE id = $1`, c.id(t, "Toren"))
	c.h.roller.queue(7)
	held := c.mustRollSave(t, c.caio, "Toren", saveInApp)
	if held.GetHeldRollOffer() == nil {
		t.Fatalf("RollMountSave() = %v; want the Bardic die question", held)
	}
	c.correct(t, c.toren, hpIs(0))
	for name, u := range map[string]*user{"the player": c.caio, "the master": c.master} {
		if p := c.mountSaveOf(t, u); p == nil || p.GetAutoFail() {
			t.Errorf("%s reads the prompt %v, want no automatic failure", name, p)
		}
	}
	dice := c.h.roller.taken()
	_, err := c.rollSave(t, c.master, "Toren", saveInApp)
	wantResourceBlocked(t, err, inspirationPending)
	answer, err := c.answerHeldRoll(t, c.caio, held.GetHeldRollOffer().GetHoldId(), dieAnswer(false))
	if err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	r := answer.GetMountSave().GetResult()
	if f := r.GetSave().GetFaces(); r.GetAutoFail() || len(f) != 1 || f[0] != 7 || r.GetHeld() != (r.GetSave().GetTotal() >= mountSaveDC) {
		t.Errorf("the result = %v, want the held 7, held by the total, and no automatic failure", r)
	}
	if c.h.roller.taken() != dice {
		t.Error("a die was drawn")
	}
	if c.mountSaveOf(t, c.master) != nil {
		t.Error("the save still waits after the answer")
	}
	wantNoHoldOpen(t, c.armed)
}

// A cast held for the master's Legendary Resistance keeps the d20 of each target: one that drops to 0 while it waits
// keeps its roll.
func TestZeroHPAKeptSaveOfAHeldCastStandsForACharacterAtZero(t *testing.T) {
	t.Parallel()
	a, e := resistFight(t, "Draco")
	a.put(t, "Draco", 8, 4)
	a.put(t, "Toren", 8, 5)
	a.h.roller.queue(20, 1) // Toren's save is rolled before the dragon's
	if _, err := a.holdAt(t, "Draco", "Toren"); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	w := a.windowOf(t, a.master, resistKind)
	a.correct(t, a.toren, hpIs(0))
	if _, err := a.resistUse(t, a.master, e, w, "Draco"); err != nil {
		t.Fatalf("AnswerReaction() error = %v", err)
	}
	save := a.castSaveOf(t, a.master, a.get(t, a.master), "Toren")
	if got := save.GetRoll().GetFaces(); len(got) != 1 || got[0] != 20 || save.GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_SAVED {
		t.Errorf("Toren's save = %v, want the kept 20, saved", save)
	}
}

// While the d20 waits, the player does not read that the save fails by itself; another save of the scene does.
func TestZeroHPAHeldSceneSaveIsNotToldToFail(t *testing.T) {
	t.Parallel()
	h := newHeldScene(t)
	if v := actionView(t, h.a, h.a.caio, h.action); v.GetAutoFail() || v.GetAutoFailReasonPt() != "" {
		t.Errorf("the held save reads %v, want no automatic failure", v)
	}
	if v := actionView(t, h.a, h.a.caio, h.other); !v.GetAutoFail() || v.GetAutoFailReasonPt() != "A 0 pontos de vida" {
		t.Errorf("the other save reads %v, want it to fail by itself", v)
	}
}

// A held roll that went stale waits for nothing: its save says it fails by itself again.
func TestZeroHPAStaleHeldSceneSaveIsToldToFail(t *testing.T) {
	t.Parallel()
	h := newHeldScene(t)
	// A hold of a combat's round, with the character in no combat, is stale.
	h.a.execSQL(t, `UPDATE inspiration_holds SET round = 1 WHERE answer_key IS NULL`)
	if v := actionView(t, h.a, h.a.caio, h.action); !v.GetAutoFail() {
		t.Errorf("the save reads %v, want it to fail by itself", v)
	}
}

func TestZeroHPAHeldGroupSaveIsNotToldToFail(t *testing.T) {
	t.Parallel()
	h := newHeldGroup(t)
	wantNotTold(t, h.a)
}

// The master's held roll for a player counts as the player's own.
func TestZeroHPAHeldGroupSaveOfTheMasterIsNotToldToFail(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("GiveBardicInspirationOutside() error = %v", err)
	}
	h := heldGroup{a: a, check: strengthGroup(t, a).GetId()}
	a.h.roller.queue(7)
	if err := h.masterRolls(t); err != nil {
		t.Fatalf("RollForPlayer() error = %v", err)
	}
	a.correct(t, a.toren, hpIs(0))
	wantNotTold(t, a)
}

// wantNotTold checks that neither the player's option nor the master's row says Toren fails by himself.
func wantNotTold(t *testing.T, a *armed) {
	t.Helper()
	if o := a.groupView(t, a.caio).GetYourOption(); o == nil || o.GetAutoFail() || o.GetAutoFailReasonPt() != "" {
		t.Errorf("the player's option = %v, want no automatic failure", o)
	}
	wantWillFail(t, a, false, "")
}

// wantKeptSave checks a held cast's save as the master reads it after the answer: passed with the die kept, of so many dice.
func wantKeptSave(t *testing.T, a *armed, label string, die int32, dice int) {
	t.Helper()
	save := a.castSaveOf(t, a.master, a.get(t, a.master), label)
	r := save.GetRoll()
	if save.GetAutoFailed() || save.GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_SAVED || len(r.GetFaces()) != dice || r.GetTotal() != die+r.GetModifier() {
		t.Errorf("%s's save = %v, want the kept %d of %d dice, saved", label, save, die, dice)
	}
}

// dodge puts the Dodge state on the combatant, which gives its Dexterity saves advantage.
func (a *armed) dodge(t *testing.T, e *playv1.Encounter, label string) {
	t.Helper()
	if _, err := playdb.New(a.h.pool).InsertCombatantState(t.Context(), playdb.InsertCombatantStateParams{
		EncounterID: e.GetId(), CombatantID: a.id(t, label), Kind: stateDodging, StartedRound: 1, CreatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("InsertCombatantState() error = %v", err)
	}
}

func (a *armed) paralyze(t *testing.T, label string) {
	t.Helper()
	a.execSQL(t, `UPDATE combatants SET conditions = ARRAY['condition:paralyzed'] WHERE id = $1`, a.id(t, label))
}

// Two d20s kept by a held cast stay two when their target comes to fail by itself and loses what gave it advantage: the
// die that counted when they were drawn counts, and the cast lands on every target.
func TestZeroHPAKeptPairOfAHeldCastStandsForACharacterAtZero(t *testing.T) {
	t.Parallel()
	a, e := resistFight(t, "Draco")
	a.put(t, "Draco", 8, 4)
	a.put(t, "Toren", 8, 5)
	a.dodge(t, e, "Toren")
	a.h.roller.queue(3, 17, 1) // Toren's save is rolled before the dragon's
	if _, err := a.holdAt(t, "Draco", "Toren"); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	w := a.windowOf(t, a.master, resistKind)
	a.correct(t, a.toren, hpIs(0))
	if _, err := a.resistUse(t, a.master, e, w, "Draco"); err != nil {
		t.Fatalf("AnswerReaction() error = %v", err)
	}
	wantKeptSave(t, a, "Toren", 17, 2)
	if _, found := a.damageTo(t, "Draco"); !found {
		t.Error("the cast opened no damage for the dragon")
	}
}

// An NPC's kept d20 stands when it comes to fail by itself.
func TestZeroHPAKeptSaveOfAParalyzedNPCStands(t *testing.T) {
	t.Parallel()
	a, e := resistFight(t, "Draco")
	a.h.roller.queue(20)
	if _, err := a.holdAt(t, "Draco"); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	w := a.windowOf(t, a.master, resistKind)
	a.paralyze(t, "Draco")
	if _, err := a.resistUse(t, a.master, e, w); err != nil {
		t.Fatalf("AnswerReaction() error = %v", err)
	}
	wantKeptSave(t, a, "Draco", 20, 1)
}

// The d20s kept by a held hit rider stand the same way.
func TestZeroHPAKeptPairOfAHeldRiderStandsForAParalyzedTarget(t *testing.T) {
	t.Parallel()
	a, e, _ := riderDragonFight(t, adultRedDragon)
	wantHit(t, "the Extra Attack", a.mustAttack(t, a.caio, e, "Toren", unarmed, "Draco", d20(15)), hit)
	if _, err := a.action(t, a.caio, e, "Toren", flurry); err != nil {
		t.Fatalf("Flurry of Blows error = %v", err)
	}
	wantHit(t, "a flurry strike", a.mustAttack(t, a.caio, e, "Toren", unarmed, "Draco", d20(15)), hit)
	a.dodge(t, e, "Draco")
	a.h.roller.queue(3, 17)
	if _, err := a.useRider(t, a.caio, e, a.riderOffers(t)[playv1.HitRiderKind_HIT_RIDER_KIND_OPEN_HAND], proneChoice); err != nil {
		t.Fatalf("UseHitRider(prone) error = %v", err)
	}
	w := a.windowOf(t, a.master, resistKind)
	a.paralyze(t, "Draco")
	if _, err := a.resistUse(t, a.master, e, w); err != nil {
		t.Fatalf("AnswerReaction() error = %v", err)
	}
	if line := a.lastRiderLine(t); line.GetResult() != playv1.HitRiderLogResult_HIT_RIDER_LOG_RESULT_SAVED || line.GetD20() != 17 {
		t.Errorf("the master's line = %v, want the save that passed with the kept 17", line)
	}
}
