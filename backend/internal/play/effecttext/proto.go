package effecttext

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// PhaseProto names the moment of a turn an effect's row keeps, as the API names it.
func PhaseProto(p string) playv1.EffectPhase {
	switch p {
	case combat.PhaseStart:
		return playv1.EffectPhase_EFFECT_PHASE_START
	case combat.PhaseEnd:
		return playv1.EffectPhase_EFFECT_PHASE_END
	}
	return playv1.EffectPhase_EFFECT_PHASE_UNSPECIFIED
}

// AudienceProto names who reads an effect the players see: everyone ("all"), else its owner.
func AudienceProto(a string) playv1.EffectAudience {
	if a == "all" {
		return playv1.EffectAudience_EFFECT_AUDIENCE_ALL
	}
	return playv1.EffectAudience_EFFECT_AUDIENCE_OWNER
}

// SpentTagPT is the tag of an effect a roll used up while its clock still runs (Zombaria Viciosa:
// the disadvantage of the next attack is gone, the effect stays until the target's turn ends).
const SpentTagPT = "Já usada em um ataque"

// SpentTagsPT is the tag of a spent effect, none for one that is not.
func SpentTagsPT(spent bool) []string {
	if !spent {
		return nil
	}
	return []string{SpentTagPT}
}

// AddedAudience is who reads what an effect's failed save adds (rules.EffectVisibilityPublic or EffectVisibilityOwner):
// the added effect's own entry, unless the master chose for the asking effect a narrower audience than its entry's
// (stored is its owner's while own is public), which what it adds keeps. A choice that widened another entry binds nothing.
func AddedAudience(stored, own, addedOwn string) string {
	if stored == rules.EffectVisibilityOwner && own == rules.EffectVisibilityPublic {
		return rules.EffectVisibilityOwner
	}
	return addedOwn
}

// ChosenAudience is who reads the effect once the master has chosen: the choice when there is one, else the effect's own
// (rules.EffectVisibilityPublic or EffectVisibilityOwner). A value the server does not know is the master's alone.
func ChosenAudience(choice playv1.EffectAudience, own string) string {
	switch choice {
	case playv1.EffectAudience_EFFECT_AUDIENCE_UNSPECIFIED:
		return own
	case playv1.EffectAudience_EFFECT_AUDIENCE_ALL:
		return rules.EffectVisibilityPublic
	case playv1.EffectAudience_EFFECT_AUDIENCE_OWNER:
		return rules.EffectVisibilityOwner
	}
	return "master"
}

// StoredAudience says how the table keeps an audience: whether the effect is the master's alone
// and the audience column. Only a known audience is read by anyone else; the rest fails closed.
func StoredAudience(a string) (masterOnly bool, stored string) {
	switch a {
	case rules.EffectVisibilityPublic, "all":
		return false, "all"
	case rules.EffectVisibilityOwner:
		return false, "owner"
	}
	return true, "owner"
}
