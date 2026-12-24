package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Who reads the duplicates of an attack (RN-10, RN-22) is settled when their d20 is rolled and stays with that
// attack: the answer, the log, a retry and a held roll's answer follow it. These tests need the database.

// mirrorInTheCave is the fog cave with Goblin 1 beside Toren, with Mirror Image, on its turn.
func mirrorInTheCave(t *testing.T, race string) (*fogCave, *playv1.Encounter) {
	t.Helper()
	return mirrorInTheCaveOf(t, func(a *armed) {
		a.toren = mirrorToren(t, a, race)
		mirrorCasters(t, a)
	})
}

// mirrorInTheCaveOf is mirrorInTheCave with the heroes given.
func mirrorInTheCaveOf(t *testing.T, heroes func(a *armed)) (*fogCave, *playv1.Encounter) {
	t.Helper()
	f := newFogCaveWith(t, newCaveFrom(t, heroes))
	e := f.fight(t)
	f.mustMove(t, f.master, "Goblin 1", 7, 8)
	goblin := f.id(t, "Goblin 1")
	if _, err := f.master.lasting.AddLastingEffect(t.Context(), connect.NewRequest(&playv1.AddLastingEffectRequest{
		CampaignId: f.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), CatalogKey: mirrorKey,
		TargetIds: []string{goblin}, CasterId: goblin,
		Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: goblin},
	})); err != nil {
		t.Fatalf("AddLastingEffect() error = %v", err)
	}
	f.passTo(t, e, "Goblin 1")
	f.execSQL(t, `UPDATE combatants SET speed_ft = 60 WHERE id = $1`, goblin)
	return f, e
}

// leaveToren walks Goblin 1 out of Toren's reach, and returns Toren's offer on it.
func (f *fogCave) leaveToren(t *testing.T, col int32) *playv1.OpportunityOffer {
	t.Helper()
	f.moveOffering(t, "Goblin 1", col, 8)
	offers := f.offersOf(t, f.caio)
	if len(offers) != 1 {
		t.Fatalf("Toren's offers = %v, want the one on Goblin 1", offers)
	}
	return offers[0]
}

// wantNoReading checks Toren's player reads nothing of the duplicates in the log, and the master reads the face.
func (f *fogCave) wantNoReading(t *testing.T, e *playv1.Encounter, face int32) {
	t.Helper()
	if got := f.newestAttack(t, f.caio, e).GetDuplicateRoll(); got != nil {
		t.Errorf("Toren's player reads %v in the log, want no duplicate_roll", got)
	}
	if got := f.newestAttack(t, f.master, e).GetDuplicateRoll(); got.GetFace() != face || !got.GetStruck() {
		t.Errorf("the master reads %v, want the face %d on a duplicate", got, face)
	}
}

func TestTheDuplicatesReadingIsSettledWhenTheD20IsRolled(t *testing.T) {
	t.Parallel()
	f, e := mirrorInTheCave(t, "race:human")
	offer := f.leaveToren(t, 16) // into the dark
	f.h.roller.queue(20)
	req := &playv1.RollAttackRequest{
		CampaignId: f.campaignID, EncounterId: e.GetId(), AttackerId: f.id(t, "Toren"), AttackKey: offer.GetAttacks()[0].GetKey(),
		TargetId: f.id(t, "Goblin 1"), IdempotencyKey: newKey(), OpportunityOfferId: offer.GetId(),
	}
	d20(15)(req)
	for _, what := range []string{"the answer", "the retry"} {
		res, err := f.caio.combat.RollAttack(t.Context(), connect.NewRequest(req))
		if err != nil {
			t.Fatalf("%s: RollAttack() error = %v", what, err)
		}
		if got := res.Msg.GetRoll().GetDuplicateRoll(); got != nil {
			t.Errorf("%s: Toren's player reads %v, want no duplicate_roll", what, got)
		}
	}
	f.wantNoReading(t, e, 20)
}

func TestTheDuplicatesReadingFollowsTheAttackersPlayerWhenTheMasterRolls(t *testing.T) {
	t.Parallel()
	f, e := mirrorInTheCave(t, "race:human")
	offer := f.leaveToren(t, 16)
	res, err := f.offerAttack(t, f.master, "Toren", offer.GetAttacks()[0].GetKey(), "Goblin 1", offer.GetId(), typedBoth(20, 15))
	if err != nil {
		t.Fatalf("RollAttack() as the master error = %v", err)
	}
	wantFace(t, "the master's answer", res.GetRoll().GetDuplicateRoll(), 20, 6, true)
	f.wantNoReading(t, e, 20)
}

