package play

import (
	"slices"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// A corridor one square wide on row 5: a Large creature stored on (5, 5) holds (5, 5) and (6, 5).
func squeezeCorridor() grid.Terrain {
	g := grid.Grid{Columns: 12, Rows: 12}
	walls := grid.NewLayer(g)
	for col := range g.Columns {
		walls.Set(col, 4, true)
		walls.Set(col, 6, true)
	}
	return grid.Terrain{Grid: g, Walls: walls}
}

func TestSpaceSqueezeIsReadFromTheRow(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 5, 5)
	ogre.SpaceOff = space.Stored(squeezeCorridor(), grid.SizeLarge, grid.Square{Col: 5, Row: 5}, false)
	rider := spaceFighter("rider", "medium", 5, 5)
	rider.MountedOnID, rider.SpaceOff = &ogre.ID, ogre.SpaceOff
	held := []grid.Square{{Col: 5, Row: 5}, {Col: 6, Row: 5}}
	moved := spaceFighter("ogre", "large", 6, 5)
	moved.SpaceOff = ogre.SpaceOff // worked out for (5, 5): on another square it says nothing
	huge := ogre
	huge.Size = "huge"
	cs := []playdb.Combatant{ogre, rider}
	for name, tc := range map[string]struct {
		got  grid.Space
		want int
	}{
		"this square":      {spaceOf(cs, ogre), 2},
		"the rider":        {spaceOf(cs, rider), 2},
		"seen":             {spreadOf(cs, ogre, false), 2},
		"the rider seen":   {spreadOf(cs, rider, false), 2},
		"another square":   {spaceOf(cs, moved), 4},
		"another side":     {spaceOf([]playdb.Combatant{huge}, huge), 9},
		"moved in the get": {spaceOf(cs, ogre).MoveTo(grid.Square{Col: 6, Row: 5}), 4},
	} {
		if n := len(tc.got.Squares()); n != tc.want {
			t.Errorf("%s: %d squares, want %d", name, n, tc.want)
		}
	}
	if got := spaceOf(cs, ogre).Squares(); !slices.Equal(got, held) {
		t.Errorf("held = %v, want %v", got, held)
	}
}

// The sun shines on every square of the whole space, walls included.
func TestSpaceSqueezeLeavesSunlightWhole(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 5, 5)
	ogre.SpaceOff = space.Stored(squeezeCorridor(), grid.SizeLarge, grid.Square{Col: 5, Row: 5}, false)
	sun := sunlight{on: true, squaresOnly: true, squares: map[grid.Square]bool{{Col: 5, Row: 6}: true}, cs: []playdb.Combatant{ogre}}
	if !sun.lit(ogre) {
		t.Error("the sun on a wall square of the ogre's space does not light it")
	}
}

// The facts of a squeezing creature make the sources, and the sources their sentences.
func TestSpaceSqueezeMakesTheSourcesAndSentences(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 5, 5)
	ogre.SpaceOff = space.Stored(squeezeCorridor(), grid.SizeLarge, grid.Square{Col: 5, Row: 5}, false)
	facts := creatureFacts(ogre, nil, link.Traits{})
	if !facts.Squeezed {
		t.Fatal("creatureFacts does not say the ogre squeezes")
	}
	ctx := advantage.TextContext{Self: true, Target: "Ogro"}
	words := func(sources []combat.Source) []string {
		var out []string
		for _, src := range sources {
			out = append(out, ctx.Sentence(src))
		}
		return out
	}
	other := combat.Creature{}
	for name, tc := range map[string]struct {
		got  []combat.Source
		want string
	}{
		"its attack": {combat.AttackMode(combat.AttackScene{Attacker: facts, Target: other}).Sources, "Espremido: desvantagem nos ataques"},
		"against it": {combat.AttackMode(combat.AttackScene{Attacker: other, Target: facts}).Sources, "Alvo espremido: vantagem"},
		"its save":   {combat.SaveMode(combat.SaveScene{Creature: facts, Ability: "dex"}), "Espremido: desvantagem em testes de resistência de Destreza"},
	} {
		if got := words(tc.got); !slices.Contains(got, tc.want) {
			t.Errorf("%s: sentences = %q, want %q", name, got, tc.want)
		}
	}
}

// A creature behind the wall of the squeezed space is measured and covered against the squares it holds.
func TestSpaceSqueezeMeasuresTheHeldSquares(t *testing.T) {
	t.Parallel()
	g := grid.Grid{Columns: 12, Rows: 12}
	walls := grid.NewLayer(g)
	walls.Set(6, 5, true)
	walls.Set(6, 6, true)
	terrain := grid.Terrain{Grid: g, Walls: walls}
	ogre := spaceFighter("ogre", "large", 5, 5)
	foe := spaceFighter("foe", "medium", 8, 5)
	cs := []playdb.Combatant{ogre, foe}
	whole, _ := distanceFt(cs, foe, ogre)
	cs[0].SpaceOff = space.Stored(terrain, grid.SizeLarge, grid.Square{Col: 5, Row: 5}, false)
	held, _ := distanceFt(cs, foe, cs[0])
	if whole != 10 || held != 15 {
		t.Errorf("distance = %d whole and %d squeezed, want 10 and 15", whole, held)
	}
	if got := coverAgainst(terrain, foe, cs[0], cs).degree; got != grid.CoverTotal {
		t.Errorf("cover of the squeezed ogre behind the wall = %v, want total", got)
	}
}

