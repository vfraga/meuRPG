package characters

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// TestTheSpellsOfTheSubclassesExpandedListAreOffered: "Preparar magias" offers what the character's own subclass adds
// to the class's list, as the sheet's check accepts it; another subclass's spells never appear (#1125).
func TestTheSpellsOfTheSubclassesExpandedListAreOffered(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	master, dona := h.newUser("Samuel"), h.newUser("Dona")
	campaign := h.newCampaign(master, "Mirathel", dona)
	subclass := func(name, spell string) *rulesv1.TableEntry {
		return master.addEntry(t, campaign, &rulesv1.TableSubclass{
			NamePt: name, ClassKey: "class:cleric", DescPt: []string{"Um domínio de teste."},
			Levels:         []*rulesv1.TableSubclassLevel{{Level: 1, Features: []*rulesv1.TableFeature{{NamePt: "Sinal de " + name, DescPt: []string{"Só texto."}}}}},
			AlwaysPrepared: []*rulesv1.TableAlwaysPrepared{{ClassLevel: 1, SpellKey: spell}},
			SpellsExpanded: true,
		})
	}
	forge := subclass("Domínio da Forja Fria", "spell:burning-hands")
	subclass("Domínio da Muralha", "spell:shield")

	sheet := pensantusSheet()
	sheet.GetFull().Classes = []*charactersv1.ClassLevel{{ClassKey: "class:cleric", Level: 3, Subclass: &charactersv1.ClassLevel_SubclassKey{SubclassKey: forge.GetKey()}}}
	sheet.GetFull().CantripKeys = []string{"spell:guidance", "spell:light", "spell:sacred-flame"}
	sheet.GetFull().KnownSpellKeys, sheet.GetFull().PreparedSpellKeys = nil, nil
	sheet.GetFull().SkillProficiencyKeys = []string{"skill:medicine", "skill:religion"}
	sheet.GetFull().BaseScores.Wisdom = 16
	cleric := dona.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Brasília", sheet)

	for _, class := range []string{"", "class:cleric"} {
		got := spellKeysOf(dona.listSpells(t, &rulesv1.ListSpellsRequest{CampaignId: campaign, CharacterId: cleric.GetId(), ClassKey: class, PageSize: 400}))
		if !slices.Contains(got, "spell:burning-hands") || slices.Contains(got, "spell:shield") {
			t.Errorf("class %q: burning hands %v, shield %v", class, slices.Contains(got, "spell:burning-hands"), slices.Contains(got, "spell:shield"))
		}
	}
}
