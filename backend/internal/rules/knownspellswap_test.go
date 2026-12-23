package rules

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// SRD 5.1, Bard, Ranger, Sorcerer and Warlock, "Spellcasting" (Pact Magic): at a level of the
// class one known spell may be replaced by another of its list, of a level it has slots for.

// casterAt is a complete character of one class at a level, with every score at 14.
func casterAt(t *testing.T, c *Content, class, sub string, level int) Build {
	t.Helper()
	b := sweepBase(t, c, class, sub)
	b.BaseScores = map[Ability]int{STR: 14, DEX: 14, CON: 14, INT: 14, WIS: 14, CHA: 14}
	return sweepUp(t, c, b, class, sub, level)
}

// takeAs takes the next level of the class with a known spell given up for one of `in`, the
// level's own new spells being the first of `in`.
func takeAs(t *testing.T, c *Content, b Build, class, out string, in ...string) (LevelUpChoices, Build) {
	t.Helper()
	ch := satisfy(t, c, b, class, "")
	ch.Spells = in
	setSwapKnownSpell(t, &ch, out)
	return ch, mustApply(t, c, b, ch)
}

// sorcererFour is a sorcerer 4 that knows Burning Hands and not Scorching Ray.
func sorcererFour(t *testing.T, c *Content) Build {
	t.Helper()
	b := casterAt(t, c, "class:sorcerer", "subclass:draconic", 4)
	b.SpellsKnown = []string{"spell:burning-hands", "spell:magic-missile", "spell:shield", "spell:mage-armor", "spell:misty-step"}
	return b
}

func TestASorcererReplacesOneKnownSpellAtALevel(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := sorcererFour(t, c)
	ch, after := takeAs(t, c, b, "class:sorcerer", "spell:burning-hands", "spell:fly", "spell:scorching-ray")
	if err := CheckLevelUpOf(b, after, ch, c); err != nil {
		t.Fatalf("one spell replaced: %v", err)
	}
	if slices.Contains(after.SpellsKnown, "spell:burning-hands") || !slices.Contains(after.SpellsKnown, "spell:scorching-ray") || !slices.Contains(after.SpellsKnown, "spell:fly") {
		t.Errorf("known after the level = %v", after.SpellsKnown)
	}
	two := after.clone()
	two.SpellsKnown = append(slices.DeleteFunc(two.SpellsKnown, func(k string) bool { return k == "spell:magic-missile" }), "spell:shatter")
	wantRefusal(t, CheckLevelUpOf(b, two, ch, c), LevelUpReasonSpells, "full.known_spell_keys")

	for name, tc := range map[string]struct{ out, in string }{
		"a level with no slots": {"spell:burning-hands", "spell:dimension-door"},
		"none in":               {"spell:burning-hands", ""},
		"the same one":          {"spell:burning-hands", "spell:burning-hands"},
		"a spell not known":     {"spell:sleep", "spell:scorching-ray"},
		"a cantrip given up":    {b.Cantrips[0], "spell:scorching-ray"},
		"a cantrip taken":       {"spell:burning-hands", "spell:acid-splash"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := []string{"spell:fly"}
			if tc.in != "" {
				in = append(in, tc.in)
			}
			ch, after := takeAs(t, c, b, "class:sorcerer", tc.out, in...)
			err := CheckLevelUpOf(b, after, ch, c)
			if _, ok := errors.AsType[*LevelUpError](err); !ok {
				t.Errorf("CheckLevelUpOf() = %v, want a refusal: known %v, cantrips %v", err, after.SpellsKnown, after.Cantrips)
			}
		})
	}
}

// swapPool is the class's list (with the patron's) up to a spell level, without the known ones.
func swapPool(c *Content, b Build, class string, maxLevel int) []string {
	patron := patronOf(b, class, c.c)
	var out []string
	for _, k := range sortedKeys(c.c.spells) {
		if s := c.c.spells[k]; s.Level >= 1 && s.Level <= maxLevel && !c.c.offList(k, class, patron) && !slices.Contains(b.SpellsKnown, k) {
			out = append(out, k)
		}
	}
	return out
}

