package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Which attackers the ward gives disadvantage to.

// Each of the six kinds attacks the bearer with disadvantage and still attacks others as before.
func TestProtectionGivesTheSixKindsDisadvantageAgainstTheBearerOnly(t *testing.T) {
	t.Parallel()
	for kind, key := range map[string]string{
		"aberration": "monster:otyugh",
		"celestial":  "monster:pegasus",
		"elemental":  "monster:azer",
		"fey":        "monster:satyr",
		"fiend":      "monster:lemure",
		"undead":     "monster:zombie",
	} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			a, e, foe := wardFight(t, newWarders(t), key, "Toren")
			if _, tg := a.strikeOn(t, e, foe, "Pensantus"); tg.GetRollMode() != playv1.RollMode_ROLL_MODE_NORMAL || carriesKind(tg.GetSources(), protectionKind) {
				t.Errorf("on a creature without the ward: %v %v, want normal", tg.GetRollMode(), tg.GetSources())
			}
			a.wantStrike(t, e, foe, "Toren", true)
		})
	}
}

// A beast and a humanoid attack the bearer as before.
func TestProtectionDoesNothingAgainstABeastOrAHumanoid(t *testing.T) {
	t.Parallel()
	for kind, key := range map[string]string{"beast": "monster:wolf", "humanoid": "monster:orc"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			a, e, foe := wardFight(t, newWarders(t), key, "Toren")
			a.wantStrike(t, e, foe, "Toren", false)
		})
	}
}

// A creature with no type (a hand-made NPC) and a player character are none of the six.
func TestProtectionDoesNothingAgainstNoTypeOrAPlayerCharacter(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ attacker, key string }{
		"a creature with no type": {"Goblin", sword},
		"a player character":      {"Pensantus", fireBolt},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newWarders(t)
			_, e, _ := creatureFightOf(t, a, true, "monster:zombie", false)
			e = a.ward(t, e, "Toren")
			e = a.passTo(t, e, tc.attacker)
			roll := a.mustAttack(t, a.master, e, tc.attacker, tc.key, "Toren", inAppRoll).GetRoll()
			if roll.GetMode() != playv1.RollMode_ROLL_MODE_NORMAL || len(roll.GetD20().GetFaces()) != 1 {
				t.Errorf("%s attacks the bearer: %v with %d d20, want normal with 1", tc.attacker, roll.GetMode(), len(roll.GetD20().GetFaces()))
			}
		})
	}
}

// A spell attack of an undead (the mummy lord's Guiding Bolt) reads the ward too.
func TestProtectionGivesASpellAttackOfTheSixKindsDisadvantage(t *testing.T) {
	t.Parallel()
	for target, want := range map[string]playv1.RollMode{
		"Toren":     playv1.RollMode_ROLL_MODE_DISADVANTAGE,
		"Pensantus": playv1.RollMode_ROLL_MODE_NORMAL,
	} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			a, e, foe := wardFight(t, newWarders(t), "monster:mummy-lord", "Toren")
			got := a.mustCast(t, a.master, e, foe, guidingBolt, slotOfLevel(1), a.at(t, target), spellRollInApp).GetCast().GetTargets()[0]
			if got.GetAttackMode() != want {
				t.Errorf("the bolt on %s: mode = %v, want %v", target, got.GetAttackMode(), want)
			}
		})
	}
}

// A player's spell attack on the bearer is as before.
func TestProtectionDoesNothingAgainstAPlayersSpellAttack(t *testing.T) {
	t.Parallel()
	a := newWarders(t)
	_, e, _ := creatureFightOf(t, a, true, "monster:zombie", false)
	e = a.ward(t, e, "Toren")
	e = a.passTo(t, e, "Pensantus")
	got := a.mustCast(t, a.ana, e, "Pensantus", acidArrow, slotOfLevel(2), a.at(t, "Toren"), spellRollInApp).GetCast().GetTargets()[0]
	if got.GetAttackMode() != playv1.RollMode_ROLL_MODE_NORMAL {
		t.Errorf("Pensantus's arrow on the bearer: mode = %v, want normal", got.GetAttackMode())
	}
}