// A rider carries its mount's squeeze, veiled while the master hides the mount; its own hiding veils nothing.
func TestSpaceSqueezeOfARiderIsVeiledByAHiddenMount(t *testing.T) {
	t.Parallel()
	ogre := spaceFighter("ogre", "large", 5, 5)
	rider := spaceFighter("rider", "medium", 5, 5)
	rider.MountedOnID = &ogre.ID
	for name, hidden := range map[string]bool{"hidden mount": true, "shown mount": false} {
		m := ogre
		m.Hidden = hidden
		got := standing([]playdb.Combatant{m, rider}, squeezeCorridor())
		if !squeezes(got[1]) || space.Veiled(got[1].SpaceOff) != hidden {
			t.Errorf("%s: rider squeezes %v veiled %v, want true and %v", name, squeezes(got[1]), space.Veiled(got[1].SpaceOff), hidden)
		}
		if !squeezes(got[0]) || space.Veiled(got[0].SpaceOff) {
			t.Errorf("%s: mount squeezes %v veiled %v, want true and false", name, squeezes(got[0]), space.Veiled(got[0].SpaceOff))
		}
	}
}

// squeezePair is a rider squeezed with its mount and another creature squeezed on its own, the rider veiled or not.
func squeezePair(veiled bool) (mount, rider, other playdb.Combatant) {
	mount = spaceFighter("mount", "large", 5, 5)
	rider = spaceFighter("rider", "medium", 5, 5)
	rider.MountedOnID = &mount.ID
	rider.SpaceOff = space.Stored(squeezeCorridor(), grid.SizeLarge, grid.Square{Col: 5, Row: 5}, veiled)
	other = spaceFighter("other", "large", 8, 5)
	other.SpaceOff = space.Stored(squeezeCorridor(), grid.SizeLarge, grid.Square{Col: 8, Row: 5}, false)
	return mount, rider, other
}

// Each squeeze is veiled by its own creature: the roller's sources by the roller, the target's by the target.
func TestSpaceSqueezeSourcesAreVeiledByRole(t *testing.T) {
	t.Parallel()
	attack := combat.Source{Kind: combat.SourceSqueezed}
	save := combat.Source{Kind: combat.SourceSqueezedSave}
	against := combat.Source{Kind: combat.SourceSqueezedTarget}
	_, rider, other := squeezePair(true)
	_, shown, _ := squeezePair(false)
	for name, tc := range map[string]struct {
		cs                    []playdb.Combatant
		unseen                map[string]bool
		attack, save, against bool
	}{
		"a veiled roller":           {cs: []playdb.Combatant{rider, other}, attack: true, save: true},
		"a veiled target":           {cs: []playdb.Combatant{other, rider}, against: true},
		"a veiled creature alone":   {cs: []playdb.Combatant{rider}, attack: true, save: true, against: true},
		"nothing veiled":            {cs: []playdb.Combatant{shown, other}},
		"a mount unseen in the fog": {cs: []playdb.Combatant{shown, other}, unseen: map[string]bool{"mount": true}, attack: true, save: true},
		"a target on an unseen one": {cs: []playdb.Combatant{other, shown}, unseen: map[string]bool{"mount": true}, against: true},
	} {
		hide := combatViewer{unseen: tc.unseen}.hidesSource(nil, tc.cs...)
		if a, s, x := hide(attack), hide(save), hide(against); a != tc.attack || s != tc.save || x != tc.against {
			t.Errorf("%s: hides attack %v save %v target %v, want %v %v %v", name, a, s, x, tc.attack, tc.save, tc.against)
		}
	}
	if h := (combatViewer{master: true}).hidesSource(nil, rider); h != nil {
		t.Error("the master has sources hidden")
	}
	own := hiddenToRoller(nil, rider, nil)
	if !own(attack) || !own(save) || hiddenToRoller(nil, shown, nil)(attack) {
		t.Error("hiddenToRoller does not follow the roller's veil")
	}
	if !hiddenToRoller(nil, shown, map[string]bool{"mount": true})(attack) {
		t.Error("a mount unseen in the fog does not veil the rider's squeeze")
	}
}

// In the list of targets the squeeze of a veiled rider reads as any hidden source, counts in the mode, and leaves the
// sentence of a squeezing creature the viewer sees.
func TestSpaceSqueezeOfAVeiledRiderReadsAsAHiddenSource(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		veiled bool
		unseen map[string]bool
		want   string
	}{
		"the mount hidden":            {veiled: true, unseen: map[string]bool{"mount": true}, want: "Outra fonte: desvantagem"},
		"the mount unseen in the fog": {unseen: map[string]bool{"mount": true}, want: "Outra fonte: desvantagem"},
		"the mount seen":              {want: "Espremido: desvantagem nos ataques"},
	} {
		mount, rider, other := squeezePair(tc.veiled)
		other.GridCol = rider.GridCol // within reach, whatever the walls
		other.SpaceOff = space.Stored(squeezeCorridor(), grid.SizeLarge, grid.Square{Col: 5, Row: 5}, false)
		f := modeFacts{cs: []playdb.Combatant{mount, rider, other}}
		got := f.attackMode(rider, other, link.Traits{}, attackShape{Melee: true, Weapon: true, RangeFt: 5, MeleeReachFt: 5}, true,
			combatViewer{unseen: tc.unseen}, func(k string) string { return k })
		var texts []string
		for _, s := range got.Shown {
			texts = append(texts, s.GetTextPt())
		}
		if !slices.Equal(texts, []string{tc.want, "Alvo espremido: vantagem"}) || got.Mode != combat.ModeNormal {
			t.Errorf("%s: sources %q mode %v, want %q and the target's, normal", name, texts, got.Mode, tc.want)
		}
	}
}
