package shaping

import (
	"slices"
	"strings"

	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// SkillAbilities are the abilities of the SRD's skills.
var SkillAbilities = map[string]string{
	"skill:acrobatics": "dex", "skill:animal-handling": "wis", "skill:arcana": "int", "skill:athletics": "str",
	"skill:deception": "cha", "skill:history": "int", "skill:insight": "wis", "skill:intimidation": "cha",
	"skill:investigation": "int", "skill:medicine": "wis", "skill:nature": "int", "skill:perception": "wis",
	"skill:performance": "cha", "skill:persuasion": "cha", "skill:religion": "int", "skill:sleight-of-hand": "dex",
	"skill:stealth": "dex", "skill:survival": "wis",
}

// CheckKey reads the key of a scene action ("skill:investigation", "ability:str",
// "save:wis") as an ability and whether it is an ability check (a save is not).
func CheckKey(key string) (ability string, check bool) {
	switch {
	case strings.HasPrefix(key, "skill:"):
		return SkillAbilities[key], true
	case strings.HasPrefix(key, "ability:"):
		return strings.TrimPrefix(key, "ability:"), true
	case strings.HasPrefix(key, "save:"):
		return strings.TrimPrefix(key, "save:"), false
	}
	return "", true
}

// DisableAll disables every option with the reason: nothing can be done off
// turn, outside a running combat or by a combatant that is out.
func DisableAll(o *rulesv1.TurnOptions, code rulesv1.DisabledReasonCode) {
	reason := func() *rulesv1.DisabledReason { return &rulesv1.DisabledReason{Code: code} }
	for _, a := range o.GetAttacks() {
		a.Enabled, a.Reason = false, reason()
	}
	for _, sp := range o.GetSpells() {
		sp.Enabled, sp.Reason = false, reason()
	}
	for _, a := range slices.Concat(o.GetStandardActions(), o.GetFeatureActions()) {
		a.Enabled, a.Reason = false, reason()
	}
}
