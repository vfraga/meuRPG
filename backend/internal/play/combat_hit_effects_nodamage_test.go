package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A spell attack with no damage of its own takes what the caster's spells add to spell attacks, and its own effect lands
// once: by the hit when a damage opens, by the cast when none does. The spell is "Farpa Firme" (invented): a ranged spell
// attack that only leaves an armor class bonus on the creature it hits, beside the mark "Marca de Nanquim".

const (
	applied     = playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_APPLIED
	unspecified = playv1.LastingEffectOutcome_LASTING_EFFECT_OUTCOME_UNSPECIFIED
)

// curseShape takes the damage away from the fixture's spell attack, which then asks no concentration.
func curseShape(s *rulesv1.TableSpell) {
	hitSpellShape(s)
	s.Damage, s.Concentration, s.Duration.UpTo = nil, false, false
}

func curseOf(shape func(*rulesv1.TableSpell)) hitSpellOf {
	return hitSpellOf{name: "Farpa Firme", key: tableBarb, shape: shape, mods: []*tableMod{{Kind: modAC, Value: 2}}}
}

// curseFight is a fight in which Pensantus has both spells and, when marked names one, has marked it.
func curseFight(t *testing.T, shape func(*rulesv1.TableSpell), marked string) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newSpellHitParty(t, rayHitter, markSpellOf(markedMod()), curseOf(shape))
	e := a.hitFight(t)
	if marked != "" {
		a.castSpellMark(t, e, rayHitter, marked)
		e = a.nextTurn(t, e)
	}
	return a, e
}

func (a *armed) curse(t *testing.T, e *playv1.Encounter, face int32, target string) *playv1.CastSpellResponse {
	t.Helper()
	return a.mustCast(t, a.ana, e, "Pensantus", tableBarb, slotOfLevel(1), a.at(t, target), d20Face(face))
}

// wantCursed wants what the cast says of the target: a damage or none, its effect's outcome, and the effect's rows.
func (a *armed) wantCursed(t *testing.T, e *playv1.Encounter, res *playv1.CastSpellResponse, target string, damage bool, outcome playv1.LastingEffectOutcome, rows int) {
	t.Helper()
	got := a.targetOf(t, e, res, target)
	if (got.GetPendingDamageId() != "") != damage || got.GetLastingEffect() != outcome {
		t.Errorf("%s: damage %q and effect %v, want a damage: %v and %v", target, got.GetPendingDamageId(), got.GetLastingEffect(), damage, outcome)
	}
	a.wantEffects(t, e, "after the cast", target, tableBarb, rows)
}

// rollCurse rolls the mark's die of the hit's damage and wants it dealt.
func (a *armed) rollCurse(t *testing.T, res *playv1.CastSpellResponse, e *playv1.Encounter, target string) {
	t.Helper()
	id := a.targetOf(t, e, res, target).GetPendingDamageId()
	got := a.rollDamage(t, &playv1.PendingDamage{Id: id}, 3)
	if r := hitRoll(got); r == nil || r.GetSum() != 3 || got.GetAmount() != 3 {
		t.Errorf("the damage = %d with %v, want the d8's 3", got.GetAmount(), got.GetPartRolls())
	}
}

func (a *armed) wantNoPending(t *testing.T) {
	t.Helper()
	if n := a.pendingCount(t); n != 0 {
		t.Errorf("pending damages = %d, want none", n)
	}
}

func TestASpellAttackWithNoDamageTakesTheMarksDie(t *testing.T) {
	t.Parallel()
	a, e := curseFight(t, curseShape, "Capitão Goblin")
	res := a.curse(t, e, 19, "Capitão Goblin")
	a.wantCursed(t, e, res, "Capitão Goblin", true, applied, 1)
	a.rollCurse(t, res, e, "Capitão Goblin")
	a.wantEffects(t, e, "after the damage", "Capitão Goblin", tableBarb, 1)
}

func TestASpellAttackWithNoDamageAndNothingToAddOpensNone(t *testing.T) {
	t.Parallel()
	a, e := curseFight(t, curseShape, "")
	res := a.curse(t, e, 19, "Capitão Goblin")
	a.wantCursed(t, e, res, "Capitão Goblin", false, applied, 1)
	a.wantNoPending(t)
}

func TestASpellAttackWithNoDamageThatMissesTheMarkedDoesNothing(t *testing.T) {
	t.Parallel()
	a, e := curseFight(t, curseShape, "Capitão Goblin")
	res := a.curse(t, e, 1, "Capitão Goblin")
	a.wantCursed(t, e, res, "Capitão Goblin", false, unspecified, 0)
	a.wantNoPending(t)
}

func TestASpellAttackWithNoDamageAtTwoTargetsPutsEachEffectOnce(t *testing.T) {
	t.Parallel()
	two := func(s *rulesv1.TableSpell) {
		curseShape(s)
		s.Target = &rulesv1.TableSpellTarget{Kind: rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_CREATURES, Count: 2}
	}
	a, e := curseFight(t, two, "Capitão Goblin")
	a.h.roller.queue(19, 19)
	res := a.mustCast(t, a.ana, e, "Pensantus", tableBarb, slotOfLevel(1), a.at(t, "Capitão Goblin", "Goblin"), poolInApp)
	a.wantCursed(t, e, res, "Capitão Goblin", true, applied, 1)
	a.wantCursed(t, e, res, "Goblin", false, applied, 1)
	a.undoLast(t, e)
	a.wantEffects(t, e, "after the undo", "Capitão Goblin", tableBarb, 0)
	a.wantEffects(t, e, "after the undo", "Goblin", tableBarb, 0)
}

