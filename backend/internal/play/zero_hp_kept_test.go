package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The death save counts of a character stay with it while it is at 0 hit points, from one fight to
// the next (SRD 5.1, "Death Saving Throws": they are reset by regaining hit points or becoming
// stable). A test whose comment says "guard" fixes a rule that the others must not change.

// keptParty is the casting party with Brisa at level 5 (Revivify, Spare the Dying, Aid and Cure
// Wounds), a potion of healing on her sheet and Toren at level 5.
func keptParty(t *testing.T) *armed {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.castingHero(t, a.campaignID, "Pensantus", classLevel("class:wizard", 5, ""),
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, []string{fireBolt},
			[]string{magicMissileSpell}, []string{magicMissileSpell}, "")
		a.bri = a.bia.castingHero(t, a.campaignID, "Brisa", classLevel("class:cleric", 5, "subclass:life"),
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{sacredFlame, spareDying}, nil,
			[]string{cureWounds, aidSpell, revivify}, "")
	})
	a.bri = a.withItems(t, a.bri, potionCommon)
	return a
}

// keptStart starts a fight of the kept party.
func keptStart(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := keptParty(t)
	e := a.castersFight(t, 1)
	return a, e
}

// torenSaves drops Toren, if he stands, and rolls one death save on each of his next turns with the
// typed faces.
func torenSaves(t *testing.T, a *armed, e *playv1.Encounter, faces ...int32) {
	t.Helper()
	if a.vitals(t, a.toren).GetHitPointsCurrent() > 0 {
		a.correct(t, a.toren, hpIs(0))
	}
	for i, face := range faces {
		if i > 0 {
			a.mustEndTurn(t, a.master, e)
		}
		a.passTo(t, e, "Toren")
		if _, err := a.deathSave(t, a.caio, e, "Toren", deathFace(face)); err != nil {
			t.Fatalf("RollDeathSave(%d) error = %v", face, err)
		}
	}
}

// nextFight ends the fight and starts another with the same party.
func nextFight(t *testing.T, a *armed, e *playv1.Encounter) *playv1.Encounter {
	t.Helper()
	a.endCombat(t, e)
	return a.castersFight(t, 1)
}

// wantCounts checks what the master reads of Toren's death saves.
func wantCounts(t *testing.T, a *armed, successes, failures int32) {
	t.Helper()
	if s, f := torenCounts(t, a); s != successes || f != failures {
		t.Errorf("Toren's death saves = %d successes, %d failures; want %d and %d", s, f, successes, failures)
	}
}

// wantSaveDue passes to Toren's turn and checks whether his player reads a death save due.
func wantSaveDue(t *testing.T, a *armed, e *playv1.Encounter, due bool) {
	t.Helper()
	a.passTo(t, e, "Toren")
	if got := byLabel(t, a.get(t, a.caio), "Toren").GetDeathSaveDue(); got != due {
		t.Errorf("Toren's death save due = %v, want %v", got, due)
	}
}

// bowHit has the Capitão shoot Toren from two squares away, so that the hit on him is no critical
// one, and the master apply 3 damage.
func bowHit(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	bowBlow(t, a, e, 3)
}

// bowBlow is bowHit with the amount the master applies, and the rules the master confirms going past.
func bowBlow(t *testing.T, a *armed, e *playv1.Encounter, amount int32, past ...playv1.MasterRule) {
	t.Helper()
	a.passTo(t, e, "Capitão Goblin")
	a.put(t, "Pensantus", 1, 1)
	a.h.roller.queue(15, 15)
	hit := a.mustAttack(t, a.master, e, "Capitão Goblin", shortBow, "Toren", confirmingAttack(inAppRoll, past))
	id := hit.GetPendingDamage().GetId()
	a.mustDamage(t, a.master, e, id, typedDamage(3))
	zeroHPApply(t, a, e, id, amount)
}

// ---- the counts go on to the next fight ----

func TestZeroHPAStableCharacterStaysStableInTheNextFight(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	torenSaves(t, a, e, 12, 12, 12)
	e = nextFight(t, a, e)
	if got := combatantState(a.get(t, a.master), "Toren"); got != playv1.CombatantState_COMBATANT_STATE_STABLE {
		t.Errorf("Toren's state = %v, want STABLE", got)
	}
	wantSaveDue(t, a, e, false)
}

