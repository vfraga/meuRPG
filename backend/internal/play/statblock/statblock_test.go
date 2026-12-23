package statblock

import (
	"errors"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The range a basic sheet writes: 0 for a melee attack at the normal reach, the reach of a longer one, the
// range of a thrown or ranged one.
func TestSheetRangeOfFollowsTheBasicSheet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		at   rules.ActionAttack
		want int
	}{
		{rules.ActionAttack{Melee: true, ReachFt: 5}, 0},
		{rules.ActionAttack{Melee: true, ReachFt: 10}, 10},
		{rules.ActionAttack{Melee: true, ReachFt: 5, RangeFt: 20, LongRangeFt: 60}, 20},
		{rules.ActionAttack{RangeFt: 80, LongRangeFt: 320}, 80},
		{rules.ActionAttack{RangeFt: 900}, 600},
	} {
		if got := sheetRangeOf(&tc.at); got != tc.want {
			t.Errorf("%+v: range %d, want %d", tc.at, got, tc.want)
		}
	}
}

// A pending damage whose key names a stat block action reads its Portuguese name; one with no key (what a player
// reads of an NPC's action, RN-20), a spell's or a sheet attack's reads none, and reads no content.
func TestNameActionsNamesOnlyStatBlockKeys(t *testing.T) {
	t.Parallel()
	content, err := rules.LoadSRD()
	if err != nil {
		t.Fatal(err)
	}
	rows := []*playv1.PendingDamage{{AttackKey: "monster:poisonous-snake#bite"}, {}, {AttackKey: "spell:sacred-flame"}}
	if err := NameActions(rows, func() (*rules.Content, error) { return content, nil }); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Mordida", "", ""} {
		if got := rows[i].GetActionNamePt(); got != want {
			t.Errorf("row %d reads %q, want %q", i, got, want)
		}
	}
	none := func() (*rules.Content, error) { return nil, errors.New("read for nothing") }
	if err := NameActions(rows[1:], none); err != nil {
		t.Error(err)
	}
}
