package play

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

const testFeature = "feature:x"

// featureFake is reactionFake with one reaction feature that waits for a turn starting within 5 ft, aimed as use says.
type featureFake struct {
	reactionFake
	use link.FeatureUse
}

func (f featureFake) CombatSheet(context.Context, pgx.Tx, string, string) (link.Sheet, error) {
	u := f.use
	u.Trigger = &link.FeatureTrigger{Kinds: []string{rules.FeatureTriggerStartsTurn}, RangeFt: 5}
	return link.Sheet{FeatureActions: []link.FeatureAction{{Key: testFeature, Use: &u}}}, nil
}

func (featureFake) CombatTurnOptions(context.Context, pgx.Tx, string, string, link.Turn) (*rulesv1.TurnOptions, error) {
	return &rulesv1.TurnOptions{FeatureActions: []*rulesv1.ActionOption{{
		Action: &rulesv1.Action{Key: testFeature}, Enabled: true, ViaUseFeature: true,
	}}}, nil
}

type wellVitals struct{ vitalsFake }

func (wellVitals) GetVitals(context.Context, string, string) (*playv1.CharacterVitals, error) {
	return &playv1.CharacterVitals{}, nil
}

// combatantsDB is quietDB with the combatants of the combat.
type combatantsDB struct {
	quietDB
	cs []playdb.Combatant
}

func (d combatantsDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.HasPrefix(sql, "-- name: ListCombatants :many") {
		return &combatantRows{cs: d.cs, at: -1}, nil
	}
	return d.quietDB.Query(ctx, sql, args...)
}

type combatantRows struct {
	emptyRows
	cs []playdb.Combatant
	at int
}

func (r *combatantRows) Next() bool { r.at++; return r.at < len(r.cs) }

// Scan fills the columns, which sqlc reads in the order of the struct's fields.
func (r *combatantRows) Scan(dest ...any) error {
	row := reflect.ValueOf(r.cs[r.at])
	for i, d := range dest {
		reflect.ValueOf(d).Elem().Set(row.Field(i))
	}
	return nil
}

func featureFixture(cs []playdb.Combatant, use link.FeatureUse) (*Service, *combatTx) {
	q := playdb.New(combatantsDB{cs: cs})
	return &Service{roster: featureFake{use: use}, vitals: wellVitals{}, queries: q}, &combatTx{q: q}
}

// A player's feature waits for the reach over the creatures that player sees.
func TestSpacePoolAPlayersFeatureWindowOpensOverWhatTheySee(t *testing.T) {
	t.Parallel()
	user := "u"
	for _, tc := range []struct {
		userID *string
		want   int
	}{{nil, 1}, {&user, 0}} {
		cs, rider, reactor := unseenMount()
		reactor.UserID, reactor.Side = tc.userID, "enemy"
		cs[2] = reactor
		s, c := featureFixture(cs, link.FeatureUse{})
		specs, err := s.featureSpecs(t.Context(), c, cs, reactor, featureMoment{kind: rules.FeatureTriggerStartsTurn, mover: rider})
		if err != nil || len(specs) != tc.want {
			t.Errorf("player %v: windows = %+v (error %v), want %d", tc.userID != nil, specs, err, tc.want)
		}
	}
}

// The window of a hidden creature stays for a player only while it is in reach over what that player sees.
func TestSpacePoolAPlayersFeatureWindowClosesOverWhatTheySee(t *testing.T) {
	t.Parallel()
	user := "u"
	for _, tc := range []struct {
		userID *string
		gone   bool
	}{{nil, false}, {&user, true}} {
		cs, rider, reactor := unseenMount()
		rider.Hidden = true
		reactor.UserID, reactor.Side = tc.userID, "enemy"
		cs[1], cs[2] = rider, reactor
		s, c := featureFixture(cs, link.FeatureUse{TargetMax: 1, TargetWho: rules.FeatureWhoAny, TargetRangeFt: 5})
		byID := map[string]playdb.Combatant{rider.ID: rider, reactor.ID: reactor}
		gone, err := s.featureGone(t.Context(), c, playdb.ReactionWindow{ReactorID: &reactor.ID},
			windowTrigger{Actor: rider.ID, Key: testFeature, Hidden: true}, byID)
		if err != nil || gone != tc.gone {
			t.Errorf("player %v: gone = %v (error %v), want %v", tc.userID != nil, gone, err, tc.gone)
		}
	}
}

// A cone of a Large caster with a wall on its edge square leaves from another square of that side.
func TestSpaceAConeLeavesFromBesideAWalledEdge(t *testing.T) {
	t.Parallel()
	caster := spaceFighter("caster", "large", 5, 5)
	east := grid.Direction{Dx: 1}
	edge := grid.Space{At: grid.Square{Col: 5, Row: 5}, Side: 2}.Edge(east)
	walls := grid.NewLayer(board.Grid)
	walls.Set(edge.Col, edge.Row, true)
	plan, err := planArea(areaInput{
		v: combatViewer{master: true}, terrain: grid.Terrain{Grid: board.Grid, Walls: walls},
		cs: []playdb.Combatant{caster}, caster: caster,
		sp:     link.Spell{AreaShape: "cone", AreaSizeFt: 15, RangeKind: rules.RangeSelf},
		choice: areaChoice{dir: &east},
		cover:  func(_, _ playdb.Combatant) (coverPair, error) { return coverPair{}, nil },
	})
	if err != nil || plan.origin == edge || plan.origin.Col != edge.Col {
		t.Errorf("origin = %v (error %v), want the other square of column %d, not %v", plan.origin, err, edge.Col, edge)
	}
}
