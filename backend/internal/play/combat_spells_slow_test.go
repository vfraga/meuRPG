package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Slow, Ray of Enfeeblement and Pass without Trace (SRD 5.1, RN-22): what each does to whom it holds. These tests need
// the database (MEURPG_TEST_DATABASE_URL).

// slowedPair is Slow failed by Bandido and passed by Bandida.
func slowedPair(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := holdTable(t, banditA, banditB)
	a.castHold(t, a.ana, e, holdCases[4], []int{1, 20}, "Bandido", "Bandida")
	return a, e
}

func TestSlowHalvesTheSpeedsOfWhoFails(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditB, eagleOne)
	bandit, eagle := a.walkAndFly(t, "Bandida"), a.walkAndFly(t, "Águia")
	a.castHold(t, a.ana, e, holdCases[4], []int{1, 20}, "Águia", "Bandida")
	if got, want := a.walkAndFly(t, "Águia"), [2]int32{eagle[0] / 2, eagle[1] / 2}; got != want {
		t.Errorf("the slowed eagle walks and flies %v ft, want %v", got, want)
	}
	if got := a.walkAndFly(t, "Bandida"); got != bandit {
		t.Errorf("the bandit that passed walks and flies %v ft, want %v", got, bandit)
	}
}

// Toren's +6 and a 4 make 10: it hits a bandit's armor class of 12 only with the -2.
func TestASlowedCreatureIsHitAtTwoLessArmorClass(t *testing.T) {
	t.Parallel()
	a, e := slowedPair(t)
	a.passTo(t, e, "Toren")
	if res := a.mustAttack(t, a.caio, a.get(t, a.master), "Toren", battleaxe, "Bandida", d20(4)); res.GetPendingDamage() != nil {
		t.Errorf("10 hit the bandit that passed: %v", res.GetRoll())
	}
	if res := a.mustAttack(t, a.caio, a.get(t, a.master), "Toren", battleaxe, "Bandido", d20(4)); res.GetPendingDamage() == nil {
		t.Errorf("10 missed the slowed bandit: %v", res.GetRoll())
	}
}

// saveTotals casts the spell on both bandits with the same d20 and returns the totals of their saves.
func (a *armed) saveTotals(t *testing.T, e *playv1.Encounter, spell string, faces ...int) (slowed, other int32) {
	t.Helper()
	a.h.roller.queue(faces...)
	res := a.mustCast(t, a.master, e, "Pensantus", spell, slotOfLevel(2), a.at(t, "Bandido", "Bandida"), noCastRoll)
	return a.targetOf(t, e, res, "Bandido").GetSave().GetRoll().GetTotal(), a.targetOf(t, e, res, "Bandida").GetSave().GetRoll().GetTotal()
}

func TestSlowTakesTwoOffDexteritySavesAndNoOtherSave(t *testing.T) {
	t.Parallel()
	a, e := slowedPair(t)
	a.stand(t, squares{"Toren": {1, 1}, "Goblin": {0, 8}, "Bandida": {5, 2}})
	e = a.nextCasting(t, e)
	if slowed, other := a.saveTotals(t, e, burningHands, 5, 5); slowed != other-2 {
		t.Errorf("Dexterity saves of %d (slowed) and %d, want 2 less for the slowed", slowed, other)
	}
	e = a.nextCasting(t, e)
	if slowed, other := a.saveTotals(t, e, charmPersonSpell, 5, 5, 5, 5); slowed != other {
		t.Errorf("Wisdom saves of %d (slowed) and %d, want the same", slowed, other)
	}
}

// Toren walks out of both bandits' reach: only the one that was not slowed may react.
func TestASlowedCreatureIsOfferedNoOpportunityAttack(t *testing.T) {
	t.Parallel()
	a, e := slowedPair(t)
	a.put(t, "Goblin", 0, 8)
	a.passTo(t, e, "Toren")
	if _, err := a.caio.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Toren"), IdempotencyKey: newKey(), Col: 4, Row: 1,
	})); err != nil {
		t.Fatalf("MoveCombatant(Toren) error = %v", err)
	}
	var reactors []string
	for _, o := range a.get(t, a.master).GetOpportunityOffers() {
		reactors = append(reactors, o.GetReactorLabel())
	}
	if !slices.Equal(reactors, []string{"Bandida"}) {
		t.Errorf("opportunity attacks offered to %v, want Bandida alone", reactors)
	}
}

