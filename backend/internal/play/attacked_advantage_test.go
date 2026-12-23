package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A Guiding Bolt hit gives the next attack roll against the target advantage, until the end of the caster's next turn
// (#967). These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	boltTag    = "O próximo ataque contra você tem vantagem"
	boltName   = "Raio Guiador"
	bolted     = "Capitão Goblin"
	advantaged = playv1.RollMode_ROLL_MODE_ADVANTAGE
	plainRoll  = playv1.RollMode_ROLL_MODE_NORMAL
)

// boltFight is a theatre fight where Brisa, first, has hit the Capitão with Guiding Bolt; Toren and Pensantus follow.
func boltFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newCasters(t)
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.capitao.GetId()}, {CharacterId: a.goblin.GetId()}},
		npcRolls: []int{1, 1},
		players:  map[string]int32{"Brisa": 18, "Toren": 14, "Pensantus": 10},
		reveal:   []string{bolted, "Goblin"},
		theatre:  true,
	})
	a.mustCast(t, a.bia, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, bolted), d20Face(19))
	a.wantBolt(t, e, "after the hit", 1)
	return a, e
}

func (a *armed) wantBolt(t *testing.T, e *playv1.Encounter, when string, want int) {
	t.Helper()
	a.wantEffects(t, e, when, bolted, guidingBolt, want)
}

// swing is Toren's battleaxe on the target, rolled in the app with the faces given; a hit's damage is dropped.
func (a *armed) swing(t *testing.T, e *playv1.Encounter, target string, faces ...int) *playv1.AttackRoll {
	t.Helper()
	a.h.roller.queue(faces...)
	res := a.mustAttack(t, a.caio, e, "Toren", battleaxe, target, func(r *playv1.RollAttackRequest) {
		r.Roll = &playv1.RollAttackRequest_RollInApp{RollInApp: true}
	})
	if id := res.GetPendingDamage().GetId(); id != "" {
		if _, err := a.settle(t, a.master, e, id, false); err != nil {
			t.Fatalf("DiscardPendingDamage() error = %v", err)
		}
	}
	return res.GetRoll()
}

// wantRoll wants the roll's mode, its number of d20 and, when named, a source that names the spell.
func wantRoll(t *testing.T, what string, r *playv1.AttackRoll, mode playv1.RollMode, dice int, named bool) {
	t.Helper()
	texts := sourceTextsOf(r.GetSources())
	if r.GetMode() != mode || len(r.GetD20().GetFaces()) != dice || strings.Contains(texts, boltName) != named {
		t.Errorf("%s: mode %v, d20 %v, sources %q; want %v, %d dice, the spell named: %v", what, r.GetMode(), r.GetD20().GetFaces(), texts, mode, dice, named)
	}
}

func TestTheNextAllyAttackAgainstAGuidingBoltHasAdvantageAndSpendsIt(t *testing.T) {
	t.Parallel()
	for name, faces := range map[string][]int{"a hit": {3, 15}, "a miss": {2, 3}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := boltFight(t)
			for _, ef := range a.effectsOf(t, e, bolted, guidingBolt) {
				if !slices.Contains(ef.GetTagsPt(), boltTag) {
					t.Errorf("the effect's tags = %v, want %q", ef.GetTagsPt(), boltTag)
				}
			}
			a.passTo(t, e, "Toren")
			wantRoll(t, "the first attack", a.swing(t, e, bolted, faces...), advantaged, 2, true)
			a.wantBolt(t, e, "after the attack", 0)
			wantRoll(t, "the attack after it", a.swing(t, e, bolted, 4), plainRoll, 1, false)
		})
	}
}

func TestAnAttackByTheBearerDoesNotSpendTheGuidingBolt(t *testing.T) {
	t.Parallel()
	a, e := boltFight(t)
	a.passTo(t, e, bolted)
	a.mustAttack(t, a.master, e, bolted, sword, "Toren", d20(3))
	a.wantBolt(t, e, "after the bearer's own attack", 1)
}

func TestAnAttackOnSomeoneElseDoesNotUseTheGuidingBolt(t *testing.T) {
	t.Parallel()
	a, e := boltFight(t)
	a.passTo(t, e, "Toren")
	wantRoll(t, "the attack on the goblin", a.swing(t, e, "Goblin", 3), plainRoll, 1, false)
	a.wantBolt(t, e, "after an attack on someone else", 1)
}

func TestASpellAttackSpendsTheGuidingBolt(t *testing.T) {
	t.Parallel()
	a, e := boltFight(t)
	a.mustEndTurnDiscarding(t, e)
	a.passTo(t, e, "Brisa")
	a.h.roller.queue(3, 2) // a miss: no new effect takes the place of the one spent
	res := a.mustCast(t, a.bia, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, bolted), func(r *playv1.CastSpellRequest) {
		r.Roll = &playv1.CastSpellRequest_RollInApp{RollInApp: true}
	})
	tg := res.GetCast().GetTargets()[0]
	texts := sourceTextsOf(tg.GetAttackSources())
	if tg.GetAttackMode() != advantaged || len(tg.GetAttackRoll().GetFaces()) != 2 || !strings.Contains(texts, boltName) {
		t.Errorf("the spell attack: mode %v, d20 %v, sources %q; want advantage from the spell", tg.GetAttackMode(), tg.GetAttackRoll().GetFaces(), texts)
	}
	a.wantBolt(t, e, "after the spell attack", 0)
}

