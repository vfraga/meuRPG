package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// #1260: the master's creatures past their action economy are warned, and a legal routine is not. These tests need the
// database (MEURPG_TEST_DATABASE_URL).

const (
	mummyGlare = "monster:mummy#dreadful-glare"
	frightful  = "monster:adult-red-dragon#frightful-presence"
	claw       = "basic:1"
)

const (
	ruleBonusActionUsed = playv1.MasterRule_MASTER_RULE_BONUS_ACTION_USED
	ruleReactionUsed    = playv1.MasterRule_MASTER_RULE_REACTION_USED
	ruleAttacksUsed     = playv1.MasterRule_MASTER_RULE_ATTACKS_USED
	ruleBonusSpellLimit = playv1.MasterRule_MASTER_RULE_BONUS_ACTION_SPELL_LIMIT
)

// statesEconomy states the whole warning of a call that breaks one rule of the turn's economy, which names no target.
func (a *armed) statesEconomy(t *testing.T, e *playv1.Encounter, actor string, rule playv1.MasterRule, call ruleCall) {
	t.Helper()
	a.statesWarning(t, a.economyWarned(e, actor, rule, call))
}

// economyWarned is a call of a combat that breaks one rule of the turn's economy.
func (a *armed) economyWarned(e *playv1.Encounter, actor string, rule playv1.MasterRule, call ruleCall) warned {
	return warned{actor: actor, call: call, breaks: []*playv1.MasterRuleBreak{brk(rule, 0, "")}, kept: a.masterLines(e)}
}

// statesContestEconomy is statesEconomy for a contest, whose line is written when the defender answers.
func (x *cx) statesContestEconomy(t *testing.T, actor string, rule playv1.MasterRule, call ruleCall) {
	t.Helper()
	w := x.economyWarned(x.e, actor, rule, call)
	w.answer = x.answersContest
	x.statesWarning(t, w)
}

// economyAttack is the master's RollAttack with a d20 of 1, as a reaction or not.
func (a *armed) economyAttack(t *testing.T, e *playv1.Encounter, actor, key, target string, asReaction bool) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := a.attackAs(t, a.master, e, actor, key, target, confirmingAttack(d20(1), confirmed), asReaction)
		return err
	}
}

// takeCall is the master's TakeAction.
func (a *armed) takeCall(t *testing.T, e *playv1.Encounter, actor, key string) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := a.master.combat.TakeAction(t.Context(), connect.NewRequest(&playv1.TakeActionRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, actor), ActionKey: key, IdempotencyKey: newKey(), ConfirmedRules: confirmed,
		}))
		return err
	}
}

// creatureCall is the master's UseCreatureAction, with a saving throw of 20 queued for each target.
func (a *armed) creatureCall(t *testing.T, e *playv1.Encounter, actor, action string, targets ...string) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		for range targets {
			a.h.roller.queue(20)
		}
		_, err := a.useAction(t, a.master, e, actor, action, targets,
			func(r *playv1.UseCreatureActionRequest) { r.ConfirmedRules = confirmed })
		return err
	}
}

// contestCall is the master's StartContest of the initiator; an escape has no target.
func (x *cx) contestCall(t *testing.T, purpose playv1.ContestPurpose, initiator, target string) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		x.h.roller.queue(10)
		_, err := x.startContest(t, x.master, func(r *playv1.StartContestRequest) {
			r.InitiatorId, r.Purpose, r.ConfirmedRules = x.id(t, initiator), purpose, confirmed
			if target != "" {
				r.TargetId = x.id(t, target)
			}
		})
		return err
	}
}

// helpCall is the master's Help with the ally's attack on the target.
func (x *cx) helpCall(t *testing.T, helper, ally, target string) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := x.help(t, x.master, helper, func(r *playv1.HelpRequest) {
			r.Kind, r.AllyId, r.TargetId, r.ConfirmedRules = playv1.HelpKind_HELP_KIND_ATTACK, x.id(t, ally), x.id(t, target), confirmed
		})
		return err
	}
}

