package statblock

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestActionTargets(t *testing.T) {
	t.Parallel()
	plan := &rules.MonsterPlan{Actions: []rules.ActionPlan{{Key: "glare", RangeFt: 60}, {Key: "spent", RangeFt: 60}, {Key: "no-distance"}}}
	got := ActionTargets(plan, func(a rules.ActionPlan) bool { return a.Key != "spent" }, func(rangeFt int32) []*playv1.TargetInReach {
		return []*playv1.TargetInReach{{CombatantId: "behind a wall", DistanceFt: &rangeFt, Cover: playv1.CoverDegree_COVER_DEGREE_TOTAL, Untargetable: true}}
	})
	if len(got) != 1 || got[0].GetActionKey() != "glare" || len(got[0].GetTargets()) != 1 {
		t.Fatalf("ActionTargets() = %v, want the glare's one target alone", got)
	}
	if tg := got[0].GetTargets()[0]; tg.GetUntargetable() || tg.GetCover() != playv1.CoverDegree_COVER_DEGREE_TOTAL || tg.GetDistanceFt() != 60 {
		t.Errorf("the target = %v, want it pickable, with its total cover told", tg)
	}
}
