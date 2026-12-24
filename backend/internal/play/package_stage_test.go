package play

import (
	"strings"
	"testing"

	pkgv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaignpackage/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/campaignpackage"
	"github.com/PuraFome/meuRPG/backend/internal/play/puzzlerules"
)

// Characterization of the staging of a puzzle's "Ao resolver", "Ao errar" and
// split information when a campaign package is imported (package.go): what is
// refused, with which reason, and the ids that come out. No database: the
// import is an in-memory campaignpackage.Import.

const (
	pkgInvalid = pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_INVALID
	pkgMissing = pkgv1.PackageProblemReason_PACKAGE_PROBLEM_REASON_NOT_IN_PACKAGE
	idMapA     = "11111111-1111-4111-8111-111111111111"
	idPointA   = "22222222-2222-4222-8222-222222222222"
	idClueA    = "33333333-3333-4333-8333-333333333333"
	idPlayerA  = "44444444-4444-4444-8444-444444444444"
	idPlayerB  = "55555555-5555-4555-8555-555555555555"
	idTrapA    = "66666666-6666-4666-8666-666666666666"
	idLightA   = "77777777-7777-4777-8777-777777777777"
)

func newStageImport() *campaignpackage.Import {
	in := campaignpackage.NewImport(nil, "campaign", "user", false, nil)
	in.Facts.DoorAt = func(mapID string, col, row int) bool { return mapID == idMapA && col == 1 && row == 2 }
	for id, kind := range map[string]string{idPointA: "scene", idTrapA: "trap", idLightA: "light"} {
		in.Facts.PointMap[id], in.Facts.PointKind[id] = idMapA, kind
	}
	in.Facts.Players[idPlayerA], in.Facts.Players[idPlayerB] = true, true
	return in
}

// newID is the id the import gave to the thing of the package (the same id every time it is asked).
func newID(t *testing.T, in *campaignpackage.Import, ns, old string) string {
	t.Helper()
	id := in.IDs.Ref(ns, old, pkgv1.PackageProblemKind_PACKAGE_PROBLEM_KIND_PUZZLE, "")
	if id == "" || id == old || !campaignpackage.ValidID(id) {
		t.Fatalf("the %s %s has no new id (%q)", ns, old, id)
	}
	return id
}

func solveDoor(mapID string, col, row int32) *playv1.PuzzleOnSolve {
	return &playv1.PuzzleOnSolve{
		Action: playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_OPEN_DOOR,
		Target: &playv1.PuzzleOnSolve_Door{Door: &playv1.PuzzleDoorTarget{MapId: mapID, Col: col, Row: row}},
	}
}

func solvePoint(mapID, pointID string) *playv1.PuzzleOnSolve {
	return &playv1.PuzzleOnSolve{
		Action: playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_POINT,
		Target: &playv1.PuzzleOnSolve_Point{Point: &playv1.PuzzlePointTarget{MapId: mapID, PointId: pointID}},
	}
}

func TestPackageStage_OnSolveRefusals(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		on   *playv1.PuzzleOnSolve
		want pkgv1.PackageProblemReason
	}{
		"a message that is too long":  {&playv1.PuzzleOnSolve{Message: strings.Repeat("a", 201)}, pkgInvalid},
		"notify with a target":        {&playv1.PuzzleOnSolve{Target: &playv1.PuzzleOnSolve_Clue{Clue: &playv1.PuzzleClueTarget{ClueId: idClueA}}}, pkgInvalid},
		"an unknown action":           {&playv1.PuzzleOnSolve{Action: 99}, pkgInvalid},
		"a door with no target":       {&playv1.PuzzleOnSolve{Action: playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_OPEN_DOOR}, pkgMissing},
		"a door that is not there":    {solveDoor(idMapA, 3, 3), pkgMissing},
		"a door of another map":       {solveDoor(idPointA, 1, 2), pkgMissing},
		"a point with no target":      {&playv1.PuzzleOnSolve{Action: playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_POINT}, pkgMissing},
		"a point of another map":      {solvePoint(idClueA, idPointA), pkgMissing},
		"a point that is not a point": {solvePoint(idMapA, idClueA), pkgMissing},
		"a light":                     {solvePoint(idMapA, idLightA), pkgMissing},
		"a clue with no target":       {&playv1.PuzzleOnSolve{Action: playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_CLUE}, pkgInvalid},
	}
	for name, tc := range cases {
		in := newStageImport()
		action, out, reason := (&packagePart{}).stageOnSolve(in, "Enigma", tc.on)
		if reason != tc.want || action != "" || out != nil {
			t.Errorf("%s: %q, %v, %v; want only the reason %v", name, action, out, reason, tc.want)
		}
	}
}

func TestPackageStage_OnSolveAccepted(t *testing.T) {
	t.Parallel()
	p := &packagePart{}

	in := newStageImport()
	if action, out, reason := p.stageOnSolve(in, "Enigma", nil); action != solveNotify || out != nil || reason != 0 {
		t.Errorf("nothing = %q, %v, %v; want notify with no payload", action, out, reason)
	}
	if action, out, reason := p.stageOnSolve(in, "Enigma", &playv1.PuzzleOnSolve{Message: "  A porta cede.  "}); action != solveNotify || out.GetMessage() != "A porta cede." || out.GetAction() != playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_NOTIFY || reason != 0 {
		t.Errorf("a message = %q, %v, %v; want notify with the trimmed message", action, out, reason)
	}

	action, out, reason := p.stageOnSolve(in, "Enigma", solveDoor(idMapA, 1, 2))
	if action != solveOpenDoor || reason != 0 || out.GetDoor().GetMapId() != newID(t, in, "map", idMapA) || out.GetDoor().GetCol() != 1 || out.GetDoor().GetRow() != 2 {
		t.Errorf("a door = %q, %v, %v; want open_door on the new map id", action, out, reason)
	}
	action, out, reason = p.stageOnSolve(in, "Enigma", solvePoint(idMapA, idPointA))
	if action != solveRevealPoint || reason != 0 || out.GetPoint().GetMapId() != newID(t, in, "map", idMapA) || out.GetPoint().GetPointId() != newID(t, in, "point", idPointA) {
		t.Errorf("a point = %q, %v, %v; want reveal_point on the new ids", action, out, reason)
	}
	clue := &playv1.PuzzleOnSolve{
		Action: playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_CLUE, Message: "x",
		Target: &playv1.PuzzleOnSolve_Clue{Clue: &playv1.PuzzleClueTarget{ClueId: idClueA}},
	}
	action, out, reason = p.stageOnSolve(in, "Enigma", clue)
	if action != solveRevealClue || reason != 0 || out.GetClue().GetClueId() != newID(t, in, "clue", idClueA) || out.GetMessage() != "x" {
		t.Errorf("a clue = %q, %v, %v; want reveal_clue on the new id, with its message", action, out, reason)
	}
}

// The players of the import reach the rule of the split information, and the owner of a part gets the id of the new campaign.
func TestPackageStage_APartOfAPlayer(t *testing.T) {
	t.Parallel()
	in := newStageImport()
	parts, reason := puzzlerules.Parts(packageFacts(in), "Enigma", []*playv1.PuzzlePart{{CharacterId: idPlayerA, Text: "Um"}})
	if reason != 0 || len(parts) != 1 || parts[0].GetCharacterId() != newID(t, in, "character", idPlayerA) {
		t.Errorf("a part of a player = %v, %v; want it with the new id of the character", parts, reason)
	}
}
