package characters

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// An NPC made from a stat block sees with the stat block's senses (#1044, SRD 5.1 "Senses").
func TestBasicSheetCarriesTheStatBlocksSenses(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	for _, tt := range []struct {
		key  string
		want map[string]int // sense key -> range in feet
	}{
		{"monster:adult-black-dragon", map[string]int{"darkvision": 120, "blindsight": 60}},
		{"monster:ankheg", map[string]int{"darkvision": 60, "tremorsense": 60}},
		{"monster:pit-fiend", map[string]int{"truesight": 120}},
		{"monster:imp", map[string]int{"darkvision": 120, "devils-sight": 120}},
		{"", map[string]int{}},
	} {
		d := basicDerived(content, &charactersv1.BasicSheet{HitPointsMax: 9, ArmorClass: 12, SpeedFt: 30, MonsterKey: tt.key})
		checkSenses(t, tt.key, d, tt.want)
	}
}

// checkSenses checks that the derived sheet has exactly the senses wanted.
func checkSenses(t *testing.T, key string, d rules.Derived, want map[string]int) {
	t.Helper()
	got := map[string]int{}
	for _, s := range d.Senses {
		got[s.Key] = s.RangeFt
	}
	if len(got) != len(want) {
		t.Errorf("%q: senses %v, want %v", key, got, want)
		return
	}
	for sense, ft := range want {
		if got[sense] != ft {
			t.Errorf("%q: senses %v, want %v", key, got, want)
			return
		}
	}
}
