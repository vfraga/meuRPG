package enchant

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

func TestBonusesFromTheSpellsLevel(t *testing.T) {
	t.Parallel()
	want := []int32{1, 1, 2, 2, 3, 3, 3, 3} // SRD 5.1, Magic Weapon: from the 2nd level slot to the 9th
	got := BonusesFrom(2)
	if len(got) != len(want) {
		t.Fatalf("BonusesFrom(2) has %d levels, want %d", len(got), len(want))
	}
	for i, b := range got {
		if int(b.GetSlotLevel()) != i+2 || b.GetBonus() != want[i] {
			t.Errorf("level %d: slot %d, bonus %+d, want %+d", i+2, b.GetSlotLevel(), b.GetBonus(), want[i])
		}
	}
}

func TestOutsideTakesOutWhoHasNoWeaponForIt(t *testing.T) {
	t.Parallel()
	fits, not := &playv1.WeaponChoice{Key: "a", Eligible: true}, &playv1.WeaponChoice{Key: "b"}
	targets := []*playv1.CastingTarget{
		{CharacterId: "armed", WeaponChoices: []*playv1.WeaponChoice{not, fits}},
		{CharacterId: "magic", WeaponChoices: []*playv1.WeaponChoice{not}},
		{CharacterId: "npc", Npc: true},
		{CharacterId: "far"},
	}
	reach := func() []*playv1.CastingReach {
		return []*playv1.CastingReach{
			{CharacterId: "armed", InRange: true},
			{CharacterId: "magic", InRange: true},
			{CharacterId: "npc", InRange: true},
			{CharacterId: "far", ReasonPt: "Longe."},
		}
	}
	read := func(picksAny bool) (weapon, other *playv1.CastingSpell) {
		weapon = &playv1.CastingSpell{Spell: &rulesv1.Spell{Key: "weapon", Level: 2}, Reach: reach()}
		other = &playv1.CastingSpell{Spell: &rulesv1.Spell{Key: "other", Level: 2}, Reach: reach()}
		Outside([]*playv1.CastingSpell{weapon, other}, targets, func(key string) bool { return key == "weapon" }, picksAny)
		return weapon, other
	}
	for _, tt := range []struct {
		name     string
		picksAny bool
		want     []string
	}{
		{"a player", false, []string{"", NoWeaponPT, MasterPicksPT, "Longe."}},
		{"the master", true, []string{"", NoWeaponPT, NoWeaponPT, NoWeaponPT}},
	} {
		weapon, other := read(tt.picksAny)
		for i, r := range weapon.GetReach() {
			if r.GetReasonPt() != tt.want[i] || r.GetInRange() != (tt.want[i] == "") {
				t.Errorf("%s, %s: in range %v, reason %q, want %q", tt.name, r.GetCharacterId(), r.GetInRange(), r.GetReasonPt(), tt.want[i])
			}
		}
		if len(weapon.GetWeaponBonuses()) != 8 || len(other.GetWeaponBonuses()) != 0 || !other.GetReach()[1].GetInRange() {
			t.Errorf("%s: %d bonuses on the weapon spell and %d on the other, want 8 and 0, and the other's reach as it was", tt.name, len(weapon.GetWeaponBonuses()), len(other.GetWeaponBonuses()))
		}
	}
}
