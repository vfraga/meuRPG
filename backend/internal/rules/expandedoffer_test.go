package rules

import (
	"slices"
	"testing"
)

// The spells of an expanded list (SRD 5.1, The Fiend, Expanded Spell List) are on the list
// the warlock chooses from, so the offer of a level names them.

// fiendSpells are the Fiend's expanded spells by spell level.
var fiendSpells = [][]string{
	{"spell:burning-hands", "spell:command"},
	{"spell:blindness-deafness", "spell:scorching-ray"},
	{"spell:fireball", "spell:stinking-cloud"},
}

// unknownOf are the keys the sheet does not know.
func unknownOf(b Build, keys []string) []string {
	return slices.Sorted(slices.Values(slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return slices.Contains(b.SpellsKnown, k) })))
}

func wantExpanded(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(slices.Sorted(slices.Values(got)), want) {
		t.Errorf("expanded spells = %v, want %v", got, want)
	}
}

func TestTheOfferNamesTheFiendsExpandedSpells(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := casterAt(t, c, "class:warlock", "subclass:fiend", 4)
	// A patron spell the sheet already knows is not named again.
	b.SpellsKnown[0] = "spell:burning-hands"
	o := mustOffer(t, c, b, "class:warlock")
	wantExpanded(t, expandedSpellsOf(t, &o), unknownOf(b, slices.Concat(fiendSpells...)))
}

func TestTheOfferNamesATableSubclasssExpandedSpells(t *testing.T) {
	t.Parallel()
	for name, expanded := range map[string]bool{"expanded": true, "not expanded": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, class := expandedContent(t, expanded)
			b := sweepUp(t, c, sweepBase(t, c, class, ""), class, expandedSub, 4)
			b.SpellsKnown[0] = "spell:bless"
			o := mustOffer(t, c, b, class)
			var want []string
			if expanded {
				want = unknownOf(b, []string{"spell:bless", "spell:spiritual-weapon"})
			}
			wantExpanded(t, expandedSpellsOf(t, &o), want)
		})
	}
}

func TestTheOfferOfANewWarlockNamesThePatronsSpellsWithTheSubclass(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := torenLevelUp()
	b.BaseScores[CHA] = 14
	o := mustOffer(t, c, b, "class:warlock")
	i := slices.IndexFunc(o.Subclasses, func(s LevelUpSubclass) bool { return s.Key == "subclass:fiend" })
	if i < 0 {
		t.Fatalf("no Fiend among %+v", o.Subclasses)
	}
	wantExpanded(t, expandedSpellsOf(t, &o.Subclasses[i]), fiendSpells[0])
}

func TestAPatronSpellCanBeSwappedInAndOut(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := casterAt(t, c, "class:warlock", "subclass:fiend", 4)
	b.SpellsKnown = []string{"spell:burning-hands", "spell:charm-person", "spell:expeditious-retreat", "spell:hellish-rebuke", "spell:illusory-script"}
	swap := knownSpellSwapOf(t, mustOffer(t, c, b, "class:warlock"))
	if !slices.Contains(namedKeys(swap.Picks), "spell:burning-hands") || !slices.Contains(namedKeys(swap.Pool), "spell:fireball") {
		t.Errorf("picks %v, pool %v; want Burning Hands to give up and Fireball to take", namedKeys(swap.Picks), namedKeys(swap.Pool))
	}
	if slices.Contains(namedKeys(swap.Pool), "spell:burning-hands") {
		t.Errorf("the pool %v holds a spell the sheet knows", namedKeys(swap.Pool))
	}
	news := satisfy(t, c, b, "class:warlock", "").Spells
	for name, tc := range map[string]struct{ out, in string }{
		"a patron spell out": {"spell:burning-hands", "spell:protection-from-evil-and-good"},
		"a patron spell in":  {"spell:charm-person", "spell:fireball"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := []string{"spell:unseen-servant", tc.in}
			if len(news) != 1 {
				t.Fatalf("the level gives %v, want one spell", news)
			}
			ch, after := takeAs(t, c, b, "class:warlock", tc.out, in...)
			if err := CheckLevelUpOf(b, after, ch, c); err != nil {
				t.Errorf("CheckLevelUpOf() = %v", err)
			}
		})
	}
}
