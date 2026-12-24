package play

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Blur (RN-22, SRD 5.1): while the caster concentrates, any creature has disadvantage on attack
// rolls against it. These tests need the database (MEURPG_TEST_DATABASE_URL). The fixture is
// Toren, a level 5 fighter; Pensantus, a level 7 wizard with Blur and Invisibility; Brisa, a
// level 3 cleric.

const (
	blurKey = "spell:blur"
	// The source of the disadvantage an attack rolls with against a creature that carries an
	// effect like Blur.
	targetEffectSource = playv1.AdvantageSourceKind(119)
	blurSourceText     = "Nublar: desvantagem"
)

// blurHeroes makes the three heroes of the Blur and perception fixtures.
func blurHeroes(t *testing.T) func(a *armed) {
	t.Helper()
	pair := blurPair(t)
	return func(a *armed) {
		pair(a)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil,
			[]string{cureWounds, healingWord, guidingBolt})
	}
}

// blurPair are Toren and Pensantus of blurHeroes, for a test that makes its own Brisa.
func blurPair(t *testing.T) func(a *armed) {
	t.Helper()
	spells := []string{magicMissileSpell, shieldSpell, blurKey, veilKey}
	return func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
	}
}

func newBlurrers(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, blurHeroes(t))
}

// blur has Pensantus, on his turn, cast Blur on himself.
func (a *armed) blur(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	a.mustCast(t, a.ana, e, "Pensantus", blurKey, slotOfLevel(2), nil, noCastRoll)
}

// mustBlur stops the test when the cast left no card: the rest means nothing without it.
func (a *armed) mustBlur(t *testing.T) *playv1.LastingEffect {
	t.Helper()
	card := cardOf(t, byLabel(t, a.get(t, a.master), "Pensantus"), blurKey)
	if card == nil {
		t.Fatalf("Pensantus has no card of %s after the cast", blurKey)
	}
	return card
}

// carriesKind says whether the list carries the kind.
func carriesKind(sources []*playv1.AdvantageSource, kind playv1.AdvantageSourceKind) bool {
	return slices.ContainsFunc(sources, func(s *playv1.AdvantageSource) bool { return s.GetKind() == kind })
}

// battleaxeOn is Toren's battleaxe against the label, as u reads Toren's turn options.
func (a *armed) battleaxeOn(t *testing.T, u *user, e *playv1.Encounter, label string) *playv1.TargetInReach {
	t.Helper()
	tg := targetOf(a.mustOptions(t, u, e, "Toren"), battleaxe, label)
	if tg == nil {
		t.Fatalf("Toren's options have no battleaxe target %s", label)
	}
	return tg
}

// wantBlurred checks a mode and a list of sources that the blur gives disadvantage.
func wantBlurred(t *testing.T, what string, mode playv1.RollMode, sources []*playv1.AdvantageSource) {
	t.Helper()
	if mode != playv1.RollMode_ROLL_MODE_DISADVANTAGE || !carriesKind(sources, targetEffectSource) {
		t.Errorf("%s: mode %v, sources %v; want disadvantage with the source of kind %d", what, mode, sources, targetEffectSource)
	}
}

