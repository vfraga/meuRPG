package rules

import (
	"fmt"
	"slices"
	"testing"
)

// A swap takes an entry out of its list, so the ones after it change places: what the sheet already had wrong there is
// the same problem, not a new one.

const offList = "spell:cure-wounds"

func TestASwapDoesNotMakeAnOldIssueOfALaterEntryNew(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)

	t.Run("an off list known spell after the one given up", func(t *testing.T) {
		t.Parallel()
		b := sorcererFour(t, c)
		b.SpellsKnown[1] = offList // the master gave it
		ch, after := takeAs(t, c, b, "class:sorcerer", "spell:burning-hands", "spell:fly", "spell:scorching-ray")
		if err := CheckLevelUpOf(b, after, ch, c); err != nil {
			t.Errorf("CheckLevelUpOf() = %v", err)
		}
	})

	t.Run("an invocation with an issue after the one swapped", func(t *testing.T) {
		t.Parallel()
		b := fiendWith(t, c, 5, agonizing, devils, beast)
		b.FeatureChoices = append(b.FeatureChoices, "feature:gone-from-the-content")
		ch, after := warlockLevel(t, c, b, devils, mire)
		if err := CheckLevelUpOf(b, after, ch, c); err != nil {
			t.Errorf("CheckLevelUpOf() = %v", err)
		}
	})

	t.Run("an off list cantrip after the one the table's rule swaps", func(t *testing.T) {
		t.Parallel()
		b := casterAt(t, c, "class:sorcerer", "subclass:draconic", 3)
		b.Cantrips[1] = "spell:sacred-flame" // the master gave it
		ch := satisfy(t, c, b, "class:sorcerer", "")
		group := mustOffer(t, c, b, "class:sorcerer").PickSwaps[0]
		free := slices.DeleteFunc(namedKeys(group.Pool), func(k string) bool { return slices.Contains(ch.Cantrips, k) || slices.Contains(b.Cantrips, k) })
		ch.Swap = PickSwap{Group: SwapGroupCantrip, From: b.Cantrips[0], To: free[0]}
		if err := CheckLevelUpOf(b, mustApply(t, c, b, ch), ch, c); err != nil {
			t.Errorf("CheckLevelUpOf() = %v", err)
		}
	})
}

// Guard: the spell a swap takes in is judged: one that is off the list is refused.
func TestASwapThatTakesInABadSpellStaysRefused(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	b := sorcererFour(t, c)
	b.SpellsKnown[1] = offList
	ch, after := takeAs(t, c, b, "class:sorcerer", "spell:burning-hands", "spell:fly", "spell:bless")
	wantRefusal(t, CheckLevelUpOf(b, after, ch, c), LevelUpReasonSpells, "full.known_spell_keys")
}

// An issue the sheet had once and has twice after is new: each entry is its own.
func TestASecondBadEntryIsStillNew(t *testing.T) {
	t.Parallel()
	bad := func(i int) Issue {
		return Issue{Code: IssueSpellNotOnList, Field: fmt.Sprintf("full.known_spell_keys[%d]", i), Message: "x"}
	}
	before := Build{SpellsKnown: []string{"spell:a", offList}}
	after := Build{SpellsKnown: []string{offList, "spell:b"}}
	if err := checkNewIssues(before, after, Derived{Issues: []Issue{bad(1)}}, Derived{Issues: []Issue{bad(0)}}, nil, false); err != nil {
		t.Errorf("the same entry in another place: %v", err)
	}
	if err := checkNewIssues(before, after, Derived{Issues: []Issue{bad(1)}}, Derived{Issues: []Issue{bad(0), bad(1)}}, nil, false); err == nil {
		t.Error("a second bad spell was taken as the first")
	}
}
