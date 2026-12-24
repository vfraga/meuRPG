package characters

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// RN-24 and #1704: a player's edit of a draft is refused only when it takes the sheet further over the
// limit of placed points than the stored sheet is. Each draft has a recorded way of making its scores.

// draftTable is one draft of a player, made with the standard array, and who edits it.
type draftTable struct {
	master, player *user
	c              *charactersv1.Character
}

func newDraft(t *testing.T, sheet *charactersv1.CharacterSheet) *draftTable {
	t.Helper()
	master, player, campaign := abilityPlayers(t)()
	c, err := player.createWith(campaign, mStd, sheet)
	if err != nil {
		t.Fatalf("create the draft: %v", err)
	}
	return &draftTable{master: master, player: player, c: c}
}

// edit is UpdateCharacter as who, over the last sheet the server answered.
func (d *draftTable) edit(t *testing.T, who *user, name string, change func(*charactersv1.FullSheet)) error {
	t.Helper()
	d.c = who.get(t, d.c.GetCampaignId(), d.c.GetId())
	sheet := d.c.GetSheet()
	change(sheet.GetFull())
	c, err := who.update(t, d.c, name, sheet)
	if err == nil {
		d.c = c
	}
	return err
}

func (d *draftTable) masterEdits(t *testing.T, change func(*charactersv1.FullSheet)) {
	t.Helper()
	if err := d.edit(t, d.master, d.c.GetName(), change); err != nil {
		t.Fatalf("the master's edit: %v", err)
	}
}

func (d *draftTable) playerEdits(t *testing.T, call string, change func(*charactersv1.FullSheet)) {
	t.Helper()
	if err := d.edit(t, d.player, d.c.GetName(), change); err != nil {
		t.Errorf("%s: %v", call, err)
	}
}

func (d *draftTable) playerIsRefused(t *testing.T, call string, change func(*charactersv1.FullSheet)) {
	t.Helper()
	wantExtraBonuses(t, call, d.edit(t, d.player, d.c.GetName(), change))
}

// wantNothingOwed fails if the master still sees an improvement to make on the draft.
func (d *draftTable) wantNothingOwed(t *testing.T) {
	t.Helper()
	const kind = charactersv1.OpenChoiceKind_OPEN_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT
	for _, s := range d.master.list(t, d.c.GetCampaignId()) {
		if slices.ContainsFunc(s.GetOpenChoices(), func(o *charactersv1.OpenChoice) bool { return o.GetKind() == kind }) {
			t.Errorf("%s still owes an improvement: %v", s.GetName(), s.GetOpenChoices())
		}
	}
}

// wizardDraft is the gnome wizard of the standard array at level 3 or above, with no manual bonus.
func wizardDraft(level int32) *charactersv1.CharacterSheet {
	s := scoresSheet(15, 14, 13, 12, 10, 8)
	toLevel(level)(s.GetFull())
	return s
}

// toLevel sets the wizard's level, with the cantrip it learns at 4.
func toLevel(level int32) func(*charactersv1.FullSheet) {
	return func(f *charactersv1.FullSheet) {
		f.Classes[0].Level = level
		f.CantripKeys = slices.DeleteFunc(f.CantripKeys, func(k string) bool { return k == "spell:mage-hand" })
		if level >= 4 {
			f.CantripKeys = append(f.CantripKeys, "spell:mage-hand")
		}
	}
}

func itemStrength(score int32) func(*charactersv1.FullSheet) {
	return func(f *charactersv1.FullSheet) { f.ItemAbilityScores = &rulesv1.AbilityScores{Strength: score} }
}

func manualBonuses(dexterity, constitution int32) func(*charactersv1.FullSheet) {
	return func(f *charactersv1.FullSheet) {
		f.ExtraAbilityBonuses = &rulesv1.AbilityScores{Dexterity: dexterity, Constitution: constitution}
	}
}

func handBonuses(strength, dexterity, constitution int32) func(*charactersv1.FullSheet) {
	return func(f *charactersv1.FullSheet) {
		f.ExtraAbilityBonuses = &rulesv1.AbilityScores{Strength: strength, Dexterity: dexterity, Constitution: constitution}
	}
}

func both(changes ...func(*charactersv1.FullSheet)) func(*charactersv1.FullSheet) {
	return func(f *charactersv1.FullSheet) {
		for _, change := range changes {
			change(f)
		}
	}
}

func unchanged(*charactersv1.FullSheet) {}

