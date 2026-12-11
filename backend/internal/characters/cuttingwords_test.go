package characters

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
)

// #1126: the Cutting Words settings are play settings, written on a locked sheet by the owner and the master.

func (u *user) cutting(t *testing.T, campaign, character string, ask *charactersv1.CuttingWordsAsk, allies *bool) (int32, error) {
	t.Helper()
	res, err := u.api.SetCuttingWords(t.Context(), connect.NewRequest(&charactersv1.SetCuttingWordsRequest{CampaignId: campaign, CharacterId: character, Ask: ask, Allies: allies}))
	if err != nil {
		return 0, err
	}
	return res.Msg.GetRevision(), nil
}

func loreBardSheet() *charactersv1.CharacterSheet {
	return casterSheet("class:bard", "subclass:lore", 3, 10, 14, 12, 10, 10, 18, nil, nil)
}

func TestSetCuttingWordsRefusals(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	master, player := h.newUser("Samuel"), h.newUser("Dona")
	other, dying := h.newUser("Bia"), h.newUser("Caio")
	campaign := h.newCampaign(master, "Mirathel", player, other, dying)
	bard := player.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Lira", loreBardSheet())
	fighter := other.createPensantus(t, campaign)
	basic := master.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_MINION, "Capanga", basicSheet())
	dead := master.markDead(t, dying.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Morta", loreBardSheet()))
	unspecified := charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_UNSPECIFIED
	all := charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL
	unnamed := charactersv1.CuttingWordsAsk(99)
	cases := []struct {
		name      string
		character string
		ask       *charactersv1.CuttingWordsAsk
		allies    *bool
		want      connect.Code
	}{
		{"neither field", bard.GetId(), nil, nil, connect.CodeInvalidArgument},
		{"an unspecified ask", bard.GetId(), &unspecified, nil, connect.CodeInvalidArgument},
		{"an ask no setting names", bard.GetId(), &unnamed, nil, connect.CodeInvalidArgument},
		{"a sheet without Cutting Words", fighter.GetId(), &all, nil, connect.CodeInvalidArgument},
		{"a basic sheet", basic.GetId(), nil, proto.Bool(true), connect.CodeInvalidArgument},
		{"a dead character", dead.GetId(), nil, proto.Bool(true), connect.CodeFailedPrecondition},
	}
	for _, c := range cases {
		if _, err := master.cutting(t, campaign, c.character, c.ask, c.allies); connect.CodeOf(err) != c.want {
			t.Errorf("%s: error = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestSetCuttingWordsChangesOnALockedSheetAndASaveKeepsTheSwitch(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	master, player := h.newUser("Samuel"), h.newUser("Dona")
	campaign := h.newCampaign(master, "Mirathel", player)
	bard := player.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Lira", loreBardSheet())
	if h.lockSheets(campaign) == 0 {
		t.Fatal("expected the sheet to lock")
	}
	never := charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_NEVER
	rev, err := player.cutting(t, campaign, bard.GetId(), &never, proto.Bool(true))
	if err != nil || rev <= bard.GetRevision() {
		t.Fatalf("owner change: revision = %d (was %d), error = %v", rev, bard.GetRevision(), err)
	}
	if again, err := master.cutting(t, campaign, bard.GetId(), &never, proto.Bool(true)); err != nil || again != rev {
		t.Errorf("unchanged request: revision = %d, want %d, error = %v", again, rev, err)
	}
	got := player.get(t, campaign, bard.GetId())
	if f := got.GetSheet().GetFull(); f.GetCuttingWordsAsk() != never || !f.GetCuttingWordsAllies() {
		t.Fatalf("stored settings = %v, %v", f.GetCuttingWordsAsk(), f.GetCuttingWordsAllies())
	}
	saved, err := master.update(t, got, "Lira", loreBardSheet())
	if err != nil {
		t.Fatalf("UpdateCharacter error = %v", err)
	}
	if !saved.GetSheet().GetFull().GetCuttingWordsAllies() {
		t.Error("a save reset cutting_words_allies")
	}
}

func TestAnOwnersSaveOfADraftSheetKeepsTheStoredCuttingWordsSwitch(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	master, player := h.newUser("Samuel"), h.newUser("Dona")
	campaign := h.newCampaign(master, "Mirathel", player)
	bard := player.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Lira", loreBardSheet())
	if _, err := player.cutting(t, campaign, bard.GetId(), nil, proto.Bool(true)); err != nil {
		t.Fatalf("SetCuttingWords on a draft error = %v", err)
	}
	stored := player.get(t, campaign, bard.GetId())
	sheet := loreBardSheet()
	sheet.GetFull().CuttingWordsAllies = false
	saved, err := player.update(t, stored, "Lira", sheet)
	if err != nil {
		t.Fatalf("UpdateCharacter error = %v", err)
	}
	if !saved.GetSheet().GetFull().GetCuttingWordsAllies() {
		t.Error("an owner's save of a draft sheet changed cutting_words_allies")
	}
}

func TestSetCuttingWordsTellsTheOpenCombatOnlyWhenItChangesSomething(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	master, player := h.newUser("Samuel"), h.newUser("Dona")
	campaign := h.newCampaign(master, "Mirathel", player)
	bard := player.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Lira", loreBardSheet())
	spy := &hostSpy{}
	h.svc.SetReviewHost(spy)
	want := "open-encounter:" + campaign
	for i, step := range []struct {
		by      *user
		allies  bool
		changed bool
	}{{master, true, true}, {player, true, false}, {player, false, true}} {
		before := len(spy.told())
		if _, err := step.by.cutting(t, campaign, bard.GetId(), nil, proto.Bool(step.allies)); err != nil {
			t.Fatalf("step %d: SetCuttingWords error = %v", i, err)
		}
		told := spy.told()[before:]
		if step.changed && (len(told) != 1 || told[0] != want) {
			t.Errorf("step %d: told %v, want [%s]", i, told, want)
		}
		if !step.changed && len(told) != 0 {
			t.Errorf("step %d: told %v, want nothing for a request that changed nothing", i, told)
		}
	}
}