// answerCall is the master's answer to a reaction window, using the reaction.
func (a *armed) answerCall(t *testing.T, e *playv1.Encounter, windowID string, slot int32) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := a.answerReaction(t, a.master, e, windowID, func(r *playv1.AnswerReactionRequest) {
			useAnswer(slot)(r)
			r.ConfirmedRules = confirmed
		})
		return err
	}
}

// offerCall is the master's OfferOpportunity.
func (a *armed) offerCall(t *testing.T, e *playv1.Encounter, mover, reactor string) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := a.master.combat.OfferOpportunity(t.Context(), connect.NewRequest(&playv1.OfferOpportunityRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), MoverId: a.id(t, mover), ReactorId: a.id(t, reactor),
			ConfirmedRules: confirmed,
		}))
		return err
	}
}

// fireCall is the master's FireReadied.
func (a *armed) fireCall(t *testing.T, e *playv1.Encounter, readiedID string) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		_, err := a.master.ready.FireReadied(t.Context(), connect.NewRequest(&playv1.FireReadiedRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), ReadiedId: readiedID, IdempotencyKey: newKey(), ConfirmedRules: confirmed,
		}))
		return err
	}
}

// featureCall is the master's UseFeature.
func (m *featureTable) featureCall(t *testing.T, e *playv1.Encounter, who, name string) ruleCall {
	t.Helper()
	return func(confirmed ...playv1.MasterRule) error {
		m.h.roller.queue(3)
		valid := m.validArgs(t, name)
		_, err := m.use(t, m.master, e, who, name, func(r *playv1.UseFeatureRequest) {
			if valid != nil { // nil: the feature takes nothing more
				valid(r)
			}
			r.ConfirmedRules = confirmed
		})
		return err
	}
}

func (a *armed) spendReaction(t *testing.T, label string) {
	t.Helper()
	a.execSQL(t, `UPDATE combatants SET reaction_used = true WHERE id = $1`, a.id(t, label))
}

func TestIssue1260_ASecondAttackOfACreatureWithNoMultiattackIsWarned(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:goblin", "Batedor")
	a.mustAttack(t, a.master, e, "Batedor", sword, "Toren", d20(1))
	a.statesEconomy(t, e, "Batedor", ruleActionUsed, a.economyAttack(t, e, "Batedor", sword, "Toren", false))
}

func TestIssue1260_ASecondSpellInTheTurnIsWarned(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.wizardFight(t, true, nil)
	a.mustCast(t, a.master, e, npcMage, magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Toren", 3)}, noCastRoll)
	a.statesEconomy(t, e, npcMage, ruleActionUsed, a.listedCall(t, e, npcMage, burningHands, 1, a.at(t, "Toren"), noCastRoll))
}

// orcAfterItsAttack is an orc on turn that has made its attack.
func orcAfterItsAttack(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := multiattackFight(t, "monster:orc", "Saqueador")
	a.mustAttack(t, a.master, e, "Saqueador", sword, "Toren", d20(1))
	return a, e
}

func TestIssue1260_DashAfterTheAttackIsWarned(t *testing.T) {
	t.Parallel()
	a, e := orcAfterItsAttack(t)
	a.statesEconomy(t, e, "Saqueador", ruleActionUsed, a.takeCall(t, e, "Saqueador", actionDash))
}

func TestIssue1260_AGrappleAfterTheAttackIsWarned(t *testing.T) {
	t.Parallel()
	a, e := orcAfterItsAttack(t)
	x := &cx{armed: a, e: e}
	x.statesContestEconomy(t, "Saqueador", ruleActionUsed, x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, "Saqueador", "Toren"))
}

