package play

import (
	"strings"
	"testing"

	"connectrpc.com/connect"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Mending on the caster's own creatures (SRD 5.1, "Mending", a minute). These tests need the database
// (MEURPG_TEST_DATABASE_URL).

func TestMending_OptionsListOnlyTheCastersLivingMendableCreatures(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	gone := m.give(t, m.pens, m.entryKey, "Ampulheta")
	m.damage(t, gone, 100)
	m.damage(t, m.clock, 5)
	for who, u := range map[string]*user{"owner": m.ana, "master": m.master} {
		got := m.creatureTargets(t, u, m.pens)
		if len(got) != 1 || got[0].GetCreatureId() != m.clock.GetId() {
			t.Fatalf("%s is offered %v, want the Relógio alone", who, got)
		}
		if got[0].GetName() != "Relógio" || got[0].GetCharacterId() != "" || got[0].GetDisabledReasonPt() != "" {
			t.Errorf("%s is offered %v, want the Relógio by name, with no character and no reason", who, got[0])
		}
	}
}

func TestMending_OptionsSayWhyAFullCreatureCannotBePicked(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	got := m.creatureTargets(t, m.ana, m.pens)
	if len(got) != 1 || got[0].GetDisabledReasonPt() != mendingFullPt {
		t.Errorf("offered %v, want the Relógio with %q", got, mendingFullPt)
	}
}

// Passes today: a guard. A character without Mending is offered none of its mendable creatures.
func TestMending_OptionsOfACasterWithoutTheSpellListNoCreature(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	if got := m.creatureTargets(t, m.caio, m.toren); len(got) != 0 {
		t.Errorf("Toren is offered %v, want no creature", got)
	}
}

// refusedCast is a cast on creatures that must be refused.
type refusedCast struct {
	u       *user
	spell   string
	targets []*charactersv1.Character
	ids     []string
}

// wantNothingCast fails unless the cast is refused with the code and nothing is written, and returns the message.
func (m *menders) wantNothingCast(t *testing.T, name string, c refusedCast, code connect.Code) string {
	t.Helper()
	written, hp := m.written(t), m.hitPoints(t, m.pens, m.clock)
	_, err := m.castOut(t, c.u, m.pens, c.spell, nil, false, c.targets, targeting(c.ids...))
	if connect.CodeOf(err) != code || err == nil {
		t.Errorf("%s: error = %v, want %v", name, err, code)
	}
	if got := m.written(t); got != written {
		t.Errorf("%s: casts and events = %v, want %v (nothing written)", name, got, written)
	}
	if got := m.hitPoints(t, m.pens, m.clock); got != hp {
		t.Errorf("%s: the Relógio has %d hit points, want %d", name, got, hp)
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestMending_RefusesMoreThanOneCreature(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	other := m.give(t, m.pens, m.entryKey, "Corda")
	m.damage(t, m.clock, 5)
	m.damage(t, other, 5)
	m.wantNothingCast(t, "two creatures", refusedCast{u: m.ana, spell: mendingSpell, ids: []string{m.clock.GetId(), other.GetId()}}, connect.CodeInvalidArgument)
}

func TestMending_RefusesACreatureTogetherWithACharacter(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 5)
	m.wantNothingCast(t, "a creature and a character",
		refusedCast{u: m.ana, spell: mendingSpell, targets: []*charactersv1.Character{m.toren}, ids: []string{m.clock.GetId()}}, connect.CodeInvalidArgument)
}

func TestMending_AnotherSpellTakesNoCreature(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 5)
	m.wantNothingCast(t, "Fire Bolt", refusedCast{u: m.ana, spell: fireBolt, ids: []string{m.clock.GetId()}}, connect.CodeInvalidArgument)
}

func TestMending_ACreatureThatIsNotTheCastersToMendIsNotFound(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	gone := m.give(t, m.pens, m.entryKey, "Ampulheta")
	m.damage(t, gone, 100)
	m.damage(t, m.torens, 5)
	m.damage(t, m.doll, 5)
	ids := map[string]string{
		"another character's": m.torens.GetId(), "not living": gone.GetId(), "no mending dice": m.doll.GetId(), "unknown": newKey(),
	}
	said := map[string]bool{}
	for name, id := range ids {
		for _, u := range []*user{m.ana, m.master} {
			said[m.wantNothingCast(t, name, refusedCast{u: u, spell: mendingSpell, ids: []string{id}}, connect.CodeNotFound)] = true
		}
	}
	if len(said) != 1 {
		t.Errorf("the refusals say %v, want one message for all", said)
	}
}

func TestMending_RefusesACreatureWithAllItsHitPoints(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.wantNothingCast(t, "full", refusedCast{u: m.ana, spell: mendingSpell, ids: []string{m.clock.GetId()}}, connect.CodeFailedPrecondition)
}

// The master and the owner read the dice to roll while the spell is cast: the panel asks for "2d6".
func TestMending_TheCastBeingMadeSaysTheDiceToTheMasterAndTheOwner(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	for who, u := range map[string]*user{"master": m.master, "owner": m.ana} {
		if c := m.castByID(t, u, id); c.GetDiceCount() != 2 || c.GetDiceSides() != 6 {
			t.Errorf("%s reads %dd%d, want 2d6", who, c.GetDiceCount(), c.GetDiceSides())
		}
	}
}

func TestMending_TheCreatureRecoversWhenTheMinutePasses(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	start := m.mend(t, m.ana, m.pens, m.clock)
	if start.GetStatus() != playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING || m.hitPoints(t, m.pens, m.clock) != 11 {
		t.Fatalf("cast = %v, want it being cast and nothing healed yet", start)
	}
	m.h.roller.queue(4, 3)
	done := m.mustFinish(t, start.GetId())
	if got := m.hitPoints(t, m.pens, m.clock); got != 18 {
		t.Errorf("the Relógio has %d hit points, want 18 (11 + 2d6 [4 3], no modifier)", got)
	}
	if done.GetDiceCount() != 2 || done.GetDiceSides() != 6 || done.GetRollTotal() != 7 {
		t.Errorf("roll = %dd%d = %d, want 2d6 = 7", done.GetDiceCount(), done.GetDiceSides(), done.GetRollTotal())
	}
	for who, u := range map[string]*user{"master": m.master, "owner": m.ana} {
		wantMended(t, who, m.castByID(t, u, start.GetId()), "Relógio", 11, 18)
	}
}

func TestMending_PhysicalDiceAreTyped(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	m.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	done := m.mustFinish(t, id, mendSum(9))
	if got := m.hitPoints(t, m.pens, m.clock); got != 20 || !done.GetPhysical() || done.GetRollTotal() != 9 {
		t.Errorf("hit points = %d, cast = %v; want 20 from a typed 9", got, done)
	}
}

func TestMending_ATypedSumOutOfTheDiceIsRefused(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	m.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	for name, edit := range map[string]func(*playv1.ConfirmCastTimePassedRequest){"below": mendSum(1), "above": mendSum(13), "none": noRoll} {
		_, err := m.finish(t, m.master, id, edit)
		wantCode(t, "a sum "+name, err, connect.CodeInvalidArgument)
	}
	if c := m.castByID(t, m.master, id); c.GetStatus() != playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING || m.hitPoints(t, m.pens, m.clock) != 11 {
		t.Errorf("cast = %v, want it still being cast and nothing healed", c)
	}
}

func TestMending_HealsUpToTheMaximum(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 2)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	m.h.roller.queue(6, 6)
	m.mustFinish(t, id)
	if got := m.hitPoints(t, m.pens, m.clock); got != cannonHP {
		t.Errorf("the Relógio has %d hit points, want the maximum %d", got, cannonHP)
	}
	wantMended(t, "master", m.castByID(t, m.master, id), "Relógio", cannonHP-2, cannonHP)
}

