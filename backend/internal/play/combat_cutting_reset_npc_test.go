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
func npcBardFight(t *testing.T, copies int32) (*armed, *playv1.Encounter, *charactersv1.Character) {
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
	at, reveal := map[string][2]int32{"Toren": {3, 3}, "Bardo": {4, 3}}, []string{"Bardo"}
	if copies > 1 {
		at, reveal = map[string][2]int32{"Toren": {3, 3}, "Bardo 1": {4, 3}, "Bardo 2": {5, 3}}, []string{"Bardo 1", "Bardo 2"}
	}
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: bard.GetId(), Count: copies}}, npcRolls: []int{3, 2},
		players: map[string]int32{"Toren": 18}, reveal: reveal,
		at: at,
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
	a, e, bard := npcBardFight(t, 1)
	a.wantNPCBardSwitch(t, bard, true, "before the end")
	a.endCombat(t, e)
	a.wantNPCBardSwitch(t, bard, false, "after EndEncounter")
}

// A session that ends closes its open combat: the NPC bard's switch goes off then too.
func TestEndGameSessionTurnsAnNPCBardsAlliesSwitchOff(t *testing.T) {
	t.Parallel()
	a, _, bard := npcBardFight(t, 1)
	var session string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT id FROM game_sessions WHERE campaign_id = $1`, a.campaignID).Scan(&session); err != nil {
		t.Fatalf("read the session: %v", err)
	}
	do(t, a.endCall(t, session))
	a.wantNPCBardSwitch(t, bard, false, "after EndGameSession")
}

// Copies of one NPC share its character: the switch stays on while a copy is in the combat and goes off with the last one.
func TestRemovingACopyOfAnNPCBardKeepsTheSwitchWhileAnotherCopyStays(t *testing.T) {
	t.Parallel()
	a, e, bard := npcBardFight(t, 2)
	var copies []string
	for _, c := range e.GetCombatants() {
		if c.GetCharacterId() == bard.GetId() {
			copies = append(copies, c.GetId())
		}
	}
	if len(copies) != 2 {
		t.Fatalf("the combat has %d copies of Bardo, want 2", len(copies))
	}
	for i, id := range copies {
		// An NPC may leave a combat that is running; a player's combatant may not.
		if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: id, IdempotencyKey: newKey(),
		})); err != nil {
			t.Fatalf("RemoveCombatant(copy %d) error = %v", i, err)
		}
		a.wantNPCBardSwitch(t, bard, i == 0, "after removing copy "+string(rune('1'+i)))
	}
}

// A creature carries its owner's character id, and leaving does not end the owner's switch.
func TestRemovingABardsCreatureLeavesItsAlliesSwitchOn(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, scores16(), []string{battleaxe}, nil)
		a.bri = allyBard(t, a, charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL)
		a.give(t, a.bri, "monster:wolf", "Presa")
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Toren": 18, "Brisa": 6}, reveal: []string{"Goblin"}, setup: true,
	})
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: byLabel(t, e, "Presa").GetId(), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("RemoveCombatant(Presa) error = %v", err)
	}
	if allies, _, _ := a.brisaSettings(t); !allies {
		t.Error("after the creature left: cutting_words_allies = false, want true (Brisa is still in)")
	}
}

func TestRemoveCombatantTurnsAnNPCBardsAlliesSwitchOff(t *testing.T) {
	t.Parallel()
	a, e, bard := npcBardFight(t, 1)
	if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Bardo"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("RemoveCombatant() error = %v", err)
	}
	a.wantNPCBardSwitch(t, bard, false, "after RemoveCombatant")
}