func TestSlowTakesSixCreaturesAndNoSeventh(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA, banditB)
	six := []string{"Toren", "Brisa", "Goblin", "Capitão Goblin", "Bandido", "Bandida"}
	all := a.at(t, append([]string{"Pensantus"}, six...)...)
	if _, err := a.cast(t, a.ana, e, "Pensantus", slowSpell, slotOfLevel(3), all, noCastRoll); err == nil {
		t.Fatal("seven creatures were accepted, want a refusal")
	}
	a.castHold(t, a.ana, e, holdCases[4], []int{1, 1, 1, 1, 1, 1}, six...)
	a.wantHeld(t, e, "six creatures", holdCases[4], six...)
}

// rayFace casts Ray of Enfeeblement as the master with a typed d20 for the attack.
func (a *armed) rayFace(t *testing.T, e *playv1.Encounter, target string, face int32) {
	t.Helper()
	a.mustCast(t, a.master, e, "Pensantus", enfeebleSpell, slotOfLevel(2), a.at(t, target), func(r *playv1.CastSpellRequest) {
		r.Roll = &playv1.CastSpellRequest_D20Face{D20Face: face}
	})
}

var rayCase = holdCase{spell: enfeebleSpell, endSave: "con", concentration: true}

// The half damage is a line on the card; the app halves nothing.
func TestARayOfEnfeeblementHitHoldsItsTargetAndHalvesNoDamage(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA)
	a.rayFace(t, e, "Toren", 19)
	a.wantHeld(t, e, "after a hit", rayCase, "Toren")
	card := cardOf(t, byLabel(t, a.get(t, a.caio), "Toren"), enfeebleSpell)
	if card == nil || !strings.Contains(asJSON(t, card), "metade") {
		t.Errorf("Toren's player reads %v, want the line of the half damage", card)
	}
	a.passTo(t, e, "Toren")
	hit := a.mustAttack(t, a.caio, a.get(t, a.master), "Toren", battleaxe, "Bandido", d20(15))
	if hit.GetPendingDamage() == nil {
		t.Fatalf("the attack = %v, want a hit", hit.GetRoll())
	}
	a.h.roller.queue(5)
	res := a.mustDamage(t, a.caio, a.get(t, a.master), hit.GetPendingDamage().GetId(), inAppDamage)
	if got := res.GetPendingDamage().GetRoll().GetTotal(); got != 8 {
		t.Errorf("the damage = %d, want the whole 8", got)
	}
}

func TestARayOfEnfeeblementThatMissesLeavesNothingAndASaveEndsAHit(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA)
	a.rayFace(t, e, "Bandido", 2)
	a.wantFree(t, e, "after a miss", rayCase, "Bandido")
	e = a.nextCasting(t, e)
	a.rayFace(t, e, "Bandido", 15)
	a.wantHeld(t, e, "after a hit", rayCase, "Bandido")
	a.endOfTurnSave(t, e, "Bandido", 1)
	a.wantHeld(t, e, "after a failed Constitution save", rayCase, "Bandido")
	a.endOfTurnSave(t, e, "Bandido", 20)
	a.wantFree(t, e, "after a passed Constitution save", rayCase, "Bandido")
}

func TestTheUndoOfARayOfEnfeeblementLeavesNoDifference(t *testing.T) {
	t.Parallel()
	a, e := holdTable(t, banditA)
	w := newUndoWatch(t, a)
	w.run(t, "Ray of Enfeeblement", nil, func() {
		a.rayFace(t, e, "Bandido", 15)
		a.wantHeld(t, e, "after the cast", rayCase, "Bandido")
	})
	a.wantFree(t, e, "after the undo", rayCase, "Bandido")
}

var traced = []string{"Brisa", "Toren", "Pensantus", "Goblin", "Capitão Goblin", "Bandido", "Bandida"}

// traceTable is a fight on Brisa's turn with everybody within 9 m of her.
func traceTable(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := holdTable(t, banditA, banditB)
	a.put(t, "Capitão Goblin", 2, 3)
	e = a.passTo(t, e, "Brisa")
	return a, e
}

func (a *armed) trace(t *testing.T, u *user, e *playv1.Encounter, labels ...string) (*playv1.CastSpellResponse, error) {
	t.Helper()
	return a.cast(t, u, e, "Brisa", passTraceSpell, slotOfLevel(2), a.at(t, labels...), noCastRoll)
}

// wantNoTracks wants the effect on each label with a tag that says it leaves no tracks.
func (a *armed) wantNoTracks(t *testing.T, e *playv1.Encounter, labels ...string) {
	t.Helper()
	for _, label := range labels {
		held := a.effectsOf(t, e, label, passTraceSpell)
		if len(held) != 1 {
			t.Errorf("%s has %d effects of Pass without Trace, want 1", label, len(held))
			continue
		}
		tags := strings.Join(held[0].GetTagsPt(), " | ")
		if !strings.Contains(tags, "rastr") && !strings.Contains(tags, "pegada") {
			t.Errorf("%s's tags = %q, want one that says no tracks are left", label, tags)
		}
	}
}

