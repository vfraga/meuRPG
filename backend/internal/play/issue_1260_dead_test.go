package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The dead regain no hit points (SRD 5.1) and a rule the master's side breaks is asked about: where one call meets both, the
// dead come first, with no question, whatever is confirmed. These tests need the database (MEURPG_TEST_DATABASE_URL).

const blockedDead = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_DEAD

// threeFailures leaves the character at 0 hit points with three failed death saves in the fight.
func (a *armed) threeFailures(t *testing.T, character *charactersv1.Character, label string) {
	t.Helper()
	a.correct(t, character, hpIs(0))
	a.execSQL(t, `UPDATE combatants SET death_failures = 3 WHERE id = $1`, a.id(t, label))
}

// wantDeadFirst runs the call bare and with the rule confirmed, and wants the refusal of the dead both times and nothing written.
func (a *armed) wantDeadFirst(t *testing.T, call ruleCall, rule playv1.MasterRule, dead playv1.EncounterBlockedReason) {
	t.Helper()
	events := a.events(t)
	wantBlockedBy(t, "with nothing confirmed", call(), dead)
	wantBlockedBy(t, "confirmed", call(rule), dead)
	if got := a.events(t); got != events {
		t.Errorf("%d events after the refusals, want %d", got, events)
	}
}

func TestIssue1260_TheDeadAreRefusedBeforeTheWarning(t *testing.T) {
	t.Parallel()
	t.Run("a healing spell", func(t *testing.T) {
		t.Parallel()
		a, e := keptStart(t)
		e = a.passTo(t, e, "Brisa")
		a.spendEconomyOf(t, "Brisa", true, false)
		a.threeFailures(t, a.toren, "Toren")
		for _, spell := range []string{cureWounds, spareDying} {
			var slot *playv1.SpellSlot
			if spell == cureWounds {
				slot = slotOfLevel(1)
			}
			a.wantDeadFirst(t, func(confirmed ...playv1.MasterRule) error {
				_, err := a.cast(t, a.master, e, "Brisa", spell, slot, a.at(t, "Toren"), confirmingCast(noCastRoll, confirmed))
				return err
			}, ruleActionUsed, blockedDead)
		}
	})
	t.Run("a feature that heals", func(t *testing.T) {
		t.Parallel()
		m := newFeatureTable(t)
		e := m.fight(t)
		m.spendEconomyOf(t, "Pensantus", false, true)
		m.threeFailures(t, m.toren, "Toren")
		m.wantDeadFirst(t, m.featureCall(t, e, "Pensantus", "Brado"), ruleBonusActionUsed, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FEATURE_TARGET) // its list has no dead target
	})
	t.Run("Preserve Life", func(t *testing.T) {
		t.Parallel()
		a, e := channelTable(t, nil)
		a.spendEconomyOf(t, "Brisa", true, false)
		a.threeFailures(t, a.toren, "Toren")
		heal := preserve(t, a, map[string]int32{"Toren": 5})
		a.wantDeadFirst(t, func(confirmed ...playv1.MasterRule) error {
			_, err := a.takeActionRaw(t, a.master, e, "Brisa", preserveLife, func(r *playv1.TakeActionRequest) {
				heal(r)
				r.ConfirmedRules = confirmed
			})
			return err
		}, ruleActionUsed, blockedDead)
	})
	t.Run("a table's healing action", func(t *testing.T) {
		t.Parallel()
		a := fxTable(t, fxTrait("Fôlego da Mesa",
			fxPool(poolKey, "5", "long_rest"),
			&rulesv1.TableEffect{Type: "grant_action", Economy: "action", Resource: poolKey, Cost: "1", Heal: "1d6", TextPt: "Cura de teste."},
		))
		e := fxFight(t, a)
		key := fxActionKey(t, a, e, "Fôlego da Mesa")
		a.spendEconomyOf(t, "Ragna", true, false)
		a.threeFailures(t, a.bri, "Brisa")
		a.wantDeadFirst(t, func(confirmed ...playv1.MasterRule) error {
			req := &playv1.TakeActionRequest{
				CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Ragna"), IdempotencyKey: newKey(), ActionKey: key,
				HealTargetCombatantId: a.id(t, "Brisa"), ConfirmedRules: confirmed,
			}
			fxSpend(0)(req)
			_, err := a.master.combat.TakeAction(t.Context(), connect.NewRequest(req))
			return err
		}, ruleActionUsed, blockedDead)
	})
	t.Run("a healing outside a combat, past its reach", func(t *testing.T) {
		t.Parallel()
		c, priest := priestAndToren(t)
		c.correct(t, c.toren, hpIs(0))
		c.execSQL(t, `UPDATE character_vitals SET death_failures = 3 WHERE character_id = $1`, c.toren.GetId())
		c.wantDeadFirst(t, touchCall(t, c, priest).call, ruleSpellRange, blockedDead)
	})
}
