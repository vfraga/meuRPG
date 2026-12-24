package characters

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
)

// The swaps of a warlock's level through the server: what the options carry, what a
// level-up saves and refuses, and what a player is kept from reading.

// fiendPlayer is tb.other's Fiend warlock at level 5, ready to go to level 6.
func fiendPlayer(t *testing.T, tb *levelUpTable) *charactersv1.Character {
	t.Helper()
	sheet := warlockSheet(5, "feature:pact-of-the-chain", testInvocation+"devils-sight", testInvocation+"beast-speech", testInvocation+"agonizing-blast")
	sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:fiend"}
	sheet.GetFull().ExperiencePoints = 14000
	c := tb.other.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Vexa", sheet)
	tb.h.lockSheets(tb.campaign)
	return tb.other.get(t, tb.campaign, c.GetId())
}

// warlockChoices is a warlock level with these spells: the new one, and the one taken in a swap.
func warlockChoices(spells ...string) *charactersv1.LevelUpChoices {
	return &charactersv1.LevelUpChoices{
		ClassKey: "class:warlock", KnownSpellKeys: spells,
		HitPoints: &charactersv1.LevelUpHitPoints{Method: charactersv1.LevelUpHitPointsMethod_LEVEL_UP_HIT_POINTS_METHOD_AVERAGE},
	}
}

func namedKeysOf(keys []*charactersv1.LevelUpNamedKey) []string {
	var out []string
	for _, k := range keys {
		out = append(out, k.GetKey())
	}
	return out
}

func wantKeys(t *testing.T, what string, got []string, has, lacks []string) {
	t.Helper()
	for _, k := range has {
		if !slices.Contains(got, k) {
			t.Errorf("%s = %v, want %s in it", what, got, k)
		}
	}
	for _, k := range lacks {
		if slices.Contains(got, k) {
			t.Errorf("%s = %v, want no %s", what, got, k)
		}
	}
}

func TestTheOptionsOfAPlayersWarlockLevelCarryTheSwaps(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 0)
	c := fiendPlayer(t, tb)
	o, err := tb.options(tb.other, c)
	if err != nil {
		t.Fatalf("GetLevelUpOptions() error = %v", err)
	}
	known := c.GetSheet().GetFull().GetKnownSpellKeys()
	swap := knownSpellSwapOf(t, o)
	picks := namedKeysOf(swap.GetPicks())
	if !slices.Equal(slices.Sorted(slices.Values(picks)), slices.Sorted(slices.Values(known))) {
		t.Errorf("the spells to give up = %v, want the known ones %v", picks, known)
	}
	wantKeys(t, "the spells to take", namedKeysOf(swap.GetPool()), []string{"spell:darkness", "spell:fly", "spell:fireball"}, known)
	wantKeys(t, "the expanded spells", expandedKeysOf(t, o), []string{"spell:burning-hands", "spell:fireball"}, nil)
	blocked := blockedKeys(t, invocationSwapOf(t, o))
	if reason := blocked[testInvocation+"ascendant-step"]; !strings.Contains(reason, "nível 9") {
		t.Errorf("blocked = %v, want Ascendant Step with its level", blocked)
	}
}

func TestTheSwapOfAPlayerLeavesOutASpellTheTableSwitchedOff(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 0)
	c := fiendPlayer(t, tb)
	off := []string{"spell:fly", "spell:fireball"}
	tb.master.setOff(t, tb.campaign, true, off...)

	// The master reads them, so the player's lists lack them for the switch alone.
	mo, err := tb.options(tb.master, c)
	if err != nil {
		t.Fatalf("GetLevelUpOptions(master) error = %v", err)
	}
	wantKeys(t, "the master's spells to take", namedKeysOf(knownSpellSwapOf(t, mo).GetPool()), off, nil)
	wantKeys(t, "the master's expanded spells", expandedKeysOf(t, mo), off[1:], nil)

	po, err := tb.options(tb.other, c)
	if err != nil {
		t.Fatalf("GetLevelUpOptions(player) error = %v", err)
	}
	wantKeys(t, "the player's spells to take", namedKeysOf(knownSpellSwapOf(t, po).GetPool()), []string{"spell:darkness"}, off)
	wantKeys(t, "the player's expanded spells", expandedKeysOf(t, po), []string{"spell:burning-hands"}, off)
}

