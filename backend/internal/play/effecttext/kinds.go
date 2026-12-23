package effecttext

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// SourceItem is the source of the effect an item leaves when it is used up: the card of the effect names the item.
const SourceItem = "item"

// SourceKindProto is where an effect comes from; one the master made that only gives conditions
// and is not in the catalog is a condition.
func SourceKindProto(kind string, onlyConditions bool) playv1.EffectSourceKind {
	switch kind {
	case "spell":
		return playv1.EffectSourceKind_EFFECT_SOURCE_KIND_SPELL
	case "feature":
		return playv1.EffectSourceKind_EFFECT_SOURCE_KIND_FEATURE
	case SourceItem:
		return playv1.EffectSourceKind_EFFECT_SOURCE_KIND_ITEM
	}
	if onlyConditions {
		return playv1.EffectSourceKind_EFFECT_SOURCE_KIND_CONDITION
	}
	return playv1.EffectSourceKind_EFFECT_SOURCE_KIND_MASTER
}

// DurationKindProto is a duration of the catalog as the API spells it.
func DurationKindProto(k string) playv1.EffectDurationKind {
	switch k {
	case rules.EffectDurationRounds:
		return playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS
	case rules.EffectDurationUntilStartOfTurnOf:
		return playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_START_OF_TURN_OF
	case rules.EffectDurationUntilEndOfTurnOf:
		return playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_END_OF_TURN_OF
	case rules.EffectDurationConcentration:
		return playv1.EffectDurationKind_EFFECT_DURATION_KIND_CONCENTRATION
	case rules.EffectDurationLongRest:
		return playv1.EffectDurationKind_EFFECT_DURATION_KIND_LONG_REST
	}
	return playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_DISMISSED
}

// DurationKindOf is a duration of the API as the catalog spells it, "" for none.
func DurationKindOf(k playv1.EffectDurationKind) string {
	switch k {
	case playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS:
		return rules.EffectDurationRounds
	case playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_START_OF_TURN_OF:
		return rules.EffectDurationUntilStartOfTurnOf
	case playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_END_OF_TURN_OF:
		return rules.EffectDurationUntilEndOfTurnOf
	case playv1.EffectDurationKind_EFFECT_DURATION_KIND_CONCENTRATION:
		return rules.EffectDurationConcentration
	case playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_DISMISSED:
		return rules.EffectDurationUntilDismissed
	case playv1.EffectDurationKind_EFFECT_DURATION_KIND_LONG_REST:
		return rules.EffectDurationLongRest
	}
	return ""
}
