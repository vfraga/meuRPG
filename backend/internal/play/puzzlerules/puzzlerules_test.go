package puzzlerules

import (
	"strings"
	"testing"

	pkgv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaignpackage/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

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

// stagePackage is a package with a door, three points and two players, whose new ids say what they stand for.
func stagePackage() Package {
	return Package{
		DoorAt:    func(mapID string, col, row int) bool { return mapID == idMapA && col == 1 && row == 2 },
		PointMap:  map[string]string{idPointA: idMapA, idTrapA: idMapA, idLightA: idMapA},
		PointKind: map[string]string{idPointA: "scene", idTrapA: "trap", idLightA: "light"},
		Players:   map[string]bool{idPlayerA: true, idPlayerB: true},
		Ref: func(namespace, old string, _ pkgv1.PackageProblemKind, _ string) string {
			return "new-" + namespace + "-" + old
		},
	}
}

func TestSolveTarget(t *testing.T) {
	t.Parallel()
	door := playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_OPEN_DOOR
	point := playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_POINT
	clue := playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_REVEAL_CLUE
	toDoor := func(col int32) *playv1.PuzzleOnSolve {
		return &playv1.PuzzleOnSolve{Target: &playv1.PuzzleOnSolve_Door{Door: &playv1.PuzzleDoorTarget{MapId: idMapA, Col: col, Row: 2}}}
	}
	toPoint := func(id string) *playv1.PuzzleOnSolve {
		return &playv1.PuzzleOnSolve{Target: &playv1.PuzzleOnSolve_Point{Point: &playv1.PuzzlePointTarget{MapId: idMapA, PointId: id}}}
	}
	toClue := &playv1.PuzzleOnSolve{Target: &playv1.PuzzleOnSolve_Clue{Clue: &playv1.PuzzleClueTarget{ClueId: idClueA}}}
	for name, tc := range map[string]struct {
		action playv1.PuzzleSolveAction
		on     *playv1.PuzzleOnSolve
		want   pkgv1.PackageProblemReason
	}{
		"a door":              {door, toDoor(1), 0},
		"no door there":       {door, toDoor(3), pkgMissing},
		"a door with none":    {door, toClue, pkgMissing},
		"a point":             {point, toPoint(idPointA), 0},
		"a light":             {point, toPoint(idLightA), pkgMissing},
		"a point not there":   {point, toPoint(idClueA), pkgMissing},
		"a clue":              {clue, toClue, 0},
		"a clue with none":    {clue, toDoor(1), pkgInvalid},
		"no action of target": {playv1.PuzzleSolveAction_PUZZLE_SOLVE_ACTION_NOTIFY, toClue, pkgInvalid},
	} {
		out := &playv1.PuzzleOnSolve{Action: tc.action}
		got := SolveTarget(stagePackage(), "Enigma", tc.on, out)
		if got != tc.want || (out.GetTarget() != nil) != (tc.want == 0) {
			t.Errorf("%s: %v, %v; want the reason %v and a target only with none", name, out, got, tc.want)
		}
	}
	out := &playv1.PuzzleOnSolve{Action: point}
	SolveTarget(stagePackage(), "Enigma", toPoint(idPointA), out)
	if out.GetPoint().GetMapId() != "new-map-"+idMapA || out.GetPoint().GetPointId() != "new-point-"+idPointA {
		t.Errorf("point = %v; want the new ids", out.GetPoint())
	}
}

func TestParts(t *testing.T) {
	t.Parallel()
	part := func(id, text string) *playv1.PuzzlePart { return &playv1.PuzzlePart{CharacterId: id, Text: text} }

	refusals := map[string]struct {
		parts []*playv1.PuzzlePart
		want  pkgv1.PackageProblemReason
	}{
		"nine parts":                 {make([]*playv1.PuzzlePart, 9), pkgInvalid},
		"an empty text":              {[]*playv1.PuzzlePart{part("", "   ")}, pkgInvalid},
		"a text of 301 characters":   {[]*playv1.PuzzlePart{part("", strings.Repeat("é", 301))}, pkgInvalid},
		"a character not in package": {[]*playv1.PuzzlePart{part(idClueA, "x")}, pkgMissing},
		"a character twice":          {[]*playv1.PuzzlePart{part(idPlayerA, "x"), part(" "+idPlayerA+" ", "y")}, pkgInvalid},
	}
	for name, tc := range refusals {
		if tc.parts[0] == nil { // the nine parts: all empty messages
			for i := range tc.parts {
				tc.parts[i] = part("", "x")
			}
		}
		in := stagePackage()
		out, reason := Parts(in, "Enigma", tc.parts)
		if reason != tc.want || out != nil {
			t.Errorf("%s: %v, %v; want only the reason %v", name, out, reason, tc.want)
		}
	}
}

func TestPartsAccepted(t *testing.T) {
	t.Parallel()
	part := func(id, text string) *playv1.PuzzlePart { return &playv1.PuzzlePart{CharacterId: id, Text: text} }
	in := stagePackage()
	out, reason := Parts(in, "Enigma", []*playv1.PuzzlePart{part(idPlayerA, " Um "), part("", "Dois"), part(idPlayerB, strings.Repeat("é", 300))})
	if reason != 0 || len(out) != 3 || out[0].GetText() != "Um" || out[0].GetCharacterId() != "new-character-"+idPlayerA ||
		out[1].GetCharacterId() != "" || out[2].GetCharacterId() != "new-character-"+idPlayerB {
		t.Errorf("parts = %v, %v; want the three in order with the owners' new ids and trimmed texts", out, reason)
	}
	if out, reason := Parts(stagePackage(), "Enigma", nil); out != nil || reason != 0 {
		t.Errorf("no parts = %v, %v; want none", out, reason)
	}
	eight := make([]*playv1.PuzzlePart, 8)
	for i := range eight {
		eight[i] = part("", "x")
	}
	if out, reason := Parts(stagePackage(), "Enigma", eight); len(out) != 8 || reason != 0 {
		t.Errorf("eight parts = %d, %v; want them all", len(out), reason)
	}
}

func TestOnWrong(t *testing.T) {
	t.Parallel()
	judging, plain := true, false
	trapOf := func(mapID, pointID string) *playv1.PuzzleTrapTarget {
		return &playv1.PuzzleTrapTarget{MapId: mapID, PointId: pointID}
	}

	refusals := map[string]struct {
		kind bool
		on   *playv1.PuzzleOnWrong
		want pkgv1.PackageProblemReason
	}{
		"attempts below 1":                     {judging, &playv1.PuzzleOnWrong{AttemptsPerPlayer: -1}, pkgInvalid},
		"attempts above 10":                    {judging, &playv1.PuzzleOnWrong{AttemptsPerPlayer: 11}, pkgInvalid},
		"attempts on a kind that never judges": {plain, &playv1.PuzzleOnWrong{AttemptsPerPlayer: 3}, pkgInvalid},
		"moves below 1":                        {judging, &playv1.PuzzleOnWrong{MaxMoves: -1}, pkgInvalid},
		"moves above 200":                      {judging, &playv1.PuzzleOnWrong{MaxMoves: 201}, pkgInvalid},
		"a time below 10 seconds":              {judging, &playv1.PuzzleOnWrong{TimeLimitSeconds: 9}, pkgInvalid},
		"a time above four hours":              {judging, &playv1.PuzzleOnWrong{TimeLimitSeconds: 14401}, pkgInvalid},
		"a trap on a kind that never judges":   {plain, &playv1.PuzzleOnWrong{Trap: trapOf(idMapA, idTrapA)}, pkgInvalid},
		"a trap of another map":                {judging, &playv1.PuzzleOnWrong{Trap: trapOf(idClueA, idTrapA)}, pkgMissing},
		"a point that is not a trap":           {judging, &playv1.PuzzleOnWrong{Trap: trapOf(idMapA, idPointA)}, pkgMissing},
	}
	for name, tc := range refusals {
		out, reason := OnWrong(stagePackage(), "Enigma", tc.kind, tc.on)
		if reason != tc.want || out != nil {
			t.Errorf("%s: %v, %v; want only the reason %v", name, out, reason, tc.want)
		}
	}
}

func TestOnWrongAccepted(t *testing.T) {
	t.Parallel()
	judging, plain := true, false
	trapOf := func(mapID, pointID string) *playv1.PuzzleTrapTarget {
		return &playv1.PuzzleTrapTarget{MapId: mapID, PointId: pointID}
	}

	if out, reason := OnWrong(stagePackage(), "Enigma", judging, nil); out != nil || reason != 0 {
		t.Errorf("nothing = %v, %v; want nothing", out, reason)
	}
	if out, reason := OnWrong(stagePackage(), "Enigma", judging, &playv1.PuzzleOnWrong{}); out != nil || reason != 0 {
		t.Errorf("an empty rule = %v, %v; want nothing", out, reason)
	}
	in := stagePackage()
	out, reason := OnWrong(in, "Enigma", judging, &playv1.PuzzleOnWrong{AttemptsPerPlayer: 10, MaxMoves: 200, TimeLimitSeconds: 14400, Trap: trapOf(idMapA, idTrapA)})
	if reason != 0 || out.GetAttemptsPerPlayer() != 10 || out.GetMaxMoves() != 200 || out.GetTimeLimitSeconds() != 14400 ||
		out.GetTrap().GetMapId() != "new-map-"+idMapA || out.GetTrap().GetPointId() != "new-point-"+idTrapA {
		t.Errorf("every limit = %v, %v; want them kept with the trap on the new ids", out, reason)
	}
	// A kind that never judges may still limit the moves and the time.
	if out, reason := OnWrong(stagePackage(), "Enigma", plain, &playv1.PuzzleOnWrong{MaxMoves: 1, TimeLimitSeconds: 10}); reason != 0 || out.GetMaxMoves() != 1 || out.GetTimeLimitSeconds() != 10 {
		t.Errorf("moves and time on a lights puzzle = %v, %v; want them kept", out, reason)
	}
}
