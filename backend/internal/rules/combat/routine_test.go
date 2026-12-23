package combat

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// routineTurn is an NPC's turn as play keeps it: what an attack and a step of its Multiattack do with the plan.
type routineTurn struct {
	plan      *rules.MonsterPlan
	perAction int
	turn      TurnState
	taken     map[string]int
}

func (r *routineTurn) left() int {
	r.turn.AttacksReplaced = AttacksReplaced(r.plan, r.taken)
	return AttacksLeft(r.perAction, r.turn)
}

// do makes an attack ("") or takes the stat block action, and says whether the turn had it. What it did not have is made
// all the same, as a confirmed warning is.
func (r *routineTurn) do(key string) bool {
	if key == "" {
		ok := r.left() > 0
		r.turn.ActionUsed, r.turn.AttacksMade = true, r.turn.AttacksMade+1
		return ok
	}
	ok := !r.turn.ActionUsed || RoutineOpen(r.turn) && StepAllowed(r.plan, r.taken, key, r.turn.AttacksMade)
	if !r.turn.ActionUsed && r.turn.LastAttackKey == "" && StepAllowed(r.plan, r.taken, key, 0) {
		r.turn.LastAttackKey = RoutineAttackKey
	}
	r.turn.ActionUsed, r.taken[key] = true, r.taken[key]+1
	return ok
}

// play answers the indexes of the things the turn did not have, in order. "" is an attack, anything else the slug of
// an action of the stat block.
func (r *routineTurn) play(things []string) []int {
	var warned []int
	for i, x := range things {
		if x != "" {
			x = r.plan.Key + "#" + x
		}
		if !r.do(x) {
			warned = append(warned, i)
		}
	}
	return warned
}

func TestAMultiattackTurnFitsOneRoutine(t *testing.T) {
	t.Parallel()
	c, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD() error = %v", err)
	}
	const a = ""
	cases := []struct {
		monster string
		things  []string
		warned  []int
	}{
		{"chimera", []string{a, a, a}, nil},
		{"chimera", []string{"fire-breath", a, a}, nil},
		{"chimera", []string{a, "fire-breath", a}, nil},
		{"chimera", []string{a, a, "fire-breath"}, nil},
		{"chimera", []string{"fire-breath", a, a, a}, []int{3}},
		{"chimera", []string{a, a, a, "fire-breath"}, []int{3}},
		{"chimera", []string{"fire-breath", a, "fire-breath", a, a}, []int{2, 4}},
		{"tarrasque", []string{"swallow", a, a, a, a}, nil},
		{"tarrasque", []string{a, a, a, a, "swallow"}, nil},
		{"tarrasque", []string{"swallow", a, a, a, a, a}, []int{5}},
		{"tarrasque", []string{"frightful-presence", a, a, a, a, a}, nil},
		{"tarrasque", []string{"frightful-presence", "swallow", a, a, a, a}, nil},
		{"kraken", []string{"fling", a, a}, nil},
		{"kraken", []string{a, "fling", a, a}, []int{3}},
		{"kraken", []string{"fling", "fling", "fling"}, nil},
		{"kraken", []string{"fling", "fling", "fling", a}, []int{3}},
		{"kraken", []string{a, a, a, "fling"}, []int{3}},
		{"kraken", []string{"fling", "fling", "fling", "fling", a}, []int{3, 4}},
		{"chuul", []string{a, a, "tentacles"}, nil},
		{"chuul", []string{"tentacles", a, a}, nil},
		{"roper", []string{"reel", a, a, a, a, a}, nil},
		{"roper", []string{a, a, a, a, a, "reel"}, nil},
		{"roper", []string{"reel", a, a, a, a, a, a}, []int{6}},
		{"lamia", []string{a, a}, nil},
		{"lamia", []string{a, a, a}, []int{2}},
		{"wight", []string{a, a}, nil},
		{"wight", []string{a, a, a}, []int{2}},
		{"brown-bear", []string{a, a}, nil},
		{"brown-bear", []string{a, a, a}, []int{2}},
		{"mummy", []string{"dreadful-glare", a}, nil},
		{"mummy", []string{a, "dreadful-glare"}, nil},
		{"mummy", []string{"dreadful-glare", a, "dreadful-glare"}, []int{2}},
		{"adult-red-dragon", []string{"frightful-presence", a, a, a}, nil},
		{"adult-red-dragon", []string{a, a, "frightful-presence", a}, nil},
		{"adult-red-dragon", []string{a, a, a, "frightful-presence"}, nil},
		{"adult-red-dragon", []string{a, "fire-breath"}, []int{1}},
		{"glabrezu", []string{a, a, a, a}, nil},
		{"glabrezu", []string{a, a, a, a, a}, []int{4}},
	}
	for _, tc := range cases {
		key := "monster:" + tc.monster
		plan, ok := c.MonsterPlan(key)
		d, found := c.MonsterDerived(key)
		if !ok || !found {
			t.Fatalf("%s is not in the content", key)
		}
		turn := &routineTurn{plan: plan, perAction: d.AttacksPerAction, taken: map[string]int{}}
		if got := turn.play(tc.things); !slices.Equal(got, tc.warned) {
			t.Errorf("%s %q: warned at %v, want %v", tc.monster, tc.things, got, tc.warned)
		}
	}
}

func TestOnlyUnevenRoutinesTradeAttacks(t *testing.T) {
	t.Parallel()
	c, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD() error = %v", err)
	}
	for monster, want := range map[string]bool{"chimera": true, "kraken": true, "tarrasque": true, "chuul": false, "mummy": false, "wight": false} {
		plan, _ := c.MonsterPlan("monster:" + monster)
		if got := UnevenRoutines(plan); got != want {
			t.Errorf("UnevenRoutines(%s) = %v, want %v", monster, got, want)
		}
	}
}

func TestAttacksLeftAfterAStepOfTheRoutine(t *testing.T) {
	t.Parallel()
	step := TurnState{ActionUsed: true, LastAttackKey: RoutineAttackKey}
	if got := AttacksLeft(3, step); got != 3 || !RoutineOpen(step) {
		t.Errorf("after a step: %d attacks left, routine open %v, want 3 and true", got, RoutineOpen(step))
	}
	if RoutineOpen(TurnState{ActionUsed: true}) {
		t.Error("a routine is open with the action spent on something else")
	}
}

func TestOptionsSayTheAttacksAStepReplaced(t *testing.T) {
	t.Parallel()
	turn := TurnState{ActionUsed: true, LastAttackKey: RoutineAttackKey, AttacksReplaced: 1}
	eco := Options(rules.Derived{AttacksPerAction: 3}, turn, Usage{}).Economy
	if eco.AttacksLeft != 2 || eco.AttacksReplaced != 1 {
		t.Errorf("economy = %d left, %d replaced, want 2 and 1", eco.AttacksLeft, eco.AttacksReplaced)
	}
}
