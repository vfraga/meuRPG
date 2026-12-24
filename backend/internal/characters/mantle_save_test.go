package characters

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// A saving throw against a spell takes the advantage of the Mantle of Spell Resistance, from the sheet's hint to the
// combat's source, which carries the item's key; unattuned it gives nothing. The sentence that source writes is
// play/advantage's (TestASaveSourceOfAnItemNamesTheItem). A magical effect that is no spell would need a kind of its own.
func TestTheMantleOfSpellResistanceGivesItsSourceOnASaveAgainstASpell(t *testing.T) {
	t.Parallel()
	c, err := rules.LoadSRD()
	if err != nil {
		t.Fatal(err)
	}
	const item = "item:mantle-of-spell-resistance"
	mantle := combat.Source{Kind: combat.SourceTaggedSave, Effect: combat.ModeAdvantage, Condition: item, Against: combat.AgainstMagic}
	for _, attuned := range []bool{true, false} {
		d := rules.Derive(rules.Build{
			Classes:    []rules.ClassLevel{{Class: "class:wizard", Level: 1}},
			MagicItems: []rules.SheetMagicItem{{Key: item, Attuned: attuned}},
		}, c)
		var tagged []combat.TaggedSave
		for _, s := range traitsOf(c, d).TaggedSaves {
			tagged = append(tagged, taggedSave(s))
		}
		got := combat.SaveMode(combat.SaveScene{
			Creature: combat.Creature{TaggedSaves: tagged}, Ability: "wis", EffectVisible: true, Against: []string{combat.AgainstMagic},
		})
		var want []combat.Source
		if attuned {
			want = []combat.Source{mantle}
		}
		if !slices.Equal(got, want) {
			t.Errorf("attuned %v: sources %+v, want %+v", attuned, got, want)
		}
	}
}

func taggedSave(t link.TaggedSave) combat.TaggedSave {
	return combat.TaggedSave{Source: t.Source, Against: t.Against, Abilities: t.Abilities, Disadvantage: t.Disadvantage}
}