// A creature healed to the full while the minute runs has no dice to roll: the cast says none, and ends with none sent.
func TestMending_ACreatureFullByThenAsksForNoDice(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	m.correct(t, m.clock, &charactersv1.AdjustCreatureHitPointsRequest{Change: &charactersv1.AdjustCreatureHitPointsRequest_Heal{Heal: 100}})
	m.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	for who, u := range map[string]*user{"master": m.master, "owner": m.ana} {
		if c := m.castByID(t, u, id); c.GetDiceCount() != 0 || c.GetDiceSides() != 0 {
			t.Errorf("%s reads %dd%d, want no dice", who, c.GetDiceCount(), c.GetDiceSides())
		}
	}
	done := m.mustFinish(t, id, noRoll)
	got := done.GetTargets()
	if done.GetDiceCount() != 0 || len(got) != 1 || got[0].GetCharacterId() != m.pens.GetId() || got[0].GetEffect() != playv1.CastEffect_CAST_EFFECT_NARRATED {
		t.Errorf("cast = %v, want no dice and the caster alone, narrated", done)
	}
}

// wantFinishedWith casts on the hurt Relógio, lets meanwhile happen, and finishes: the cast ends and the creature has hp.
func (m *menders) wantFinishedWith(t *testing.T, meanwhile func(), hp int32) {
	t.Helper()
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	meanwhile()
	if done := m.mustFinish(t, id); done.GetStatus() != playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_ENDED {
		t.Errorf("cast = %v, want it ended", done)
	}
	if got := m.hitPoints(t, m.pens, m.clock); got != hp {
		t.Errorf("the Relógio has %d hit points, want %d", got, hp)
	}
}

