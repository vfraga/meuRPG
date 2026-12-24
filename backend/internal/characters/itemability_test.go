package characters

import (
	"testing"

	"github.com/jackc/pgx/v5"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/campaignpackage"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
)

// wantItemScore fails unless the character keeps an item's Strength of 19 and derives it apart
// from its own score, which is lower.
func wantItemScore(t *testing.T, what string, c *charactersv1.Character) {
	t.Helper()
	if got := c.GetSheet().GetFull().GetItemAbilityScores().GetStrength(); got != 19 {
		t.Errorf("%s: the item's Strength = %d, want 19", what, got)
	}
	str := c.GetDerived().GetAbilities()[0]
	if own, item := str.GetOwnScore(), str.GetItemScore(); own != 12 || item != 19 || str.GetScore() != 19 {
		t.Errorf("%s: Strength = own %d, item %d, score %d; want 12, 19, 19", what, own, item, str.GetScore())
	}
}

// pensantusWithItem is Pensantus (Strength 12) with an item that makes Strength 19.
func pensantusWithItem(t *testing.T) *charactersv1.CharacterSheet {
	t.Helper()
	s := pensantusSheet()
	s.GetFull().ItemAbilityScores = &rulesv1.AbilityScores{Strength: 19}
	return s
}

func TestTheItemsScoreIsSavedAndRead(t *testing.T) {
	t.Parallel()
	tb := newChoiceTable(t)
	c := tb.ana.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", pensantusWithItem(t))
	wantItemScore(t, "created", c)
	wantItemScore(t, "read", tb.ana.get(t, tb.campaign, c.GetId()))
	saved, err := tb.ana.update(t, c, c.GetName(), c.GetSheet())
	if err != nil {
		t.Fatalf("UpdateCharacter() error = %v", err)
	}
	wantItemScore(t, "saved again", saved)
}

// The paths that write part of a stored sheet keep the rest of it.
func TestStowingAWeaponKeepsTheItemsScore(t *testing.T) {
	t.Parallel()
	tb := newChoiceTable(t)
	c := tb.ana.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", pensantusWithItem(t))
	if _, err := setEquipped(tb.ana, c, "equipment:quarterstaff", false); err != nil {
		t.Fatalf("SetEquipped() error = %v", err)
	}
	wantItemScore(t, "after SetEquipped", tb.ana.get(t, tb.campaign, c.GetId()))
}

func TestALevelUpKeepsTheItemsScore(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 2700)
	sheet := tb.pc.GetSheet()
	sheet.GetFull().ItemAbilityScores = &rulesv1.AbilityScores{Strength: 19}
	edited, err := tb.master.update(t, tb.pc, tb.pc.GetName(), sheet)
	if err != nil {
		t.Fatalf("the master gives the item: %v", err)
	}
	up, err := tb.levelUp(tb.owner, edited, pensantusLevelUp())
	if err != nil {
		t.Fatalf("LevelUpCharacter() error = %v", err)
	}
	wantItemScore(t, "after the level", up)
	wantItemScore(t, "read after the level", tb.owner.get(t, tb.campaign, up.GetId()))
}

// A player's character and an NPC keep the item's score through the campaign package.
func TestAPackageKeepsTheItemsScore(t *testing.T) {
	t.Parallel()
	tb := newChoiceTable(t)
	m, ctx := tb.master, t.Context()
	tb.ana.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", pensantusWithItem(t))
	m.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, "Ogro", pensantusWithItem(t))

	part := tb.h.svc.PackagePart()
	snap := campaignpackage.NewSnapshot(tb.campaign)
	if err := db.InTx(ctx, tb.h.pool, func(tx pgx.Tx) error { return part.Export(ctx, tx, tb.campaign, snap) }); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	in := campaignpackage.NewImport(packagePartOpen(t, packagePartSnapshotEntries(t, snap)), tb.h.newCampaign(m, "Destino"), m.id, false, nil)
	if err := part.Stage(ctx, in); err != nil || len(in.Problems.List) != 0 {
		t.Fatalf("Stage() = %v, problems %v", err, in.Problems.List)
	}
	if err := db.InTx(ctx, tb.h.pool, func(tx pgx.Tx) error { return part.Apply(ctx, tx, in) }); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	for _, name := range []string{"Pensantus", "Ogro"} {
		var doc []byte
		if err := tb.h.pool.QueryRow(ctx, `SELECT sheet FROM characters WHERE campaign_id = $1 AND name = $2`, in.CampaignID, name).Scan(&doc); err != nil {
			t.Fatalf("read the imported %s: %v", name, err)
		}
		sheet, err := loadSheet(name, doc)
		if err != nil {
			t.Fatal(err)
		}
		if got := sheet.GetFull().GetItemAbilityScores().GetStrength(); got != 19 {
			t.Errorf("the imported %s: the item's Strength = %d, want 19", name, got)
		}
	}
}

