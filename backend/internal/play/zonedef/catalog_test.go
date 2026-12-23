package zonedef

import (
	"slices"
	"strings"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func TestEachDefinitionIsFoundBySpell(t *testing.T) {
	t.Parallel()
	for key, want := range Defs {
		if got, ok := Of(key); !ok || got != want {
			t.Errorf("Of(%s) = %v, %v; want the row of the table", key, got, ok)
		}
		if got, ok := OfSpell(link.Spell{Key: key}); !ok || got != want {
			t.Errorf("OfSpell(%s) = %v, %v; want the row of the table", key, got, ok)
		}
		if raw := Stored(key, want); raw != nil {
			t.Errorf("Stored(%s) = %s, want nothing: the table is its truth", key, raw)
		}
	}
	if _, ok := OfSpell(link.Spell{Key: "spell:of-the-table"}); ok {
		t.Error("a spell with no zone rule keeps a zone")
	}
}

func TestATableZoneIsFoundByItsRuleAndReadBackEqual(t *testing.T) {
	t.Parallel()
	for _, rule := range []link.ZoneRule{
		{Trigger: rules.ZoneStartOfTurn},
		{Trigger: rules.ZoneFirstEntry, FollowsCaster: true},
	} {
		want, ok := OfSpell(link.Spell{
			Key: "spell:of-the-table", AreaShape: string(grid.ShapeSphere), AreaSizeFt: 15,
			SaveAbility: "dex", SpreadsAroundCorners: true, Zone: &rule,
		})
		if !ok || want.SizeFt != 15 || want.OnStart == want.OnEnter {
			t.Fatalf("OfSpell(%+v) = %v, %v; want the zone of the rule", rule, want, ok)
		}
		got, ok := FromStored(Stored("spell:of-the-table", want))
		if !ok || got != want {
			t.Errorf("FromStored(Stored(%+v)) = %v, %v; want %v", rule, got, ok, want)
		}
	}
}

// The master's calls ride the zone's notes (the web shows them on the master's card alone, RN-37).
func TestZoneDefsNameTheMastersCalls(t *testing.T) {
	t.Parallel()
	for key, want := range map[string]string{
		"spell:darkness": "master_light", "spell:fog-cloud": "master_wind", "spell:stinking-cloud": "master_breath",
		"spell:moonbeam": "master_moonlight", "spell:web": "master_webs",
	} {
		if !slices.Contains(Defs[key].Notes(true), want) {
			t.Errorf("%s notes = %v, want %s", key, Defs[key].Notes(true), want)
		}
	}
	for key := range map[string]bool{"spell:darkness": true, "spell:fog-cloud": true, "spell:stinking-cloud": true, "spell:moonbeam": true, "spell:web": true} {
		for _, n := range Defs[key].Notes(false) {
			if strings.HasPrefix(n, "master_") {
				t.Errorf("%s notes for a player = %v, want no master call", key, Defs[key].Notes(false))
			}
		}
	}
	if slices.Contains(Defs["spell:silence"].Notes(true), "master_wind") || len(Defs["spell:silence"].Notes(true)) != 0 {
		t.Errorf("silence notes = %v, want none", Defs["spell:silence"].Notes(true))
	}
}
