// Package featureuse reads a feature's use from a sheet and the options of a turn.
package featureuse

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Rules is the use of a feature as the rules read it, for the seam ActionUse.Left.
func Rules(u link.FeatureUse) *rules.ActionUse {
	return &rules.ActionUse{Scope: u.Scope, Uses: u.Uses}
}

// OfKey is the feature action of the sheet with the key that declares a use.
func OfKey(sheet link.Sheet, key string) (link.FeatureAction, bool) {
	i := slices.IndexFunc(sheet.FeatureActions, func(a link.FeatureAction) bool { return a.Key == key && a.Use != nil })
	if i < 0 {
		return link.FeatureAction{}, false
	}
	return sheet.FeatureActions[i], true
}

// Economy is the economy the option of a feature action spends.
func Economy(row *rulesv1.ActionOption) rulesv1.ActionEconomy {
	return row.GetAction().GetEconomy()
}

// TargetRules is what a feature asks of its targets, as the rules read it.
func TargetRules(u link.FeatureUse) rules.FeatureTargets {
	return rules.FeatureTargets{Min: u.TargetMin, Max: u.TargetMax, Who: u.TargetWho, RangeFt: u.TargetRangeFt}
}

// Pickable is the candidates the feature can be aimed at now.
func Pickable(list []*playv1.ResourceTarget) []*playv1.ResourceTarget {
	return slices.DeleteFunc(slices.Clone(list), func(t *playv1.ResourceTarget) bool { return t.GetDisabledReasonPt() != "" })
}

// MasterMayOverride says the reason is one of the economy: the master uses the feature anyway.
func MasterMayOverride(code rulesv1.DisabledReasonCode) bool {
	switch code {
	case rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ACTION_USED, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED,
		rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ALREADY_USED_THIS_TURN,
		rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ATTACK_ACTION_FIRST:
		return true
	}
	return false
}
