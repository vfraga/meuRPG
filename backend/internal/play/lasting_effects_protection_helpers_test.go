package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Protection from Evil and Good (RN-22, SRD 5.1): while the caster concentrates, up to 10 minutes,
// aberrations, celestials, elementals, fey, fiends and undead have disadvantage to attack the
// creature touched, and cannot charm, frighten or possess it. These tests need the database
// (MEURPG_TEST_DATABASE_URL). The fixture is Toren, a level 5 fighter (or druid); Pensantus, a level
// 7 wizard with Acid Arrow; Brisa, a level 3 cleric with the spell. The creatures fight in the
// theatre of the mind, so no square changes a roll.

const (
	protectionKey  = "spell:protection-from-evil-and-good"
	protectionKind = playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_TARGET_WARD
)

func wardHeroes(t *testing.T, torenClass string) func(a *armed) {
	t.Helper()
	return func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", torenClass, "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		spells := []string{magicMissileSpell, acidArrow}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil,
			[]string{protectionKey, cureWounds})
	}
}

func newWarders(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, wardHeroes(t, "class:fighter"))
}

// mustWard stops the test when the cast left no card: the rest means nothing without it.
func (a *armed) mustWard(t *testing.T, label string) *playv1.LastingEffect {
	t.Helper()
	card := cardOf(t, byLabel(t, a.get(t, a.master), label), protectionKey)
	if card == nil {
		t.Fatalf("%s has no card of %s after the cast", label, protectionKey)
	}
	return card
}

// ward has Brisa, on her turn, cast the spell on the combatant.
func (a *armed) ward(t *testing.T, e *playv1.Encounter, label string) *playv1.Encounter {
	t.Helper()
	e = a.passTo(t, e, "Brisa")
	a.mustCast(t, a.bia, e, "Brisa", protectionKey, slotOfLevel(1), a.at(t, label), noCastRoll)
	a.mustWard(t, label)
	return e
}

// wardFight is a fight against one creature of the key with the spell on the combatant, at the
// creature's turn; the last result is the creature's label.
func wardFight(t *testing.T, a *armed, key, bearer string) (*armed, *playv1.Encounter, string) {
	t.Helper()
	a, e, foe := creatureFightOf(t, a, true, key, false)
	e = a.ward(t, e, bearer)
	e = a.passTo(t, e, foe)
	return a, e, foe
}

// strikeOn is the first attack of the attacker that reaches the target, as the master reads it.
func (a *armed) strikeOn(t *testing.T, e *playv1.Encounter, attacker, target string) (string, *playv1.TargetInReach) {
	t.Helper()
	for _, at := range a.mustOptions(t, a.master, e, attacker).GetAttackTargets() {
		if tg := targetOf(&playv1.GetTurnOptionsResponse{AttackTargets: []*playv1.AttackTargets{at}}, at.GetAttackKey(), target); tg != nil {
			return at.GetAttackKey(), tg
		}
	}
	t.Fatalf("%s has no attack on %s", attacker, target)
	return "", nil
}

// wantStrike has the master attack with the attacker and checks the mode of the options and of the
// roll, the number of d20, and whether the master reads the ward among the sources.
func (a *armed) wantStrike(t *testing.T, e *playv1.Encounter, attacker, target string, warded bool) {
	t.Helper()
	want, dice := playv1.RollMode_ROLL_MODE_NORMAL, 1
	if warded {
		want, dice = playv1.RollMode_ROLL_MODE_DISADVANTAGE, 2
	}
	key, tg := a.strikeOn(t, e, attacker, target)
	if tg.GetRollMode() != want || carriesKind(tg.GetSources(), protectionKind) != warded {
		t.Errorf("options of %s on %s: %v %v; want %v, ward %v", attacker, target, tg.GetRollMode(), tg.GetSources(), want, warded)
	}
	roll := a.mustAttack(t, a.master, e, attacker, key, target, inAppRoll).GetRoll()
	if roll.GetMode() != want || len(roll.GetD20().GetFaces()) != dice {
		t.Errorf("%s attacks %s: %v with %d d20; want %v with %d", attacker, target, roll.GetMode(), len(roll.GetD20().GetFaces()), want, dice)
	}
}

func (a *armed) dropWard(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.bia.combat.EndConcentration(t.Context(), connect.NewRequest(&playv1.EndConcentrationRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Brisa"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndConcentration() error = %v", err)
	}
}