// Passes today: a guard of the heal to come.
func TestMending_ACreatureFullByThenTakesNothing(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.wantFinishedWith(t, func() {
		m.correct(t, m.clock, &charactersv1.AdjustCreatureHitPointsRequest{Change: &charactersv1.AdjustCreatureHitPointsRequest_Heal{Heal: 100}})
	}, cannonHP)
}

// Passes today: a guard of the heal to come.
func TestMending_ACreatureGoneByThenTakesNothing(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.wantFinishedWith(t, func() { m.damage(t, m.clock, 100) }, -1)
}

// Passes today: a guard. A creature is in a combat only with its caster, who cannot finish there: nothing is healed.
func TestMending_NothingIsHealedWhileTheCreatureIsInACombat(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	m.start(t, plan{npcs: []*playv1.Participant{{CharacterId: m.goblin.GetId()}}, npcRolls: []int{2}, setup: true})
	_, err := m.finish(t, m.master, id)
	wantCastingBlocked(t, "ConfirmCastTimePassed in a combat", err, playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_IN_COMBAT)
	if got := m.hitPoints(t, m.pens, m.clock); got != 11 {
		t.Errorf("the Relógio has %d hit points, want 11", got)
	}
}

// Passes today: a guard of the heal to come.
func TestMending_AnInterruptedCastGivesNothing(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	if err := m.interrupt(t, m.ana, id); err != nil {
		t.Fatalf("AbandonCast() error = %v", err)
	}
	_, err := m.finish(t, m.master, id)
	wantCastingBlocked(t, "ConfirmCastTimePassed on an interrupted cast", err, playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_CAST_NOT_GOING)
	if got := m.hitPoints(t, m.pens, m.clock); got != 11 {
		t.Errorf("the Relógio has %d hit points, want 11", got)
	}
}

func TestMending_TheDiceAreTheEntrysWhenTheMinutePasses(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	if _, err := m.master.table.UpdateTableEntry(t.Context(), connect.NewRequest(&rulesv1.UpdateTableEntryRequest{
		CampaignId: m.campaignID, Key: m.entryKey, ExpectedRevision: m.entryRevision,
		Body: &rulesv1.UpdateTableEntryRequest_TableCreature{TableCreature: mendableEntry("Autômato", "3d4")},
	})); err != nil {
		t.Fatalf("UpdateTableEntry() error = %v", err)
	}
	m.h.roller.queue(1, 2, 3)
	done := m.mustFinish(t, id)
	if got := m.hitPoints(t, m.pens, m.clock); got != 17 || done.GetDiceCount() != 3 || done.GetDiceSides() != 4 {
		t.Errorf("hit points = %d, roll %dd%d; want 17 from 3d4 [1 2 3]", got, done.GetDiceCount(), done.GetDiceSides())
	}
}

