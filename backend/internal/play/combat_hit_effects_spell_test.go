package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The damage of a marked_target on the caster's spell attacks (spell_attacks). These tests need the database
// (MEURPG_TEST_DATABASE_URL). The spells are "Marca de Nanquim" and, for the concentration that replaces it, "Farpa
// Firme" (both invented). The Capitão Goblin is the marked one and the Goblin is not.

const (
	necroticType = "damage-type:necrotic"
	forceType    = "damage-type:force"
	tableBarb    = "spell:farpa-firme@mesa"
)

// markedMod is a marked_target d8 that rides on spell attacks too; edit changes it.
func markedMod(edit ...func(*tableMod)) *tableMod {
	m := hitMod(trigMarked, func(m *tableMod) { m.SpellAttacks = true })
	for _, e := range edit {
		e(m)
	}
	return m
}

// spellHitter is Pensantus with the SRD spells beside the table's: a warlock 5 for the two beams of Eldritch Blast, a
// wizard 9 for the leveled ones.
type spellHitter struct {
	class         string
	level         int32
	cantrips, srd []string
}

var (
	beamHitter = spellHitter{class: "class:warlock", level: 5, cantrips: []string{eldritchBlast}}
	rayHitter  = spellHitter{class: "class:wizard", level: 9, cantrips: []string{fireBolt}, srd: []string{scorchingRay, acidArrow, magicMissileSpell, burningHands}}
)

// newSpellHitParty is newHitParty for a caster with spell attacks.
func newSpellHitParty(t *testing.T, who spellHitter, spells ...hitSpellOf) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		book := append([]string{}, who.srd...)
		for _, h := range spells {
			createHitSpell(t, a, who.class, h)
			book = append(book, h.key)
		}
		prepared := book
		if who.class == "class:warlock" {
			prepared = nil
		}
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", who.class, "race:gnome", who.level,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 16}, nil, who.cantrips, book, prepared)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil, nil)
	})
}

// markSpellOf is Marca de Nanquim as a marked_target spell of the modifier.
func markSpellOf(mod *tableMod) hitSpellOf {
	return hitSpellOf{name: "Marca de Nanquim", key: tableMark, shape: markShape, mods: []*tableMod{mod}}
}

// castSpellMark has Pensantus mark the target, with the slot of who he is.
func (a *armed) castSpellMark(t *testing.T, e *playv1.Encounter, who spellHitter, target string) {
	t.Helper()
	slot := slotOfLevel(1)
	if who.class == "class:warlock" {
		slot = &playv1.SpellSlot{Level: 3, Pact: true}
	}
	var targets []*playv1.SpellTarget
	if target != "" {
		targets = a.at(t, target)
	}
	a.mustCast(t, a.ana, e, "Pensantus", tableMark, slot, targets, noCastRoll)
}

// markedFight is a theatre fight in which Pensantus has marked the Capitão with the modifier and has his turn again.
func markedFight(t *testing.T, who spellHitter, mod *tableMod) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newSpellHitParty(t, who, markSpellOf(mod))
	e := a.hitFight(t)
	a.castSpellMark(t, e, who, "Capitão Goblin")
	e = a.nextTurn(t, e)
	return a, e
}

// beam is one beam of Eldritch Blast that hits or misses as the d20 says: its pending damage.
func (a *armed) beam(t *testing.T, e *playv1.Encounter, target string, face int32) *playv1.PendingDamage {
	t.Helper()
	return a.strike(t, e, eldritchBlast, target, d20(face))
}

// castAttack casts a leveled spell with the d20 faces and answers its pending damages as Pensantus's player reads them
// in his options.
func (a *armed) castAttack(t *testing.T, e *playv1.Encounter, spell string, level int32, targets []*playv1.SpellTarget, faces ...int) []*playv1.PendingDamage {
	t.Helper()
	a.h.roller.queue(faces...)
	cast := a.mustCast(t, a.ana, e, "Pensantus", spell, slotOfLevel(level), targets, poolInApp)
	options := a.mustOptions(t, a.ana, e, "Pensantus").GetPendingDamages()
	var out []*playv1.PendingDamage
	for _, made := range cast.GetCast().GetPendingDamages() {
		for _, p := range options {
			if p.GetId() == made.GetId() {
				out = append(out, p)
			}
		}
	}
	if len(out) != len(cast.GetCast().GetPendingDamages()) {
		t.Fatalf("Pensantus's player reads %d of the cast's damages %v", len(out), cast.GetCast().GetPendingDamages())
	}
	return out
}