func wantSameSpells(t *testing.T, what string, got []NamedKey, want []string) {
	t.Helper()
	have := slices.Sorted(slices.Values(namedKeys(got)))
	if !slices.Equal(have, slices.Sorted(slices.Values(want))) {
		t.Errorf("%s = %v, want %v", what, have, want)
	}
}

func TestTheOfferListsTheKnownSpellSwap(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for class, sub := range map[string]string{
		"class:bard": "subclass:lore", "class:ranger": "subclass:hunter",
		"class:sorcerer": "subclass:draconic", "class:warlock": "subclass:fiend",
	} {
		t.Run(class, func(t *testing.T) {
			t.Parallel()
			b := casterAt(t, c, class, sub, 4)
			o := mustOffer(t, c, b, class)
			swap := knownSpellSwapOf(t, o)
			wantSameSpells(t, "picks", swap.Picks, b.SpellsKnown)
			// A bard's Magical Secrets are no part of the swap: the pool is the class's own list.
			wantSameSpells(t, "pool", swap.Pool, swapPool(c, b, class, o.MaxSpellLevel))
		})
	}
}

func TestTheOfferHasNoKnownSpellSwapWithoutKnownSpells(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	cases := map[string]struct {
		from, sub string
		level     int
		to        string
	}{
		"a wizard":               {"class:wizard", "subclass:evocation", 4, "class:wizard"},
		"a cleric":               {"class:cleric", "subclass:life", 4, "class:cleric"},
		"a new class at level 1": {"class:fighter", "subclass:champion", 4, "class:sorcerer"},
		"a ranger going to 2":    {"class:ranger", "subclass:hunter", 1, "class:ranger"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := mustOffer(t, c, casterAt(t, c, tc.from, tc.sub, tc.level), tc.to)
			if swap := knownSpellSwapOf(t, o); len(swap.Picks) != 0 || len(swap.Pool) != 0 {
				t.Errorf("swap = %d picks, %d in the pool, want none", len(swap.Picks), len(swap.Pool))
			}
		})
	}
}

// The spells a feature or the race gives are not spells the class knows.
func TestTheSwapOffersOnlyTheSpellsTheClassLearned(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	cases := map[string]struct {
		class string
		build func(t *testing.T) Build
	}{
		"the Tome's cantrips and the Book's rituals": {"class:warlock", func(t *testing.T) Build {
			t.Helper()
			b := aBookWarlock(t, c)
			b.FeatureChoices = append(b.FeatureChoices, ScopedChoice(bookKey, "spell:detect-magic"), ScopedChoice(bookKey, "spell:find-familiar"))
			return b
		}},
		"a Mystic Arcanum": {"class:warlock", func(t *testing.T) Build {
			t.Helper()
			return casterAt(t, c, "class:warlock", "subclass:fiend", 11)
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := tc.build(t)
			if !slices.ContainsFunc(Derive(b, c).Spells, func(s CharacterSpell) bool {
				return !slices.Contains(b.SpellsKnown, s.Spell.Key) && !slices.Contains(b.Cantrips, s.Spell.Key)
			}) {
				t.Fatal("the sheet has no spell besides the ones it learned")
			}
			wantSameSpells(t, "picks", knownSpellSwapOf(t, mustOffer(t, c, b, tc.class)).Picks, b.SpellsKnown)
		})
	}
}

func TestTheSwapOffersNoSpellASubclassGives(t *testing.T) {
	t.Parallel()
	c, class := expandedContent(t, false)
	b := sweepUp(t, c, sweepBase(t, c, class, ""), class, expandedSub, 4)
	if _, on := sheetHas(Derive(b, c), "spell:bless"); !on {
		t.Fatal("the subclass gives no Bless")
	}
	wantSameSpells(t, "picks", knownSpellSwapOf(t, mustOffer(t, c, b, class)).Picks, b.SpellsKnown)
}

