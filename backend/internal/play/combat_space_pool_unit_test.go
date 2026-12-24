package play

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// unseenMount is a Large hidden mount on (5, 5) and 6, its rider, and a creature on (7, 6): 5 ft from the mount,
// 10 ft from the rider's own square.
func unseenMount() (cs []playdb.Combatant, rider, other playdb.Combatant) {
	mount := spaceFighter("mount", "large", 5, 5)
	mount.Kind, mount.Hidden, mount.Side = kindNPC, true, "party"
	rider = spaceFighter("rider", "medium", 5, 5)
	rider.MountedOnID, rider.Side = &mount.ID, "party"
	other = spaceFighter("other", "medium", 7, 6)
	other.Side = "party"
	return []playdb.Combatant{mount, rider, other}, rider, other
}

var (
	aMaster = authz.Membership{UserID: "m", Role: authz.RoleMaster}
	aPlayer = authz.Membership{UserID: "u", Role: authz.RolePlayer}
	board   = grid.Terrain{Grid: grid.Grid{Columns: 20, Rows: 20}}
)

func TestSpacePoolAGiftIsReachedAsTheCallerSeesIt(t *testing.T) {
	t.Parallel()
	cs, rider, other := unseenMount()
	for _, pair := range [][2]playdb.Combatant{{other, rider}, {rider, other}} {
		f := &consumableFight{c: &combatTx{}, cs: cs, giver: &pair[0], recv: &pair[1]}
		if err := f.mustReach(aMaster); err != nil {
			t.Errorf("%s gives %s, the master: %v", pair[0].ID, pair[1].ID, err)
		}
		if err := f.mustReach(aPlayer); err == nil {
			t.Errorf("%s gives %s, a player who does not see the mount: no refusal", pair[0].ID, pair[1].ID)
		}
	}
}

func checkListed(t *testing.T, name string, list []*playv1.TargetInReach, id string, wantFt int32, far bool) {
	t.Helper()
	for _, got := range list {
		if got.GetCombatantId() == id && (got.GetDistanceFt() != wantFt || got.GetTooFar() != far) {
			t.Errorf("%s list, to %s = %v", name, id, got)
		}
	}
}

func TestSpacePoolTargetListsAndRefusalsUseTheSeenMount(t *testing.T) {
	t.Parallel()
	cs, rider, other := unseenMount()
	sp := link.Spell{Key: "spell:x", RangeKind: rules.RangeRanged, RangeFt: 5}
	for _, pair := range [][2]playdb.Combatant{{other, rider}, {rider, other}} {
		by, at := pair[0], pair[1]
		for _, v := range []combatViewer{{master: true}, {userID: "u"}} {
			wantFt, far := int32(5), false
			if !v.master {
				wantFt, far = 10, true
			}
			checkListed(t, "attack", targetsFor(board, cs, by, v, 5, targetScope{}), at.ID, wantFt, far)
			checkListed(t, "spell", spellTargetList(board, cs, by, v, sp, false), at.ID, wantFt, far)
			err := (&Service{}).checkTargets(&rulewarn.Collector{}, v, board, cs, sp, by, []playdb.Combatant{at}, []int{0}, 0, 0, false)
			if (err != nil) != far {
				t.Errorf("%s casts at %s (master %v): %v", by.ID, at.ID, v.master, err)
			}
		}
	}
}

// The master's cover for a rider is measured to the mount; a player who does not see it reads the own square's.
func TestSpacePoolTheMastersCoverForARiderIsTheMounts(t *testing.T) {
	t.Parallel()
	cs, rider, _ := unseenMount()
	foe := spaceFighter("foe", "medium", 9, 6)
	walls := grid.NewLayer(board.Grid)
	walls.Set(7, 5, true)
	terrain := grid.Terrain{Grid: board.Grid, Walls: walls}
	whole, own := coverAgainst(terrain, foe, rider, cs[:2]), coverAgainst(terrain, foe, rider, coverPool(cs[:2], combatViewer{userID: "u"}))
	if whole.degree != grid.CoverNone || own.degree == grid.CoverNone {
		t.Errorf("the master's cover = %v, the player's %v", whole, own)
	}
}

func TestSpacePoolAPlayersAreaLeavesFromTheSpaceTheySee(t *testing.T) {
	t.Parallel()
	cs, rider, _ := unseenMount()
	for _, tc := range []struct {
		v    combatViewer
		want grid.Square
	}{{combatViewer{master: true}, grid.Square{Col: 6, Row: 5}}, {combatViewer{userID: "u"}, grid.Square{Col: 5, Row: 5}}} {
		plan, err := planArea(areaInput{
			v: tc.v, terrain: board, cs: cs, caster: rider,
			sp:     link.Spell{AreaShape: "cone", AreaSizeFt: 15, RangeKind: rules.RangeSelf},
			choice: areaChoice{dir: &grid.Direction{Dx: 1}},
			cover:  func(_, _ playdb.Combatant) (coverPair, error) { return coverPair{}, nil },
		})
		if err != nil || plan.origin != tc.want {
			t.Errorf("master %v: origin = %v (error %v), want %v", tc.v.master, plan.origin, err, tc.want)
		}
	}
}

