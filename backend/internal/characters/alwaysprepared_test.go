package characters

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The DerivedSheet carries the mark of an always-prepared spell, its source and the number of
// picked prepared spells that counts (#1705).
func TestDerivedToProtoCarriesTheAlwaysPreparedMark(t *testing.T) {
	t.Parallel()
	got := derivedToProto(rules.Derived{
		PreparedSpellsCounted: 3,
		Spells: []rules.CharacterSpell{
			{Prepared: true, AlwaysPrepared: true, AlwaysPreparedSourcePT: "Círculo da Terra"},
			{Prepared: true},
		},
	})
	if got.GetPreparedSpellsCounted() != 3 {
		t.Errorf("prepared_spells_counted = %d, want 3", got.GetPreparedSpellsCounted())
	}
	marked, own := got.GetSpells()[0], got.GetSpells()[1]
	if !marked.GetAlwaysPrepared() || marked.GetAlwaysPreparedSourcePt() != "Círculo da Terra" {
		t.Errorf("the marked spell = %v", marked)
	}
	if own.GetAlwaysPrepared() || own.GetAlwaysPreparedSourcePt() != "" {
		t.Errorf("the own spell = %v, want no mark", own)
	}
}
