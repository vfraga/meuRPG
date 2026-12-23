package reach

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestNatural(t *testing.T) {
	t.Parallel()
	melee := func(key, name string, reachFt int) link.Attack {
		return link.Attack{Key: key, Name: name, Melee: true, ReachFt: reachFt}
	}
	cases := []struct {
		name    string
		attacks []link.Attack
		want    int
	}{
		{"no attack", nil, 5},
		{"a character's reach weapon", []link.Attack{{Key: "equipment:glaive", Melee: true, RangeFt: 10}, melee(rules.UnarmedStrikeKey, "Ataque desarmado", 0)}, 5},
		{"the longest melee attack", []link.Attack{melee("monster:x#bite", "Mordida", 0), melee("monster:x#tentacles", "Tentáculos", 15)}, 15},
		{"a stat block's reach weapon", []link.Attack{melee("monster:x#pike", "Lança longa", 10), melee("monster:x#hooves", "Cascos", 0)}, 5},
		{"an NPC's sheet, the range as reach", []link.Attack{{Key: "basic:0", Name: "Clava", Melee: true, RangeFt: 10}}, 10},
		{"an NPC's lance", []link.Attack{{Key: "basic:0", Name: "Lança de montaria", Melee: true, RangeFt: 10}}, 5},
		{"an NPC's spear is not a lance", []link.Attack{{Key: "basic:0", Name: "Lança", Melee: true, RangeFt: 10}}, 10},
		{"a spike is not a pike", []link.Attack{melee("monster:x#spiked-club", "Spiked Club", 10)}, 10},
		{"a ranged attack", []link.Attack{{Key: "monster:x#rock", Name: "Pedra", RangeFt: 60}}, 5},
	}
	for _, c := range cases {
		if got := Natural(link.Sheet{Attacks: c.attacks}); got != c.want {
			t.Errorf("%s: Natural = %d, want %d", c.name, got, c.want)
		}
	}
}

// The attacks of the bestiary the natural reach leaves out, by name: a new one shows here.
func TestNaturalLeavesOutTheBestiarysReachWeapons(t *testing.T) {
	t.Parallel()
	content, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD() error = %v", err)
	}
	creatures, err := content.ListCreatures(rules.CreatureFilter{})
	if err != nil {
		t.Fatalf("ListCreatures() error = %v", err)
	}
	var got []string
	for _, c := range creatures {
		d, _ := content.MonsterDerived(c.Key)
		for _, a := range d.Attacks {
			english := reachWeapon(link.Attack{Key: a.Key})
			// The key and the Portuguese name, which an NPC's sheet copies, must agree.
			if portuguese := reachWeapon(link.Attack{Name: a.NamePT}); english != portuguese {
				t.Errorf("%s (%s): reach weapon by key = %v, by name = %v", a.Key, a.NamePT, english, portuguese)
			}
			if english {
				got = append(got, a.Key)
			}
		}
	}
	slices.Sort(got)
	want := []string{"monster:balor#whip", "monster:bearded-devil#glaive", "monster:centaur#pike", "monster:oni#glaive"}
	if !slices.Equal(got, want) {
		t.Errorf("left out = %v, want %v", got, want)
	}
}