func TestZeroHPFailuresGoOnToTheNextFight(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	torenSaves(t, a, e, 5, 5)
	e = nextFight(t, a, e)
	wantCounts(t, a, 0, 2)
	wantSaveDue(t, a, e, true)
}

// A damage on a character that joined stable starts the counts over.
func TestZeroHPADamageOnACharacterThatJoinedStableStartsTheCountsOver(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	torenSaves(t, a, e, 12, 12, 12)
	e = nextFight(t, a, e)
	if got := combatantState(a.get(t, a.master), "Toren"); got != playv1.CombatantState_COMBATANT_STATE_STABLE {
		t.Fatalf("Toren's state = %v, want STABLE", got)
	}
	bowHit(t, a, e)
	wantCounts(t, a, 0, 1)
}

// A character with three failures joins dying, and the master may confirm the death there.
func TestZeroHPACharacterWithThreeFailuresJoinsDying(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	torenSaves(t, a, e, 1, 5)
	e = nextFight(t, a, e)
	wantCounts(t, a, 0, 3)
	if got := combatantState(a.get(t, a.master), "Toren"); got != playv1.CombatantState_COMBATANT_STATE_DYING {
		t.Errorf("Toren's state = %v, want DYING", got)
	}
	confirmToren(t, a, e)
}

func confirmToren(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.master.combat.ConfirmDeath(t.Context(), connect.NewRequest(&playv1.ConfirmDeathRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Toren"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ConfirmDeath() error = %v", err)
	}
}

// ---- what clears the counts ----

// torenSpendsADie is Toren's player spending one d10 of his hit dice.
func torenSpendsADie(t *testing.T, a *armed) error {
	t.Helper()
	_, err := a.caio.resource.SpendHitDice(t.Context(), connect.NewRequest(&playv1.SpendHitDiceRequest{
		CampaignId: a.campaignID, CharacterId: a.toren.GetId(), Faces: 10, IdempotencyKey: newKey(),
		Roll: &playv1.SpendHitDiceRequest_RollInApp{RollInApp: true},
	}))
	return err
}

// healingOutside are the calls that give a character hit points between fights.
func healingOutside() map[string]func(t *testing.T, a *armed) error {
	cast := func(spell string, level int32) func(t *testing.T, a *armed) error {
		return func(t *testing.T, a *armed) error {
			t.Helper()
			var slot *playv1.SpellSlot
			if level > 0 {
				slot = slotOfLevel(level)
			}
			_, err := a.castOut(t, a.bia, a.bri, spell, slot, false, []*charactersv1.Character{a.toren})
			return err
		}
	}
	return map[string]func(t *testing.T, a *armed) error{
		"hit die":     torenSpendsADie,
		"Cure Wounds": cast(cureWounds, 1),
		"Aid":         cast(aidSpell, 2),
		"potion": func(t *testing.T, a *armed) error {
			t.Helper()
			_, err := (&stocked{a}).use(t, a.bia, a.bri, potionCommon, giveTo(a.toren))
			return err
		},
	}
}

// keptClearing are the healing calls and the master's own correction.
func keptClearing() map[string]func(t *testing.T, a *armed) error {
	out := healingOutside()
	out["correction"] = func(t *testing.T, a *armed) error {
		t.Helper()
		a.correct(t, a.toren, hpIs(5))
		return nil
	}
	return out
}

// Guard: a character that regains hit points between fights and falls again joins the next fight
// with no count.
func TestZeroHPGuardHitPointsBetweenFightsClearTheCounts(t *testing.T) {
	t.Parallel()
	for name, give := range keptClearing() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := keptStart(t)
			torenSaves(t, a, e, 5, 5)
			a.endCombat(t, e)
			if err := give(t, a); err != nil {
				t.Fatalf("%s error = %v", name, err)
			}
			if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got == 0 {
				t.Fatalf("Toren has 0 hit points after %s", name)
			}
			a.correct(t, a.toren, hpIs(0))
			e = a.castersFight(t, 1)
			wantCounts(t, a, 0, 0)
			wantSaveDue(t, a, e, true)
		})
	}
}

