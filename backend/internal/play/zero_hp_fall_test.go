package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A combatant's death save counts mean something only while its character is at 0 hit points.

// levelableParty is the kept party with a Toren of level 1 who has the experience for level 2.
func levelableParty(t *testing.T) *armed {
	t.Helper()
	a := keptParty(t)
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, RaceKey: "race:human",
		Classes:    []*charactersv1.ClassLevel{{ClassKey: "class:fighter", Level: 1}},
		WeaponKeys: []string{battleaxe}, FeatureChoiceKeys: styleOf("class:fighter", 1, nil), ExperiencePoints: 300,
	}}}
	cur := a.caio.character(t, a.toren)
	res, err := a.master.characters.UpdateCharacter(t.Context(), connect.NewRequest(&charactersv1.UpdateCharacterRequest{
		CampaignId: a.campaignID, CharacterId: a.toren.GetId(), Revision: cur.GetRevision(), Name: cur.GetName(), Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("UpdateCharacter(Toren) error = %v", err)
	}
	a.toren = res.Msg.GetCharacter()
	return a
}

// torenLevels takes Toren to level 2, which gives hit points back.
func torenLevels(t *testing.T, a *armed) {
	t.Helper()
	if _, err := a.caio.characters.LevelUpCharacter(t.Context(), connect.NewRequest(&charactersv1.LevelUpCharacterRequest{
		CampaignId: a.campaignID, CharacterId: a.toren.GetId(), Revision: a.caio.character(t, a.toren).GetRevision(),
		Choices: &charactersv1.LevelUpChoices{
			ClassKey:  "class:fighter",
			HitPoints: &charactersv1.LevelUpHitPoints{Method: charactersv1.LevelUpHitPointsMethod_LEVEL_UP_HIT_POINTS_METHOD_AVERAGE},
		},
	})); err != nil {
		t.Fatalf("LevelUpCharacter() error = %v", err)
	}
	if a.vitals(t, a.toren).GetHitPointsCurrent() == 0 {
		t.Fatal("Toren has 0 hit points after the level")
	}
}

// raisedInSetup is a running fight that Toren joined with two failures, at 0 hit points, and where
// a level gained while it was in setup left them on his combatant above 0.
func raisedInSetup(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := levelableParty(t)
	e := a.castersFight(t, 1)
	torenSaves(t, a, e, 5, 5)
	a.endCombat(t, e)
	e = a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.capitao.GetId()}}, npcRolls: []int{1}, setup: true,
		players: map[string]int32{"Pensantus": 10, "Toren": 9, "Brisa": 8}, reveal: []string{"Capitão Goblin"},
		at: map[string][2]int32{"Pensantus": {5, 5}, "Toren": {6, 5}, "Brisa": {5, 6}, "Capitão Goblin": {4, 4}},
	})
	torenLevels(t, a)
	wantCounts(t, a, 0, 2)
	e = a.begin(t, e)
	return a, e
}

func TestZeroHPAFallStartsTheCombatantCountsOver(t *testing.T) {
	t.Parallel()
	a, _ := raisedInSetup(t)
	a.correct(t, a.toren, hpIs(0))
	wantCounts(t, a, 0, 0)
}

// The undo of a fall puts back what the combatant had, and a blow that kills outright counts its
// three failures from nothing.
func TestZeroHPTheUndoOfAFallPutsTheCombatantCountsBack(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		massive bool
		want    int32
	}{"a blow": {false, 0}, "a blow that kills outright": {true, 3}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := raisedInSetup(t)
			a.correct(t, a.toren, hpIs(1))
			amount := int32(3)
			if c.massive {
				amount = 1 + torenMax(t, a)
			}
			bowBlow(t, a, e, amount)
			wantCounts(t, a, 0, c.want)
			if got := appliedLine(t, a, a.master, e).GetDeathFailuresAdded(); got != c.want {
				t.Errorf("failures added = %d, want %d", got, c.want)
			}
			undoLast(t, a, e)
			wantCounts(t, a, 0, 2)
		})
	}
}

// raisedAboveZero are the roads that give hit points to a combatant with three failures without
// going through the fight's change of vitals.
func raisedAboveZero() map[string]func(t *testing.T, a *armed) {
	return map[string]func(t *testing.T, a *armed){
		"a level gained": torenLevels,
		"marked dead and revived": func(t *testing.T, a *armed) {
			t.Helper()
			if _, err := a.master.characters.MarkCharacterDead(t.Context(), connect.NewRequest(&charactersv1.MarkCharacterDeadRequest{CampaignId: a.campaignID, CharacterId: a.toren.GetId()})); err != nil {
				t.Fatalf("MarkCharacterDead() error = %v", err)
			}
			keptRevivals()["ReviveCharacter"](t, a)
		},
	}
}

func TestZeroHPThreeFailuresAboveZeroHitPointsAreNotDeath(t *testing.T) {
	t.Parallel()
	for name, raise := range raisedAboveZero() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := levelableParty(t)
			e := a.castersFight(t, 1)
			torenSaves(t, a, e, 1, 5)
			raise(t, a)
			wantCounts(t, a, 0, 3)
			_, err := a.master.combat.ConfirmDeath(t.Context(), connect.NewRequest(&playv1.ConfirmDeathRequest{
				CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Toren"), IdempotencyKey: newKey(),
			}))
			wantBlockedBy(t, "ConfirmDeath", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_DYING)
			a.passTo(t, e, "Brisa")
			healToren(t, a, e)
		})
	}
}

