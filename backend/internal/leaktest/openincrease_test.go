package leaktest

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1/charactersv1connect"
)

// An ability score increase a character still has open (#1704) is the master's and the character's player's. Another
// player, a pending member and the table screen read it in no read, and PreviewChoices of a sheet that is not theirs
// answers them as for an id that does not exist, whatever draft and picks come with it.
func TestAnOpenIncreaseIsTheOwnersAndTheMastersAlone(t *testing.T) {
	w := newWorld(t)
	for _, n := range []string{`CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT`, `Incremento no Valor de Habilidade (Guerreiro, nível 4)`} {
		w.secrets.add(&canary{needle: n, kind: "open-increase", readers: names([]*person{w.caio})})
	}
	toren := w.leaveTorensIncreaseOpen(t)
	draft := &charactersv1.PreviewChoicesRequest{
		CampaignId: w.campaign, CharacterId: toren, Sheet: w.fullSheet("class:fighter", "race:human", 4),
		Picks: []*charactersv1.ChoicePick{{ChoiceKey: "feature:fighter-ability-score-improvement-1", OptionKeys: []string{"ability:str"}}},
	}
	stored := &charactersv1.PreviewChoicesRequest{CampaignId: w.campaign, CharacterId: toren}

	for _, p := range []*person{w.master, w.caio} {
		if r := p.call(charactersv1connect.CharacterServicePreviewChoicesProcedure, stored); !contains(r.body, `CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT`) {
			t.Errorf("%s: PreviewChoices holds no open increase: the needle is unreachable (HTTP %d %s)", p.name, r.status, shorten(r.body))
		}
	}
	list := &charactersv1.GetCampaignOpenChoicesRequest{CampaignId: w.campaign}
	if r := w.master.call(charactersv1connect.CharacterServiceGetCampaignOpenChoicesProcedure, list); !contains(r.body, `(Guerreiro, nível 4)`) {
		t.Errorf("the master's pre-session list lacks the increase: HTTP %d %s", r.status, shorten(r.body))
	}

	checkNoOutsiderReadsTheIncrease(t, w, toren, stored, draft, list)
	w.readScreen(t, "with an increase open", w.tvReader(), nil)
}

// checkNoOutsiderReadsTheIncrease asks, as another player and as the pending member, for every read that could
// carry Toren's open increase.
func checkNoOutsiderReadsTheIncrease(t *testing.T, w *world, toren string, stored, draft *charactersv1.PreviewChoicesRequest, list *charactersv1.GetCampaignOpenChoicesRequest) {
	t.Helper()
	for _, p := range []*person{w.ana, w.pending} {
		for _, req := range []*charactersv1.PreviewChoicesRequest{stored, draft} {
			if _, err := p.characters.PreviewChoices(t.Context(), rq(req)); connect.CodeOf(err) != connect.CodeNotFound {
				t.Errorf("%s: PreviewChoices of Toren = %v, want not_found", p.name, err)
			}
		}
		replies := append(w.reads(p),
			p.call(charactersv1connect.CharacterServicePreviewChoicesProcedure, draft),
			p.call(charactersv1connect.CharacterServiceGetCharacterProcedure, &charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: toren}),
			p.call(charactersv1connect.CharacterServiceListCharactersProcedure, &charactersv1.ListCharactersRequest{CampaignId: w.campaign}),
			p.call(charactersv1connect.CharacterServiceGetCampaignOpenChoicesProcedure, list))
		for _, r := range replies {
			for _, f := range w.inspect(p, r, nil) {
				t.Errorf("%s: %s\n\tanswer: %s", p.name, f, shorten(r.body))
			}
		}
	}
}

// leaveTorensIncreaseOpen has the master save Caio's Toren as a fighter of level 4 with no increase made. The call is
// raw: the harness's client would make the choice for the sheet (choicetest).
func (w *world) leaveTorensIncreaseOpen(t *testing.T) string {
	t.Helper()
	id := w.toren.GetId()
	cur := must(w.master.characters.GetCharacter(t.Context(), rq(&charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: id}))).GetCharacter()
	r := w.master.call(charactersv1connect.CharacterServiceUpdateCharacterProcedure, &charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: id, Revision: cur.GetRevision(), Name: cur.GetName(), Sheet: w.fullSheet("class:fighter", "race:human", 4),
	})
	if !r.ok() {
		t.Fatalf("leave the increase open: HTTP %d %s", r.status, shorten(r.body))
	}
	return id
}