// keptRevivals bring back a character whose death the master confirmed.
func keptRevivals() map[string]func(t *testing.T, a *armed) {
	return map[string]func(t *testing.T, a *armed){
		"ReviveCharacter": func(t *testing.T, a *armed) {
			t.Helper()
			if _, err := a.master.characters.ReviveCharacter(t.Context(), connect.NewRequest(&charactersv1.ReviveCharacterRequest{
				CampaignId: a.campaignID, CharacterId: a.toren.GetId(), IdempotencyKey: newKey(),
			})); err != nil {
				t.Fatalf("ReviveCharacter() error = %v", err)
			}
		},
		"Revivify": func(t *testing.T, a *armed) {
			t.Helper()
			req, err := a.ask(a.bia, a.bri, a.toren, newKey())
			if err != nil {
				t.Fatalf("RequestRevivify() error = %v", err)
			}
			if _, err := a.answerRevivify(t, a.master, req.GetId(), true, newKey()); err != nil {
				t.Fatalf("ConfirmRevivifyTime() error = %v", err)
			}
		},
	}
}

// Guard: the dead that come back and fall again join with no count.
func TestZeroHPGuardARevivalClearsTheCounts(t *testing.T) {
	t.Parallel()
	for name, revive := range keptRevivals() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := keptStart(t)
			torenSaves(t, a, e, 1, 5)
			confirmToren(t, a, e)
			a.endCombat(t, e)
			revive(t, a)
			a.correct(t, a.toren, hpIs(0))
			a.castersFight(t, 1)
			wantCounts(t, a, 0, 0)
		})
	}
}

// keptInFight are the ways a fight gives a character back its hit points, after a failed death save.
func keptInFight() map[string]func(t *testing.T, a *armed, e *playv1.Encounter) {
	return map[string]func(t *testing.T, a *armed, e *playv1.Encounter){
		"a heal": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			torenSaves(t, a, e, 5, 5)
			a.passTo(t, e, "Brisa")
			healToren(t, a, e)
		},
		"a natural 20": func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			torenSaves(t, a, e, 5, 20)
		},
	}
}

// healToren is Brisa's Cure Wounds on Toren in the fight, dice rolled.
func healToren(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	cast := a.mustCast(t, a.bia, e, "Brisa", cureWounds, slotOfLevel(1), a.at(t, "Toren"), noCastRoll)
	a.mustDamage(t, a.bia, e, cast.GetCast().GetPendingDamages()[0].GetId(), inAppDamage)
}

// Guard: a character healed in a fight that falls again joins the next one with no count.
func TestZeroHPGuardHitPointsInAFightClearTheCounts(t *testing.T) {
	t.Parallel()
	for name, give := range keptInFight() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := keptStart(t)
			give(t, a, e)
			a.correct(t, a.toren, hpIs(0))
			nextFight(t, a, e)
			wantCounts(t, a, 0, 0)
		})
	}
}

// Guard: a stable character that spends a hit die joins above 0, and a fall there starts at 0.
func TestZeroHPGuardAStableCharacterThatSpendsAHitDieJoinsStanding(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	torenSaves(t, a, e, 12, 12, 12)
	a.endCombat(t, e)
	if err := torenSpendsADie(t, a); err != nil {
		t.Fatalf("SpendHitDice() error = %v", err)
	}
	e = a.castersFight(t, 1)
	if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got == 0 {
		t.Fatal("Toren joined at 0 hit points")
	}
	a.correct(t, a.toren, hpIs(0))
	wantCounts(t, a, 0, 0)
	wantSaveDue(t, a, e, true)
}

// A long rest gives nothing to a character at 0, and keeps its counts.
func TestZeroHPALongRestAtZeroKeepsTheCounts(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	torenSaves(t, a, e, 5, 5)
	a.endCombat(t, e)
	if err := a.rpcLongRest(t); err != nil {
		t.Fatalf("TakeRest(long) error = %v", err)
	}
	a.castersFight(t, 1)
	wantCounts(t, a, 0, 2)
}

// Spare the Dying between fights makes a character with two failures stable.
func TestZeroHPSpareTheDyingBetweenFightsLeavesTheCharacterStable(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	torenSaves(t, a, e, 5, 5)
	a.endCombat(t, e)
	a.mustCastOut(t, a.bia, a.bri, spareDying, nil, false, []*charactersv1.Character{a.toren})
	a.castersFight(t, 1)
	if got := combatantState(a.get(t, a.master), "Toren"); got != playv1.CombatantState_COMBATANT_STATE_STABLE {
		t.Errorf("Toren's state = %v, want STABLE", got)
	}
}