// offListKnown is a spell of the sheet that is not on the class's list.
func offListKnown(t *testing.T, c *Content, b Build, class string) string {
	t.Helper()
	i := slices.IndexFunc(b.SpellsKnown, func(k string) bool { return c.c.offList(k, class, "") })
	if i < 0 {
		t.Fatalf("no spell off the list of %s in %v", class, b.SpellsKnown)
	}
	return b.SpellsKnown[i]
}

func TestTheSwapDoesNotAddToTheBardsSecrets(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	nine := casterAt(t, c, "class:bard", "subclass:lore", 9)
	level10 := satisfy(t, c, nine, "class:bard", "")
	ten := mustApply(t, c, nine, level10)
	onList := func(b Build) string {
		return b.SpellsKnown[slices.IndexFunc(b.SpellsKnown, func(k string) bool { return !c.c.offList(k, "class:bard", "") })]
	}
	other := func(b Build, news []string, offList bool) string {
		have := slices.Concat(b.SpellsKnown, news)
		return pickSpells(c, "class:bard", 1, 5, have, 1, offList)[len(have)]
	}
	for name, tc := range map[string]struct {
		before  Build
		out     func() string
		offList bool
		refused bool
	}{
		"at 10, one of the list in":        {nine, func() string { return onList(nine) }, false, false},
		"at 10, a third from another list": {nine, func() string { return onList(nine) }, true, true},
		"at 11, an off list one given up":  {ten, func() string { return offListKnown(t, c, ten, "class:bard") }, false, false},
		"at 11, another list's one taken":  {ten, func() string { return onList(ten) }, true, true},
		"at 11, off list out and in":       {ten, func() string { return offListKnown(t, c, ten, "class:bard") }, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			news := satisfy(t, c, tc.before, "class:bard", "").Spells
			ch, after := takeAs(t, c, tc.before, "class:bard", tc.out(), append(slices.Clone(news), other(tc.before, news, tc.offList))...)
			err := CheckLevelUpOf(tc.before, after, ch, c)
			if tc.refused {
				wantRefusal(t, err, LevelUpReasonSpells, "full.known_spell_keys")
			} else if err != nil {
				t.Errorf("CheckLevelUpOf() = %v", err)
			}
		})
	}
}

// withSecondClass is b with a first level of another class.
func withSecondClass(t *testing.T, c *Content, b Build, class string) Build {
	t.Helper()
	sub := ""
	if c.c.classes[class].SubclassLevel == 1 {
		sub = c.c.classes[class].Subclasses[0]
	}
	return mustApply(t, c, b, satisfy(t, c, b, class, sub))
}

// A wizard and a cleric have no known spell to replace at a level.
func TestAWizardAndAClericReplaceNoSpellAtALevel(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	t.Run("a wizard", func(t *testing.T) {
		t.Parallel()
		b := casterAt(t, c, "class:wizard", "subclass:evocation", 4)
		news := satisfy(t, c, b, "class:wizard", "")
		out := b.SpellsKnown[slices.IndexFunc(b.SpellsKnown, func(k string) bool {
			return !slices.Contains(b.SpellsPrepared, k) && !slices.Contains(news.Prepared, k)
		})]
		in := pickSpells(c, "class:wizard", 1, 2, slices.Concat(b.SpellsKnown, news.Spells), 1, false)
		ch, after := takeAs(t, c, b, "class:wizard", out, append(slices.Clone(news.Spells), in[len(in)-1])...)
		wantRefusal(t, CheckLevelUpOf(b, after, ch, c), LevelUpReasonSpells, "full.known_spell_keys")
	})
	t.Run("a cleric", func(t *testing.T) {
		t.Parallel()
		b := casterAt(t, c, "class:cleric", "subclass:life", 4)
		if len(b.SpellsPrepared) == 0 {
			t.Fatal("the cleric has no prepared spell")
		}
		ch, after := takeAs(t, c, b, "class:cleric", b.SpellsPrepared[0], "spell:guiding-bolt")
		wantRefusal(t, CheckLevelUpOf(b, after, ch, c), LevelUpReasonSpells, "full.known_spell_keys")
	})
}

