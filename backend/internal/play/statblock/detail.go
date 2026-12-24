package statblock

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// AttackDetailPT is the line of an action with an attack roll: its name, attack bonus, damage and reach.
func AttackDetailPT(a rules.ActionPlan) string {
	name := cmp.Or(a.NamePT, a.Name)
	parts := []string{fmt.Sprintf("%s: %+d", name, a.Attack.Bonus)}
	var dmg []string
	for _, d := range a.Damage {
		dmg = append(dmg, DamageDiceText(d.Dice)+" de "+d.TypeNamePT)
	}
	if len(dmg) > 0 {
		parts = append(parts, strings.Join(dmg, " + "))
	}
	parts = append(parts, "alcance "+AttackReachPT(a.Attack))
	return strings.Join(parts, " · ")
}