// The player was a reader when the d20 was rolled: the answer keeps it, whatever is in sight by then.
func TestAHeldAttackKeepsItsReadersWhenTheBearerLeavesSight(t *testing.T) {
	t.Parallel()
	f, e := mirrorInTheCave(t, "race:halfling")
	offer := f.leaveToren(t, 9)
	held, err := f.offerAttack(t, f.caio, "Toren", offer.GetAttacks()[0].GetKey(), "Goblin 1", offer.GetId(), typedBoth(14, 1))
	if err != nil || held.GetHeldRollOffer() == nil {
		t.Fatalf("the attack = %v, %v; want Lucky's question", held, err)
	}
	f.put(t, "Goblin 1", 16, 8)
	if _, err := f.answerLucky(t, f.caio, e, held.GetHeldRollOffer().GetHoldId(), rerollTyped(15)); err != nil {
		t.Fatalf("AnswerLucky() error = %v", err)
	}
	got := f.newestAttack(t, f.caio, e).GetDuplicateRoll()
	wantFace(t, "after the answer", got, 14, 6, true)
	wantStruck(t, "after the answer", got, true, true, 2)
}

// The player was no reader when the d20 was rolled: the answer does not make one of them.
func TestAHeldAttackKeepsItsReadersWhenTheBearerComesIntoSight(t *testing.T) {
	t.Parallel()
	f, e := mirrorInTheCave(t, "race:halfling")
	offer := f.leaveToren(t, 16)
	f.h.roller.queue(20)
	held, err := f.offerAttack(t, f.caio, "Toren", offer.GetAttacks()[0].GetKey(), "Goblin 1", offer.GetId(), d20(1))
	if err != nil || held.GetHeldRollOffer() == nil {
		t.Fatalf("the attack = %v, %v; want Lucky's question", held, err)
	}
	f.put(t, "Goblin 1", 9, 8)
	out, err := f.answerLucky(t, f.caio, e, held.GetHeldRollOffer().GetHoldId(), rerollTyped(15))
	if err != nil {
		t.Fatalf("AnswerLucky() error = %v", err)
	}
	if got := out.GetAttack().GetRoll().GetDuplicateRoll(); got != nil {
		t.Errorf("Toren's player reads %v in the answer, want no duplicate_roll", got)
	}
	f.wantNoReading(t, e, 20)
}

// The master rolls for a level 20 rogue whose player does not read the effect: Stroke of Luck is asked against the creature's
// armor class (12), not the duplicate's (10). The d20 of 2 makes 11.
func TestStrokeOfLuckIsAskedByWhatTheAttackersPlayerReads(t *testing.T) {
	t.Parallel()
	f, e := mirrorInTheCaveOf(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:rogue", "race:human", 20,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 10}, []string{rapier}, nil)
		mirrorCasters(t, a)
	})
	offer := f.leaveToren(t, 16)
	held, err := f.offerAttack(t, f.master, "Toren", offer.GetAttacks()[0].GetKey(), "Goblin 1", offer.GetId(), typedBoth(20, 2))
	if err != nil {
		t.Fatalf("RollAttack() as the master error = %v", err)
	}
	wantStroke(t, "the master's attack", held.GetHeldRollOffer(), playv1.HeldRollKind_HELD_ROLL_KIND_WEAPON_ATTACK, true)
	out, err := f.answerHeldRoll(t, f.caio, held.GetHeldRollOffer().GetHoldId(), strokeAnswer(true))
	if err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	if got := out.GetAttack().GetRoll().GetDuplicateRoll(); got != nil {
		t.Errorf("Toren's player reads %v in the answer, want no duplicate_roll", got)
	}
	f.wantNoReading(t, e, 20)
	wantStruck(t, "after Stroke of Luck", f.newestAttack(t, f.master, e).GetDuplicateRoll(), true, true, 2)
}

