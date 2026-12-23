package play

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/vision"
)

// squareSight is a map sight where every square is seen, or none.
type squareSight bool

func (squareSight) Users() []string                                     { return nil }
func (s squareSight) Sees(string, grid.Square) bool                     { return bool(s) }
func (squareSight) CanSee(grid.Square, vision.Senses, grid.Square) bool { return true }
func (squareSight) KnownTerrain(context.Context, pgx.Tx, string) (grid.Terrain, error) {
	return grid.Terrain{}, nil
}

// sightFog answers with the sight that read returns at each call.
type sightFog struct {
	read func(ctx context.Context, tx pgx.Tx) (squareSight, error)
}

func (f sightFog) CombatSight(ctx context.Context, tx pgx.Tx, _, _ string) (maplink.CombatSight, error) {
	return f.read(ctx, tx)
}

func (sightFog) CombatMoved(context.Context, string, string, bool, grid.Square, grid.Square) {}

func TestUnseenByReadsTheSightAgain(t *testing.T) {
	t.Parallel()
	col := int32(1)
	npc := playdb.Combatant{ID: "npc", Kind: kindNPC, GridCol: &col, GridRow: &col}
	character := playdb.Combatant{ID: "pc", Kind: kindPlayer, GridCol: &col, GridRow: &col}
	creature := playdb.Combatant{ID: "familiar", Kind: kindCreature, GridCol: &col, GridRow: &col}
	cs := []playdb.Combatant{npc, character, creature}
	for _, tc := range []struct {
		name        string
		before, now squareSight
		who         playdb.Combatant
		want        bool
	}{
		{"comes into sight", false, true, npc, false},
		{"goes out of sight", true, false, npc, true},
		{"a character", false, false, character, false},
		{"a player's creature", false, false, creature, false},
	} {
		s := &Service{fog: sightFog{read: func(context.Context, pgx.Tx) (squareSight, error) { return tc.now, nil }}}
		c := &combatTx{svc: s, sight: &fogSight{sight: tc.before}}
		if got, err := c.unseenBy(t.Context(), "user", tc.who, cs); err != nil || got != tc.want {
			t.Errorf("%s: unseenBy() = %v, %v, want %v", tc.name, got, err, tc.want)
		}
	}
}

func TestFallSecret(t *testing.T) {
	t.Parallel()
	npc, character := playdb.Combatant{Kind: kindNPC}, playdb.Combatant{Kind: kindPlayer}
	hidden := playdb.Combatant{Kind: kindNPC, Hidden: true}
	for _, tc := range []struct {
		name         string
		unheard      bool
		rider, mount playdb.Combatant
		want         bool
	}{
		{"an ordinary fall", false, npc, npc, false},
		{"a hidden mount", false, character, hidden, true},
		{"a quiet answer, the master's rider", true, npc, npc, true},
		{"a quiet answer, a character", true, character, npc, false},
	} {
		c := &combatTx{unheard: tc.unheard}
		if got := c.fallSecret(tc.rider, tc.mount); got != tc.want {
			t.Errorf("%s: fallSecret() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestGroupOfMark(t *testing.T) {
	t.Parallel()
	high, low := int32(12), int32(3)
	cs := []playdb.Combatant{{ID: "pc", Initiative: &high}, {ID: "a", Initiative: &low}, {ID: "b", Initiative: &low}}
	for _, mark := range []string{"2:a", "2:b:end", "2:a:cast"} {
		if got := groupOfMark(cs, mark); !slices.Equal(got, []string{"a", "b"}) {
			t.Errorf("groupOfMark(%q) = %v, want a and b", mark, got)
		}
	}
}
