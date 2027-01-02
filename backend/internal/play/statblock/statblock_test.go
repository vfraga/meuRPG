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
	if err := NameActions(rows, false, func() (*rules.Content, error) { return content, nil }); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Mordida", "", ""} {
		if got := rows[i].GetActionNamePt(); got != want {
			t.Errorf("row %d reads %q, want %q", i, got, want)
		}
	}
	none := func() (*rules.Content, error) { return nil, errors.New("read for nothing") }
	if err := NameActions(rows[1:], false, none); err != nil {
		t.Error(err)
	}
}

// The damage a cantrip's mark opens keeps the cantrip's own key, with no weapon: it reads the table spell's name.
// A player reads none for a spell of the SRD.
func TestNameActionsNamesATableSpellKey(t *testing.T) {
	t.Parallel()
	srd, err := rules.LoadSRD()
	if err != nil {
		t.Fatal(err)
	}
	const key = "spell:passo-em-chamas@mesa"
	content, err := srd.With(rules.Overlay{Revision: 1, Spells: []rules.TableSpell{{
		TableEntry: rules.TableEntry{Key: key, NamePT: "Passo em Chamas"}, School: "school:evocation",
		CastingTime: rules.TableCastingTime{Unit: rules.CastAction}, Range: rules.TableRange{Kind: rules.RangeSelf},
		Duration: rules.TableDuration{Kind: rules.DurationInstantaneous}, Components: rules.TableComponents{Verbal: true},
		Classes: []string{"class:wizard"}, Target: rules.SpellTarget{Kind: rules.TargetSelf},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	rows := []*playv1.PendingDamage{{AttackKey: key}, {AttackKey: "spell:sacred-flame"}}
	if err := NameActions(rows, false, func() (*rules.Content, error) { return content, nil }); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Passo em Chamas", ""} {
		if got := rows[i].GetActionNamePt(); got != want {
			t.Errorf("row %d reads %q, want %q", i, got, want)
		}
	}
}

// The master reads the Portuguese name of a spell of the SRD; a player reads none.
func TestNameActionsNamesAnSRDSpellForTheMasterAlone(t *testing.T) {
	t.Parallel()
	content, err := rules.LoadSRD()
	if err != nil {
		t.Fatal(err)
	}
	read := func() (*rules.Content, error) { return content, nil }
	for master, want := range map[bool]string{true: "Bola de Fogo", false: ""} {
		rows := []*playv1.PendingDamage{{AttackKey: "spell:fireball"}}
		if err := NameActions(rows, master, read); err != nil {
			t.Fatal(err)
		}
		if got := rows[0].GetActionNamePt(); got != want {
			t.Errorf("master %v reads %q, want %q", master, got, want)
		}
	}
}
