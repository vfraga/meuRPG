package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The roads a hit's effect takes beyond its landing (#967): a table spell's added damage, temporary hit points and
// their undo, a release inside another change, and the terms of the slot through a window.

// hitSpellShape makes the table spell of the fixture a ranged spell attack whose effect takes the creature it hits.
func hitSpellShape(s *rulesv1.TableSpell) {
	markShape(s)
	s.Attack = "ranged"
	s.Damage = []*rulesv1.TableSpellDamage{{DamageTypeKey: "damage-type:necrotic", Dice: "1d4"}}
	s.Effect.Applies = rulesv1.TableEffectApplies_TABLE_EFFECT_APPLIES_HIT
}

// newDuel is Pensantus, a level 5 wizard, and Brisa, a wizard with Shield and Ray of Frost, who has no Counterspell to
// answer a cast. With modifiers Pensantus also has a table spell that hits and leaves them.
func newDuel(t *testing.T, mods ...*tableMod) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		spells := []string{shieldSpell, acidArrow}
		if len(mods) > 0 {
			createHitSpell(t, a, "class:wizard", hitSpellOf{name: "Marca de Nanquim", key: tableMark, shape: hitSpellShape, mods: mods})
			spells = append(spells, tableMark)
		}
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil,
			[]string{rayOfFrost}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:wizard", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil,
			[]string{rayOfFrost}, []string{shieldSpell}, []string{shieldSpell})
	})
}

// castOn has Pensantus cast the spell at the target with the slot, a hit.
func (a *armed) castOn(t *testing.T, e *playv1.Encounter, spell string, slot int32, target string) *playv1.CastSpellResponse {
	t.Helper()
	return a.mustCast(t, a.ana, e, "Pensantus", spell, slotOfLevel(slot), a.at(t, target), d20Face(19))
}

// declineHit lets the hit of the cast go on without its Shield.
func (a *armed) declineHit(t *testing.T, e *playv1.Encounter, res *playv1.CastSpellResponse, target string) {
	t.Helper()
	id := a.targetOf(t, e, res, target).GetPendingDamageId()
	if _, err := a.declineReaction(t, a.master, e, id); err != nil {
		t.Fatalf("DeclineReaction() error = %v", err)
	}
}

func TestATableSpellsAddedDamageStaysOnTheCaster(t *testing.T) {
	t.Parallel()
	a := newHitCasters(t, hitSpellShape, hitMod(trigEach))
	e := a.hitFight(t)
	a.castOn(t, e, tableMark, 1, "Capitão Goblin")
	if on, hit := a.rowsOn(t, "Pensantus"), a.rowsOn(t, "Capitão Goblin"); on != 1 || hit != 0 {
		t.Fatalf("rows on the caster %d and on the creature hit %d, want 1 and 0", on, hit)
	}
	wantHitPart(t, "the caster's weapon hit", a.strike(t, e, battleaxe, "Capitão Goblin", d20(19)), true)
}

// wantTemp wants the character with this many temporary hit points.
func (a *armed) wantTemp(t *testing.T, when string, got, want int32) {
	t.Helper()
	if got != want {
		t.Errorf("%s: temporary hit points = %d, want %d", when, got, want)
	}
}

func tempMod() *tableMod { return &tableMod{Kind: modTemp, Value: 5} }

func TestTheUndoOfACastTakesBackTheTemporaryHitPointsOfItsHit(t *testing.T) {
	t.Parallel()
	a := newDuel(t, tempMod())
	e := a.hitFight(t)
	temp := func() int32 { return a.vitals(t, a.toren).GetHitPointsTemporary() }
	a.castOn(t, e, tableMark, 1, "Toren")
	a.wantTemp(t, "after the hit", temp(), 5)
	a.undoLast(t, e)
	a.wantTemp(t, "after the undo of the cast", temp(), 0)
}

func TestTheUndoChainOfAPassedShieldTakesBackTheTemporaryHitPoints(t *testing.T) {
	t.Parallel()
	a := newDuel(t, tempMod())
	e := a.hitFight(t)
	temp := func() int32 { return a.vitals(t, a.bri).GetHitPointsTemporary() }
	res := a.castOn(t, e, tableMark, 1, "Brisa")
	a.declineHit(t, e, res, "Brisa")
	a.wantTemp(t, "after Shield is passed", temp(), 5)
	a.undoLast(t, e)
	a.wantTemp(t, "after the undo of the pass", temp(), 0)
	a.undoLast(t, e)
	a.wantTemp(t, "after the undo of the cast", temp(), 0)
}