func TestIssue1260_AShoveAfterTheAttackIsWarned(t *testing.T) {
	t.Parallel()
	a, e := orcAfterItsAttack(t)
	x := &cx{armed: a, e: e}
	x.statesContestEconomy(t, "Saqueador", ruleActionUsed, x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE, "Saqueador", "Toren"))
}

func TestIssue1260_HelpAfterTheAttackIsWarned(t *testing.T) {
	t.Parallel()
	a, e := orcAfterItsAttack(t)
	x := &cx{armed: a, e: e}
	a.statesEconomy(t, e, "Saqueador", ruleActionUsed, x.helpCall(t, "Saqueador", "Goblin", "Toren"))
}

func TestIssue1260_HideAfterTheAttackIsWarned(t *testing.T) {
	t.Parallel()
	a, e := orcAfterItsAttack(t)
	a.statesEconomy(t, e, "Saqueador", ruleActionUsed, func(confirmed ...playv1.MasterRule) error {
		_, err := a.master.contests.Hide(t.Context(), connect.NewRequest(&playv1.HideRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Saqueador"), ActionKey: actionHide,
			IdempotencyKey: newKey(), Roll: faces(10), ConfirmedRules: confirmed,
		}))
		return err
	})
}

func TestIssue1260_AnEscapeWithTheActionSpentIsWarned(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:orc", "Saqueador")
	x := &cx{armed: a, e: a.passTo(t, e, "Toren")}
	(&cave{armed: a}).reveal(t, "Saqueador") // Toren's player grapples it, so it must be in their sight
	x.h.roller.queue(18)
	grapple := x.mustStart(t, a.caio, func(r *playv1.StartContestRequest) {
		r.InitiatorId, r.TargetId, r.Purpose = x.id(t, "Toren"), x.id(t, "Saqueador"), playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE
	})
	x.mustRespond(t, a.master, grapple.GetContest().GetId(), playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, 2)
	x.e = a.passTo(t, x.e, "Saqueador")
	a.execSQL(t, `UPDATE combatants SET action_used = true WHERE id = $1`, a.id(t, "Saqueador"))
	x.statesContestEconomy(t, "Saqueador", ruleActionUsed, x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_ESCAPE, "Saqueador", ""))
}

func TestIssue1260_AReactionAttackWithTheReactionSpentIsWarned(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:bandit", "Salteador")
	e = a.passTo(t, e, "Toren")
	a.spendReaction(t, "Salteador")
	a.statesEconomy(t, e, "Salteador", ruleReactionUsed, a.economyAttack(t, e, "Salteador", sword, "Toren", true))
}

// mummyAfterItsRoutine is a mummy that used its Dreadful Glare and then its fist.
func mummyAfterItsRoutine(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := multiattackFight(t, "monster:mummy", "Guardião")
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
	a.mustAttack(t, a.master, e, "Guardião", sword, "Toren", d20(1))
	return a, e
}

func TestIssue1260_ASecondGlareAfterTheRoutineIsWarned(t *testing.T) {
	t.Parallel()
	a, e := mummyAfterItsRoutine(t) // the routine itself warns about nothing
	a.statesEconomy(t, e, "Guardião", ruleActionUsed, a.creatureCall(t, e, "Guardião", mummyGlare, "Brisa"))
}

// veteranRoutine is the veteran's Multiattack: two longsword attacks and one shortsword attack.
func veteranRoutine(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	for _, key := range []string{sword, sword, shortBow} { // basic:1 is the shortsword of this block
		a.mustAttack(t, a.master, e, "Mercenário", key, "Toren", d20(1))
	}
}

func TestIssue1260_AFourthAttackOfAVeteranIsWarned(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:veteran", "Mercenário")
	veteranRoutine(t, a, e)
	a.statesEconomy(t, e, "Mercenário", ruleAttacksUsed, a.economyAttack(t, e, "Mercenário", sword, "Toren", false))
}

func TestIssue1260_AVeteransThreeAttacksGoWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:veteran", "Mercenário")
	veteranRoutine(t, a, e)
}