func (a *armed) stealthBonus(t *testing.T, c *charactersv1.Character) int {
	t.Helper()
	n := 0
	for _, b := range a.checkModeFor(t, c.GetId(), "skill:stealth", "dex", true).Bonuses {
		n += b.Value
	}
	return n
}

func TestPassWithoutTraceTakesEveryCreaturePickedAndConcentrationEndsItAll(t *testing.T) {
	t.Parallel()
	a, e := traceTable(t)
	if _, err := a.trace(t, a.bia, e, traced...); err != nil {
		t.Fatalf("Pass without Trace on %d creatures: error = %v", len(traced), err)
	}
	a.wantNoTracks(t, e, traced...)
	if got := a.stealthBonus(t, a.toren); got != 10 {
		t.Errorf("Toren's Stealth bonus = %d, want 10", got)
	}
	a.endConcentration(t, e, "Brisa")
	for _, label := range traced {
		a.wantEffects(t, e, "after the concentration ended", label, passTraceSpell, 0)
	}
	if got := a.stealthBonus(t, a.toren); got != 0 {
		t.Errorf("Toren's Stealth bonus after the end = %d, want 0", got)
	}
}

// Brisa stands at (3,2): six squares are 9 m.
func TestPassWithoutTraceReachesNoFartherThanNineMeters(t *testing.T) {
	t.Parallel()
	a, e := traceTable(t)
	a.put(t, "Capitão Goblin", 10, 2)
	if _, err := a.trace(t, a.bia, e, "Toren", "Capitão Goblin"); err == nil {
		t.Fatal("a creature 10.5 m away was accepted, want a refusal")
	}
	a.put(t, "Capitão Goblin", 9, 2)
	if _, err := a.trace(t, a.bia, e, "Toren", "Capitão Goblin"); err != nil {
		t.Fatalf("a creature 9 m away: error = %v", err)
	}
	a.wantNoTracks(t, e, "Toren", "Capitão Goblin")
	a.wantEffects(t, e, "a caster not picked", "Brisa", passTraceSpell, 0)
}

func TestTheUndoOfPassWithoutTraceLeavesNoDifference(t *testing.T) {
	t.Parallel()
	a, e := traceTable(t)
	w := newUndoWatch(t, a)
	w.run(t, "Pass without Trace", nil, func() {
		if _, err := a.trace(t, a.bia, e, traced...); err != nil {
			t.Fatalf("Pass without Trace: error = %v", err)
		}
		a.wantNoTracks(t, e, "Toren")
	})
	a.wantEffects(t, e, "after the undo", "Toren", passTraceSpell, 0)
}

// wantTraceTag wants the character's effect, as the master lists it, to say it leaves no tracks.
func (a *armed) wantTraceTag(t *testing.T, c *charactersv1.Character) {
	t.Helper()
	res, err := a.master.lasting.ListCharacterEffects(t.Context(), connect.NewRequest(&playv1.ListCharacterEffectsRequest{CampaignId: a.campaignID}))
	if err != nil {
		t.Fatalf("ListCharacterEffects() error = %v", err)
	}
	for _, f := range res.Msg.GetEffects() {
		if f.GetCharacterId() != c.GetId() || f.GetSourceKey() != passTraceSpell {
			continue
		}
		if tags := strings.Join(f.GetTagsPt(), " | "); !strings.Contains(tags, "rastr") && !strings.Contains(tags, "pegada") {
			t.Errorf("%s's tags = %q, want one that says no tracks are left", c.GetName(), tags)
		}
		return
	}
	t.Errorf("%s has no effect of Pass without Trace", c.GetName())
}

func TestPassWithoutTraceOutsideAFightHoldsTheChosenUntilItsHourPasses(t *testing.T) {
	t.Parallel()
	a := newHoldParty(t)
	a.mustCastOut(t, a.bia, a.bri, passTraceSpell, slotOfLevel(2), false, []*charactersv1.Character{a.toren, a.pens, a.bri})
	for _, c := range []*charactersv1.Character{a.toren, a.pens, a.bri} {
		a.wantTraceTag(t, c)
	}
	if got := a.seenBy(t, a.caio, a.ana, a.toren.GetId()); got != "1/1/0" {
		t.Errorf("Toren's effects read as %s, want 1/1/0", got)
	}
	if got := a.stealthBonus(t, a.toren); got != 10 {
		t.Errorf("Toren's Stealth bonus = %d, want 10", got)
	}
	a.advanceGameTime(t, 3600)
	if got := a.seenBy(t, a.caio, a.ana, a.toren.GetId()); got != "0/0/0" {
		t.Errorf("after 1 hour the effects read as %s, want 0/0/0", got)
	}
}
