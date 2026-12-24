package apiwords

import (
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

func TestASaveThatRestrainsSaysTheConditionsName(t *testing.T) {
	t.Parallel()
	if text := ZoneSave("Destreza", "", false, false, true); !strings.Contains(text, "impedido até se soltar") {
		t.Errorf("a restraining zone's save says %q, want the condition's own name", text)
	}
}

func TestTVState(t *testing.T) {
	for in, want := range map[playv1.CombatantState]playv1.TvState{
		playv1.CombatantState_COMBATANT_STATE_UNHURT:      playv1.TvState_TV_STATE_UNHURT,
		playv1.CombatantState_COMBATANT_STATE_HURT:        playv1.TvState_TV_STATE_HURT,
		playv1.CombatantState_COMBATANT_STATE_BADLY_HURT:  playv1.TvState_TV_STATE_VERY_HURT,
		playv1.CombatantState_COMBATANT_STATE_DEFEATED:    playv1.TvState_TV_STATE_DEFEATED,
		playv1.CombatantState_COMBATANT_STATE_DEAD:        playv1.TvState_TV_STATE_DEFEATED,
		playv1.CombatantState_COMBATANT_STATE_DOWN:        playv1.TvState_TV_STATE_FALLEN,
		playv1.CombatantState_COMBATANT_STATE_STABLE:      playv1.TvState_TV_STATE_FALLEN,
		playv1.CombatantState_COMBATANT_STATE_UNSPECIFIED: playv1.TvState_TV_STATE_UNSPECIFIED,
	} {
		if got := TVState(in); got != want {
			t.Errorf("TVState(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestShape(t *testing.T) {
	t.Parallel()
	for in, want := range map[grid.Shape]rulesv1.SpellAreaShape{
		grid.ShapeCone:     rulesv1.SpellAreaShape_SPELL_AREA_SHAPE_CONE,
		grid.ShapeCube:     rulesv1.SpellAreaShape_SPELL_AREA_SHAPE_CUBE,
		grid.ShapeCylinder: rulesv1.SpellAreaShape_SPELL_AREA_SHAPE_CYLINDER,
		grid.ShapeLine:     rulesv1.SpellAreaShape_SPELL_AREA_SHAPE_LINE,
		grid.ShapeSphere:   rulesv1.SpellAreaShape_SPELL_AREA_SHAPE_SPHERE,
		grid.Shape(""):     rulesv1.SpellAreaShape_SPELL_AREA_SHAPE_UNSPECIFIED,
	} {
		if got := Shape(in); got != want {
			t.Errorf("Shape(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestSolveLine(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		master  string
		outcome playv1.PuzzleSolveOutcome
		point   string
		want    string
	}{
		{"A porta cede.", playv1.PuzzleSolveOutcome_PUZZLE_SOLVE_OUTCOME_DOOR_OPENED, "", "A porta cede."},
		{"", playv1.PuzzleSolveOutcome_PUZZLE_SOLVE_OUTCOME_DOOR_OPENED, "", "Uma porta se abriu."},
		{"", playv1.PuzzleSolveOutcome_PUZZLE_SOLVE_OUTCOME_POINT_REVEALED, "", "Algo apareceu no mapa."},
		{"", playv1.PuzzleSolveOutcome_PUZZLE_SOLVE_OUTCOME_POINT_REVEALED, "O altar", "O altar apareceu no mapa."},
		{"", playv1.PuzzleSolveOutcome_PUZZLE_SOLVE_OUTCOME_CLUE_REVEALED, "", "Você ganhou uma pista."},
		{"", playv1.PuzzleSolveOutcome_PUZZLE_SOLVE_OUTCOME_UNSPECIFIED, "", ""},
	} {
		if got := SolveLine(tc.master, tc.outcome, tc.point); got != tc.want {
			t.Errorf("SolveLine(%q, %v, %q) = %q, want %q", tc.master, tc.outcome, tc.point, got, tc.want)
		}
	}
}