func TestIssue1260_ADragonsFrightfulPresenceThenBiteAndClawsGoWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e, _ := dragonFight(t)
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Draco", frightful, []string{"Toren"})
	for _, key := range []string{dragonBite, claw, claw} {
		a.mustAttack(t, a.master, e, "Draco", key, "Toren", d20(1))
	}
}

// dragonRoutine makes the routine of the dragon with Frightful Presence before the attack of the given index.
func dragonRoutine(t *testing.T, at int) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e, _ := dragonFight(t)
	attacks := []string{dragonBite, claw, claw}
	for i := range len(attacks) + 1 {
		if i == at {
			a.h.roller.queue(20)
			a.mustUseAction(t, a.master, e, "Draco", frightful, []string{"Toren"})
		}
		if i < len(attacks) {
			a.mustAttack(t, a.master, e, "Draco", attacks[i], "Toren", d20(1))
		}
	}
	return a, e
}

func TestIssue1260_ADragonsFrightfulPresenceBetweenOrAfterTheAttacksIsTakenOnce(t *testing.T) {
	t.Parallel()
	for name, at := range map[string]int{"between the bite and the claws": 1, "after the claws": 3} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := dragonRoutine(t, at) // the routine itself warns about nothing
			a.statesEconomy(t, e, "Draco", ruleActionUsed, a.creatureCall(t, e, "Draco", frightful, "Brisa"))
		})
	}
}

func TestIssue1260_AnUndoneGlareIsAStepOfTheRoutineAgain(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:mummy", "Guardião")
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
	(&cave{armed: a}).undoLast(t)
	if byLabel(t, a.get(t, a.master), "Guardião").GetActionUsed() {
		t.Error("the undone glare left the action spent")
	}
	a.mustAttack(t, a.master, e, "Guardião", sword, "Toren", d20(1))
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
	(&cave{armed: a}).undoLast(t)
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
}

func TestIssue1260_AStepOfAnEarlierTurnDoesNotCount(t *testing.T) {
	t.Parallel()
	a, e := mummyAfterItsRoutine(t)
	a.passTo(t, e, "Toren")
	e = a.passTo(t, e, "Guardião")
	a.mustAttack(t, a.master, e, "Guardião", sword, "Toren", d20(1))
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
}

// The glabrezu's Multiattack may be two pincers and a spell, a step the plan cannot read. The spell is its innate
// Detect Magic: at will, so with no slot, and cast with an action.
func TestIssue1260_ASpellStepOfAMultiattackIsWarned(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:glabrezu", "Demônio")
	for range 2 {
		a.mustAttack(t, a.master, e, "Demônio", sword, "Toren", d20(1))
	}
	a.statesEconomy(t, e, "Demônio", ruleActionUsed, func(confirmed ...playv1.MasterRule) error {
		_, err := a.cast(t, a.master, e, "Demônio", "spell:detect-magic", nil, nil, confirmingCast(func(r *playv1.CastSpellRequest) {
			r.GrantedBy = "monster:glabrezu#innate-spellcasting"
			noCastRoll(r)
		}, confirmed))
		return err
	})
}

func TestIssue1260_ALegendaryAttackOffTurnGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := onToren(t)
	if _, err := a.legendaryAttack(t, e, "Draco", "tail-attack", dragonTail, "Toren", 1); err != nil {
		t.Fatalf("legendary attack error = %v", err)
	}
	if got := a.spentOn(t, "Draco"); got != 1 {
		t.Errorf("the dragon spent %d legendary actions, want 1", got)
	}
	if byLabel(t, a.get(t, a.master), "Draco").GetActionUsed() {
		t.Error("the legendary attack spent the dragon's action")
	}
}

func TestIssue1260_AnUndoneAttackGivesTheActionBackWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:goblin", "Batedor")
	a.mustAttack(t, a.master, e, "Batedor", sword, "Toren", d20(1))
	(&cave{armed: a}).undoLast(t)
	a.mustAttack(t, a.master, e, "Batedor", sword, "Toren", d20(1))
}

