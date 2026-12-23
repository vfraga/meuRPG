package play

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// flurryStrikes is how many unarmed strikes Flurry of Blows makes.
const flurryStrikes = 2

// flurryOfBlows is the monk's bonus action that spends 1 ki point for two
// unarmed strikes.
const flurryOfBlows = combat.FlurryOfBlowsKey

// traitsOf is what the bonus action rules read of a sheet attack.
func traitsOf(a link.Attack) combat.AttackTraits {
	return combat.AttackTraits{Spell: a.Spell, Melee: a.Melee, Light: a.Light, Unarmed: a.Unarmed, MartialArts: a.MartialArts}
}

// lastAttack is the sheet attack the combatant made last with its action this
// turn.
func lastAttack(sheet link.Sheet, c playdb.Combatant) (link.Attack, bool) {
	if c.ActionAttackKey == nil {
		return link.Attack{}, false
	}
	if *c.ActionAttackKey == combat.ContestAttackKey {
		// A grapple or a shove made the Attack action: see combat.ContestAttackKey.
		return link.Attack{Key: combat.ContestAttackKey, Melee: true}, true
	}
	i := slices.IndexFunc(sheet.Attacks, func(a link.Attack) bool { return a.Key == *c.ActionAttackKey })
	if i < 0 {
		return link.Attack{}, false
	}
	return sheet.Attacks[i], true
}

// attackEconomy is what an attack (not a reaction) costs. It is the
// action when the action is free; the next attack of the Attack action when
// Extra Attack leaves one; the next beam of the cantrip the action cast; and
// otherwise the bonus action, when a bonus action attack rule lets it (Flurry
// of Blows, the Berserker's Frenzy, Martial Arts, Two-Weapon Fighting). frenzy says a
// frenzied rage that began in an earlier turn is on. It returns the rule that made
// it a bonus action attack, or the error that says why it cannot be made.
func attackEconomy(attacker playdb.Combatant, sheet link.Sheet, attack link.Attack, frenzy bool) (combat.BonusKind, error) {
	last, hasLast := lastAttack(sheet, attacker)
	if attack.Spell {
		return spellAttackEconomy(attacker, attack, last, hasLast)
	}
	perAction := max(sheet.AttacksPerAction, 1)
	castCantrip := hasLast && last.Spell // the action went to a cantrip: no Attack action attacks left
	turn := turnOfAttacks(attacker, sheet.AttacksReplaced)
	if !castCantrip && combat.AttacksLeft(perAction, turn) > 0 {
		return combat.BonusNone, nil
	}
	kind := combat.BonusAttack(combat.BonusAttackTurn{
		AttackAction: attacker.ActionUsed && attacker.AttacksMade > 0 && hasLast,
		FlurryLeft:   int(attacker.BonusAttacksLeft), Last: traitsOf(last),
		NoSecondLight: combat.SecondLightWeaponMissing(lightMelee(sheet)), FrenzyReady: frenzy,
	}, traitsOf(attack))
	return bonusAttackEconomy(attacker, kind, castCantrip, perAction)
}

// turnOfAttacks is what combat.AttacksLeft reads of the combatant's turn.
func turnOfAttacks(who playdb.Combatant, replaced int) combat.TurnState {
	return combat.TurnState{AttacksReplaced: replaced, ActionUsed: who.ActionUsed, AttacksMade: int(who.AttacksMade), LastAttackKey: conv.OrZero(who.ActionAttackKey)}
}

// errActionUsed is the refusal of an attack that finds the action of the turn spent.
func errActionUsed() error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ACTION_USED, "the action of this turn is used")
}

// spellAttackEconomy is what a cantrip attack costs: the whole action, whatever the Attack
// action did; the beams of one cast (Eldritch Blast) are the exception.
func spellAttackEconomy(attacker playdb.Combatant, attack, last link.Attack, hasLast bool) (combat.BonusKind, error) {
	switch {
	case !attacker.ActionUsed:
		return combat.BonusNone, nil
	case attack.Beams > 1 && hasLast && last.Key == attack.Key && int(attacker.AttacksMade) < attack.Beams:
		return combat.BonusNone, nil
	}
	return combat.BonusNone, errActionUsed()
}

// bonusAttackEconomy settles an attack the action cannot make: the bonus action attack rule
// kind that lets it, or the refusal that says why it cannot be made. A spent bonus action keeps the kind: a master who
// goes past it still makes that bonus action attack.
func bonusAttackEconomy(attacker playdb.Combatant, kind combat.BonusKind, castCantrip bool, perAction int) (combat.BonusKind, error) {
	switch {
	case kind == combat.BonusFlurry:
		return kind, nil
	case kind != combat.BonusNone && attacker.BonusActionUsed:
		return kind, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_BONUS_ACTION_USED, "the bonus action of this turn is used")
	case kind != combat.BonusNone:
		return kind, nil
	case !castCantrip && attacker.AttacksMade > 0 && perAction > 1:
		return combat.BonusNone, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ATTACKS_USED, "the Attack action made all its attacks")
	}
	return combat.BonusNone, errActionUsed()
}

// lightMelee counts the light melee weapons the sheet carries, one per weapon.
func lightMelee(sheet link.Sheet) int {
	n := 0
	for _, a := range sheet.Attacks {
		if a.Melee && a.Light && !a.Spell {
			n++
		}
	}
	return n
}
