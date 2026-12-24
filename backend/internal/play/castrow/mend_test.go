package castrow

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

func TestRead_AMendedCreatureIsTheCasterNarratedToWhoMayNotReadIt(t *testing.T) {
	t.Parallel()
	mended := []Target{{Creature: "cr", Name: "Relógio", Effect: link.EffectHeal, Amount: 7}}
	chosen := []Target{{Creature: "cr", Name: "Relógio"}}
	other := []Target{{ID: "toren", Effect: link.EffectHeal}}
	for name, c := range map[string]struct {
		in    []Target
		reads bool
		want  []Target
	}{
		"mended, not read":   {mended, false, []Target{{ID: "pens", Effect: link.EffectNarrated}}},
		"mended, read":       {mended, true, mended},
		"only chosen so far": {chosen, false, chosen},
		"no creature":        {other, false, other},
	} {
		if got := Read(c.in, "pens", c.reads); !slices.Equal(got, c.want) {
			t.Errorf("%s: Read() = %v, want %v", name, got, c.want)
		}
	}
}

func TestDiceOf_AFullCreatureHasNoDiceToRoll(t *testing.T) {
	t.Parallel()
	got := DiceOf([]link.Creature{
		{ID: "hurt", MendingDice: "2d6", HitPointsCurrent: 1, HitPointsMax: 9},
		{ID: "full", MendingDice: "2d6", HitPointsCurrent: 9, HitPointsMax: 9},
	})
	if _, ok := got["full"]; ok || got["hurt"] != (link.Dice{Count: 2, Sides: 6}) {
		t.Errorf("DiceOf() = %v, want the hurt creature alone", got)
	}
}
