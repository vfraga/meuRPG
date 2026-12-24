package characters

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/choicetest"
)

// payIncreases answers the ability score increases a test's sheet owes without moving a total
// (choicetest.TradeForIncrease), for the sheets that are not about an open one: the server
// refuses a player's sheet with a choice open (#1704). It returns the sheet it changed. The
// SRD's content is enough: a class of the table needs the table's own (the preview).
func payIncreases(s *charactersv1.CharacterSheet) *charactersv1.CharacterSheet {
	content, err := testRules()
	if err != nil {
		panic(err)
	}
	for _, g := range content.Choices(buildOf(s.GetFull())).Groups {
		for _, ch := range g.Choices {
			choicetest.TradeForIncrease(choiceToProto(ch), s.GetFull())
		}
	}
	return s
}

// payTableIncreases is payIncreases for a sheet with a class of the table: the choices are
// the ones the server's preview answers.
func (u *user) payTableIncreases(t *testing.T, campaignID string, s *charactersv1.CharacterSheet) {
	t.Helper()
	res, err := u.api.PreviewChoices(t.Context(), connect.NewRequest(&charactersv1.PreviewChoicesRequest{
		CampaignId: campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Sheet: s,
	}))
	if err != nil {
		t.Fatalf("PreviewChoices() error = %v", err)
	}
	for _, g := range res.Msg.GetGroups() {
		for _, ch := range g.GetChoices() {
			choicetest.TradeForIncrease(ch, s.GetFull())
		}
	}
}
