package shaping

import (
	"errors"
	"fmt"
	"strings"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/dice"
	"github.com/PuraFome/meuRPG/backend/internal/platform/rpcerr"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// RolledHitPoints says whether the monsters' hit points are rolled (not the average), and
// refuses a mode the app does not know. field names the request's field in the refusal.
func RolledHitPoints(mode playv1.MonsterHitPoints, field string) (bool, error) {
	switch mode {
	case playv1.MonsterHitPoints_MONSTER_HIT_POINTS_UNSPECIFIED, playv1.MonsterHitPoints_MONSTER_HIT_POINTS_AVERAGE:
		return false, nil
	case playv1.MonsterHitPoints_MONSTER_HIT_POINTS_ROLLED:
		return true, nil
	}
	return false, rpcerr.Invalid(fmt.Errorf("%s is not a known mode", field))
}

// PhysicalPool takes the sum a player typed for the dice of a pool, and refuses one the dice cannot make. The cast checks it
// before a window can hold it (checkPool): the replay never meets a sum out of range.
func PhysicalPool(d link.Dice, sum int) (dice.Result, error) {
	expr := dice.Expr{Count: d.Count, Sides: d.Sides}
	roll, err := dice.Physical(expr, sum)
	if err != nil {
		return dice.Result{}, rpcerr.Invalid(fmt.Errorf("pool_sum must be %d to %d", expr.Count, expr.Count*expr.Sides))
	}
	return roll, nil
}

// RayRollsAlone refuses ray_rolls beside another way of rolling (others says one is set); fields are the fields the
// caller's request calls them.
func RayRollsAlone(others bool, fields string) error {
	if others {
		return rpcerr.Invalid(errors.New("ray_rolls take the place of " + fields))
	}
	return nil
}

// SummonSpecs are the creatures of a choice, with their names.
func SummonSpecs(made []link.SummonedForm, given []string) []link.CreatureSpec {
	out := make([]link.CreatureSpec, len(made))
	for i, m := range made {
		out[i] = link.CreatureSpec{MonsterKey: m.MonsterKey, Name: given[i], Attack: m.Attack, CreatureType: m.CreatureType, Mount: m.Mount, MinInt: m.MinInt}
	}
	return out
}

// RestKindName names the kind of rest TakeRest and GetRestPreview take.
func RestKindName(kind playv1.RestKind) (string, error) {
	switch kind {
	case playv1.RestKind_REST_KIND_SHORT:
		return "short", nil
	case playv1.RestKind_REST_KIND_LONG:
		return "long", nil
	}
	return "", rpcerr.Invalid(errors.New("kind must be a short or a long rest"))
}

// PowerAttackLine is the attack line of the sheet as the weapon filter reads it.
func PowerAttackLine(a link.Attack) rules.Attack {
	line := rules.Attack{Melee: a.Melee, Properties: a.Properties, Proficient: a.Proficient}
	if a.Weapon && !a.Spell {
		line.Kind = "weapon"
	}
	return line
}

// HitConditionText is the names of the conditions a failed save gave, for the line of the save.
func HitConditionText(nameOf func(string) string, conds []string) string {
	out := make([]string, len(conds))
	for i, k := range conds {
		out[i] = nameOf(k)
	}
	return strings.Join(out, ", ")
}
