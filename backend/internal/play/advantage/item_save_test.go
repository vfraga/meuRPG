package advantage

import (
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The sentence of a save against a spell begins with the Portuguese name of the item whose advantage it is (the Mantle
// of Spell Resistance). That the sheet gives this very source is package characters'
// (TestTheMantleOfSpellResistanceGivesItsSourceOnASaveAgainstASpell).
func TestASaveSourceOfAnItemNamesTheItem(t *testing.T) {
	t.Parallel()
	c, err := rules.LoadSRD()
	if err != nil {
		t.Fatal(err)
	}
	const item = "item:mantle-of-spell-resistance"
	got := TextContext{Self: true, Names: c.NamePT}.Sentence(combat.Source{Kind: combat.SourceTaggedSave, Effect: combat.ModeAdvantage, Condition: item, Against: combat.AgainstMagic})
	if name := c.NamePT(item); name == item || name == "" || !strings.HasPrefix(got, name+":") {
		t.Errorf("sentence %q, want one that begins with the item's name %q", got, name)
	}
}