// ---- the undo ----

// keptUndos are changes the master takes back from a dying Toren with failures, and the failures
// that stand then and at the start of the next fight.
func keptUndos() map[string]func(t *testing.T, a *armed, e *playv1.Encounter) int32 {
	return map[string]func(t *testing.T, a *armed, e *playv1.Encounter) int32{
		"a heal": func(t *testing.T, a *armed, e *playv1.Encounter) int32 {
			t.Helper()
			torenSaves(t, a, e, 5, 5)
			a.passTo(t, e, "Brisa")
			healToren(t, a, e)
			undoLast(t, a, e) // the heal's roll
			undoLast(t, a, e) // the cast
			return 2
		},
		"a death save": func(t *testing.T, a *armed, e *playv1.Encounter) int32 {
			t.Helper()
			torenSaves(t, a, e, 5, 5)
			undoLast(t, a, e)
			return 1
		},
		"a blow absorbed by temporary hit points": func(t *testing.T, a *armed, e *playv1.Encounter) int32 {
			t.Helper()
			torenSaves(t, a, e, 5)
			a.setTemp(t, a.toren, 5)
			bowHit(t, a, e)
			wantCounts(t, a, 0, 1)
			undoLast(t, a, e)
			return 1
		},
		"a massive damage": func(t *testing.T, a *armed, e *playv1.Encounter) int32 {
			t.Helper()
			torenSaves(t, a, e, 5)
			bowBlow(t, a, e, torenMax(t, a))
			wantCounts(t, a, 0, 3)
			undoLast(t, a, e)
			return 1
		},
		"a damage at 0": func(t *testing.T, a *armed, e *playv1.Encounter) int32 {
			t.Helper()
			torenSaves(t, a, e, 5)
			bowHit(t, a, e)
			undoLast(t, a, e)
			return 1
		},
	}
}

func undoLast(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
}

func TestZeroHPTheUndoGivesBackTheCountsTheNextFightStartsWith(t *testing.T) {
	t.Parallel()
	for name, run := range keptUndos() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := keptStart(t)
			failures := run(t, a, e)
			wantCounts(t, a, 0, failures)
			nextFight(t, a, e)
			wantCounts(t, a, 0, failures)
		})
	}
}

// Guard: a fall the master takes back leaves no count behind.
func TestZeroHPGuardTheUndoOfAFallLeavesNoCount(t *testing.T) {
	t.Parallel()
	a, e := keptStart(t)
	hp := a.vitals(t, a.toren).GetHitPointsCurrent()
	a.correct(t, a.toren, hpIs(1))
	bowHit(t, a, e)
	undoLast(t, a, e)
	if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got != 1 {
		t.Fatalf("Toren after the undo has %d hit points, want 1 (of %d)", got, hp)
	}
	e = nextFight(t, a, e)
	a.correct(t, a.toren, hpIs(0))
	wantCounts(t, a, 0, 0)
	wantSaveDue(t, a, e, true)
}

// ---- three failures between fights ----

// keptState is what a refused call between fights must leave as it was: the vitals, the potion and
// the events.
func keptState(t *testing.T, a *armed) string {
	t.Helper()
	var out string
	for _, c := range []*charactersv1.Character{a.toren, a.pens, a.bri} {
		v := a.vitals(t, c)
		v.Revision, v.UpdatedAt = 0, nil
		out += asJSON(t, v)
	}
	if !(&stocked{a}).holds(t, a.bri, potionCommon) {
		out += "no potion"
	}
	return out
}

// deadBetweenFights is the kept party after a fight that left Toren with three failures.
func deadBetweenFights(t *testing.T) *armed {
	t.Helper()
	a, e := keptStart(t)
	torenSaves(t, a, e, 1, 5)
	a.endCombat(t, e)
	return a
}

// Guard: the master's correction is never refused: it is how the master overrules a death.
func TestZeroHPGuardTheMasterOverrulesThreeFailures(t *testing.T) {
	t.Parallel()
	a := deadBetweenFights(t)
	a.correct(t, a.toren, hpIs(5))
	if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got != 5 {
		t.Fatalf("Toren has %d hit points after the correction, want 5", got)
	}
	a.correct(t, a.toren, hpIs(0))
	e := a.castersFight(t, 1)
	wantCounts(t, a, 0, 0)
	wantSaveDue(t, a, e, true)
}

