package characters

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
)

// wholeDruid is a Land druid's sheet with nothing open but the increases of its level.
func wholeDruid(level int32) *charactersv1.CharacterSheet {
	s := choiceSheet("race:human", "", "class:druid", "subclass:land", level, "feature:circle-of-the-land-forest")
	cantrips := []string{"spell:druidcraft", "spell:guidance", "spell:shillelagh", "spell:produce-flame"}
	if level < 4 {
		cantrips = cantrips[:3]
	}
	s.GetFull().CantripKeys = cantrips
	return s
}

// Who a missing ability score increase stops (#1704): only a player saving a new open
// increase. The gate is refuseChoices, the one of every other open choice.
func TestTheGateForAnOpenIncrease(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	at := func(level int32) *charactersv1.FullSheet { return wholeDruid(level).GetFull() }
	player, master := authz.Membership{Role: authz.RolePlayer}, authz.Membership{Role: authz.RoleMaster}
	for name, tc := range map[string]struct {
		m             authz.Membership
		kind          string
		sheet, before *charactersv1.FullSheet
		refused       bool
	}{
		"a player creates with one open":         {player, kindPlayer, at(4), nil, true},
		"a draft raised past the level":          {player, kindPlayer, at(4), at(3), true},
		"a draft that had it open keeps saving":  {player, kindPlayer, at(5), at(4), false},
		"the master creates with one open":       {master, kindPlayer, at(4), nil, false},
		"an NPC is never asked":                  {player, "enemy", at(4), nil, false},
		"a level with no increase asks for none": {player, kindPlayer, at(3), nil, false},
	} {
		err := refuseChoices(content, tc.m, tc.kind, tc.sheet, tc.before)
		if !tc.refused {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		r := choiceRefusal(t, name, err)
		if r.GetReason() != charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICES_MISSING ||
			r.GetIssues()[0].GetField() != "sheet.full.extra_ability_bonuses" || r.GetIssues()[0].GetChoiceKey() != testDruidIncrease {
			t.Errorf("%s: %v", name, r)
		}
	}
}

// The master's pre-session list counts the increase in points.
func TestTheMastersListCountsAnOpenIncrease(t *testing.T) {
	t.Parallel()
	content, _, current := druid4(t)
	open, err := openChoicesOf(content, charactersdb.ListCharactersRow{ID: "c", Kind: kindPlayer, Status: statusActive, Sheet: current.Sheet})
	if err != nil || open.GetPendingCount() < 2 {
		t.Errorf("open = %v, %v", open, err)
	}
}

// The level-up's catch-up never offers the empty key an ability option has for a stored one.
func TestTheLevelUpOffersNoEmptyKey(t *testing.T) {
	t.Parallel()
	content, _, _ := druid4(t)
	full := choiceSheet("race:human", "", "class:druid", "subclass:land", 4).GetFull()
	o := offeredChoices{values: map[string]bool{}}
	o.addScopedValues(levelUpTarget{build: buildOf(full), content: content, classKey: "class:druid"}, &charactersv1.LevelUpChoices{})
	if !o.scoped || o.values[""] {
		t.Errorf("scoped %v, empty key offered %v", o.scoped, o.values[""])
	}
}
