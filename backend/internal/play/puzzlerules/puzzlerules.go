// Package puzzlerules is the rules of a puzzle over plain values: the limits of its split information and of "Ao
// errar", and the checks of "Ao resolver"'s target, the split information and "Ao errar" of a puzzle that comes in a
// campaign package.
package puzzlerules

import (
	"strings"

	pkgv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaignpackage/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The limits of the split information and of "Ao errar".
const (
	MaxParts      = 8
	MaxPartText   = 300
	MaxAttempts   = 10
	MaxMovesLimit = 200
	MinTimeLimit  = 10    // seconds
	MaxTimeLimit  = 14400 // seconds: four hours
)

// Package is what the checks read of the campaign package that is imported.
type Package struct {
	// DoorAt says whether the square of a map has a door (nil: no map has one).
	DoorAt func(mapID string, col, row int) bool
	// PointMap and PointKind are the map and the kind of each point.
	PointMap, PointKind map[string]string
	// Players are the characters of the players.
	Players map[string]bool
	// Ref is the new id of a thing of the package, noted as named by the subject.
	Ref func(namespace, old string, kind pkgv1.PackageProblemKind, subject string) string
}

// SolveTarget checks the target of an action that has one and writes it, with
// the new ids, into out.
func SolveTarget(in Package, name string, on, out *playv1.PuzzleOnSolve) pkgv1.PackageProblemReason {
	kind := pkgv1.PackageProblemKind_PACKAGE_PROBLEM_KIND_PUZZLE
	switch out.GetAction() {
	case playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_OPEN_DOOR:
		t := on.GetDoor()
		if t == nil || in.DoorAt == nil || !in.DoorAt(t.GetMapId(), int(t.GetCol()), int(t.GetRow())) {
			return pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_NOT_IN_PACKAGE
		}
		out.Target = &playv1.PuzzleOnSolve_Door{Door: &playv1.PuzzleDoorTarget{
			MapId: in.Ref("map", t.GetMapId(), kind, name), Col: t.GetCol(), Row: t.GetRow(),
		}}
	case playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_POINT:
		t := on.GetPoint()
		if t == nil || in.PointMap[t.GetPointId()] != t.GetMapId() || in.PointKind[t.GetPointId()] == "light" {
			return pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_NOT_IN_PACKAGE
		}
		out.Target = &playv1.PuzzleOnSolve_Point{Point: &playv1.PuzzlePointTarget{
			MapId: in.Ref("map", t.GetMapId(), kind, name), PointId: in.Ref("point", t.GetPointId(), kind, name),
		}}
	case playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_CLUE:
		t := on.GetClue()
		if t == nil {
			return pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_INVALID
		}
		out.Target = &playv1.PuzzleOnSolve_Clue{Clue: &playv1.PuzzleClueTarget{ClueId: in.Ref("clue", t.GetClueId(), kind, name)}}
	default:
		return pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_INVALID
	}
	return 0
}

// Parts normalises the split information as play's checkParts does: up to 8
// parts of 1 to 300 characters, each for a player's character of the package or
// for nobody yet, and no character twice.
func Parts(in Package, name string, parts []*playv1.PuzzlePart) ([]*playv1.PuzzlePart, pkgv1.PackageProblemReason) {
	invalid := pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_INVALID
	if len(parts) > MaxParts {
		return nil, invalid
	}
	var out []*playv1.PuzzlePart
	owners := map[string]bool{}
	for _, pt := range parts {
		text := strings.TrimSpace(pt.GetText())
		if n := len([]rune(text)); n < 1 || n > MaxPartText {
			return nil, invalid
		}
		id := strings.TrimSpace(pt.GetCharacterId())
		if id != "" {
			if !in.Players[id] {
				return nil, pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_NOT_IN_PACKAGE
			}
			if owners[id] {
				return nil, invalid
			}
			owners[id] = true
			id = in.Ref("character", id, pkgv1.PackageProblemKind_PACKAGE_PROBLEM_KIND_PUZZLE, name)
		}
		out = append(out, &playv1.PuzzlePart{CharacterId: id, Text: text})
	}
	return out, 0
}

// OnWrong normalises "Ao errar" as play's checkOnWrong does, and checks its trap
// against the package.
// judges says the kind of the puzzle judges answers.
func OnWrong(in Package, name string, judges bool, on *playv1.PuzzleOnWrong) (*playv1.PuzzleOnWrong, pkgv1.PackageProblemReason) {
	if on == nil {
		return nil, 0
	}
	out := &playv1.PuzzleOnWrong{}
	if reason := wrongLimits(judges, on, out); reason != 0 {
		return nil, reason
	}
	if reason := wrongTrap(in, name, judges, on, out); reason != 0 {
		return nil, reason
	}
	if out.GetTrap() == nil && out.GetAttemptsPerPlayer() == 0 && out.GetMaxMoves() == 0 && out.GetTimeLimitSeconds() == 0 {
		return nil, 0
	}
	return out, 0
}

// wrongLimits checks the attempts, the moves and the time of "Ao errar" and
// copies them into out.
func wrongLimits(judges bool, on, out *playv1.PuzzleOnWrong) pkgv1.PackageProblemReason {
	invalid := pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_INVALID
	if n := on.GetAttemptsPerPlayer(); n != 0 {
		if n < 1 || n > MaxAttempts || !judges {
			return invalid
		}
		out.AttemptsPerPlayer = n
	}
	if n := on.GetMaxMoves(); n != 0 {
		if n < 1 || n > MaxMovesLimit {
			return invalid
		}
		out.MaxMoves = n
	}
	if n := on.GetTimeLimitSeconds(); n != 0 {
		if n < MinTimeLimit || n > MaxTimeLimit {
			return invalid
		}
		out.TimeLimitSeconds = n
	}
	return 0
}

// wrongTrap checks the trap of "Ao errar" against the package and writes it,
// with the new ids, into out.
func wrongTrap(in Package, name string, judges bool, on, out *playv1.PuzzleOnWrong) pkgv1.PackageProblemReason {
	t := on.GetTrap()
	if t == nil {
		return 0
	}
	if !judges {
		return pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_INVALID
	}
	if in.PointMap[t.GetPointId()] != t.GetMapId() || in.PointKind[t.GetPointId()] != "trap" {
		return pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_NOT_IN_PACKAGE
	}
	out.Trap = &playv1.PuzzleTrapTarget{
		MapId:   in.Ref("map", t.GetMapId(), pkgv1.PackageProblemKind_PACKAGE_PROBLEM_KIND_PUZZLE, name),
		PointId: in.Ref("point", t.GetPointId(), pkgv1.PackageProblemKind_PACKAGE_PROBLEM_KIND_PUZZLE, name),
	}
	return 0
}