// rayAt casts Scorching Ray with its three rays on the Capitão.
func (a *armed) rayAt(t *testing.T, e *playv1.Encounter, faces ...int) []*playv1.PendingDamage {
	t.Helper()
	pending := a.castAttack(t, e, scorchingRay, 2, rayTargets(t, a, capitaoShares, "Capitão Goblin"), faces...)
	if len(pending) == 0 {
		t.Fatalf("no ray hit with %v", faces)
	}
	return pending
}

// wantSpellDie wants the part of the mark with its dice and type, doubled or not.
func wantSpellDie(t *testing.T, what string, p *playv1.PendingDamage, typ string, critical bool) {
	t.Helper()
	part := wantHitPart(t, what, p, true)
	dice := int32(1)
	if critical {
		dice = 2
	}
	if part.GetDiceCount() != dice || part.GetDiceSides() != 8 || part.GetDamageTypeKey() != typ || part.GetDoubled() != critical {
		t.Errorf("%s: the part = %v, want %dd8 of %s, doubled: %v", what, part, dice, typ, critical)
	}
}

func TestBothBeamsOnTheMarkedCreatureTakeTheSpellsDie(t *testing.T) {
	t.Parallel()
	a, e := markedFight(t, beamHitter, markedMod())
	for _, which := range []string{"the first beam", "the second beam"} {
		hit := a.beam(t, e, "Capitão Goblin", 19)
		wantSpellDie(t, which, hit, forceType, false)
		if r := hitRoll(a.rollDamage(t, hit, 1, 3)); r == nil || r.GetSum() != 3 {
			t.Errorf("%s: the part rolled %v, want the d8's 3", which, r)
		}
	}
	if all, spent := a.rows(t); all != 2 || spent != 0 {
		t.Errorf("after the beams: %d rows, %d spent, want the pair, none spent", all, spent)
	}
}

func TestEveryRayOnTheMarkedCreatureTakesTheSpellsDie(t *testing.T) {
	t.Parallel()
	a, e := markedFight(t, rayHitter, markedMod())
	pending := a.rayAt(t, e, 19, 19, 19)
	if len(pending) != 3 {
		t.Fatalf("pending damages = %d, want one for each ray", len(pending))
	}
	for _, p := range pending[:2] {
		wantSpellDie(t, "a ray", p, fireType, false)
		if r := hitRoll(a.rollDamage(t, p, 1, 1, 3)); r == nil || r.GetSum() != 3 {
			t.Errorf("the part rolled %v, want the d8's 3", r)
		}
	}
	// The third is typed: the ray's two d6 and the mark's d8 are one sum of fire.
	got := a.mustDamage(t, a.ana, e, pending[2].GetId(), typedParts(&playv1.TypedPart{DamageType: fireType, Sum: 12})).GetPendingDamage()
	if got.GetAmount() != 12 {
		t.Errorf("the typed damage = %d, want 12", got.GetAmount())
	}
}

func TestRaysSplitBetweenTheMarkedAndAnotherTakeTheDieOnTheMarkedAlone(t *testing.T) {
	t.Parallel()
	a, e := markedFight(t, rayHitter, markedMod())
	shares := map[string]int32{"Capitão Goblin": 2, "Goblin": 1}
	pending := a.castAttack(t, e, scorchingRay, 2, rayTargets(t, a, shares, "Capitão Goblin", "Goblin"), 19, 19, 19)
	marked := 0
	for _, p := range pending {
		on := p.GetTargetId() == a.id(t, "Capitão Goblin")
		wantHitPart(t, "a ray", p, on)
		if on {
			marked++
		}
	}
	if len(pending) != 3 || marked != 2 {
		t.Errorf("%d damages, %d on the marked, want 3 and 2", len(pending), marked)
	}
}

func TestACriticalBeamDoublesTheSpellsDie(t *testing.T) {
	t.Parallel()
	a, e := markedFight(t, beamHitter, markedMod())
	hit := a.beam(t, e, "Capitão Goblin", 20)
	wantSpellDie(t, "the critical beam", hit, forceType, true)
	if r := hitRoll(a.rollDamage(t, hit, 1, 1, 2, 3)); r == nil || r.GetSum() != 5 {
		t.Errorf("the part rolled %v, want 2 and 3", r)
	}
}

