package rules

import (
	"maps"
	"slices"
	"testing"
)

// The mark of the spells a subclass always prepares, and the number of picked prepared spells that
// counts against the limit (#1705).

// alwaysMarks are the marked spells of a sheet, by key, with the subclass named as their source.
func alwaysMarks(t *testing.T, d Derived) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, s := range d.Spells {
		switch {
		case s.AlwaysPrepared:
			out[s.Spell.Key] = s.AlwaysPreparedSourcePT
			if !s.Prepared {
				t.Errorf("%s is always prepared but not prepared", s.Spell.Key)
			}
		case s.AlwaysPreparedSourcePT != "":
			t.Errorf("%s names the source %q without the mark", s.Spell.Key, s.AlwaysPreparedSourcePT)
		}
	}
	return out
}

func from(source string, keys ...string) map[string]string {
	out := map[string]string{}
	for _, k := range keys {
		out[k] = source
	}
	return out
}

func checkMarks(t *testing.T, d Derived, want map[string]string, counted int) {
	t.Helper()
	if got := alwaysMarks(t, d); !maps.Equal(got, want) {
		t.Errorf("marked = %v, want %v", got, want)
	}
	if d.PreparedSpellsCounted != counted {
		t.Errorf("counted = %d, want %d", d.PreparedSpellsCounted, counted)
	}
}

var arcticAtFive = []string{"spell:hold-person", "spell:spike-growth", "spell:sleet-storm", "spell:slow"}

func TestAlwaysPreparedMarkOfTheLandDruid(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	own := []string{"spell:cure-wounds", "spell:entangle", "spell:faerie-fire", "spell:goodberry"}
	b := landDruid(5, "arctic")
	b.SpellsPrepared = own
	checkMarks(t, Derive(b, c), from("Círculo da Terra", arcticAtFive...), 4)
	// A spell the player picked too is marked and still does not count.
	b.SpellsPrepared = append(slices.Clone(own), "spell:slow")
	checkMarks(t, Derive(b, c), from("Círculo da Terra", arcticAtFive...), 4)
}

// The no-mark half passes without the fix; the count does not.
func TestNoAlwaysPreparedMarkWithoutSuchSpells(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	checkMarks(t, Derive(pensantus(), c), map[string]string{}, len(pensantus().SpellsPrepared))
}

func TestAlwaysPreparedMarkOfADomain(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	want := from("Domínio da Vida", "spell:bless", "spell:cure-wounds", "spell:lesser-restoration", "spell:spiritual-weapon")
	checkMarks(t, Derive(clericBuild(3), c), want, 1)
}

// A patron's expanded list is spells to choose from, not spells given.
func TestAnExpandedListIsNotAlwaysPrepared(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := standard("class:warlock", 3)
	b.Classes[0].Subclass = "subclass:fiend"
	b.SpellsKnown = []string{"spell:burning-hands", "spell:command"}
	checkMarks(t, Derive(b, c), map[string]string{}, 0)
}

func TestAlwaysPreparedMarkOfATableSubclass(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, genOverlay(t, loadForTest(t)))
	classKey, subKey := "class:gen-full-prepared@mesa", "subclass:gen-full-prepared-b@mesa"
	b := sweepUp(t, c, sweepBase(t, c, classKey, subKey), classKey, subKey, 5)
	d := Derive(b, c)
	counted := 0
	for _, k := range b.SpellsPrepared {
		if k != "spell:bless" && k != "spell:fireball" {
			counted++
		}
	}
	checkMarks(t, d, from("Caminho B", "spell:bless", "spell:fireball"), counted)
}

func TestPreparedSpellsCountedOfAMulticlass(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := landDruid(3, "arctic")
	b.Classes = append(b.Classes, ClassLevel{Class: "class:wizard", Level: 1})
	b.SpellsKnown = []string{"spell:magic-missile", "spell:shield"}
	b.SpellsPrepared = []string{"spell:cure-wounds", "spell:entangle", "spell:magic-missile", "spell:shield", "spell:hold-person"}
	checkMarks(t, Derive(b, c), from("Círculo da Terra", "spell:hold-person", "spell:spike-growth"), 4)
}

// A spell a pick gives (a Mystic Arcanum) that is also in the prepared list is prepared, but neither marked nor
// counted: only the cleric's own prepared spell counts.
func TestAPickedSpellInThePreparedListIsNotCounted(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	const picked = "spell:eyebite"
	b := clericBuild(1)
	b.Classes = append(b.Classes, ClassLevel{Class: "class:warlock", Level: 11})
	b.FeatureChoices = append(b.FeatureChoices, ScopedChoice("feature:mystic-arcanum-6th-level", picked))
	b.SpellsPrepared = []string{"spell:guiding-bolt", picked}
	d := Derive(b, c)
	checkMarks(t, d, from("Domínio da Vida", "spell:bless", "spell:cure-wounds"), 1)
	if !slices.ContainsFunc(d.Spells, func(s CharacterSpell) bool { return s.Spell.Key == picked && s.Prepared }) {
		t.Errorf("%s is not on the sheet as prepared: %+v", picked, d.Spells)
	}
}

// Two subclasses that give one spell: the source is the first in the sheet's class order.
func TestAlwaysPreparedSourceIsTheFirstClass(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	cleric := ClassLevel{Class: "class:cleric", Subclass: "subclass:life", Level: 3}
	paladin := ClassLevel{Class: "class:paladin", Subclass: "subclass:devotion", Level: 5}
	const both = "spell:lesser-restoration"
	for want, classes := range map[string][]ClassLevel{
		c.c.namePT(cleric.Subclass):  {cleric, paladin},
		c.c.namePT(paladin.Subclass): {paladin, cleric},
	} {
		b := standard("class:cleric", 1)
		b.Classes = classes
		if got := alwaysMarks(t, Derive(b, c))[both]; got != want {
			t.Errorf("%s of %v comes from %q, want %q", both, classes, got, want)
		}
	}
}