func TestTheGuidingBoltCancelsADisadvantageAndIsSpent(t *testing.T) {
	t.Parallel()
	a, e := boltFight(t)
	a.passTo(t, e, "Toren")
	a.setConditions(t, e, "Toren", "condition:poisoned")
	wantRoll(t, "a poisoned attack", a.swing(t, e, bolted, 9), plainRoll, 1, true)
	a.wantBolt(t, e, "after the attack", 0)
}

func TestAnUnusedGuidingBoltEndsWithTheCastersNextTurn(t *testing.T) {
	t.Parallel()
	a, e := boltFight(t)
	a.passTo(t, e, "Pensantus")
	a.wantBolt(t, e, "after the turn it was cast in", 1)
	a.passTo(t, e, "Brisa")
	a.wantBolt(t, e, "on the caster's next turn", 1)
	a.passTo(t, e, "Toren")
	a.wantBolt(t, e, "after the caster's next turn", 0)
}

func TestTheUndoOfTheAttackThatSpentTheGuidingBoltGivesItBack(t *testing.T) {
	t.Parallel()
	a, e := boltFight(t)
	a.passTo(t, e, "Toren")
	newUndoWatch(t, a).run(t, "the attack that spends the bolt", nil, func() {
		a.swing(t, e, bolted, 2, 3)
		a.wantBolt(t, e, "after the attack", 0)
	})
	a.wantBolt(t, e, "after the undo", 1)
}

// wantListed wants the target in a list with advantage from the spell before anything is rolled.
func wantListed(t *testing.T, what string, targets []*playv1.TargetInReach) {
	t.Helper()
	for _, tg := range targets {
		if tg.GetLabel() != bolted {
			continue
		}
		if texts := sourceTextsOf(tg.GetSources()); tg.GetRollMode() != advantaged || !strings.Contains(texts, boltName) {
			t.Errorf("%s: mode %v, sources %q; want advantage from the spell", what, tg.GetRollMode(), texts)
		}
		return
	}
	t.Errorf("%s does not list %s", what, bolted)
}

func TestTheTargetListsAndThePreviewShowTheGuidingBoltBeforeTheRoll(t *testing.T) {
	t.Parallel()
	a, e := boltFight(t)
	a.passTo(t, e, "Toren")
	opts := a.mustOptions(t, a.caio, e, "Toren")
	wantListed(t, "the weapon's targets", []*playv1.TargetInReach{targetOf(opts, battleaxe, bolted)})
	wantListed(t, "a cantrip's targets", []*playv1.TargetInReach{targetOf(a.mustOptions(t, a.ana, e, "Pensantus"), fireBolt, bolted)})
	// The preview already says advantage, so asking for it is refused.
	_, err := a.caio.combat.RequestRollMode(t.Context(), connect.NewRequest(&playv1.RequestRollModeRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), AttackerId: a.id(t, "Toren"), AttackKey: battleaxe, TargetId: a.id(t, bolted),
		RollMode: advantaged, Reason: "O alvo brilha", IdempotencyKey: newKey(),
	}))
	wantCode(t, "asking for the advantage the attack already has", err, connect.CodeInvalidArgument)
	// The options list a spell's targets on a turn it can be cast.
	a.mustEndTurnDiscarding(t, e)
	a.passTo(t, e, "Brisa")
	wantListed(t, "a spell's targets", spellTargetsOf(a.mustOptions(t, a.bia, e, "Brisa"), guidingBolt).GetTargets())
}

func TestAHiddenGuidingBoltGivesAPlayerAdvantageFromAnotherSource(t *testing.T) {
	t.Parallel()
	a, e := boltFight(t)
	for _, ef := range a.effectsOf(t, e, bolted, guidingBolt) {
		if _, err := a.rpcVisibility(t, a.master, e, ef.GetId(), func(r *playv1.SetLastingEffectVisibilityRequest) { r.PlayerVisible = false }); err != nil {
			t.Fatalf("SetLastingEffectVisibility() error = %v", err)
		}
	}
	a.passTo(t, e, "Toren")
	roll := a.swing(t, e, bolted, 2, 3)
	wantRoll(t, "a player's attack", roll, advantaged, 2, false)
	if texts := sourceTextsOf(roll.GetSources()); !strings.Contains(texts, "Outra fonte") {
		t.Errorf("Toren's player reads the sources %q, want \"Outra fonte\"", texts)
	}
}