// Guard: a level gained at 0 hit points gives some back, and the counts go with them.
func TestZeroHPGuardALevelGainedAtZeroClearsTheCounts(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, RaceKey: "race:human",
			Classes:    []*charactersv1.ClassLevel{{ClassKey: "class:fighter", Level: 1}},
			WeaponKeys: []string{battleaxe}, FeatureChoiceKeys: styleOf("class:fighter", 1, nil), ExperiencePoints: 300,
		}}}
		res, err := a.caio.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
			CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Toren", Sheet: sheet,
		}))
		if err != nil {
			t.Fatalf("CreateCharacter(Toren) error = %v", err)
		}
		a.toren = res.Msg.GetCharacter()
	})
	alone := plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{20}, players: map[string]int32{"Toren": 5}, // the turn he falls on is not his
		at: map[string][2]int32{"Toren": {6, 5}, "Goblin": {12, 9}},
	}
	e := a.start(t, alone)
	torenSaves(t, a, e, 5, 5)
	a.endCombat(t, e)
	if _, err := a.caio.characters.LevelUpCharacter(t.Context(), connect.NewRequest(&charactersv1.LevelUpCharacterRequest{
		CampaignId: a.campaignID, CharacterId: a.toren.GetId(), Revision: a.caio.character(t, a.toren).GetRevision(),
		Choices: &charactersv1.LevelUpChoices{
			ClassKey:  "class:fighter",
			HitPoints: &charactersv1.LevelUpHitPoints{Method: charactersv1.LevelUpHitPointsMethod_LEVEL_UP_HIT_POINTS_METHOD_AVERAGE},
		},
	})); err != nil {
		t.Fatalf("LevelUpCharacter() error = %v", err)
	}
	if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got == 0 {
		t.Fatal("Toren has 0 hit points after the level")
	}
	a.correct(t, a.toren, hpIs(0))
	e = a.start(t, alone)
	wantCounts(t, a, 0, 0)
	wantSaveDue(t, a, e, true)
}

// A character with three failures regains nothing between fights, and nothing is spent on it.
func TestZeroHPHealingBetweenFightsRefusesThreeFailures(t *testing.T) {
	t.Parallel()
	calls := healingOutside()
	calls["Spare the Dying"] = func(t *testing.T, a *armed) error {
		t.Helper()
		_, err := a.castOut(t, a.bia, a.bri, spareDying, nil, false, []*charactersv1.Character{a.toren})
		return err
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := deadBetweenFights(t)
			before, events := keptState(t, a), a.events(t)
			wantBlockedBy(t, name, call(t, a), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_DEAD)
			if after := keptState(t, a); after != before || a.events(t) != events {
				t.Errorf("the refused call spent something:\nbefore %s\nafter  %s", before, after)
			}
		})
	}
}

// A table rest goes on for the others and gives a character with three failures nothing.
func TestZeroHPATableRestGivesThreeFailuresNothing(t *testing.T) {
	t.Parallel()
	for name, kind := range map[string]playv1.RestKind{"short": playv1.RestKind_REST_KIND_SHORT, "long": playv1.RestKind_REST_KIND_LONG} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := keptParty(t)
			a.setResourceUsed(t, a.toren, "second_wind", 1)
			a.setResourceUsed(t, a.bri, "channel_divinity", 1)
			e := a.castersFight(t, 1)
			torenSaves(t, a, e, 1, 5)
			a.endCombat(t, e)
			a.correct(t, a.pens, hpIs(1))
			a.rest(t, kind)
			if got := usedOf(a.vitals(t, a.toren), "second_wind"); got != 1 {
				t.Errorf("Toren's Second Wind used = %d, want 1: the rest gives him nothing", got)
			}
			if kind == playv1.RestKind_REST_KIND_LONG && a.vitals(t, a.pens).GetHitPointsCurrent() == 1 {
				t.Error("the long rest healed nobody else")
			}
			if got := usedOf(a.vitals(t, a.bri), "channel_divinity"); got != 0 {
				t.Errorf("Brisa's Channel Divinity used = %d, want 0: the rest goes on for the others", got)
			}
			a.castersFight(t, 1)
			wantCounts(t, a, 0, 3)
		})
	}
}