// newestRay is the first target's duplicates on the latest spell line of the log as u reads it.
func (a *armed) newestRay(t *testing.T, u *user, e *playv1.Encounter) *playv1.DuplicateRoll {
	t.Helper()
	for _, l := range logEntries(a.log(t, u, e)) {
		if targets := l.GetSpell().GetTargets(); len(targets) > 0 {
			return targets[0].GetDuplicateRoll()
		}
	}
	t.Fatal("the log has no spell line")
	return nil
}

// showCard is the master showing the card to the players, or hiding it.
func (a *armed) showCard(t *testing.T, e *playv1.Encounter, effectID string, visible bool) {
	t.Helper()
	if _, err := a.master.lasting.SetLastingEffectVisibility(t.Context(), connect.NewRequest(&playv1.SetLastingEffectVisibilityRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), EffectId: effectID,
		PlayerVisible: visible, Audience: playv1.EffectAudience_EFFECT_AUDIENCE_ALL,
	})); err != nil {
		t.Fatalf("SetLastingEffectVisibility() error = %v", err)
	}
}

// A held spell attack: its reading is settled with the d20, whatever the card and the sight do before the answer. An answer
// given while the target is out of sight is refused and the question stays.
func TestAHeldSpellAttackKeepsItsReaders(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		readsNow bool // the player reads the effect when the d20 is rolled; it changes before the answer
	}{{"read at the roll", true}, {"not read at the roll", false}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, e := mirrorInTheCaveOf(t, func(a *armed) {
				a.toren = mirrorToren(t, a, "race:human")
				mirrorCastersOf(t, a, "race:halfling")
			})
			e = f.passTo(t, e, "Brisa")
			card := cardOf(t, byLabel(t, f.get(t, f.master), "Goblin 1"), mirrorKey)
			if !tc.readsNow {
				f.showCard(t, e, card.GetId(), false)
				f.h.roller.queue(20) // the duplicates' d20: a typed one is not taken from this player
			}
			res := f.mustCast(t, f.bia, e, "Brisa", acidArrow, slotOfLevel(2), f.at(t, "Goblin 1"), typedSpell(20, 1))
			if res.GetHeldRollOffer() == nil {
				t.Fatalf("the cast = %v, want Lucky's question", res)
			}
			f.showCard(t, e, card.GetId(), !tc.readsNow)
			f.put(t, "Goblin 1", 16, 8)
			_, err := f.answerHeldRoll(t, f.bia, res.GetHeldRollOffer().GetHoldId(), luckyAnswer(15))
			wantCode(t, "the answer with the target out of sight", err, connect.CodeNotFound)
			f.put(t, "Goblin 1", 7, 8)
			out, err := f.answerHeldRoll(t, f.bia, res.GetHeldRollOffer().GetHoldId(), luckyAnswer(15))
			if err != nil {
				t.Fatalf("AnswerHeldRoll() error = %v", err)
			}
			f.wantHeldSpellReaders(t, e, out.GetSpellCast().GetCast().GetTargets()[0].GetDuplicateRoll(), tc.readsNow)
		})
	}
}

// wantHeldSpellReaders says the answer and the log give the caster's player the roll only when they read the effect at the
// d20, and give the master its face.
func (a *armed) wantHeldSpellReaders(t *testing.T, e *playv1.Encounter, answered *playv1.DuplicateRoll, readsNow bool) {
	t.Helper()
	for what, got := range map[string]*playv1.DuplicateRoll{"the answer": answered, "the log": a.newestRay(t, a.bia, e)} {
		if (got != nil) != readsNow {
			t.Errorf("%s: the caster's player reads %v, want a duplicate_roll: %v", what, got, readsNow)
		}
	}
	if got := a.newestRay(t, a.master, e); got.GetFace() != 20 {
		t.Errorf("the master reads %v, want the face 20", got)
	}
}

// An effect that a viewer with no account would read is read by every member, one with no living character included.
func TestAPublicEffectIsReadByAMemberWithNoCharacter(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	duda := a.h.newUser("Duda")
	a.h.join(a.master, a.campaignID, duda)
	e := a.mirrorFight(t)
	a.axePensantus(t, e, 20, 15)
	got := a.newestAttack(t, duda, e).GetDuplicateRoll()
	wantStruck(t, "a member with no character", got, true, true, 2)
	wantFace(t, "a member with no character", got, 0, 0, false)
}
