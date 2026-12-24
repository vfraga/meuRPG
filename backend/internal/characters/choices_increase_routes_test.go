package characters

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Each route that makes a player's character, with an ability score increase open (#1704): a
// player's own creation is refused, pending or not; the master's is not, nor an NPC; and the
// sheet made with it open is claimed, saved and counted as any other.
func TestTheRoutesThatMakeACharacterWithAnOpenIncrease(t *testing.T) {
	t.Parallel()
	tb := newChoiceTable(t)
	open := func() *charactersv1.CharacterSheet { return wholeDruid(4) }
	wantMissing := func(call string, err error) {
		t.Helper()
		if r := choiceRefusal(t, call, err); r.GetReason() != charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICES_MISSING ||
			len(r.GetIssues()) != 1 || r.GetIssues()[0].GetChoiceKey() != testDruidIncrease {
			t.Errorf("%s: %v", call, r)
		}
	}

	_, err := tb.create(tb.ana, open())
	wantMissing("a member's creation", err)
	pending := tb.h.newUser("Duda")
	tb.h.joinPending(tb.master, tb.campaign, pending)
	_, err = tb.create(pending, open())
	wantMissing("a pending member's creation", err)

	// Nothing but the increase stops it: paid, the same sheet is taken.
	if _, err := tb.create(tb.caio, payIncreases(open())); err != nil {
		t.Errorf("the same sheet with the increase made: %v", err)
	}

	tb.master.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, "Druida inimiga", open())
	res, err := tb.master.api.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: tb.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Kai", Sheet: open(), ForPlayer: true,
	}))
	if err != nil {
		t.Fatalf("the master's creation for a player: %v", err)
	}
	made := res.Msg.GetCharacter()

	lia := tb.h.newUser("Lia")
	if _, err := lia.claim(t, tb.master.link(t, made, 7)); err != nil {
		t.Fatalf("ClaimCharacter: %v", err)
	}
	mine := lia.get(t, tb.campaign, made.GetId())
	if _, err := lia.update(t, mine, "Kai da floresta", mine.GetSheet()); err != nil {
		t.Errorf("the player's save of a sheet that had it open: %v", err)
	}

	list, err := tb.master.api.GetCampaignOpenChoices(t.Context(), connect.NewRequest(&charactersv1.GetCampaignOpenChoicesRequest{CampaignId: tb.campaign}))
	if err != nil {
		t.Fatalf("GetCampaignOpenChoices: %v", err)
	}
	if got := list.Msg.GetCharacters(); len(got) != 1 || got[0].GetCharacterId() != made.GetId() || got[0].GetPendingCount() < 2 {
		t.Errorf("the master's pre-session read = %v; want the claimed character with the increase's 2 points", got)
	}
}

// A package's character is the master's to bring: it keeps the increase it has open.
func TestAnImportedSheetKeepsItsOpenIncrease(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	sheet := choiceSheet("race:human", "", "class:druid", "subclass:land", 4)
	got, err := checkImportedSheet(content, authz.Membership{Role: authz.RoleMaster}, kindPlayer, sheet)
	if err != nil {
		t.Fatal(err)
	}
	pending := content.Choices(buildOf(got.GetFull())).Pending()
	if !slices.ContainsFunc(pending, func(p rules.PendingChoice) bool { return p.ChoiceKey == testDruidIncrease && p.Missing == 2 }) {
		t.Errorf("the imported sheet lost the open increase: %v", pending)
	}
}
