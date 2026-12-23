package play

import (
	"errors"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Why an option is off is read from who acts: the master, whose rows stay pressable, reads it too. These tests need the
// database (MEURPG_TEST_DATABASE_URL).

const reasonActionUsed = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ACTION_USED

func TestIssue1260_TheMasterReadsWhyTheEscapeAndTheSpecialAttacksAreOff(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	c := a.arena(t, arenaPlan{at: map[string][2]int32{"Brisa": {5, 3}}})
	c.grappledByAttack(t, "Brisa", 16)
	c.advance(t, "Brisa")
	a.spendEconomyOf(t, "Brisa", true, false)

	o := c.readOptions(t, a.master, "Brisa")
	if st := o.GetContestState(); st.GetCanEscape() || st.GetEscapeReason().GetCode() != reasonActionUsed {
		t.Errorf("the master reads Brisa's escape as %v, want it off for ACTION_USED", st)
	}
	for _, kind := range []playv1.ContestAttackOptionKind{playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE, playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_SHOVE} {
		if opt := grappleOption(o, kind); opt.GetEnabled() || opt.GetReason().GetCode() != reasonActionUsed {
			t.Errorf("the master reads Brisa's %v as %v, want it off for ACTION_USED", kind, opt)
		}
	}
}

func TestIssue1260_TheMasterReadsWhyTheGrappleManeuverIsOff(t *testing.T) {
	t.Parallel()
	m := newManeuverTable(t, "4")
	e := m.passTo(t, m.castersFight(t, 1), "Pensantus")
	m.spendEconomyOf(t, "Pensantus", false, true)

	grapple := grappleOption(m.mustOptions(t, m.master, e, "Pensantus"), playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE)
	for _, o := range grapple.GetManeuvers() {
		if o.GetKey() == m.grip {
			if o.GetEnabled() || o.GetReason().GetCode() != rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED {
				t.Errorf("the master reads the grapple maneuver as %v, want it off for BONUS_ACTION_USED", o)
			}
			return
		}
	}
	t.Fatalf("the grapple %v does not list the grapple maneuver", grapple)
}

// Revivify names every rule it breaks: the spent action and, behind it, the bonus action spell limit.
func TestIssue1260_RevivifyPastTheActionAndTheBonusSpellLimitWarnsBoth(t *testing.T) {
	t.Parallel()
	a, e := newMortuaryWithout(t, "", healingWord)
	a.dies(t, e, "Toren", a.toren)
	e = a.passTo(t, a.get(t, a.master), "Ilaria")
	a.mustCast(t, a.ana, e, "Ilaria", healingWord, slotOfLevel(1), a.at(t, "Brisa"), noCastRoll)
	a.mustAttack(t, a.ana, e, "Ilaria", maceKey, "Goblin", d20(1))
	w := a.economyWarned(e, "Ilaria", ruleActionUsed, func(confirmed ...playv1.MasterRule) error {
		_, err := a.cast(t, a.master, e, "Ilaria", revivify, slotOfLevel(3), a.deadTarget(t, "Toren"), confirmingCast(withDiamonds, confirmed))
		return err
	})
	w.breaks = append(w.breaks, brk(ruleBonusSpellLimit, 0, ""))
	a.statesWarning(t, w)
}

// What refuses the master too is refused before the warning: a living character of the dead's player.
func TestIssue1260_RevivifyOfAPlayerWithALivingCharacterIsRefusedBeforeTheWarning(t *testing.T) {
	t.Parallel()
	a, e := newMortuary(t)
	a.dies(t, e, "Toren", a.toren)
	a.caio.hero(t, a.campaignID, "Nuvem", "class:fighter", "race:human", 1,
		&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
	e = a.passTo(t, a.get(t, a.master), "Ilaria")
	a.spendEconomyOf(t, "Ilaria", true, false)
	for _, confirmed := range [][]playv1.MasterRule{nil, {ruleActionUsed}} {
		_, err := a.cast(t, a.master, e, "Ilaria", revivify, slotOfLevel(3), a.deadTarget(t, "Toren"), confirmingCast(withDiamonds, confirmed))
		wantLivingCharacter(t, err)
	}
	if v := a.vitals(t, a.pens); usedSlots(v, 3) != 0 {
		t.Errorf("3rd level slots used = %d, want 0", usedSlots(v, 3))
	}
}

// wantLivingCharacter checks the refusal of RN-03, as the master reads it, and not the master's warning.
func wantLivingCharacter(t *testing.T, err error) {
	t.Helper()
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok || ce.Code() != connect.CodeFailedPrecondition {
		t.Fatalf("Revivify error = %v, want failed_precondition", err)
	}
	for _, d := range ce.Details() {
		msg, derr := d.Value()
		if blocked, ok := msg.(*charactersv1.CharacterBlocked); ok && derr == nil && blocked.GetReason() == charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_LIVING_CHARACTER_EXISTS {
			return
		}
	}
	t.Errorf("Revivify error = %v, want LIVING_CHARACTER_EXISTS and no warning", err)
}

// A table feature that spends a spell slot, with none free and the action spent, is refused before the warning.
func TestIssue1260_ATableFeatureWithNoFreeSlotIsRefusedBeforeTheWarning(t *testing.T) {
	t.Parallel()
	a := fxTableOf(t, "class:cleric", fxTrait("Chama da Mesa",
		&rulesv1.TableEffect{Type: "grant_action", Economy: "action", SpendsSlot: true, Heal: "1d8", ValuePerPoint: "1d8", TextPt: "Cura de teste."},
	))
	e := fxFight(t, a)
	key := fxActionKey(t, a, e, "Chama da Mesa")
	a.correct(t, a.toren, func(r *playv1.AdjustCharacterVitalsRequest) {
		r.SpellSlotsUsed = []*playv1.SpellSlotsUsed{{Level: 3, Used: 2}}
	})
	a.spendEconomyOf(t, "Ragna", true, false)
	for _, confirmed := range [][]playv1.MasterRule{nil, {ruleActionUsed}} {
		take := func(level int32) error {
			_, err := a.master.combat.TakeAction(t.Context(), connect.NewRequest(&playv1.TakeActionRequest{
				CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Ragna"), ActionKey: key, IdempotencyKey: newKey(),
				Spend: level, Roll: &playv1.TakeActionRequest_RollInApp{RollInApp: true}, ConfirmedRules: confirmed,
			}))
			return err
		}
		wantResourceBlocked(t, take(3), playv1.ResourceBlockedReason_RESOURCE_BLOCKED_REASON_NO_FREE_SLOT)
		wantCode(t, "TakeAction with no slot level", take(0), connect.CodeInvalidArgument)
	}
}

// The window that closed while the master read the warning of its answer refuses the confirmed answer, and spends nothing.
func TestIssue1260_AConfirmedAnswerToAWindowThatClosedIsRefused(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:goblin", "Batedor")
	a.mustReady(t, a.master, &playv1.ReadyActionRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Batedor"), IdempotencyKey: newKey(),
		TriggerText: readyTrigger, Kind: playv1.ReadiedKind_READIED_KIND_ATTACK, ActionKey: sword, TargetCombatantId: a.id(t, "Toren"),
	})
	e = a.passTo(t, e, "Toren")
	w := a.mustFire(t, e, "Batedor")
	(&cave{armed: a}).mark(t, "Toren", playv1.CoverDegree_COVER_DEGREE_TOTAL)
	answer := func(confirmed ...playv1.MasterRule) error {
		_, err := a.answerReaction(t, a.master, e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
			useTyped(1)(r)
			r.ConfirmedRules = confirmed
		})
		return err
	}
	wantMasterWarned(t, "the answer at total cover", answer(), brk(ruleTotalCover, 0, a.id(t, "Toren")))
	a.setConditions(t, e, "Batedor", "condition:paralyzed")
	before, revision := a.spentBy(t, "Batedor"), a.get(t, a.master).GetRevision()
	wantBlockedBy(t, "the confirmed answer", answer(ruleTotalCover), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN_TO_ANSWER)
	if got, now := a.spentBy(t, "Batedor"), a.get(t, a.master).GetRevision(); got != before || now != revision {
		t.Errorf("after the refusal %+v at revision %d, want %+v at %d", got, now, before, revision)
	}
}
