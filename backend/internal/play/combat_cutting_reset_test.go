package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The bard's switch "Também nas jogadas de aliados" lasts while the combat holds the bard: it goes off when the combat ends and when the bard leaves
// it, and "Perguntar" stays.

// brisaSettings reads Brisa's stored sheet: the switch, "Perguntar" and the revision.
func (a *armed) brisaSettings(t *testing.T) (allies bool, ask charactersv1.CuttingWordsAsk, revision int32) {
	t.Helper()
	res, err := a.bia.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: a.bri.GetId()}))
	if err != nil {
		t.Fatalf("GetCharacter() error = %v", err)
	}
	c := res.Msg.GetCharacter()
	return c.GetSheet().GetFull().GetCuttingWordsAllies(), c.GetSheet().GetFull().GetCuttingWordsAsk(), c.GetRevision()
}

// wantSwitchOff says Brisa's switch reads off and "Perguntar" is still "Em ataques, testes e dano".
func (a *armed) wantSwitchOff(t *testing.T, when string) {
	t.Helper()
	allies, ask, _ := a.brisaSettings(t)
	if allies {
		t.Errorf("%s: cutting_words_allies = true, want false", when)
	}
	if ask != charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL {
		t.Errorf("%s: cutting_words_ask = %v, want ALL kept", when, ask)
	}
}

func (a *armed) endCombat(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.master.combat.EndEncounter(t.Context(), connect.NewRequest(&playv1.EndEncounterRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey()})); err != nil {
		t.Fatalf("EndEncounter() error = %v", err)
	}
}

func TestEndEncounterTurnsTheBardsAlliesSwitchOff(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	a.endCombat(t, e)
	a.wantSwitchOff(t, "after EndEncounter")
}

func TestEndGameSessionTurnsTheBardsAlliesSwitchOff(t *testing.T) {
	t.Parallel()
	a, _ := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	var session string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT id FROM game_sessions WHERE campaign_id = $1`, a.campaignID).Scan(&session); err != nil {
		t.Fatalf("read the session: %v", err)
	}
	do(t, a.endCall(t, session))
	a.wantSwitchOff(t, "after EndGameSession")
}

func TestRemoveCombatantTurnsTheBardsAlliesSwitchOff(t *testing.T) {
	t.Parallel()
	p := newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL)
	p.setup = true // a player's combatant leaves only a combat that has not begun
	a, e := allyFight(t, p)
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Brisa"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("RemoveCombatant() error = %v", err)
	}
	a.wantSwitchOff(t, "after RemoveCombatant")
}

func TestABardWhoseAlliesSwitchIsOffIsNotWrittenAtTheEndOfTheCombat(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL))
	_, _, before := a.brisaSettings(t)
	a.endCombat(t, e)
	if _, _, after := a.brisaSettings(t); after != before {
		t.Errorf("revision = %d, want %d: the switch was off, nothing is written", after, before)
	}
}

func TestTheWindowOfAnAlliesRollSaysTheRollerIsAnAlly(t *testing.T) {
	t.Parallel()
	a, e := allyFight(t, newAllyPlan(charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ONLY_ATTACKS))
	a.changeBrisa(t, a.bia, alliesSwitch(true))
	a.setConditions(t, e, "Toren", dominated)
	w := a.wantHeldForBard(t, a.torenHitsPensantus(t, e, 8))
	if !w.GetCuttingWords().GetRollerAlly() {
		t.Errorf("the window of an ally's roll = %v, want roller_ally", w.GetCuttingWords())
	}
}

func TestTheWindowOfAnEnemysRollSaysTheRollerIsNotAnAlly(t *testing.T) {
	t.Parallel()
	a, e := reactorFight(t, loreBard)
	a.mustAttack(t, a.master, e, "Goblin", sword, "Toren", d20(8))
	w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
	if w == nil || w.GetCuttingWords().GetRollerAlly() {
		t.Errorf("the window of an enemy's roll = %v, want a window with roller_ally false", w)
	}
}
