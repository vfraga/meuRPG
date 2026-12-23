package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1209: the master's grapple past the size limit is warned. These tests need the database (MEURPG_TEST_DATABASE_URL).

const ruleGrappleSize = playv1.MasterRule_MASTER_RULE_GRAPPLE_SIZE

// sizeFight is the cave with Goblin 1 (Small) on turn next to the ogre (Large).
func sizeFight(t *testing.T) *sizeCave {
	t.Helper()
	c := newCave(t)
	e := c.passTo(t, c.fight(t), "Goblin 1")
	c.aim(t, map[string][2]int32{"Ogro": {19, 5}})
	return &sizeCave{cx: &cx{armed: c.armed, e: e}, cave: c}
}

// sizeCave is a cx that can still move the cave's creatures.
type sizeCave struct {
	*cx
	cave *cave
}

func (x *sizeCave) aim(t *testing.T, at map[string][2]int32) {
	t.Helper()
	x.cave.aim(t, at)
}

func TestIssue1209_AGrapplePastTheSizeIsWarned(t *testing.T) {
	t.Parallel()
	cases := map[string]playv1.ContestPurpose{
		"grapple": playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, "shove": playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE,
	}
	for name, purpose := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			x := sizeFight(t)
			x.statesWarning(t, warned{
				actor: "Goblin 1", call: x.contestCall(t, purpose, "Goblin 1", "Ogro"),
				breaks: []*playv1.MasterRuleBreak{brk(ruleGrappleSize, 0, x.id(t, "Ogro"))}, answer: x.answersContest, kept: x.masterLines(x.e),
			})
		})
	}
}

func TestIssue1209_AGrapplePastTheSizeAndTheReachIsWarnedOnce(t *testing.T) {
	t.Parallel()
	x := sizeFight(t)
	x.aim(t, map[string][2]int32{"Ogro": {21, 5}}) // 15 ft from Goblin 1
	ogre := x.id(t, "Ogro")
	x.statesWarning(t, warned{
		actor: "Goblin 1", call: x.contestCall(t, playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE, "Goblin 1", "Ogro"),
		breaks: []*playv1.MasterRuleBreak{brk(ruleReach, 10, ogre), brk(ruleGrappleSize, 0, ogre)}, answer: x.answersContest, kept: x.masterLines(x.e),
	})
}

func TestIssue1209_TheMastersTargetListMarksTheOgreTooBig(t *testing.T) {
	t.Parallel()
	x := sizeFight(t)
	ogre := x.id(t, "Ogro")
	opts := x.mustOptions(t, x.master, x.e, "Goblin 1")
	for _, tg := range grappleOption(opts, playv1.ContestAttackOptionKind_CONTEST_ATTACK_OPTION_KIND_GRAPPLE).GetTargets() {
		if tg.GetCombatantId() != ogre {
			continue
		}
		if tg.GetEligible() || tg.GetReason() != playv1.ContestTargetReason_CONTEST_TARGET_REASON_TOO_BIG {
			t.Errorf("the master's ogre = %v, want not eligible: too big", tg)
		}
		return
	}
	t.Fatal("the master's grapple list has no ogre")
}

func TestIssue1209_AGrappleThatCameFromAnAttackGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	x := sizeFight(t)
	x.mustStart(t, x.master, func(r *playv1.StartContestRequest) {
		r.InitiatorId, r.TargetId, r.Purpose = x.id(t, "Goblin 1"), x.id(t, "Ogro"), playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE
		r.Kind, r.EscapeDc, r.Roll = kindEscapeDC, 12, nil
	})
}

func TestIssue1209_AGoblinGrapplingAMediumBanditGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	x := sizeFight(t)
	x.h.roller.queue(1)
	x.mustAddMonsters(t, x.e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = bandit, 1, "Salteador", new(false)
	})
	x.put(t, "Salteador", 17, 5)
	if _, err := x.grapple(t, x.master, "Goblin 1", "Salteador", 10); err != nil {
		t.Fatalf("a goblin grappling a bandit error = %v", err)
	}
}

func TestIssue1209_APlayersHalflingGrapplingTheOgreIsStillRefused(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.passTo(t, c.fight(t), "Brisa")
	c.aim(t, map[string][2]int32{"Brisa": {9, 7}, "Ogro": {10, 7}})
	x := &cx{armed: c.armed, e: e}
	_, err := x.grapple(t, c.bia, "Brisa", "Ogro", 10)
	wantContestBlocked(t, "a halfling grappling an ogre", err, playv1.ContestBlockedReason_CONTEST_BLOCKED_REASON_TARGET_TOO_BIG)
}
