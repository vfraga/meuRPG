package effecttext

import (
	"strings"

	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// Reasons are the reasons of the disabled lines of a turn.
func Reasons(o *rulesv1.TurnOptions) []*rulesv1.DisabledReason {
	var out []*rulesv1.DisabledReason
	for _, a := range o.GetAttacks() {
		out = append(out, a.GetReason())
	}
	for _, sp := range o.GetSpells() {
		out = append(out, sp.GetReason())
	}
	for _, a := range append(append([]*rulesv1.ActionOption{}, o.GetStandardActions()...), o.GetFeatureActions()...) {
		out = append(out, a.GetReason())
	}
	return out
}

// Incapacitating are the conditions of the list that leave a creature unable to act.
func Incapacitating(conds []string) []string {
	var out []string
	for _, k := range conds {
		if (combat.Creature{Conditions: []string{k}}).Incapacitated() {
			out = append(out, k)
		}
	}
	return out
}

// JoinNames is the list of the names of the keys, with commas.
func JoinNames(names func(string) string, keys []string) string {
	var out []string
	for _, k := range keys {
		out = append(out, names(k))
	}
	return strings.Join(out, ", ")
}