func TestAReleaseInsideAnotherChangeDoesNotGiveTheReplacedEffectBack(t *testing.T) {
	t.Parallel()
	a, e := monsterFightOn(t, newDuel(t), mageKey, "Mago")
	a.pensantusTurn(t, e)
	speed := a.speedOf(t, "Mago")
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Mago", d20(15))
	a.mustAnswer(t, a.master, e, a.shieldWindow(t).GetId(), passAnswer)
	a.passTo(t, e, "Brisa")
	a.mustAttack(t, a.bia, e, "Brisa", rayOfFrost, "Mago", d20(15))
	a.shieldWindow(t)
	a.wantSlowed(t, e, "while the second ray waits", "Mago", 1, speed-10)
	a.setConditions(t, e, "Mago", "condition:stunned") // the window closes by itself and the second ray lands
	a.wantEffects(t, e, "after the window closed", "Mago", rayOfFrost, 1)
	a.undoLast(t, e)
	a.wantSlowed(t, e, "after the undo of the conditions", "Mago", 1, speed-10)
}

func TestAWindowThatClosesByItselfPutsTheHitsEffect(t *testing.T) {
	t.Parallel()
	a, e := beamMageFight(t)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Mago", d20(15))
	a.shieldWindow(t)
	a.setConditions(t, e, "Mago", "condition:stunned")
	a.wantEffects(t, e, "after the window closed", "Mago", rayOfFrost, 1)
}

// The table rule asks the master twice: on the roll, before there is a hit, and on the hit.
func TestTheMastersCheckReleasedPutsTheHitsEffect(t *testing.T) {
	t.Parallel()
	a, e := beamFight(t)
	a.setRules(t, enemyReactionsAlways)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Goblin", d20(15))
	for _, when := range []string{"while the roll waits", "while the hit waits"} {
		w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_MASTER_CHECK)
		if w == nil {
			t.Fatalf("%s: no master's check", when)
		}
		a.wantEffects(t, e, when, "Goblin", rayOfFrost, 0)
		a.mustAnswer(t, a.master, e, w.GetId(), passAnswer)
	}
	a.wantEffects(t, e, "after both checks", "Goblin", rayOfFrost, 1)
}

// An attack that went on through AnswerReaction cannot be undone, so no undo has to give back the row it replaced.
func TestAHitAnsweredThroughAnswerReactionClosesTheUndoChain(t *testing.T) {
	t.Parallel()
	a, e := beamMageFight(t)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Mago", d20(9))
	a.mustAnswer(t, a.master, e, a.shieldWindow(t).GetId(), passAnswer)
	a.anotherAction(t)
	a.mustAttack(t, a.ana, e, "Pensantus", rayOfFrost, "Mago", d20(9))
	attack := lastUndoable(t, a)
	a.mustAnswer(t, a.master, e, a.shieldWindow(t).GetId(), passAnswer)
	wantChainClosed(t, a, attack)
}

func TestAnAcidArrowOfAHigherSlotKeepsItsDiceAndDCThroughAPassedShield(t *testing.T) {
	t.Parallel()
	a := newDuel(t)
	e := a.hitFight(t)
	res := a.castOn(t, e, acidArrow, 3, "Brisa")
	if got := a.targetOf(t, e, res, "Brisa").GetLastingEffect(); got != playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_UNSPECIFIED {
		t.Errorf("lasting effect while the hit waits = %v, want none", got)
	}
	a.declineHit(t, e, res, "Brisa")
	var dice string
	var dc int32
	if err := a.h.pool.QueryRow(t.Context(), `SELECT trigger_dice, save_dc FROM combatant_states WHERE source_key = $1`, acidArrow).Scan(&dice, &dc); err != nil {
		t.Fatalf("read the effect's row: %v", err)
	}
	if dice != "3d4" || dc != 15 {
		t.Errorf("the row has dice %q and DC %d, want 3d4 and 15", dice, dc)
	}
	a.undoLast(t, e)
	a.wantEffects(t, e, "after the undo of the pass", "Brisa", acidArrow, 0)
	a.undoLast(t, e)
	a.wantEffects(t, e, "after the undo of the cast", "Brisa", acidArrow, 0)
}

func TestTheUndoOfACastTakesAwayTheEffectItsHitPutAtOnce(t *testing.T) {
	t.Parallel()
	a := newDuel(t)
	e := a.hitFight(t)
	res := a.castOn(t, e, acidArrow, 2, "Toren")
	if got := a.targetOf(t, e, res, "Toren").GetLastingEffect(); got != playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_APPLIED {
		t.Errorf("lasting effect of a hit that lands at once = %v, want applied", got)
	}
	a.wantEffects(t, e, "after the hit", "Toren", acidArrow, 1)
	a.undoLast(t, e)
	a.wantEffects(t, e, "after the undo of the cast", "Toren", acidArrow, 0)
}