// With no other class that keeps known spells or a book, every known spell is the bard's to
// give up, the ones of its Magical Secrets too.
func TestABardBesideAClericGivesUpAnOffListSpell(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := withSecondClass(t, c, casterAt(t, c, "class:bard", "subclass:lore", 10), "class:cleric")
	out := offListKnown(t, c, b, "class:bard")
	if picks := namedKeys(knownSpellSwapOf(t, mustOffer(t, c, b, "class:bard")).Picks); !slices.Contains(picks, out) {
		t.Fatalf("picks = %v, want %s", picks, out)
	}
	news := satisfy(t, c, b, "class:bard", "").Spells
	in := pickSpells(c, "class:bard", 1, 5, slices.Concat(b.SpellsKnown, news), 1, false)
	ch, after := takeAs(t, c, b, "class:bard", out, append(slices.Clone(news), in[len(in)-1])...)
	if err := CheckLevelUpOf(b, after, ch, c); err != nil {
		t.Errorf("CheckLevelUpOf() = %v", err)
	}
}

// One level may hold the invocation swap, the known spell swap and the table's cantrip swap.
func TestAWarlockMakesTheThreeSwapsAtOneLevel(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := fiendWith(t, c, 3, agonizing, devils)
	ch, _ := warlockLevel(t, c, b, devils, armor)
	o := mustOffer(t, c, b, "class:warlock")
	group := o.PickSwaps[slices.IndexFunc(o.PickSwaps, func(g SwapGroup) bool { return g.Group == SwapGroupCantrip })]
	free := slices.DeleteFunc(namedKeys(group.Pool), func(k string) bool { return slices.Contains(ch.Cantrips, k) })
	cantrip := b.Cantrips[slices.IndexFunc(b.Cantrips, func(k string) bool { return k != blast })]
	ch.Swap = PickSwap{Group: SwapGroupCantrip, From: cantrip, To: free[0]}
	spell := b.SpellsKnown[0]
	in := pickSpells(c, "class:warlock", 1, 2, slices.Concat(b.SpellsKnown, ch.Spells), 1, false)
	ch.Spells = append(ch.Spells, in[len(in)-1])
	setSwapKnownSpell(t, &ch, spell)
	after := mustApply(t, c, b, ch)
	if err := CheckLevelUpOf(b, after, ch, c); err != nil {
		t.Fatalf("CheckLevelUpOf() = %v", err)
	}
	if slices.Contains(after.FeatureChoices, devils) || slices.Contains(after.Cantrips, cantrip) || slices.Contains(after.SpellsKnown, spell) {
		t.Errorf("after: invocations and picks %v, cantrips %v, known %v; want the three given up", after.FeatureChoices, after.Cantrips, after.SpellsKnown)
	}
}