// The real cover and the shown one are each the least over the squares of the body inside the area.
func TestSpacePoolAreaCoverIsTheLeastOfEach(t *testing.T) {
	t.Parallel()
	body := spaceFighter("big", "large", 5, 5)
	space := grid.Space{At: grid.Square{Col: 5, Row: 5}, Side: 2}
	half, three := coverView{degree: grid.CoverHalf}, coverView{degree: grid.CoverThreeQuarters}
	p := &areaPlan{squares: space.Squares()}
	got, _, err := p.leastCover(areaInput{cover: func(_, part playdb.Combatant) (coverPair, error) {
		if *part.GridCol == 5 {
			return coverPair{real: half, shown: three}, nil
		}
		return coverPair{real: three}, nil
	}}, playdb.Combatant{}, body, space)
	if err != nil || got.real != half || got.shown.degree != grid.CoverNone {
		t.Errorf("leastCover = %+v (error %v), want real half and shown none", got, err)
	}
}

func TestSpacePoolTheFamiliarIsMeasuredAsTheCharactersPlayerSees(t *testing.T) {
	t.Parallel()
	cs, rider, _ := unseenMount()
	user, creature := "u", "fam"
	rider.UserID = &user
	familiar := spaceFighter("familiar", "medium", 9, 5)
	familiar.CreatureID = &creature
	me, _, ok, err := (&Service{}).familiarSquares(t.Context(), &combatTx{}, &rider, append(cs, familiar), "", creature)
	if err != nil || !ok || me.Side > 1 {
		t.Errorf("the rider = %v (%v, %v), want its own square", me, ok, err)
	}
}

// reactionFake is a roster where every character has the Protection style, the Shield spell and no sense but sight.
type reactionFake struct{ CombatRoster }

func (reactionFake) CombatSheet(context.Context, pgx.Tx, string, string) (link.Sheet, error) {
	return link.Sheet{}, nil
}

func (reactionFake) ReactionStats(context.Context, pgx.Tx, string, string) (link.ReactionStats, error) {
	return link.ReactionStats{Protection: true}, nil
}

func (reactionFake) CombatTurnOptions(context.Context, pgx.Tx, string, string, link.Turn) (*rulesv1.TurnOptions, error) {
	return &rulesv1.TurnOptions{Spells: []*rulesv1.SpellOption{{
		Spell: &rulesv1.Spell{Key: spellShield}, Slots: []*rulesv1.SlotChoice{{Level: 1, Free: 1}},
	}}}, nil
}

type vitalsFake struct{ VitalsKeeper }

func (vitalsFake) GetVitalsTx(context.Context, pgx.Tx, string, string) (*playv1.CharacterVitals, error) {
	return &playv1.CharacterVitals{}, nil
}

// quietDB is noRows that also answers a one-row read, with nothing.
type quietDB struct{ noRows }

func (quietDB) QueryRow(context.Context, string, ...any) pgx.Row { return quietRow{} }

type quietRow struct{}

func (quietRow) Scan(...any) error { return nil }

func windowFixture() (*Service, *combatTx) {
	q := playdb.New(quietDB{})
	return &Service{roster: reactionFake{}, vitals: vitalsFake{}, queries: q}, &combatTx{q: q}
}

func TestSpacePoolAPlayersWindowsAreMeasuredOverWhatTheySee(t *testing.T) {
	t.Parallel()
	cs, rider, reactor := unseenMount()
	user := "u"
	player := reactor
	player.UserID = &user
	attacker := spaceFighter("attacker", "medium", 9, 9)
	attacker.Side = "enemy"
	for _, tc := range []struct {
		reactor      playdb.Combatant
		wantFt       int32
		wantProtects int
	}{{reactor, 5, 1}, {player, 10, 0}} {
		s, c := windowFixture()
		cs[0].Side, cs[2] = "", tc.reactor
		dist, _, err := s.reactorSees(t.Context(), c, cs, tc.reactor, rider)
		if err != nil || dist != tc.wantFt {
			t.Errorf("reactorSees = %d ft (error %v), want %d", dist, err, tc.wantFt)
		}
		if dist, _, err = s.reactorKnows(t.Context(), c, cs, tc.reactor, rider); err != nil || dist != tc.wantFt {
			t.Errorf("reactorKnows = %d ft (error %v), want %d", dist, err, tc.wantFt)
		}
		specs, err := s.protectionWindows(t.Context(), c, cs, attacker, rider, "attack")
		if err != nil || len(specs) != tc.wantProtects {
			t.Errorf("protection windows = %v (error %v), want %d", specs, err, tc.wantProtects)
		}
	}
}

// The distance on a Shield window and the range of a feature's trigger are the player's.
func TestSpacePoolAPlayersShieldAndTriggerAreMeasuredOverWhatTheySee(t *testing.T) {
	t.Parallel()
	cs, rider, player := unseenMount()
	user := "u"
	player.UserID = &user
	cs[2] = player
	s, c := windowFixture()
	specs, err := s.hitWindows(t.Context(), c, cs, rider, player, "attack", false, false, 10, 10)
	if err != nil || len(specs) != 1 || specs[0].kind != reaction.Shield || specs[0].trigger.Distance != 10 {
		t.Errorf("hit windows = %+v (error %v), want a Shield at 10 ft", specs, err)
	}
	m := featureMoment{kind: rules.FeatureTriggerStartsTurn, mover: rider}
	if _, near := m.within(c.controllerPool(cs, player), player, 5); near {
		t.Error("the rider is within 5 ft of a player who does not see its mount")
	}
}
