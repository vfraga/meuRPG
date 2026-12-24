package puzzlekinds

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// TestEachKindIsFoundByWhatIsStored says every kind has a stored name and an API name of its own, and a config of none is
// no kind.
func TestEachKindIsFoundByWhatIsStored(t *testing.T) {
	t.Parallel()
	ids := map[playv1.PuzzleKind]bool{}
	for _, k := range allKinds {
		if got := ByStored(k.Stored()); got != k {
			t.Errorf("ByStored(%q) = %T, want %T", k.Stored(), got, k)
		}
		ids[k.ID()] = true
	}
	if len(ids) != len(allKinds) || ids[playv1.PuzzleKind_PUZZLE_KIND_UNSPECIFIED] {
		t.Errorf("the kinds have the API names %v", ids)
	}
	if ByStored("none") != nil || Of(&playv1.PuzzleConfig{}) != nil {
		t.Error("an unknown kind was found")
	}
}

// TestALockTurnsToItsSolution plays a lock from its start to its solution by the fewest moves.
func TestALockTurnsToItsSolution(t *testing.T) {
	t.Parallel()
	cfg := &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Lock{Lock: &playv1.LockConfig{Wheels: 3, Alphabet: playv1.PuzzleAlphabet_PUZZLE_ALPHABET_DIGITS}}}
	built, err := Of(cfg).Build(Input{
		Config:   cfg,
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Lock{Lock: &playv1.LockSolution{Wheels: []int32{4, 0, 9}}}},
		Start:    &playv1.PuzzleState{Kind: &playv1.PuzzleState_Lock{Lock: &playv1.LockState{Wheels: []int32{3, 0, 1}}}},
	}, 0)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	def, state := Def{Config: built.Config, Solution: built.Solution}, built.Start
	least, err := lock{}.Minimum(def, state)
	if err != nil || least.GetMoves() != 3 {
		t.Fatalf("Minimum() = %v, %v, want 3 moves", least, err)
	}
	for _, mv := range least.GetPath() {
		out, err := lock{}.Move(def, state, mv)
		if err != nil || out.Wrong {
			t.Fatalf("Move() = %+v, %v", out, err)
		}
		state = out.State
	}
	if done, err := (lock{}).Solved(def, state); err != nil || !done {
		t.Errorf("Solved() = %v, %v after the fewest moves", done, err)
	}
}
