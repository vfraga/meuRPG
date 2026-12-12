package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The reset of the allies switch covers every combatant a character stands behind, whoever controls it: an NPC bard's switch goes
// off when the combat ends and when the master removes it.

// npcBardFight starts a combat with an NPC bard (an enemy with a Lore bard sheet) whose allies switch is on, and returns the bard.
func npcBardFight(t *testing.T, setup bool) (*armed, *playv1.Encounter, *charactersv1.Character) {
	t.Helper()
	var bard *charactersv1.Character
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, scores16(), []string{battleaxe}, nil)
		sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: abilities(10, 14, 12, 10, 16), RaceKey: "race:human", WeaponKeys: []string{rapier},
			Classes:         []*charactersv1.ClassLevel{classLevel("class:bard", 3, "subclass:lore")},
			CuttingWordsAsk: charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL, CuttingWordsAllies: true,
		}}}
		res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
			CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Bardo", Sheet: sheet,
		}))
		if err != nil {
			t.Fatalf("CreateCharacter(Bardo) error = %v", err)
		}
		bard = res.Msg.GetCharacter()
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: bard.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Toren": 18}, reveal: []string{"Bardo"},
		at:    map[string][2]int32{"Toren": {3, 3}, "Bardo": {4, 3}},
		setup: setup,
	})
	return a, e, bard
}

// wantNPCBardSwitch reads the NPC bard's stored sheet and fails when the switch is not want or "Perguntar" moved.
func (a *armed) wantNPCBardSwitch(t *testing.T, bard *charactersv1.Character, want bool, when string) {
	t.Helper()
	res, err := a.master.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: bard.GetId()}))
	if err != nil {
		t.Fatalf("GetCharacter(Bardo) error = %v", err)
	}
	f := res.Msg.GetCharacter().GetSheet().GetFull()
	if f.GetCuttingWordsAllies() != want {
		t.Errorf("%s: cutting_words_allies = %v, want %v", when, f.GetCuttingWordsAllies(), want)
	}
	if f.GetCuttingWordsAsk() != charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL {
		t.Errorf("%s: cutting_words_ask = %v, want ALL kept", when, f.GetCuttingWordsAsk())
	}
}

func TestEndEncounterTurnsAnNPCBardsAlliesSwitchOff(t *testing.T) {
	t.Parallel()
	a, e, bard := npcBardFight(t, false)
	a.wantNPCBardSwitch(t, bard, true, "before the end")
	a.endCombat(t, e)
	a.wantNPCBardSwitch(t, bard, false, "after EndEncounter")
}

func TestRemoveCombatantTurnsAnNPCBardsAlliesSwitchOff(t *testing.T) {
	t.Parallel()
	a, e, bard := npcBardFight(t, false)
	if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Bardo"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("RemoveCombatant() error = %v", err)
	}
	a.wantNPCBardSwitch(t, bard, false, "after RemoveCombatant")
}