func TestRN24_AnItemOfTheMasterDoesNotStopThePlayersEdits(t *testing.T) {
	t.Parallel()
	made := wizardDraft(4)
	manualBonuses(2, 0)(made.GetFull())
	d := newDraft(t, made)
	d.masterEdits(t, itemStrength(19))
	if err := d.edit(t, d.player, "Novo nome", unchanged); err != nil {
		t.Fatalf("a new name under the item: %v", err)
	}
	d.playerIsRefused(t, "1 more point by hand", manualBonuses(2, 1))
	d.playerIsRefused(t, "a higher score of the item", itemStrength(25))
}

func TestRN24_AnOwedImprovementIsMadeUnderTheMastersItem(t *testing.T) {
	t.Parallel()
	d := newDraft(t, wizardDraft(3))
	d.masterEdits(t, both(toLevel(4), itemStrength(19)))
	d.playerEdits(t, "the improvement in the editor", manualBonuses(2, 0))
	d.wantNothingOwed(t)
}

func TestRN24_ALevelAndItsImprovementInOneEditUnderTheMastersItem(t *testing.T) {
	t.Parallel()
	d := newDraft(t, wizardDraft(3))
	d.masterEdits(t, itemStrength(19))
	d.playerEdits(t, "level 4 with its improvement", both(toLevel(4), manualBonuses(2, 0)))
	d.wantNothingOwed(t)
}

func TestRN24_AHalfElfPlacesNoPointPastTheLimit(t *testing.T) {
	t.Parallel()
	key := rules.AbilityChoiceKey("race:half-elf")
	d := newDraft(t, choiceSheet("race:half-elf", "", "class:fighter", "", 1,
		rules.ScopedChoice(key, "ability:dex"), rules.ScopedChoice(key, "ability:con"), "feature:fighter-fighting-style-defense"))
	d.playerIsRefused(t, "1 point by hand", manualBonuses(1, 0))
}

func TestRN24_AnOwedImprovementPaysNoMoreThanItsPoints(t *testing.T) {
	t.Parallel()
	d := newDraft(t, wizardDraft(3))
	d.masterEdits(t, toLevel(4))
	d.playerIsRefused(t, "4 points by hand with one improvement owed", manualBonuses(2, 2))
	d.playerEdits(t, "2 points by hand", manualBonuses(2, 0))
	d.wantNothingOwed(t)
}

func TestRN24_AnOwedImprovementThatGoesAwayPaysNothing(t *testing.T) {
	t.Parallel()
	d := newDraft(t, wizardDraft(3))
	d.masterEdits(t, toLevel(8))
	d.playerIsRefused(t, "down to level 3 with 4 points by hand", both(toLevel(3), manualBonuses(2, 2)))
}

func TestRN24_AFeatInTheSlotPaysNoPointByHand(t *testing.T) {
	t.Parallel()
	d := newDraft(t, wizardDraft(3))
	d.masterEdits(t, both(toLevel(4), itemStrength(19), func(f *charactersv1.FullSheet) { f.FeatKeys = []string{"feat:grappler"} }))
	slot := func(f *charactersv1.FullSheet) {
		f.FeatSlots = map[string]string{"feat:grappler": "feature:wizard-ability-score-improvement-1"}
	}
	d.playerIsRefused(t, "the feat in the slot and 2 points by hand", both(slot, manualBonuses(2, 0)))
	d.playerEdits(t, "the feat in the slot", slot)
	d.wantNothingOwed(t)
}

// Strength 15 of the character's own, an item of 19 and the improvement of level 4 made on Dexterity.
func newDraftUnderAnItem(t *testing.T) *draftTable {
	t.Helper()
	made := wizardDraft(4)
	manualBonuses(2, 0)(made.GetFull())
	d := newDraft(t, made)
	d.masterEdits(t, itemStrength(19))
	return d
}

func TestRN24_TheItemsLiftIsNotRoomForPointsByHand(t *testing.T) {
	t.Parallel()
	d := newDraftUnderAnItem(t)
	d.playerIsRefused(t, "1 point by hand on Strength", handBonuses(1, 2, 0))
	d.playerIsRefused(t, "4 points by hand on Strength", handBonuses(4, 2, 0))
	d.playerIsRefused(t, "no item and its lift by hand", both(itemStrength(0), handBonuses(0, 2, 4)))
	d.playerEdits(t, "no item", itemStrength(0))
}

func TestRN24_TheLiftOfADroppedItemIsNotPlacedByHandLater(t *testing.T) {
	t.Parallel()
	d := newDraftUnderAnItem(t)
	d.playerEdits(t, "no item", itemStrength(0))
	d.playerIsRefused(t, "its lift by hand", handBonuses(0, 2, 4))
}
