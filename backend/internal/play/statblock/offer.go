package statblock

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// What a stat block says of an attack's offer and of a monster's traits, over plain values.

// DecorateOffer writes on a hit rider's offer what the stat block says of its attack.
func DecorateOffer(o *playv1.HitRiderOffer, plan rules.ActionPlan, reminder bool) {
	o.ActionNamePt = Name(plan)
	if reminder {
		o.Text, o.NoDamage = plan.Text, plan.Figures.None
		return
	}
	if plan.Hit.More {
		o.Text = plan.Text
	}
	if sv := plan.Save; sv != nil {
		o.SaveDc, o.ConditionKey, o.ConditionNamePt = conv.Int32(sv.DC), sv.ConditionKey, sv.ConditionNamePT
	}
	if hc := plan.HitCondition; hc != nil {
		o.EscapeDc, o.ConditionKey, o.ConditionNamePt = conv.Int32(hc.EscapeDC), hc.ConditionKey, hc.ConditionNamePT
	}
}
