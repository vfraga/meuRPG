package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// #1257: a master's call that breaks a rule is refused with a warning of its own and writes nothing; it goes when
// every broken rule is confirmed. These tests need the database (MEURPG_TEST_DATABASE_URL).

// spentWizard is the wizard with its action spent, the fighter out of range and behind a wall.
func spentWizard(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	o := a.useFlatMap(t, 40)
	e := a.wizardFight(t, false, map[string][2]int32{npcMage: {1, 5}, "Toren": {3, 5}, "Pensantus": {3, 7}, "Brisa": {3, 8}})
	a.mustCast(t, a.master, e, npcMage, magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Toren", 3)}, noCastRoll)
	a.put(t, "Toren", 31, 5) // 150 ft
	o.wall(grid.Square{Col: 6, Row: 5})
	return a, e
}

func TestIssue1257_ACallBreakingThreeRulesIsWarnedOnce(t *testing.T) {
	t.Parallel()
	for name, state := range map[string]func(t *testing.T, a *armed, e *playv1.Encounter) (ruleCall, int32){
		"a listed cast": func(t *testing.T, a *armed, e *playv1.Encounter) (ruleCall, int32) {
			t.Helper()
			return a.listedCall(t, e, npcMage, holdPerson, 2, a.at(t, "Toren"), noCastRoll), 90
		},
		"a spell attack line": func(t *testing.T, a *armed, e *playv1.Encounter) (ruleCall, int32) {
			t.Helper()
			return a.attackCall(t, e, npcMage, fireBolt, "Toren", twoD20(15)), 30 // beyond the range: disadvantage
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := spentWizard(t)
			toren := a.id(t, "Toren")
			call, missing := state(t, a, e)
			// The line of the Magic Missile before it breaks nothing, so only one line carries rules.
			a.statesWarning(t, warned{
				actor: npcMage, call: call, kept: a.masterLines(e),
				breaks: []*playv1.MasterRuleBreak{brk(ruleSpellRange, missing, toren), brk(ruleTotalCover, 0, toren), brk(ruleActionUsed, 0, "")},
			})
		})
	}
}

func TestIssue1257_ALegalCallWithANeedlessConfirmationGoesAndKeepsNoRule(t *testing.T) {
	t.Parallel()
	t.Run("a cast within the range", func(t *testing.T) {
		t.Parallel()
		a, e := rangeFight(t, 13) // 60 ft
		if err := a.listedCall(t, e, npcMage, holdPerson, 2, a.at(t, "Toren"), noCastRoll)(ruleSpellRange); err != nil {
			t.Fatalf("the cast error = %v", err)
		}
		wantKept(t, "the master", a.loggedRules(t, a.master, e))
	})
	t.Run("a shot with a clear line", func(t *testing.T) {
		t.Parallel()
		a, e, _ := goblinShot(t)
		if err := a.attackCall(t, e, "Goblin", shortBow, "Toren", d20(1))(ruleTotalCover); err != nil {
			t.Fatalf("the shot error = %v", err)
		}
		wantKept(t, "the master", a.loggedRules(t, a.master, e))
	})
	t.Run("a cast outside a combat within reach", func(t *testing.T) {
		t.Parallel()
		c := healerCave(t)
		c.standOn(t, c.bri, brisaSquare)
		c.standOn(t, c.toren, torenSquare)
		if err := c.outsideCall(t, c.bri, healingWord, c.toren)(ruleSpellRange, ruleTotalCover); err != nil {
			t.Fatalf("the cast error = %v", err)
		}
		wantKept(t, "the master", c.outsideRules(t, c.master))
	})
}

