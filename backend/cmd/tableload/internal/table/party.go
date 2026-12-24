package table

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/plan"
	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

const (
	inviteLife    = time.Hour
	choiceRounds  = 12
	creatureMaxCR = "2"
)

func (t *Table) campaign(ctx context.Context) error {
	res, err := t.Master.Campaigns().CreateCampaign(ctx, connect.NewRequest(&campaignsv1.CreateCampaignRequest{
		Name: t.Plan.Name, XpMode: campaignsv1.XpMode_XP_MODE_ENEMIES, IdempotencyKey: uuid.NewString(),
	}))
	if err != nil {
		return err
	}
	t.CampaignID = res.Msg.GetCampaign().GetId()
	return nil
}

func (t *Table) invite(ctx context.Context) error {
	for _, player := range t.Players {
		invite, err := t.Master.Campaigns().CreateInvite(ctx, connect.NewRequest(&campaignsv1.CreateInviteRequest{
			CampaignId: t.CampaignID, MaxUses: 1, ExpiresIn: durationpb.New(inviteLife),
		}))
		if err != nil {
			return err
		}
		if _, err := player.Campaigns().AcceptInvite(ctx, connect.NewRequest(&campaignsv1.AcceptInviteRequest{Token: invite.Msg.GetToken()})); err != nil {
			return err
		}
	}
	return nil
}

func (t *Table) characters(ctx context.Context) error {
	for i, c := range t.Plan.Characters {
		id, err := t.character(ctx, t.Players[i], c)
		if err != nil {
			return err
		}
		t.CharacterIDs = append(t.CharacterIDs, id)
	}
	return nil
}

func (t *Table) character(ctx context.Context, player *Person, c plan.Character) (string, error) {
	sheet := fullSheet(c)
	if err := t.makeChoices(ctx, player, sheet); err != nil {
		return "", err
	}
	res, err := player.Characters().CreateCharacter(ctx, connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: t.CampaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: c.Name,
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: sheet}}, IdempotencyKey: uuid.NewString(),
	}))
	if err != nil {
		return "", err
	}
	return res.Msg.GetCharacter().GetId(), nil
}

func fullSheet(c plan.Character) *charactersv1.FullSheet {
	s := c.Scores
	return &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: s.Str, Dexterity: s.Dex, Constitution: s.Con, Intelligence: s.Int, Wisdom: s.Wis, Charisma: s.Cha},
		RaceKey:    c.RaceKey,
		SubraceKey: c.SubraceKey,
		Classes: []*charactersv1.ClassLevel{{
			ClassKey: c.ClassKey, Level: c.Level, Subclass: &charactersv1.ClassLevel_SubclassKey{SubclassKey: c.SubclassKey},
		}},
		Background: &charactersv1.FullSheet_CustomBackground{CustomBackground: &charactersv1.CustomBackground{
			Name: "Aventureiro", SkillKeys: []string{"skill:insight", "skill:animal-handling"},
		}},
		SkillProficiencyKeys: c.Skills,
		HitPoints:            &charactersv1.HitPoints{Method: charactersv1.HitPointsMethod_HIT_POINTS_METHOD_AVERAGE},
		ArmorKey:             c.ArmorKey,
		Shield:               c.Shield,
		WeaponKeys:           c.Weapons,
		CantripKeys:          c.Cantrips,
		KnownSpellKeys:       c.Spells,
		PreparedSpellKeys:    c.Spells,
	}
}

// makeChoices takes the first options of each choice the sheet leaves open,
// asking the server again until none is: a player's sheet with a choice open
// is refused.
func (t *Table) makeChoices(ctx context.Context, player *Person, sheet *charactersv1.FullSheet) error {
	for range choiceRounds {
		res, err := player.Characters().PreviewChoices(ctx, connect.NewRequest(&charactersv1.PreviewChoicesRequest{
			CampaignId: t.CampaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER,
			Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: sheet}},
		}))
		if err != nil {
			return err
		}
		if !takeChoices(sheet, res.Msg.GetGroups()) {
			return nil
		}
	}
	return nil
}