// abilityPlayers gives a player with no character yet at each call, for a player has one living
// character in a campaign, with the master and the campaign.
func abilityPlayers(t *testing.T) func() (master, player *user, campaign string) {
	t.Helper()
	var master *user
	var players []*user
	var campaign string
	return func() (*user, *user, string) {
		if len(players) == 0 {
			_, master, players, campaign, _ = newAbilityTable(t)
		}
		player := players[0]
		players = players[1:]
		return master, player, campaign
	}
}

// wantOpenImprovement fails unless the call was refused because the improvement is still to be placed, and for nothing else.
func wantOpenImprovement(t *testing.T, call string, err error) {
	t.Helper()
	r := choiceRefusal(t, call, err)
	if r.GetReason() != charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICES_MISSING ||
		len(r.GetIssues()) != 1 || r.GetIssues()[0].GetField() != "sheet.full.extra_ability_bonuses" {
		t.Errorf("%s: refusal = %v, want CHOICES_MISSING for the improvement alone", call, r)
	}
}

// wantExtraBonuses fails unless the call was refused for more bonuses than the race and the improvements allow.
func wantExtraBonuses(t *testing.T, call string, err error) {
	t.Helper()
	if r := abilityRefusal(t, call, err); r.GetReason() != charactersv1.AbilityScoresRefusalReason_ABILITY_SCORES_REFUSAL_REASON_EXTRA_BONUSES {
		t.Errorf("%s: refusal = %v, want EXTRA_BONUSES", call, r)
	}
}

// RN-24: with a method, the manual bonuses and what an item lifts a score above the own one are
// held together to what the race and the improvements allow. A penalty and an item under the own
// score give no points back. What an item lifts does not pay an improvement: the choice stays open
// until its points are placed (#1704). The master's save is free.
func TestRN24_TheItemsLiftCountsWithTheManualBonuses(t *testing.T) {
	t.Parallel()
	// A gnome wizard 4 may place the 2 points of one improvement.
	with := func(manual, item *rulesv1.AbilityScores) *charactersv1.CharacterSheet {
		s := scoresSheet(15, 14, 13, 12, 10, 8)
		s.GetFull().Classes[0].Level = 4
		s.GetFull().CantripKeys = append(s.GetFull().CantripKeys, "spell:mage-hand")
		s.GetFull().ExtraAbilityBonuses = manual
		if item != nil {
			s.GetFull().ItemAbilityScores = item
		}
		return s
	}
	cases := []struct {
		name         string
		manual, item *rulesv1.AbilityScores
		refused      bool
		open         bool // the improvement's points are not placed: the choice is still to make
	}{
		// Strength 15, Dexterity 14, Wisdom 10, and Intelligence 12 with the gnome's 2.
		{"1 by hand and 1 of an item", &rulesv1.AbilityScores{Strength: 1}, &rulesv1.AbilityScores{Dexterity: 15}, false, true},
		{"2 by hand", &rulesv1.AbilityScores{Strength: 2}, nil, false, false},
		{"the same 2 moved to the item's place", nil, &rulesv1.AbilityScores{Strength: 17}, false, true},
		{"the same 2 in both places", &rulesv1.AbilityScores{Strength: 1}, &rulesv1.AbilityScores{Strength: 17}, false, true},
		// Intelligence 12, the gnome's 2 and 2 by hand are 16, so the item lifts nothing; it would lift 2 without the race's.
		{"the race's points are the character's own", &rulesv1.AbilityScores{Intelligence: 2}, &rulesv1.AbilityScores{Intelligence: 16}, false, false},
		{"2 by hand under an item of the same score", &rulesv1.AbilityScores{Strength: 2}, &rulesv1.AbilityScores{Strength: 17}, false, false},
		{"2 by hand and 1 of an item", &rulesv1.AbilityScores{Strength: 2}, &rulesv1.AbilityScores{Dexterity: 15}, true, false},
		{"3 of an item", &rulesv1.AbilityScores{Constitution: 2}, &rulesv1.AbilityScores{Strength: 18}, true, false},
		{"a manual penalty gives nothing back", &rulesv1.AbilityScores{Wisdom: -2, Constitution: 2}, &rulesv1.AbilityScores{Strength: 18}, true, false},
		{"an item under the own score gives nothing back", &rulesv1.AbilityScores{Strength: 3}, &rulesv1.AbilityScores{Wisdom: 5}, true, false},
	}
	next := abilityPlayers(t)
	for _, tc := range cases {
		master, player, campaign := next()
		c, err := player.createWith(campaign, mStd, with(tc.manual, tc.item))
		if tc.refused {
			wantExtraBonuses(t, tc.name, err)
			continue
		}
		if tc.open {
			wantOpenImprovement(t, tc.name, err)
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		// The draft edit of the player is held too; the master's is free.
		more := c.GetSheet()
		more.GetFull().ItemAbilityScores = &rulesv1.AbilityScores{Strength: 25}
		_, err = player.update(t, c, c.GetName(), more)
		wantExtraBonuses(t, "a draft edit with an item of 25", err)
		if _, err := master.update(t, c, c.GetName(), more); err != nil {
			t.Errorf("the master's save: %v", err)
		}
	}
}
