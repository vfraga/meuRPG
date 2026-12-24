// Package summoned is what a casting that brings creatures records, over plain values: where a creature came from,
// the casting the roster keeps and the spell its concentration is on.
package summoned

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// SourceTable is the source of the creatures of a table spell's summon.
const SourceTable = "table"

// SourceSteed is the source of the steed of Find Steed.
const SourceSteed = "find_steed"

// SourceOf is where a creature of the spell came from, as the table says: a table spell's summon (chk.Table)
// or one of the SRD's spells.
func SourceOf(spellKey string, chk link.SummonSpell) string {
	if chk.Table {
		return SourceTable
	}
	switch spellKey {
	case "spell:find-familiar":
		return "familiar"
	case "spell:animate-dead":
		return "animate_dead"
	case "spell:conjure-animals":
		return "conjure_animals"
	case "spell:find-steed":
		return SourceSteed
	}
	return ""
}

// Of is the casting to record in the roster: the creatures of the check, from the slot of the circle
// (0 for a ritual), with the source and, for a table spell, its key and rule.
func Of(campaignID, characterID, spellKey, groupID string, slot int, chk link.SummonSpell, specs []link.CreatureSpec) link.Summon {
	sm := link.Summon{
		CampaignID: campaignID, CharacterID: characterID, Source: SourceOf(spellKey, chk), GroupID: groupID, Slot: slot,
		Concentration: chk.Concentration, Creatures: specs,
	}
	if chk.Table {
		sm.SummonKey, sm.OwnInitiative, sm.MaxLive, sm.ReplacesSame = spellKey, rules.OwnInitiativeInCombat(chk.TurnMode), chk.MaxLive, chk.ReplacesSame
	}
	return sm
}

// ConcentrationSpell is the spell a creature's source depends on for
// concentration: Conjurar Animais, and the table spell (summonKey) that made a creature of the source "table".
func ConcentrationSpell(source, summonKey string) string {
	switch source {
	case "conjure_animals":
		return "spell:conjure-animals"
	case SourceTable:
		return summonKey
	}
	return ""
}

// AttackProto is what the spell lets a creature do (rules.SummonAttack*), as the API says it.
var AttackProto = map[string]playv1.CreatureAttack{
	"none":     playv1.CreatureAttack_CREATURE_ATTACK_NONE,
	"reaction": playv1.CreatureAttack_CREATURE_ATTACK_REACTION,
	"full":     playv1.CreatureAttack_CREATURE_ATTACK_FULL,
}