func takeChoices(sheet *charactersv1.FullSheet, groups []*charactersv1.ChoiceGroup) bool {
	before, paid := len(sheet.FeatureChoiceKeys), sheet.GetExtraAbilityBonuses().String()
	// A language or a proficiency taken for one choice is taken for the others
	// of the same answer, which does not say so yet.
	taken := map[string]bool{}
	for _, g := range groups {
		for _, choice := range g.GetChoices() {
			takeOptions(sheet, choice, taken)
		}
	}
	return len(sheet.FeatureChoiceKeys) > before || sheet.GetExtraAbilityBonuses().String() != paid
}

func takeOptions(sheet *charactersv1.FullSheet, choice *charactersv1.Choice, taken map[string]bool) {
	if choice.GetKind() == charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT {
		payIncrease(sheet, choice)
		return
	}
	need := choice.GetMissing()
	for _, o := range choice.GetOptions() {
		if need <= 0 {
			return
		}
		held := slices.Contains(choice.GetPicked(), o.GetKey()) || slices.Contains(sheet.FeatureChoiceKeys, o.GetStoredKey()) || taken[o.GetKey()]
		if held || o.GetReasonPt() != "" || o.GetNeedsText() {
			continue
		}
		if strings.HasPrefix(o.GetKey(), "language:") || strings.HasPrefix(o.GetKey(), "proficiency:") {
			taken[o.GetKey()] = true
		}
		sheet.FeatureChoiceKeys = append(sheet.FeatureChoiceKeys, o.GetStoredKey())
		need--
	}
}

// The floors a base score stays at when its points move to the manual bonus: the
// lowest a bought score takes, then the lowest a typed one does.
var baseFloors = []int32{8, 3}

// maxManualBonus is the largest manual bonus the server takes.
const maxManualBonus = 10

// payIncrease answers an open ability score increase without moving any total: the
// missing points go to the sheet's manual bonuses and come off the same ability's
// base score. An ability with a negative bonus takes none.
func payIncrease(sheet *charactersv1.FullSheet, choice *charactersv1.Choice) {
	base := sheet.GetBaseScores()
	if base == nil {
		return
	}
	if sheet.ExtraAbilityBonuses == nil {
		sheet.ExtraAbilityBonuses = &rulesv1.AbilityScores{}
	}
	x := sheet.ExtraAbilityBonuses
	from := []struct{ base, bonus *int32 }{
		{&base.Strength, &x.Strength},
		{&base.Dexterity, &x.Dexterity},
		{&base.Constitution, &x.Constitution},
		{&base.Intelligence, &x.Intelligence},
		{&base.Wisdom, &x.Wisdom},
		{&base.Charisma, &x.Charisma},
	}
	need := choice.GetMissing()
	for _, floor := range baseFloors {
		for _, a := range from {
			if n := min(need, *a.base-floor, maxManualBonus-*a.bonus); *a.bonus >= 0 && n > 0 {
				*a.base -= n
				*a.bonus += n
				need -= n
			}
		}
	}
}

// creatures makes the NPCs out of the SRD bestiary.
func (t *Table) creatures(ctx context.Context) error {
	keys, err := t.bestiary(ctx)
	if err != nil {
		return err
	}
	for i, pick := range t.Plan.CreaturePicks {
		key := keys[pick%len(keys)]
		res, err := t.Master.Characters().CreateNpcFromCreature(ctx, connect.NewRequest(&charactersv1.CreateNpcFromCreatureRequest{
			CampaignId: t.CampaignID, CreatureKey: key, Name: npcName(i),
			Kind: charactersv1.CharacterKind_CHARACTER_KIND_MINION, IdempotencyKey: uuid.NewString(),
		}))
		if err != nil {
			return err
		}
		t.NPCIDs = append(t.NPCIDs, res.Msg.GetCharacter().GetId())
	}
	return nil
}

func npcName(i int) string { return fmt.Sprintf("Inimigo %d", i+1) }

// bestiary returns the keys of the creatures weak enough for the party, sorted.
func (t *Table) bestiary(ctx context.Context) ([]string, error) {
	var keys []string
	token := ""
	for {
		res, err := t.Master.Content().ListCreatures(ctx, connect.NewRequest(&rulesv1.ListCreaturesRequest{
			CampaignId: t.CampaignID, MaxCr: creatureMaxCR, PageToken: token,
		}))
		if err != nil {
			return nil, err
		}
		for _, c := range res.Msg.GetCreatures() {
			keys = append(keys, c.GetKey())
		}
		if token = res.Msg.GetNextPageToken(); token == "" {
			slices.Sort(keys)
			return keys, nil
		}
	}
}