func TestIssue1260_AGlareAfterTheFistGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:mummy", "Guardião")
	a.mustAttack(t, a.master, e, "Guardião", sword, "Toren", d20(1))
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
}

// The master makes a legal two-weapon attack for Toren, who has no fighting style that adds the modifier.
func TestIssue1260_TheMastersOffHandAttackForAPlayerGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.heroWith(t, a.campaignID, "Toren", classLevel("class:fighter", 1, ""), abilities(16, 13, 14, 10, 8), []string{shortsword, dagger}, nil,
			[]string{"feature:fighter-fighting-style-defense"})
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 16, 8), nil, []string{fireBolt})
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 1, abilities(10, 16, 14, 10, 8), []string{rapier}, nil)
	})
	e := a.closeFight(t)
	a.mustAttack(t, a.master, e, "Toren", shortsword, "Goblin", d20(1))
	p := wantHit(t, "off hand", a.mustAttack(t, a.master, e, "Toren", dagger, "Goblin", d20(15)), hit)
	if p.GetBonus() != 0 {
		t.Errorf("off hand damage bonus = %d, want none (no ability modifier)", p.GetBonus())
	}
}

// torenAfterItsAttack is Toren on turn with his one attack made by his player.
func torenAfterItsAttack(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(1))
	return a, e
}

func TestIssue1260_TheMastersSecondAttackForAnAbsentPlayerIsWarned(t *testing.T) {
	t.Parallel()
	a, e := torenAfterItsAttack(t)
	a.statesEconomy(t, e, "Toren", ruleActionUsed, a.economyAttack(t, e, "Toren", battleaxe, "Goblin", false))
}

func TestIssue1260_APlayersSecondAttackIsStillRefused(t *testing.T) {
	t.Parallel()
	a, e := torenAfterItsAttack(t)
	_, err := a.attack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(1))
	wantBlockedBy(t, "a second attack", err, blockedActionUsed)
}

func TestIssue1260_TheMastersBonusFeatureWithTheBonusActionSpentIsWarned(t *testing.T) {
	t.Parallel()
	m := newFeatureTable(t)
	e := m.fight(t)
	m.h.roller.queue(3)
	m.mustUse(t, m.master, e, "Pensantus", "Brado", m.validArgs(t, "Brado"))
	m.statesEconomy(t, e, "Pensantus", ruleBonusActionUsed, m.featureCall(t, e, "Pensantus", "Brado"))
	overridden := 0
	for _, l := range logLinesOf(t, m.armed, m.master, e, playv1.CombatLogKind_COMBAT_LOG_KIND_FEATURE_USED) {
		if l.GetFeatureUsed().GetOverridden() {
			overridden++
		}
	}
	if overridden != 1 {
		t.Errorf("%d uses read as overridden, want the confirmed one", overridden)
	}
}

func TestIssue1260_TheMastersBonusSpellWithQuickenedAndTheBonusActionSpentIsWarned(t *testing.T) {
	t.Parallel()
	a := newResourceTableWith(t, []string{rules.MetamagicQuickened, rules.MetamagicSubtle})
	e := a.sorcererFight(t, nil)
	a.execSQL(t, `UPDATE combatants SET bonus_action_used = true WHERE id = $1`, a.id(t, "Nael"))
	a.statesEconomy(t, e, "Nael", ruleBonusActionUsed, func(confirmed ...playv1.MasterRule) error {
		req := &playv1.CastSpellRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CasterId: a.id(t, "Nael"), SpellKey: burningHands, Slot: slotOfLevel(1),
			Targets: a.at(t, "Goblin"), IdempotencyKey: newKey(), Metamagic: []*playv1.MetamagicChoice{choice(rules.MetamagicQuickened)},
			Roll: &playv1.CastSpellRequest_RollInApp{RollInApp: true}, ConfirmedRules: confirmed,
		}
		a.placeArea(t, req)
		_, err := a.master.combat.CastSpell(t.Context(), connect.NewRequest(req))
		return err
	})
}