// A player's call with confirmed_rules is refused for that before anything else in it is looked at.
func TestIssue1257_APlayersConfirmedRulesAreRefusedFirst(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	ctx, id, rules := t.Context(), a.campaignID, []playv1.MasterRule{ruleSpellRange}
	for name, call := range map[string]func() error{
		"CastSpell": func() error {
			_, err := a.ana.combat.CastSpell(ctx, connect.NewRequest(&playv1.CastSpellRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"CastSpellOutsideCombat": func() error {
			_, err := a.ana.casting.CastSpellOutsideCombat(ctx, connect.NewRequest(&playv1.CastSpellOutsideCombatRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"RollAttack": func() error {
			_, err := a.ana.combat.RollAttack(ctx, connect.NewRequest(&playv1.RollAttackRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"TakeAction": func() error {
			_, err := a.ana.combat.TakeAction(ctx, connect.NewRequest(&playv1.TakeActionRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"UseCreatureAction": func() error {
			_, err := a.ana.combat.UseCreatureAction(ctx, connect.NewRequest(&playv1.UseCreatureActionRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"AnswerReaction": func() error {
			_, err := a.ana.combat.AnswerReaction(ctx, connect.NewRequest(&playv1.AnswerReactionRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"UseReaction": func() error {
			_, err := a.ana.combat.UseReaction(ctx, connect.NewRequest(&playv1.UseReactionRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"OfferOpportunity": func() error {
			_, err := a.ana.combat.OfferOpportunity(ctx, connect.NewRequest(&playv1.OfferOpportunityRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"StartContest": func() error {
			_, err := a.ana.contests.StartContest(ctx, connect.NewRequest(&playv1.StartContestRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"Help": func() error {
			_, err := a.ana.contests.Help(ctx, connect.NewRequest(&playv1.HelpRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"Hide": func() error {
			_, err := a.ana.contests.Hide(ctx, connect.NewRequest(&playv1.HideRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"FireReadied": func() error {
			_, err := a.ana.ready.FireReadied(ctx, connect.NewRequest(&playv1.FireReadiedRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
		"UseFeature": func() error {
			_, err := a.ana.feature.UseFeature(ctx, connect.NewRequest(&playv1.UseFeatureRequest{CampaignId: id, ConfirmedRules: rules}))
			return err
		},
	} {
		wantCode(t, "a player's "+name+" with confirmed_rules", call(), connect.CodePermissionDenied)
	}
}

// The rules of a line are read by the master and by the player of the combatant that broke them.
func TestIssue1257_TheRulesOfALineAreReadByTheMasterAndTheBreakersPlayer(t *testing.T) {
	t.Parallel()
	a, e := markedInTheatre(t, "Pensantus", "Toren")
	call := a.attackCall(t, e, "Pensantus", fireBolt, "Toren", d20(15)) // the master acts for Pensantus
	wantMasterWarned(t, "the shot", call(), brk(ruleTotalCover, 0, a.id(t, "Toren")))
	if err := call(ruleTotalCover); err != nil {
		t.Fatalf("the confirmed shot error = %v", err)
	}
	wantKept(t, "the master", a.loggedRules(t, a.master, e), ruleTotalCover)
	wantKept(t, "the breaker's player", a.loggedRules(t, a.ana, e), ruleTotalCover)
	for who, u := range map[string]*user{"another player": a.bia, "the target's player": a.caio} {
		if !readsAnAttack(a.log(t, u, e)) {
			t.Fatalf("%s reads no attack line", who)
		}
		wantKept(t, who, a.loggedRules(t, u, e))
	}
}

func readsAnAttack(log *playv1.ListCombatLogResponse) bool {
	for _, r := range log.GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK {
				return true
			}
		}
	}
	return false
}

// The same for a cast outside a combat.
func TestIssue1257_TheRulesOfACastOutsideACombatAreReadByTheMasterAndTheCastersPlayer(t *testing.T) {
	t.Parallel()
	c := walledPair(t)
	call := c.outsideCall(t, c.bri, healingWord, c.toren)
	wantMasterWarned(t, "Healing Word through a wall", call(), brk(ruleTotalCover, 0, c.toren.GetId()))
	if err := call(ruleTotalCover); err != nil {
		t.Fatalf("the confirmed cast error = %v", err)
	}
	wantKept(t, "the master", c.outsideRules(t, c.master), ruleTotalCover)
	wantKept(t, "the caster's player", c.outsideRules(t, c.bia), ruleTotalCover)
	wantKept(t, "another player", c.outsideRules(t, c.ana))
	wantKept(t, "the target's player", c.outsideRules(t, c.caio))
}

// A confirmed call that waits for a reaction goes with no new question once the reaction is answered.
func TestIssue1257_AHeldCallKeepsItsRulesWithNoNewQuestion(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		target string
		kind   playv1.ReactionKind
		call   func(t *testing.T, a *armed, e *playv1.Encounter) ruleCall
	}{
		"a cast held for Counterspell": {
			"Toren", playv1.ReactionKind_REACTION_KIND_COUNTERSPELL,
			func(t *testing.T, a *armed, e *playv1.Encounter) ruleCall {
				t.Helper()
				return a.listedCall(t, e, npcMage, magicMissileSpell, 1, []*playv1.SpellTarget{darts(a, t, "Toren", 3)}, noCastRoll)
			},
		},
		"an attack held for Shield": {
			"Pensantus", playv1.ReactionKind_REACTION_KIND_SHIELD,
			func(t *testing.T, a *armed, e *playv1.Encounter) ruleCall {
				t.Helper()
				return a.attackCall(t, e, npcMage, fireBolt, "Pensantus", d20(8))
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := counterFight(t)
			(&cave{armed: a}).mark(t, tc.target, playv1.CoverDegree_COVER_DEGREE_TOTAL)
			call := tc.call(t, a, e)
			wantMasterWarned(t, "the call", call(), brk(ruleTotalCover, 0, a.id(t, tc.target)))
			if w := a.windowOf(t, a.ana, tc.kind); w != nil {
				t.Fatalf("the warned call opened %v", w)
			}
			if err := call(ruleTotalCover); err != nil {
				t.Fatalf("the confirmed call error = %v", err)
			}
			w := a.windowOf(t, a.ana, tc.kind)
			if w == nil {
				t.Fatalf("no %v window after the confirmed call", tc.kind)
			}
			a.mustAnswer(t, a.ana, e, w.GetId(), passAnswer)
			wantKept(t, "the master", a.loggedRules(t, a.master, e), ruleTotalCover)
		})
	}
}
