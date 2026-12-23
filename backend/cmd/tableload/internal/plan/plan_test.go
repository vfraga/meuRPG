package plan_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/plan"
)

func TestSameSeedSamePlan(t *testing.T) {
	a, b := plan.New(7), plan.New(7)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("seed 7 gave two plans:\n%+v\n%+v", a, b)
	}
}

func TestOtherSeedOtherPlan(t *testing.T) {
	if reflect.DeepEqual(plan.New(1).Walls, plan.New(2).Walls) {
		t.Fatal("seeds 1 and 2 gave the same walls")
	}
}

func TestPartyShape(t *testing.T) {
	p := plan.New(1)
	if len(p.Characters) != plan.Players {
		t.Fatalf("characters = %d, want %d", len(p.Characters), plan.Players)
	}
	classes := map[string]bool{}
	for _, c := range p.Characters {
		classes[c.ClassKey] = true
		if c.Level < 3 || c.Level > 5 {
			t.Errorf("%s has level %d", c.Name, c.Level)
		}
	}
	if len(classes) != plan.Players {
		t.Errorf("classes are not all different: %v", classes)
	}
}

func TestStartSquaresAreFree(t *testing.T) {
	p := plan.New(1)
	if len(p.PlayerStarts) != plan.Players || len(p.NPCStarts) != plan.NPCs || len(p.CreaturePicks) != plan.NPCs {
		t.Fatalf("starts: %d players, %d NPCs, %d picks", len(p.PlayerStarts), len(p.NPCStarts), len(p.CreaturePicks))
	}
	taken := map[plan.Square]bool{}
	for _, w := range p.Walls {
		taken[w] = true
	}
	for _, s := range slices.Concat(p.PlayerStarts, p.NPCStarts) {
		if taken[s] || !onGrid(s) {
			t.Errorf("bad start square %+v", s)
		}
		taken[s] = true
	}
}

func onGrid(s plan.Square) bool {
	return s.Col >= 0 && s.Col < plan.Columns && s.Row >= 0 && s.Row < plan.Rows
}
