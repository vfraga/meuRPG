package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A confirmed off-hand attack with the bonus action spent is still the off-hand attack.
func TestIssue1260_AConfirmedOffHandAttackStaysABonusActionAttack(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.heroWith(t, a.campaignID, "Toren", classLevel("class:fighter", 1, ""), abilities(16, 13, 14, 10, 8), []string{shortsword, dagger}, nil,
			[]string{"feature:fighter-fighting-style-defense"})
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 16, 8), nil, []string{fireBolt})
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 1, abilities(10, 16, 14, 10, 8), []string{rapier}, nil)
	})
	e := a.closeFight(t)
	a.mustAttack(t, a.master, e, "Toren", shortsword, "Goblin", d20(1))
	a.spendEconomyOf(t, "Toren", true, true)
	var res *playv1.RollAttackResponse
	a.statesEconomy(t, e, "Toren", ruleBonusActionUsed, func(confirmed ...playv1.MasterRule) error {
		got, err := a.attack(t, a.master, e, "Toren", dagger, "Goblin", confirmingAttack(d20(15), confirmed))
		res = got
		return err
	})
	if p := wantHit(t, "the off hand", res, hit); p.GetBonus() != 0 {
		t.Errorf("off hand damage bonus = %d, want none (no ability modifier)", p.GetBonus())
	}
	if n := a.attacksMade(t, "Toren"); n != 1 {
		t.Errorf("attacks_made = %d, want 1 (the off hand is not the Attack action's)", n)
	}
	pending := func() int { return len(a.mustOptions(t, a.master, e, "Toren").GetPendingDamages()) }
	before := pending()
	(&cave{armed: a}).undoLast(t)
	if c := byLabel(t, a.get(t, a.master), "Toren"); before != 1 || pending() != 0 || !c.GetBonusActionUsed() || a.attacksMade(t, "Toren") != 1 {
		t.Errorf("after the undo: %d pending damages (%d before), bonus action used %v, attacks %d; want 0 (1 before), true and 1",
			pending(), before, c.GetBonusActionUsed(), a.attacksMade(t, "Toren"))
	}
}

// Healing Word, then Cure Wounds with the action spent, breaks two rules: one warning names both and the line keeps both.
func TestIssue1260_ASpellPastTheActionAndTheBonusSpellLimitWarnsBoth(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.passTo(t, a.castersFight(t, 1), "Brisa")
	a.mustCast(t, a.bia, e, "Brisa", healingWord, slotOfLevel(1), a.at(t, "Toren"), noCastRoll)
	a.spendEconomyOf(t, "Brisa", true, true)
	w := a.economyWarned(e, "Brisa", ruleActionUsed, a.listedCall(t, e, "Brisa", cureWounds, 1, a.at(t, "Toren"), noCastRoll))
	w.breaks = append(w.breaks, brk(ruleBonusSpellLimit, 0, ""))
	a.statesWarning(t, w)
}

// A spent resource is refused before the question, for the master too: there is no rule to confirm for it.
func TestIssue1260_ASpentResourceIsRefusedBeforeTheWarning(t *testing.T) {
	t.Parallel()
	noUses := playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_USES
	check := func(t *testing.T, call ruleCall, confirmed playv1.MasterRule) {
		t.Helper()
		wantBlockedBy(t, "with nothing confirmed", call(), noUses)
		wantBlockedBy(t, "confirmed", call(confirmed), noUses)
	}
	t.Run("TakeAction", func(t *testing.T) {
		t.Parallel()
		a, e := torenAfterItsAttack(t)
		a.spendEconomyOf(t, "Toren", true, true)
		a.correct(t, a.toren, func(r *playv1.AdjustCharacterVitalsRequest) {
			r.ResourcesUsed = []*playv1.ResourceUsed{{Key: "second_wind", Used: 1}}
		})
		check(t, a.takeCall(t, e, "Toren", secondWind), ruleBonusActionUsed)
		_, err := a.action(t, a.caio, e, "Toren", secondWind)
		wantBlockedBy(t, "the player's", err, blockedBonusUsed)
	})
	t.Run("UseFeature", func(t *testing.T) {
		t.Parallel()
		m := newFeatureTable(t)
		e := m.fight(t)
		m.spendEconomyOf(t, "Pensantus", false, true)
		m.correct(t, m.pens, func(r *playv1.AdjustCharacterVitalsRequest) {
			r.ResourcesUsed = []*playv1.ResourceUsed{{Key: callsKey, Used: 2}}
		})
		check(t, m.featureCall(t, e, "Pensantus", "Chamado"), ruleBonusActionUsed)
	})
	t.Run("an NPC's innate spell", func(t *testing.T) {
		t.Parallel()
		a, e := monsterFight(t, "monster:couatl", "Couatl")
		e = a.passTo(t, e, "Couatl")
		source := grantOf(a.mustOptions(t, a.master, e, "Couatl"), "spell:bless").GetSourceKey()
		a.spendEconomyOf(t, "Couatl", true, false)
		a.execSQL(t, `UPDATE combatants SET slots_used = '{"res:innate_3_day_bless": 3}' WHERE id = $1`, a.id(t, "Couatl"))
		check(t, func(confirmed ...playv1.MasterRule) error {
			_, err := a.cast(t, a.master, e, "Couatl", "spell:bless", nil, a.at(t, "Toren"), confirmingCast(func(r *playv1.CastSpellRequest) { r.GrantedBy = source }, confirmed))
			return err
		}, ruleActionUsed)
		var used int
		if err := a.h.pool.QueryRow(t.Context(), `SELECT (slots_used->>'res:innate_3_day_bless')::int FROM combatants WHERE id = $1`, a.id(t, "Couatl")).Scan(&used); err != nil || used != 3 {
			t.Errorf("uses spent = %d (%v), want 3", used, err)
		}
	})
}