// In a multiclass sheet a spell another class prepares is not a known spell, and a spell of a
// wizard's book that is not on this class's list is not this class's to give up.
func TestTheSwapOfAMulticlassSheetOffersTheClasssOwnSpells(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	cases := map[string]struct {
		class, sub, second, other string
	}{
		"a cleric and sorcerer": {"class:sorcerer", "subclass:draconic", "class:cleric", "spell:cure-wounds"},
		"a bard and wizard":     {"class:bard", "subclass:lore", "class:wizard", "spell:magic-missile"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := withSecondClass(t, c, casterAt(t, c, tc.class, tc.sub, 3), tc.second)
			list := &b.SpellsKnown
			if tc.second == "class:cleric" {
				list = &b.SpellsPrepared
			}
			if !slices.Contains(*list, tc.other) {
				*list = append(*list, tc.other)
			}
			own := slices.DeleteFunc(slices.Clone(b.SpellsKnown), func(k string) bool {
				// Beside a wizard, a prepared spell stays: the book has to keep holding it.
				return c.c.offList(k, tc.class, "") || tc.second == "class:wizard" && slices.Contains(b.SpellsPrepared, k)
			})
			wantSameSpells(t, "picks", knownSpellSwapOf(t, mustOffer(t, c, b, tc.class)).Picks, own)
			news := satisfy(t, c, b, tc.class, "").Spells
			in := pickSpells(c, tc.class, 1, 2, slices.Concat(b.SpellsKnown, news), 1, false)
			ch, after := takeAs(t, c, b, tc.class, tc.other, append(slices.Clone(news), in[len(in)-1])...)
			err := CheckLevelUpOf(b, after, ch, c)
			if err == nil || !strings.Contains(err.Error(), "known_spell_keys") {
				t.Errorf("giving up %s = %v, want the spells refused", tc.other, err)
			}
		})
	}
}

// wizardSorcerer is a wizard 5 and sorcerer 1 that does not have Scorching Ray.
func wizardSorcerer(t *testing.T, c *Content) Build {
	t.Helper()
	b := withSecondClass(t, c, casterAt(t, c, "class:wizard", "subclass:evocation", 5), "class:sorcerer")
	drop := func(k string) bool { return k == "spell:scorching-ray" }
	b.SpellsKnown = slices.DeleteFunc(b.SpellsKnown, drop)
	b.SpellsPrepared = slices.DeleteFunc(b.SpellsPrepared, drop)
	return b
}

// The new spells of a level are of a level the class that levels casts, whatever the slots of the whole sheet.
func TestANewSpellIsOfALevelTheClassCasts(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := wizardSorcerer(t, c)
	o := mustOffer(t, c, b, "class:sorcerer")
	if o.MaxSpellLevel != 1 || o.Spells != 1 {
		t.Fatalf("offer: max spell level %d, %d new spells, want 1 and 1", o.MaxSpellLevel, o.Spells)
	}
	picks := knownSpellSwapOf(t, o).Picks
	i := slices.IndexFunc(picks, func(n NamedKey) bool { return !slices.Contains(b.SpellsPrepared, n.Key) })
	if i < 0 {
		t.Fatalf("no spell to give up in %v", picks)
	}
	out := picks[i].Key
	first := swapPool(c, b, "class:sorcerer", 1)
	for name, tc := range map[string]struct {
		out     string
		in      []string
		refused bool
	}{
		"swap to the 2nd level":  {out, []string{first[0], "spell:scorching-ray"}, true},
		"swap to the 1st level":  {out, []string{first[0], first[1]}, false},
		"the new one at the 2nd": {"", []string{"spell:scorching-ray"}, true},
		"the new one at the 1st": {"", []string{first[0]}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ch, after := takeAs(t, c, b, "class:sorcerer", tc.out, tc.in...)
			err := CheckLevelUpOf(b, after, ch, c)
			if tc.refused {
				wantRefusal(t, err, LevelUpReasonSpells, "full.known_spell_keys")
			} else if err != nil {
				t.Errorf("CheckLevelUpOf() = %v", err)
			}
		})
	}
}

// With another class that keeps a spellbook, a prepared spell is not offered to go: the book would no longer hold it.
func TestTheSwapOffersNoSpellPreparedFromAnotherClasssBook(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := wizardSorcerer(t, c)
	list := swapPool(c, b, "class:sorcerer", 1)
	prepared, kept := list[0], list[1]
	b.SpellsKnown = append(b.SpellsKnown, prepared, kept)
	b.SpellsPrepared = append(b.SpellsPrepared, prepared)
	picks := namedKeys(knownSpellSwapOf(t, mustOffer(t, c, b, "class:sorcerer")).Picks)
	if slices.Contains(picks, prepared) || !slices.Contains(picks, kept) {
		t.Errorf("picks = %v, want %s and not %s", picks, kept, prepared)
	}
}