// Mending is a cantrip and no healing spell of the Life Domain: the roll alone, no slot.
func TestMending_ALifeClericAddsNothingAndSpendsNoSlot(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.brisas, 20)
	id := m.mend(t, m.bia, m.bri, m.brisas).GetId()
	m.h.roller.queue(4, 3)
	done := m.mustFinish(t, id)
	if got := m.hitPoints(t, m.bri, m.brisas); got != 18 {
		t.Errorf("the Sino has %d hit points, want 18 (no Disciple of Life)", got)
	}
	if done.GetSlotLevel() != 0 || usedSlots(m.vitals(t, m.bri), 1) != 0 || done.GetTargets()[0].GetExtraHitPoints() != 0 {
		t.Errorf("cast = %v, want no slot and no extra", done)
	}
}

// eventPayload is the stored payload of the session's one event of a kind.
func (m *menders) eventPayload(t *testing.T, kind string) string {
	t.Helper()
	var p string
	if err := m.h.pool.QueryRow(t.Context(), `SELECT payload::TEXT FROM session_events WHERE kind = $1`, kind).Scan(&p); err != nil {
		t.Fatalf("read the %s event: %v", kind, err)
	}
	return p
}

func TestMending_TheEventKeepsTheCreatureAndARetryReadsItBack(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	id := m.mend(t, m.ana, m.pens, m.clock).GetId()
	key := func(r *playv1.ConfirmCastTimePassedRequest) {
		r.IdempotencyKey = "6f0c2a52-3d0e-4a43-9a57-4e1f0d7c9b11"
	}
	m.h.roller.queue(4, 3)
	m.mustFinish(t, id, key)
	again := m.mustFinish(t, id, key)
	wantMended(t, "the retry", again, "Relógio", 11, 18)
	if p := m.eventPayload(t, "spell_cast_finished"); !strings.Contains(p, m.clock.GetId()) {
		t.Errorf("event = %s, want the creature %s", p, m.clock.GetId())
	}
}

func TestMending_TheSameKeySentTwiceHealsOnce(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	start := func(r *playv1.CastSpellOutsideCombatRequest) {
		r.IdempotencyKey = "0d1a7b1e-52c4-4a5e-8a39-2b9f6c1d4e22"
	}
	first := m.mustCastOut(t, m.ana, m.pens, mendingSpell, nil, false, nil, targeting(m.clock.GetId()), start).GetCast()
	second := m.mustCastOut(t, m.ana, m.pens, mendingSpell, nil, false, nil, targeting(m.clock.GetId()), start).GetCast()
	if first.GetId() != second.GetId() {
		t.Fatalf("a retry made a second cast: %s and %s", first.GetId(), second.GetId())
	}
	end := func(r *playv1.ConfirmCastTimePassedRequest) {
		r.IdempotencyKey = "9b7e4c3a-1f68-4d2b-b0a5-7c8d2e5f6a33"
	}
	m.h.roller.queue(4, 3)
	m.mustFinish(t, first.GetId(), end)
	m.mustFinish(t, first.GetId(), end)
	if got := m.hitPoints(t, m.pens, m.clock); got != 18 || m.eventCount(t, "spell_cast_finished") != 1 {
		t.Errorf("hit points = %d, finished events = %d; want 18 and 1", got, m.eventCount(t, "spell_cast_finished"))
	}
}

// Passes today: a guard. With no creature Mending is as it was, and asks for no dice.
func TestMending_WithNoCreatureNothingChanges(t *testing.T) {
	t.Parallel()
	m := newMenders(t)
	m.damage(t, m.clock, 20)
	start := m.mustCastOut(t, m.ana, m.pens, mendingSpell, nil, false, nil).GetCast()
	done := m.mustFinish(t, start.GetId(), noRoll)
	got := done.GetTargets()
	if done.GetStatus() != playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_ENDED || done.GetDiceCount() != 0 || len(got) != 1 ||
		got[0].GetCharacterId() != m.pens.GetId() || got[0].GetEffect() != playv1.CastEffect_CAST_EFFECT_NARRATED {
		t.Errorf("cast = %v, want ended with no dice and the caster alone, narrated", done)
	}
	if got := m.hitPoints(t, m.pens, m.clock); got != 11 {
		t.Errorf("the Relógio has %d hit points, want 11", got)
	}
}
