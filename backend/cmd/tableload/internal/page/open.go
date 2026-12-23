package page

import (
	"context"

	"connectrpc.com/connect"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	identityv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/identity/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/identity/v1/identityv1connect"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1/mapsv1connect"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	progressionv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/progression/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/progression/v1/progressionv1connect"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

func (p *Page) sheet(ctx context.Context, characterID string) {
	call(ctx, p.person.Characters().GetCharacter, &charactersv1.GetCharacterRequest{CampaignId: p.campaignID, CharacterId: characterID})
}

func (p *Page) contest() playv1connect.ContestServiceClient {
	return playv1connect.NewContestServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
}

func (p *Page) lasting() playv1connect.LastingEffectServiceClient {
	return playv1connect.NewLastingEffectServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
}

// turnOptions is turn-options-state.ts's: the current combatant's for the
// master, the player's own otherwise.
func turnOptions(ctx context.Context, p *Page, _ string) {
	c := p.Copy()
	who := c.Own
	if p.characterID == "" {
		who = c.Current
	}
	if c.EncounterID == "" || who == "" {
		return
	}
	call(ctx, p.combat().GetTurnOptions, &playv1.GetTurnOptionsRequest{CampaignId: p.campaignID, EncounterId: c.EncounterID, CombatantId: who})
}

func contests(ctx context.Context, p *Page, _ string) {
	call(ctx, p.contest().GetContestState, &playv1.GetContestStateRequest{CampaignId: p.campaignID, EncounterId: p.Copy().EncounterID})
}

func surprise(ctx context.Context, p *Page, _ string) {
	call(ctx, p.contest().GetSurpriseSuggestion, &playv1.GetSurpriseSuggestionRequest{CampaignId: p.campaignID, EncounterId: p.Copy().EncounterID})
}

func effects(ctx context.Context, p *Page, _ string) {
	call(ctx, p.lasting().ListLastingEffects, &playv1.ListLastingEffectsRequest{CampaignId: p.campaignID, EncounterId: p.Copy().EncounterID})
}

func (p *Page) members(ctx context.Context) {
	call(ctx, p.person.Campaigns().ListMembers, &campaignsv1.ListMembersRequest{CampaignId: p.campaignID})
}

func (p *Page) roster(ctx context.Context) {
	call(ctx, p.person.Characters().ListCharacters, &charactersv1.ListCharactersRequest{CampaignId: p.campaignID})
}

// onActive is what the panels read when the combat's screen appears.
func onActive(ctx context.Context, p *Page, _ string) {
	p.members(ctx)
	if p.characterID == "" {
		p.roster(ctx)
	}
}

// onOpen is what the page's panels read once, when the page is opened.
func onOpen(ctx context.Context, p *Page, _ string) {
	all := p.everyoneOnOpen(ctx)
	if p.characterID == "" {
		all = append(all, p.masterOnOpen(ctx)...)
	} else {
		all = append(all, p.playerOnOpen(ctx)...)
	}
	together(all...)
}

func (p *Page) everyoneOnOpen(ctx context.Context) []func() {
	me := identityv1connect.NewIdentityServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
	resources := playv1connect.NewResourceServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
	effectsOf := func() {
		call(ctx, p.lasting().ListCharacterEffects, &playv1.ListCharacterEffectsRequest{CampaignId: p.campaignID})
	}
	return []func(){
		func() { call(ctx, me.GetMe, &identityv1.GetMeRequest{}) },
		func() { p.members(ctx) },
		effectsOf, effectsOf,
		func() {
			call(ctx, resources.GetOutsideInspiration, &playv1.GetOutsideInspirationRequest{CampaignId: p.campaignID})
		},
		func() {
			call(ctx, resources.ListHeldRolls, &playv1.ListHeldRollsRequest{CampaignId: p.campaignID})
		},
		func() {
			call(ctx, p.contest().GetGroupCheck, &playv1.GetGroupCheckRequest{CampaignId: p.campaignID})
		},
		func() {
			call(ctx, p.person.Content().ListLightPresets, &rulesv1.ListLightPresetsRequest{CampaignId: p.campaignID})
		},
		func() {
			call(ctx, p.person.Campaigns().GetTableRules, &campaignsv1.GetTableRulesRequest{CampaignId: p.campaignID})
		},
	}
}

// masterOnOpen: the roster is read by several panels, and each character's
// sheet by the party's charges.
func (p *Page) masterOnOpen(ctx context.Context) []func() {
	casting := playv1connect.NewCastingServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
	xp := progressionv1connect.NewProgressionServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
	gallery := mapsv1connect.NewGalleryServiceClient(p.person.HTTP, p.base, connect.WithProtoJSON())
	roster := func() { p.roster(ctx) }
	all := []func(){
		roster, roster, roster, roster,
		func() { p.members(ctx) },
		func() {
			call(ctx, casting.ListSpellCasts, &playv1.ListSpellCastsRequest{CampaignId: p.campaignID})
		},
		func() { call(ctx, p.play().GetNpcCheck, &playv1.GetNpcCheckRequest{CampaignId: p.campaignID}) },
		func() {
			call(ctx, xp.GetCampaignExperience, &progressionv1.GetCampaignExperienceRequest{CampaignId: p.campaignID})
		},
		func() {
			call(ctx, xp.ListTreasuresToConvert, &progressionv1.ListTreasuresToConvertRequest{CampaignId: p.campaignID})
		},
		func() {
			call(ctx, gallery.ListGalleryImages, &mapsv1.ListGalleryImagesRequest{CampaignId: p.campaignID})
		},
	}
	for _, id := range p.party {
		all = append(all, func() { p.sheet(ctx, id) })
	}
	return all
}

func (p *Page) playerOnOpen(ctx context.Context) []func() {
	creatures := func() {
		call(ctx, p.person.Characters().ListCharacterCreatures, &charactersv1.ListCharacterCreaturesRequest{CampaignId: p.campaignID, CharacterId: p.characterID})
	}
	return []func(){creatures, creatures}
}