func TestIssue1260_ASpellAfterABonusActionSpellIsWarned(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.passTo(t, a.castersFight(t, 1), "Brisa")
	a.mustCast(t, a.bia, e, "Brisa", healingWord, slotOfLevel(1), a.at(t, "Toren"), noCastRoll)
	a.statesEconomy(t, e, "Brisa", ruleBonusSpellLimit, a.listedCall(t, e, "Brisa", cureWounds, 1, a.at(t, "Toren"), noCastRoll))
}

// A second Surto de ação in a turn has no rule of its own: the master's goes with no question.
func TestIssue1260_TheMastersSecondActionSurgeGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 17, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 16, 8), nil, []string{fireBolt})
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 2, abilities(10, 16, 14, 10, 8), []string{rapier}, nil)
	})
	e := a.threeAndAGoblin(t)
	for range 2 {
		if _, err := a.feature(t, a.master, e, "Toren", actionSurgeKey, noTakeRoll); err != nil {
			t.Fatalf("Surto de ação by the master error = %v", err)
		}
	}
}

// Flurry of Blows before the Attack action has no rule of its own either.
func TestIssue1260_TheMastersFlurryBeforeTheAttackGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.heroWith(t, a.campaignID, "Toren", classLevel("class:monk", 3, ""), abilities(10, 16, 14, 14, 8), nil, nil, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 16, 8), nil, []string{fireBolt})
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 2, abilities(10, 16, 14, 10, 8), []string{rapier}, nil)
	})
	e := a.threeAndAGoblin(t)
	if _, err := a.action(t, a.master, e, "Toren", flurry); err != nil {
		t.Fatalf("Flurry of Blows by the master error = %v", err)
	}
}

// twoScimitarFight is a goblin, with a scimitar in each of the two lines of its block, on turn without a map.
func twoScimitarFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	line := &charactersv1.BasicAttack{Name: "Cimitarra", AttackBonus: 4, DamageDiceCount: 1, DamageDiceSides: 6, DamageBonus: 2, DamageType: charactersv1.DamageType_DAMAGE_TYPE_SLASHING}
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_MINION, Name: "Duelista",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Basic{Basic: &charactersv1.BasicSheet{
			HitPointsMax: 7, ArmorClass: 12, SpeedFt: 30, Attacks: []*charactersv1.BasicAttack{line, line},
		}}},
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(Duelista) error = %v", err)
	}
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: res.Msg.GetCharacter().GetId()}}, npcRolls: []int{20}, reveal: []string{"Duelista"},
		players: map[string]int32{"Toren": 10, "Pensantus": 5, "Brisa": 1}, theatre: true,
	})
	return a, e
}

func TestIssue1260_AnotherLineOfTheBlockIsNoFreeOffHandAttack(t *testing.T) {
	t.Parallel()
	a, e := twoScimitarFight(t)
	wantDamage := func(res *playv1.RollAttackResponse) {
		t.Helper()
		if got := a.mustDamage(t, a.master, e, res.GetPendingDamage().GetId(), typedDamage(3)).GetPendingDamage().GetAmount(); got != 5 {
			t.Errorf("damage = %d, want 5 (the die and the line's modifier)", got)
		}
	}
	wantDamage(a.mustAttack(t, a.master, e, "Duelista", sword, "Toren", d20(19)))
	var second *playv1.RollAttackResponse
	a.statesEconomy(t, e, "Duelista", ruleActionUsed, func(confirmed ...playv1.MasterRule) error {
		res, err := a.attack(t, a.master, e, "Duelista", shortBow, "Toren", confirmingAttack(d20(19), confirmed)) // the second line
		second = res
		return err
	})
	if second != nil {
		wantDamage(second)
	}
}