func TestTheNewWarlocksSubclassCarriesThePatronsSpells(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 2700)
	scores := proto.CloneOf(tb.pc.GetSheet().GetFull().GetBaseScores())
	scores.Charisma = 13
	pc := tb.withScores(t, tb.pc, scores)
	tb.master.setOff(t, tb.campaign, true, "spell:command")
	read := func(u *user) []string {
		t.Helper()
		o, err := tb.optionsFor(u, pc, "class:warlock")
		if err != nil {
			t.Fatalf("GetLevelUpOptions() error = %v", err)
		}
		i := slices.IndexFunc(o.GetSubclasses(), func(s *charactersv1.LevelUpSubclass) bool { return s.GetKey() == "subclass:fiend" })
		if i < 0 {
			t.Fatalf("no Fiend among %v", o.GetSubclasses())
		}
		return expandedKeysOf(t, o.GetSubclasses()[i])
	}
	wantKeys(t, "the master's Fiend spells", read(tb.master), []string{"spell:burning-hands", "spell:command"}, nil)
	wantKeys(t, "the player's Fiend spells", read(tb.owner), []string{"spell:burning-hands"}, []string{"spell:command"})
}

func TestAPlayersWarlockLevelSavesTheSpellSwap(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 0)
	c := fiendPlayer(t, tb)
	ch := warlockChoices("spell:fireball", "spell:darkness")
	setSwapKnownSpell(t, ch, "spell:hold-person")
	has, lacks := []string{"spell:fireball", "spell:darkness", "spell:misty-step"}, []string{"spell:hold-person"}

	p, err := tb.preview(tb.other, c, ch)
	if err != nil || p.GetRefusal() != nil {
		t.Fatalf("PreviewLevelUp() refusal = %v, error = %v", p.GetRefusal(), err)
	}
	var after []string
	for _, s := range p.GetAfter().GetSpells() {
		after = append(after, s.GetSpell().GetKey())
	}
	wantKeys(t, "the preview's spells", after, has, lacks)

	up, err := tb.levelUp(tb.other, c, ch)
	if err != nil {
		t.Fatalf("LevelUpCharacter() error = %v", err)
	}
	wantKeys(t, "the saved known spells", up.GetSheet().GetFull().GetKnownSpellKeys(), has, lacks)
}

// A swap that gives up what the sheet does not have is refused, by the preview too.
func wantSwapRefused(t *testing.T, tb *levelUpTable, c *charactersv1.Character, ch *charactersv1.LevelUpChoices, field string) {
	t.Helper()
	want := charactersv1.LevelUpRefusalReason_LEVEL_UP_REFUSAL_REASON_SWAP_NOT_ALLOWED
	p, err := tb.preview(tb.other, c, ch)
	if err != nil {
		t.Fatalf("PreviewLevelUp() error = %v", err)
	}
	if r := p.GetRefusal(); r.GetReason() != want || r.GetField() != field {
		t.Errorf("preview refusal = %v, want %v on %s", r, want, field)
	}
	_, err = tb.levelUp(tb.other, c, ch)
	if r := refusal(t, "LevelUpCharacter", err); r.GetReason() != want || r.GetField() != field {
		t.Errorf("refusal = %v, want %v on %s", r, want, field)
	}
}

func TestASpellSwapOfASpellTheSheetLacksIsRefused(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 0)
	c := fiendPlayer(t, tb)
	ch := warlockChoices("spell:fly", "spell:darkness")
	setSwapKnownSpell(t, ch, "spell:fear")
	wantSwapRefused(t, tb, c, ch, "choices.swap_known_spell_key")
}

func TestAnInvocationSwapOfOneTheSheetLacksIsRefused(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 0)
	c := fiendPlayer(t, tb)
	ch := warlockChoices("spell:fly")
	ch.SwapInvocationKey = testInvocation + "armor-of-shadows"
	wantSwapRefused(t, tb, c, ch, "choices.swap_invocation_key")
}

