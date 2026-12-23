package castrow

import playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"

// The words a cast's row stores, as the API names them.
var (
	// StatusProto names the state of a cast (spell_casts.status).
	StatusProto = map[string]playv1.OutsideCastStatus{
		"casting": playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING,
		"active":  playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_ACTIVE,
		"ended":   playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_ENDED,
		"failed":  playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_FAILED,
	}
	// EndProto names why a cast is over (spell_casts.end_reason).
	EndProto = map[string]playv1.OutsideCastEnd{
		"instant":       playv1.OutsideCastEnd_OUTSIDE_CAST_END_INSTANT,
		"dismissed":     playv1.OutsideCastEnd_OUTSIDE_CAST_END_DISMISSED,
		"concentration": playv1.OutsideCastEnd_OUTSIDE_CAST_END_CONCENTRATION,
		"rest":          playv1.OutsideCastEnd_OUTSIDE_CAST_END_REST,
		"interrupted":   playv1.OutsideCastEnd_OUTSIDE_CAST_END_INTERRUPTED,
		"caster_gone":   playv1.OutsideCastEnd_OUTSIDE_CAST_END_CASTER_GONE,
	}
	// EffectProto names what a cast did to a target.
	EffectProto = map[string]playv1.CastEffect{
		"narrated":    playv1.CastEffect_CAST_EFFECT_NARRATED,
		"heal":        playv1.CastEffect_CAST_EFFECT_HEAL,
		"temp_hp":     playv1.CastEffect_CAST_EFFECT_TEMPORARY_HIT_POINTS,
		"max_hp":      playv1.CastEffect_CAST_EFFECT_MAX_HIT_POINTS,
		"armor_class": playv1.CastEffect_CAST_EFFECT_ARMOR_CLASS,
	}
	// RestProto names the rest that ends a spell (spell_casts.rest_ends).
	RestProto = map[string]playv1.RestThatEnds{
		"short": playv1.RestThatEnds_REST_THAT_ENDS_SHORT,
		"long":  playv1.RestThatEnds_REST_THAT_ENDS_LONG,
	}
)
