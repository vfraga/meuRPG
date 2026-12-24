package characters

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// What the options of a feature's summon offer by the entry's slot_min_level (#874): the use first, and with none
// left the circles of the slots that may pay, each with the counts and creatures of a use. No database.

const (
	slotSummonFeature = "classfeature:chamado-da-matilha@mesa"
	slotSummonUses    = "chamados"
)

// slotSummonContent is the SRD with a level 2 druid feature that summons wolves, a count that reads slot().
func slotSummonContent(t *testing.T, slotMinLevel int) *rules.Content {
	t.Helper()
	srd, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD() error = %v", err)
	}
	c, err := srd.With(rules.Overlay{Revision: 1, ClassFeatures: []rules.TableClassFeature{{
		TableEntry: rules.TableEntry{Key: slotSummonFeature, NamePT: "Chamado da Matilha"}, DescPT: []string{"O druida chama a matilha."},
		Class: "class:druid", Level: 2,
		Effects: []rules.Effect{{Type: "resource", Resource: slotSummonUses, Max: "2", Recharge: rules.RechargeLongRest}},
		Summon: &rules.TableSummon{
			CreatureKeys: []string{"monster:wolf"}, Count: "1 + floor(prof() / 2) + slot()", MaxLive: 8,
			ResourceKey: slotSummonUses, SlotMinLevel: slotMinLevel,
		},
	}}})
	if err != nil {
		t.Fatalf("With() error = %v", err)
	}
	return c
}

func slotsOfCircles(normal []int32, pactCircle int32) []*charactersv1.SummonSlot {
	var out []*charactersv1.SummonSlot
	for i, total := range normal {
		out = append(out, &charactersv1.SummonSlot{Level: int32(i + 1), Total: total, Free: total})
	}
	if pactCircle > 0 {
		out = append(out, &charactersv1.SummonSlot{Level: pactCircle, Pact: true, Total: 2, Free: 2})
	}
	return out
}

func featureOptionOf(t *testing.T, content *rules.Content, classes []rules.ClassLevel, slots []*charactersv1.SummonSlot, used int) *charactersv1.SummonSpellOptions {
	t.Helper()
	b := rules.Build{
		BaseScores: map[rules.Ability]int{rules.STR: 10, rules.DEX: 12, rules.CON: 14, rules.INT: 10, rules.WIS: 16, rules.CHA: 14},
		Race:       "race:human", Background: "background:acolyte", Languages: testLanguages, Classes: classes,
	}
	// No concentration and no replacement: nothing is read from the database.
	out, err := (&Service{}).summonSpellOptions(t.Context(), nil, content, "campaign", "character", b, rules.Derive(b, content),
		rules.FeatureSummonSpellKey(slotSummonFeature), summonSpend{slots: slots, used: combat.Usage{ResourcesUsed: map[string]int{slotSummonUses: used}}})
	if err != nil || out == nil {
		t.Fatalf("summonSpellOptions() = %v, %v; want the feature's summon", out, err)
	}
	return out
}

func TestMR874_TheOptionsOfAFeatureSummonOfferTheSlotsOnceTheUsesAreGone(t *testing.T) {
	t.Parallel()
	druid5 := []rules.ClassLevel{{Class: "class:druid", Level: 5}}
	druidSlots := slotsOfCircles([]int32{4, 3, 2}, 0)
	mixed := []rules.ClassLevel{{Class: "class:druid", Level: 2}, {Class: "class:warlock", Level: 3}}
	mixedSlots := slotsOfCircles([]int32{3}, 2)
	for _, c := range []struct {
		name    string
		minimum int32
		classes []rules.ClassLevel
		slots   []*charactersv1.SummonSlot
		used    int
		circles []int32
	}{
		{"a use left", 1, druid5, druidSlots, 1, []int32{1}},
		{"no use, from circle 1", 1, druid5, druidSlots, 2, []int32{1, 2, 3}},
		{"no use, from circle 2", 2, druid5, druidSlots, 2, []int32{2, 3}},
		{"no use, a circle above every slot", 4, druid5, druidSlots, 2, nil},
		{"no use, no slot may pay", 0, druid5, druidSlots, 2, nil},
		{"no use, normal and pact slots", 1, mixed, mixedSlots, 2, []int32{1, 2}},
		{"no use, the pact slots alone reach the circle", 2, mixed, mixedSlots, 2, []int32{2}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := featureOptionOf(t, slotSummonContent(t, int(c.minimum)), c.classes, c.slots, c.used)
			if got.GetSlotMinLevel() != c.minimum {
				t.Errorf("slot_min_level = %d, want %d", got.GetSlotMinLevel(), c.minimum)
			}
			var circles []int32
			for _, sc := range got.GetCircles() {
				circles = append(circles, sc.GetCircle())
				wantAsAUse(t, sc)
			}
			if !slices.Equal(circles, c.circles) {
				t.Errorf("circles = %v, want %v", circles, c.circles)
			}
		})
	}
}

// wantAsAUse fails unless the circle brings what a use brings at level 5: two wolves (slot() is 0).
func wantAsAUse(t *testing.T, sc *charactersv1.SummonCircle) {
	t.Helper()
	if got := counts(sc); !slices.Equal(got, []int32{2}) || !slices.Equal(formKeys(sc.GetOptions()[0]), []string{"monster:wolf"}) {
		t.Errorf("circle %d brings %v, want two wolves", sc.GetCircle(), sc.GetOptions())
	}
}