// sorcererPlayer is tb.other's Draconic sorcerer at level 4, ready to go to level 5, which
// gives one new spell.
func sorcererPlayer(t *testing.T, tb *levelUpTable) *charactersv1.Character {
	t.Helper()
	sheet := choiceSheet("race:human", "", "class:sorcerer", "subclass:draconic", 4,
		"feature:dragon-ancestor-black---acid-damage", "feature:metamagic-careful-spell", "feature:metamagic-distant-spell")
	full := sheet.GetFull()
	full.CantripKeys = []string{"spell:acid-splash", "spell:chill-touch", "spell:dancing-lights", "spell:fire-bolt", "spell:light"}
	full.KnownSpellKeys = []string{"spell:burning-hands", "spell:magic-missile", "spell:shield", "spell:mage-armor", "spell:misty-step"}
	full.SkillProficiencyKeys = []string{"skill:arcana", "skill:deception"}
	full.ExperiencePoints = 6500
	c := tb.other.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Nyx", payIncreases(sheet))
	tb.h.lockSheets(tb.campaign)
	return tb.other.get(t, tb.campaign, c.GetId())
}

// sorcererSwap is a sorcerer level that gives up Burning Hands; spells are the level's new
// one and the one taken in its place.
func sorcererSwap(t *testing.T, spells ...string) *charactersv1.LevelUpChoices {
	t.Helper()
	ch := &charactersv1.LevelUpChoices{
		ClassKey: "class:sorcerer", KnownSpellKeys: spells,
		HitPoints: &charactersv1.LevelUpHitPoints{Method: charactersv1.LevelUpHitPointsMethod_LEVEL_UP_HIT_POINTS_METHOD_AVERAGE},
	}
	setSwapKnownSpell(t, ch, "spell:burning-hands")
	return ch
}

func TestTheSpellTakenInASwapIsNotAlsoANewSpellOfTheLevel(t *testing.T) {
	t.Parallel()
	t.Run("the same spell twice is refused", func(t *testing.T) {
		t.Parallel()
		tb := newLevelUpTable(t, 0)
		c := sorcererPlayer(t, tb)
		wantSwapRefused(t, tb, c, sorcererSwap(t, "spell:fly", "spell:fly"), "choices.swap_known_spell_key")
	})
	t.Run("two different spells are accepted", func(t *testing.T) {
		t.Parallel()
		tb := newLevelUpTable(t, 0)
		c := sorcererPlayer(t, tb)
		ch := sorcererSwap(t, "spell:fly", "spell:scorching-ray")
		p, err := tb.preview(tb.other, c, ch)
		if err != nil || p.GetRefusal() != nil {
			t.Fatalf("PreviewLevelUp() refusal = %v, error = %v", p.GetRefusal(), err)
		}
		up, err := tb.levelUp(tb.other, c, ch)
		if err != nil {
			t.Fatalf("LevelUpCharacter() error = %v", err)
		}
		wantKeys(t, "the saved known spells", up.GetSheet().GetFull().GetKnownSpellKeys(),
			[]string{"spell:fly", "spell:scorching-ray"}, []string{"spell:burning-hands"})
	})
}

func TestTheRecordOfAWarlockLevelNamesWhatBothSwapsGaveUp(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 0)
	c := fiendPlayer(t, tb)
	spell, invocation := "spell:hold-person", testInvocation+"beast-speech"
	ch := warlockChoices("spell:fireball", "spell:darkness")
	setSwapKnownSpell(t, ch, spell)
	ch.SwapInvocationKey = invocation
	ch.FeatureChoiceKeys = []string{testInvocation + "mire-the-mind"}
	if _, err := tb.levelUp(tb.other, c, ch); err != nil {
		t.Fatalf("LevelUpCharacter() error = %v", err)
	}
	records, err := tb.levelUps(tb.master, c.GetId())
	if err != nil || len(records) != 1 {
		t.Fatalf("level ups = %v, %v, want one", records, err)
	}
	for _, k := range []string{spell, invocation} {
		if records[0].GetNamesPt()[k] == "" {
			t.Errorf("the record names %v, want the name of %s", records[0].GetNamesPt(), k)
		}
	}
}
