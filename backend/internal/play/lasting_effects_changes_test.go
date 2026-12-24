package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The card of an effect shows every line the catalog has of what the effect changes, in a combat and outside one.
func TestTheCardShowsWhatTheCatalogSaysTheEffectChanges(t *testing.T) {
	t.Parallel()
	c, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("rules.LoadSRD() error = %v", err)
	}
	ev := &effectViewer{content: c}
	for _, key := range []string{veilKey, greaterVeilKey, blurKey, mirrorKey, protectionKey} {
		def, _ := c.CombatSpellEffect(key)
		if len(def.ChangesPT) == 0 {
			t.Errorf("the catalog says nothing of what %s changes", key)
		}
		card := &playv1.LastingEffect{}
		ev.cardNotes(card, playdb.CombatantState{SourceKey: &key}, def)
		for _, line := range def.ChangesPT {
			if !slices.Contains(card.GetChangesPt(), line) {
				t.Errorf("the card of %s = %q, without %q", key, card.GetChangesPt(), line)
			}
			if tags := effectTagsPT(playdb.CharacterEffect{SourceKey: key}, c); !slices.Contains(tags, line) {
				t.Errorf("outside a combat the card of %s = %q, without %q", key, tags, line)
			}
		}
	}
}