// 1 minute is 10 rounds (SRD 5.1, Blur: "Concentration, up to 1 minute"). The weapon attack and
// the spell attack against the caster roll with disadvantage, the caster's own attacks do not
// change, and the end of the concentration takes it away.
func TestBlurGivesAttacksAgainstTheCasterDisadvantageWhileItConcentrates(t *testing.T) {
	t.Parallel()
	a := newBlurrers(t)
	e := a.castersFight(t, 1)
	a.blur(t, e)
	a.wantOthersRead(t, blurKey, "Nublado")
	card := a.mustBlur(t)
	if !card.GetConcentration() || card.GetRoundsLeft() != 10 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration of 10 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	a.wantConcentrating(t, blurKey)
	a.put(t, "Capitão Goblin", 12, 2) // nobody hostile beside the caster of the bolt
	own := targetOf(a.mustOptions(t, a.ana, e, "Pensantus"), fireBolt, "Goblin")
	if own.GetRollMode() != playv1.RollMode_ROLL_MODE_NORMAL || carriesKind(own.GetSources(), targetEffectSource) {
		t.Errorf("Pensantus's own fire bolt = %v %v, want normal and no source of the blur", own.GetRollMode(), own.GetSources())
	}

	e = a.passTo(t, e, "Toren")
	weapon := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", inAppRoll).GetRoll()
	wantBlurred(t, "the battleaxe", weapon.GetMode(), weapon.GetSources())
	e = a.passTo(t, e, "Brisa")
	bolt := a.mustCast(t, a.bia, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, "Pensantus"), spellRollInApp).GetCast().GetTargets()[0]
	wantBlurred(t, "the guiding bolt", bolt.GetAttackMode(), bolt.GetAttackSources())

	e = a.passTo(t, e, "Pensantus")
	a.dropVeil(t, e) // ends Pensantus's concentration
	if cardOf(t, byLabel(t, a.get(t, a.master), "Pensantus"), blurKey) != nil {
		t.Error("the card of the blur outlasts the concentration")
	}
	e = a.passTo(t, e, "Toren")
	if after := a.battleaxeOn(t, a.caio, e, "Pensantus"); after.GetRollMode() != playv1.RollMode_ROLL_MODE_NORMAL {
		t.Errorf("after the concentration ended = %v %v, want normal", after.GetRollMode(), after.GetSources())
	}
}

// The blur is public: the master and the attacker's player read the same source and words.
func TestTheMasterAndTheAttackersPlayerReadTheBlurSource(t *testing.T) {
	t.Parallel()
	a := newBlurrers(t)
	e := a.castersFight(t, 1)
	a.blur(t, e)
	a.mustBlur(t)
	e = a.passTo(t, e, "Toren")
	for who, u := range map[string]*user{"the master": a.master, "Toren's player": a.caio} {
		tg := a.battleaxeOn(t, u, e, "Pensantus")
		i := slices.IndexFunc(tg.GetSources(), func(s *playv1.AdvantageSource) bool { return s.GetKind() == targetEffectSource })
		if i < 0 || tg.GetSources()[i].GetTextPt() != blurSourceText || tg.GetSources()[i].GetEffect() != playv1.RollMode_ROLL_MODE_DISADVANTAGE {
			t.Errorf("%s reads %v, want %q of kind %d", who, tg.GetSources(), blurSourceText, targetEffectSource)
		}
	}
}

// Desfazer of the cast takes the card and the concentration away.
func TestUndoKindSpellCastBlur(t *testing.T) {
	t.Parallel()
	a := newBlurrers(t)
	e := a.castersFight(t, 1)
	w := newUndoWatch(t, a)
	w.run(t, "Nublar", nil, func() {
		a.blur(t, e)
		a.mustBlur(t)
		a.wantConcentrating(t, blurKey)
	})
	if cardOf(t, byLabel(t, a.get(t, a.master), "Pensantus"), blurKey) != nil {
		t.Error("the card of the blur outlasts the undo")
	}
	a.wantConcentrating(t, "")
}

// The effect cast before a fight enters it with the time it has left (9 rounds after 6 seconds).
func TestBlurCastBeforeTheFightEntersItWithItsClock(t *testing.T) {
	t.Parallel()
	a := newBlurrers(t)
	a.mustCastOut(t, a.ana, a.pens, blurKey, slotOfLevel(2), false, []*charactersv1.Character{})
	if n := a.effectRows(t, a.pens.GetId(), blurKey); n != 1 {
		t.Fatalf("Pensantus has %d rows of the spell, want 1", n)
	}
	a.advanceGameTime(t, 6)
	a.closeFight(t)
	card := a.mustBlur(t)
	if !card.GetConcentration() || card.GetRoundsLeft() != 9 {
		t.Errorf("the card = concentration %v, %d rounds left; want a concentration with 9 rounds", card.GetConcentration(), card.GetRoundsLeft())
	}
	a.wantConcentrating(t, blurKey)
}