func TestTheUndoOfASpellAttackWithNoDamageTakesBackItsDamageAndEffect(t *testing.T) {
	t.Parallel()
	a, e := curseFight(t, curseShape, "Capitão Goblin")
	res := a.curse(t, e, 19, "Capitão Goblin")
	a.rollCurse(t, res, e, "Capitão Goblin")
	a.undoLast(t, e)
	a.wantEffects(t, e, "after the undo of the damage", "Capitão Goblin", tableBarb, 1)
	a.undoLast(t, e)
	a.wantEffects(t, e, "after the undo of the cast", "Capitão Goblin", tableBarb, 0)
	if n := a.count(t, `SELECT count(*) FROM pending_damages WHERE status = 'awaiting_roll'`); n != 0 {
		t.Errorf("damages waiting after the undo of the cast = %d, want none", n)
	}
}

func TestAConcentrationSpellAttackWithNoDamageThatReplacesTheMarkOpensNone(t *testing.T) {
	t.Parallel()
	held := func(s *rulesv1.TableSpell) {
		hitSpellShape(s)
		s.Damage = nil
	}
	a, e := curseFight(t, held, "Capitão Goblin")
	res := a.curse(t, e, 19, "Capitão Goblin")
	a.wantCursed(t, e, res, "Capitão Goblin", false, applied, 1)
	a.wantNoPending(t)
}

// shieldedCurse is the curse at Brisa, whom Pensantus has marked and who holds Shield.
func shieldedCurse(t *testing.T) (*armed, *playv1.Encounter, *playv1.CastSpellResponse) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		createHitSpell(t, a, "class:wizard", markSpellOf(markedMod()))
		createHitSpell(t, a, "class:wizard", curseOf(curseShape))
		spells := []string{tableMark, tableBarb}
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{rayOfFrost}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:wizard", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil,
			[]string{rayOfFrost}, []string{shieldSpell}, []string{shieldSpell})
	})
	e := a.hitFight(t)
	a.castSpellMark(t, e, rayHitter, "Brisa")
	e = a.nextTurn(t, e)
	res := a.curse(t, e, 8, "Brisa") // 14: over her 12, under the 17 of Shield
	a.wantCursed(t, e, res, "Brisa", true, unspecified, 0)
	return a, e, res
}

func TestShieldTurnsAwayASpellAttackWithNoDamage(t *testing.T) {
	t.Parallel()
	a, e, res := shieldedCurse(t)
	a.mustAnswer(t, a.bia, e, a.shieldWindow(t).GetId(), useAnswer(1))
	if got := a.pendingStatus(t, a.targetOf(t, e, res, "Brisa").GetPendingDamageId()); got != "discarded" {
		t.Errorf("the hit is %q after Shield, want discarded", got)
	}
	a.wantEffects(t, e, "after Shield", "Brisa", tableBarb, 0)
}

func TestAPassedShieldLetsASpellAttackWithNoDamageLandOnce(t *testing.T) {
	t.Parallel()
	a, e, res := shieldedCurse(t)
	a.declineHit(t, e, res, "Brisa")
	a.wantEffects(t, e, "after the pass", "Brisa", tableBarb, 1)
	a.rollCurse(t, res, e, "Brisa")
}

// lastPartKey is the key of the last part of a damage of Pensantus, the one his mark adds.
func (a *armed) lastPartKey(t *testing.T, id string) string {
	t.Helper()
	for _, p := range a.pendingOfPensantus(t, a.ana, a.get(t, a.master)) {
		if parts := p.GetParts(); p.GetId() == id && len(parts) > 0 {
			return parts[len(parts)-1].GetKey()
		}
	}
	t.Fatalf("no parts on the damage %s", id)
	return ""
}

// The player types the physical die of the mark: under the type the mark states, or, when it states none, under the part's
// own key.
func TestTheMarksDieOfASpellWithNoDamageIsTypedFromPhysicalDice(t *testing.T) {
	t.Parallel()
	for name, stated := range map[string]string{"by its damage type": necroticType, "by its part": ""} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mark := markedMod(func(m *tableMod) { m.DamageType = stated })
			a := newSpellHitParty(t, rayHitter, markSpellOf(mark), curseOf(curseShape))
			e := a.hitFight(t)
			a.castSpellMark(t, e, rayHitter, "Capitão Goblin")
			e = a.nextTurn(t, e)
			res := a.curse(t, e, 19, "Capitão Goblin")
			id := a.targetOf(t, e, res, "Capitão Goblin").GetPendingDamageId()
			part := &playv1.TypedPart{DamageType: stated, Sum: 5}
			if stated == "" {
				part.PartKey = a.lastPartKey(t, id)
			}
			got := a.mustDamage(t, a.ana, a.get(t, a.master), id, typedParts(part)).GetPendingDamage()
			if r := hitRoll(got); r == nil || r.GetSum() != 5 || got.GetAmount() != 5 {
				t.Errorf("the damage = %d with %v, want the typed 5", got.GetAmount(), got.GetPartRolls())
			}
		})
	}
}