func TestACriticalRayDoublesTheSpellsDieOfTheMark(t *testing.T) {
	t.Parallel()
	a, e := markedFight(t, rayHitter, markedMod())
	hit := a.rayAt(t, e, 20, 1, 1)[0]
	wantSpellDie(t, "the critical ray", hit, fireType, true)
	if r := hitRoll(a.rollDamage(t, hit, 1, 1, 1, 1, 2, 3)); r == nil || r.GetSum() != 5 {
		t.Errorf("the part rolled %v, want 2 and 3", r)
	}
}

// The modifier's own type wins over the attack's.
func TestTheSpellsDieOfAStatedTypeKeepsItOnASpellAttack(t *testing.T) {
	t.Parallel()
	necrotic := markedMod(func(m *tableMod) { m.DamageType = necroticType })
	t.Run("a beam", func(t *testing.T) {
		t.Parallel()
		a, e := markedFight(t, beamHitter, necrotic)
		wantSpellDie(t, "the beam", a.beam(t, e, "Capitão Goblin", 19), necroticType, false)
	})
	t.Run("a ray", func(t *testing.T) {
		t.Parallel()
		a, e := markedFight(t, rayHitter, necrotic)
		wantSpellDie(t, "the ray", a.rayAt(t, e, 19, 19, 19)[0], necroticType, false)
	})
}

func TestABeamOffTheMarkOrThatMissesTakesNoDie(t *testing.T) {
	t.Parallel()
	a, e := markedFight(t, beamHitter, markedMod())
	wantHitPart(t, "a beam on another creature", a.beam(t, e, "Goblin", 19), false)
	if miss := a.beam(t, e, "Capitão Goblin", 1); miss.GetId() != "" {
		t.Errorf("a natural 1 opened the damage %v", miss)
	}
}

// A half damage on a miss, a saving throw and a dart that hits by itself are no spell attack that hit.
func TestASpellThatDoesNotHitByAnAttackRollTakesNoDie(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		spell   string
		level   int32
		targets func(t *testing.T, a *armed) []*playv1.SpellTarget
		faces   []int
	}{
		"the half damage of a miss": {acidArrow, 2, func(t *testing.T, a *armed) []*playv1.SpellTarget { t.Helper(); return a.at(t, "Capitão Goblin") }, []int{1}},
		"a saving throw":            {burningHands, 1, func(t *testing.T, a *armed) []*playv1.SpellTarget { t.Helper(); return a.at(t, "Capitão Goblin") }, []int{1}},
		"an automatic hit": {magicMissileSpell, 1, func(t *testing.T, a *armed) []*playv1.SpellTarget {
			t.Helper()
			return []*playv1.SpellTarget{darts(a, t, "Capitão Goblin", 3)}
		}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := markedFight(t, rayHitter, markedMod())
			pending := a.castAttack(t, e, tc.spell, tc.level, tc.targets(t, a), tc.faces...)
			if len(pending) == 0 {
				t.Fatal("the cast opened no damage, so it proves nothing")
			}
			for _, p := range pending {
				wantHitPart(t, name, p, false)
			}
		})
	}
}

// Without spell_attacks, and on every other trigger, a spell attack takes nothing: no off row either.
func TestASpellAttackTakesNothingFromASpellThatDoesNotSayIt(t *testing.T) {
	t.Parallel()
	for name, mod := range map[string]*tableMod{
		"a marked_target without it": hitMod(trigMarked),
		"next_hit":                   hitMod(trigNext),
		"next_melee_hit":             hitMod(trigMelee),
		"each_hit":                   hitMod(trigEach),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			spell := markSpellOf(mod)
			target := "Capitão Goblin"
			if mod.Trigger != trigMarked {
				spell.shape, target = nil, ""
			}
			a := newSpellHitParty(t, beamHitter, spell)
			e := a.hitFight(t)
			a.castSpellMark(t, e, beamHitter, target)
			wantHitPart(t, name, a.beam(t, e, "Capitão Goblin", 19), false)
		})
	}
}