// fightWithoutBrisa prepares a fight that Brisa is taken out of, and begins it when begin says so.
func fightWithoutBrisa(t *testing.T, a *armed, begin bool) *playv1.Encounter {
	t.Helper()
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.capitao.GetId()}}, npcRolls: []int{1}, setup: true,
		players: map[string]int32{"Pensantus": 10, "Toren": 9},
	})
	if _, err := a.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Brisa"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("RemoveCombatant() error = %v", err)
	}
	if !begin {
		return e
	}
	begun, err := a.master.combat.BeginCombat(t.Context(), connect.NewRequest(&playv1.BeginCombatRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey()}))
	if err != nil {
		t.Fatalf("BeginCombat() error = %v", err)
	}
	return begun.Msg.GetEncounter()
}

// Spare the Dying cast from outside a fight on a character that stands in one, running or
// prepared, makes its combatant stable too.
func TestZeroHPSpareTheDyingFromOutsideStabilizesTheCombatant(t *testing.T) {
	t.Parallel()
	for name, prepared := range map[string]bool{"a running fight": false, "a prepared fight": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := keptParty(t)
			e := fightWithoutBrisa(t, a, true)
			torenSaves(t, a, e, 5, 5)
			if prepared {
				a.endCombat(t, e)
				fightWithoutBrisa(t, a, false)
			}
			streams := a.listen(t)
			if _, err := a.castOut(t, a.master, a.bri, spareDying, nil, false, []*charactersv1.Character{a.toren}); err != nil {
				t.Fatalf("CastSpellOutsideCombat() error = %v", err)
			}
			a.master.markCurrentMap(t, a.campaignID, a.mapID, streams.master)
			if !slices.ContainsFunc(streams.master.beforeMarker(t), func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetEncounterChanged() != nil }) {
				t.Error("the master heard no encounter_changed")
			}
			wantCounts(t, a, 3, 0)
			if got := combatantState(a.get(t, a.master), "Toren"); got != playv1.CombatantState_COMBATANT_STATE_STABLE {
				t.Errorf("Toren's state = %v, want STABLE", got)
			}
		})
	}
}

// Three failures above 0 hit points are no death: a feature that picks creatures accepts the
// character and the master's receivers of an item hold him.
func TestZeroHPThreeFailuresAboveZeroArePickedByFeaturesAndItems(t *testing.T) {
	t.Parallel()
	a := levelableParty(t)
	e := a.castersFight(t, 1)
	torenSaves(t, a, e, 1, 5)
	torenLevels(t, a)
	wantCounts(t, a, 0, 3)
	targets := (&stocked{a}).targets(t, a.master, a.bri, potionCommon)
	if !slices.ContainsFunc(targets, func(r *playv1.ConsumableTarget) bool { return r.GetCharacterId() == a.toren.GetId() }) {
		t.Errorf("the receivers = %v, want Toren among them", targets)
	}
	a.passTo(t, e, "Brisa")
	if _, err := a.takeActionRaw(t, a.bia, e, "Brisa", preserveLife, preserve(t, a, map[string]int32{"Toren": 1})); err != nil {
		t.Errorf("Preserve Life on Toren: error = %v", err)
	}
}

// Any item given to a character with three failures between fights is refused, and nothing is spent.
func TestZeroHPAnyItemToTheDeadBetweenFightsIsRefused(t *testing.T) {
	t.Parallel()
	for _, key := range []string{potionFire, potionClimb} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			a := deadBetweenFights(t)
			a.bri = a.withItems(t, a.bri, key)
			events := a.events(t)
			_, err := (&stocked{a}).use(t, a.bia, a.bri, key, giveTo(a.toren))
			wantBlockedBy(t, key, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_DEAD)
			if !(&stocked{a}).holds(t, a.bri, key) || a.events(t) != events {
				t.Errorf("the refused %s was spent or logged", key)
			}
		})
	}
}

// The preview of a rest gives a character with three failures nothing, as the rest does.
func TestZeroHPTheRestPreviewGivesThreeFailuresNothing(t *testing.T) {
	t.Parallel()
	for name, kind := range map[string]playv1.RestKind{"short": playv1.RestKind_REST_KIND_SHORT, "long": playv1.RestKind_REST_KIND_LONG} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := keptParty(t)
			a.setResourceUsed(t, a.toren, "second_wind", 1)
			e := a.castersFight(t, 1)
			torenSaves(t, a, e, 1, 5)
			a.endCombat(t, e)
			res, err := a.master.resource.GetRestPreview(t.Context(), connect.NewRequest(&playv1.GetRestPreviewRequest{CampaignId: a.campaignID, Kind: kind}))
			if err != nil {
				t.Fatalf("GetRestPreview() error = %v", err)
			}
			i := slices.IndexFunc(res.Msg.GetCharacters(), func(p *playv1.RestPreview) bool { return p.GetCharacterId() == a.toren.GetId() })
			if i < 0 {
				t.Fatalf("Toren is not in the preview: %v", res.Msg)
			}
			if p := res.Msg.GetCharacters()[i]; !p.GetNoBenefit() || len(p.GetResources()) != 0 {
				t.Errorf("Toren's preview = %v, want no benefit and no gain", p)
			}
		})
	}
}
