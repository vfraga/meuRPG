package leaktest

import (
	"strings"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A bard's Cutting Words settings (Combatant.cutting_words, RN-31) are read by the bard's own player and the master. No other
// player's copy of the combat has the field, not even empty, nor the words of its values.

// cuttingNeedles are what another player must not read in a combat that holds a bard: the field and the value the test sets.
var cuttingNeedles = []string{"cuttingWords", "cutting_words", "CUTTING_WORDS_ASK_NEVER"}

// cuttingFight makes Toren a Lore bard of the 3rd level with "Perguntar" at "Nunca" and the allies switch on, as the master.
func (w *world) cuttingFight() {
	w.t.Helper()
	ctx := w.t.Context()
	sheet := w.fullSheet("class:bard", "race:human", 3)
	sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:lore"}
	must(w.master.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: w.toren.GetId(), Revision: w.toren.GetRevision(), Name: w.toren.GetName(), Sheet: sheet,
	})))
	ask, allies := charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_NEVER, true
	must(w.master.characters.SetCuttingWords(ctx, rq(&charactersv1.SetCuttingWordsRequest{CampaignId: w.campaign, CharacterId: w.toren.GetId(), Ask: &ask, Allies: &allies})))
}

func TestABardsCuttingWordsReachItsOwnerAndTheMasterAlone(t *testing.T) {
	w := newWorld(t)
	w.cuttingFight()
	w.wantCuttingWordsRead(t, 1)
}

// A dead bard keeps the field (default 8: its row reads the settings, disabled), for its owner and the master.
func TestADeadBardsCuttingWordsStillReachItsOwnerAndTheMaster(t *testing.T) {
	w := newWorld(t)
	w.cuttingFight()
	must(w.master.characters.MarkCharacterDead(t.Context(), rq(&charactersv1.MarkCharacterDeadRequest{CampaignId: w.campaign, CharacterId: w.toren.GetId()})))
	w.wantCuttingWordsRead(t, 0) // the dead have no vitals to count the uses on
}

func (w *world) wantCuttingWordsRead(t *testing.T, uses int32) {
	t.Helper()
	toren := w.combatant(w.toren)
	for _, p := range []*person{w.master, w.caio} {
		enc := must(p.combat.GetEncounter(t.Context(), rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))).GetEncounter()
		var got *playv1.Combatant
		for _, c := range enc.GetCombatants() {
			if c.GetId() == toren.GetId() {
				got = c
			}
		}
		cw := got.GetCuttingWords()
		if cw == nil || cw.GetAsk() != charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_NEVER || !cw.GetAllies() || cw.GetUsesLeft() != uses {
			t.Errorf("%s reads %v on Toren, want the settings (never, allies, %d uses left)", p.name, cw, uses)
		}
	}
	for _, r := range w.reads(w.ana) {
		for _, needle := range cuttingNeedles {
			if strings.Contains(string(r.body), needle) {
				t.Errorf("Ana's read of the combat holds %q: %s", needle, r.body)
			}
		}
	}
}