func TestTheSaveOfTheSpellIsMadeAfterABeam(t *testing.T) {
	t.Parallel()
	a, e := markedFight(t, beamHitter, markedMod(func(m *tableMod) {
		m.Save, m.OnFailConditions, m.ConditionDuration = "wis", []string{"condition:frightened"}, spellEnd
	}))
	hit := a.beam(t, e, "Capitão Goblin", 19)
	wantSpellDie(t, "the beam", hit, forceType, false)
	a.rollDamage(t, hit, 1, 1, 2) // the beam, the mark's die, the save that fails
	if got := byLabel(t, a.get(t, a.master), "Capitão Goblin").GetConditions(); len(got) != 1 || got[0] != "condition:frightened" {
		t.Errorf("the Capitão is %v, want frightened", got)
	}
}

func TestTheUndoOfASpellAttacksDamageOffersTheDieAgain(t *testing.T) {
	t.Parallel()
	a, e := markedFight(t, rayHitter, markedMod())
	hit := a.rayAt(t, e, 19, 1, 1)[0]
	a.rollDamage(t, hit, 1, 1, 3)
	a.undoLast(t, e)
	if r := hitRoll(a.rollDamage(t, hit, 1, 1, 6)); r == nil || r.GetSum() != 6 {
		t.Errorf("the damage rolled again = %v, want the part back with its die", r)
	}
}

func TestABeamHeldByShieldKeepsTheSpellsDie(t *testing.T) {
	t.Parallel()
	for _, tt := range shieldAnswers {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			wantHeldBeamDie(t, tt.face, tt.answer, tt.lands)
		})
	}
}

func wantHeldBeamDie(t *testing.T, face int32, answer func(*playv1.AnswerReactionRequest), lands int) {
	t.Helper()
	a, e := monsterFightOn(t, newSpellHitParty(t, beamHitter, markSpellOf(markedMod())), mageKey, "Mago")
	a.pensantusTurn(t, e)
	a.castSpellMark(t, e, beamHitter, "Mago")
	if w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL); w != nil {
		a.mustAnswer(t, a.master, e, w.GetId(), passAnswer)
	}
	hit := a.beam(t, e, "Mago", face)
	wantSpellDie(t, "the beam that waits", hit, forceType, false)
	a.mustAnswer(t, a.master, e, a.shieldWindow(t).GetId(), answer)
	if lands == 0 {
		if got := a.pendingStatus(t, hit.GetId()); got != "discarded" {
			t.Errorf("the hit is %q after Shield, want discarded", got)
		}
		return
	}
	if r := hitRoll(a.rollDamage(t, hit, 1, 3)); r == nil || r.GetSum() != 3 {
		t.Errorf("the part rolled %v, want the d8's 3", r)
	}
}

// barbShape makes the second table spell a ranged spell attack that asks for concentration: casting it ends the mark.
func barbShape(s *rulesv1.TableSpell) {
	markShape(s)
	s.CastingTime = &rulesv1.TableSpellCastingTime{Unit: rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_ACTION, Amount: 1}
	s.Effect, s.Attack = nil, "ranged"
	s.Damage = []*rulesv1.TableSpellDamage{{DamageTypeKey: necroticType, Dice: "2d8"}}
}

func TestAConcentrationSpellAttackThatReplacesTheMarkTakesNoDie(t *testing.T) {
	t.Parallel()
	a := newSpellHitParty(t, rayHitter, markSpellOf(markedMod()), hitSpellOf{name: "Farpa Firme", key: tableBarb, shape: barbShape})
	e := a.hitFight(t)
	a.castSpellMark(t, e, rayHitter, "Capitão Goblin")
	e = a.nextTurn(t, e)
	if all, _ := a.rows(t); all != 2 {
		t.Fatalf("before the second spell: %d rows of the mark, want the pair", all)
	}
	pending := a.castAttack(t, e, tableBarb, 1, a.at(t, "Capitão Goblin"), 19)
	if len(pending) != 1 {
		t.Fatalf("pending damages = %v, want one", pending)
	}
	wantHitPart(t, "the attack that ends the mark", pending[0], false)
	if all, _ := a.rows(t); all != 0 {
		t.Errorf("after the cast: %d rows of the mark, want none", all)
	}
	got := a.mustDamage(t, a.ana, e, pending[0].GetId(), typedDamage(9)).GetPendingDamage()
	if got.GetAmount() != 9 || hitRoll(got) != nil {
		t.Errorf("the damage = %d with %v, want the typed 9 and no part of the mark", got.GetAmount(), got.GetPartRolls())
	}
}
