package play

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Find Traps (#1485). SRD 5.1, Find Traps (2nd level, 1 action, 120 feet, instantaneous): the caster senses that a
// trap is present within range and in its line of sight, does not learn where it is, and learns the general nature of
// the danger each trap poses. The app answers two facts and nothing else: whether a trap is sensed, and the names of
// the danger (the damage types and the conditions of the sensed traps' effects, each once, in the order of the SRD's
// own lists). These tests need the database (MEURPG_TEST_DATABASE_URL). The caster is Silvia, a ranger of level 5
// (two 2nd-level slots) with Find Traps; the master's traps carry names with "Zq" so that a leak is found by name.
// A square is 5 ft, and the map's distances along a row or a column are exact.

const (
	findTraps = "spell:find-traps"
	// The names of the master's traps, which no player may read.
	nameFirstPit  = "Fosso Zq-Um"
	nameSecondPit = "Fosso Zq-Dois"
	nameStatue    = "Estatua Zq-Fogo"
	nameNeedle    = "Agulha Zq-Veneno"
	nameDisarmed  = "Laco Zq-Desarmado"
)

// corridor is where the traps and the caster stand: the caster at one end of a row, a pit 40 ft ahead in a clear line, a second pit
// nearer on the same row, a fire-breathing statue 60 ft away behind a wall, a poison needle 150 ft away in a clear line (-1 column: none), and
// a disarmed trap 30 ft away.
type senseCorridor struct {
	g                               grid.Grid
	caster, pit, pit2, wall, statue grid.Square
	needle, disarmed                grid.Square
	hasNeedle                       bool
	nearEdgePit, outsideEdgePit     grid.Square // a pit 120 ft away and one 125 ft away
	door                            grid.Square // between the caster and the pit
}

var (
	// wideCorridor is a map of 60 x 16 squares (3000 x 800 px): the caster at (20, 8), the pit at (28, 8) (40 ft), the second pit at (24, 10)
	// (about 20.6 ft), the wall at (14, 8) and the statue at (8, 8) (60 ft), the needle at (50, 8) (150 ft), the disarmed trap at (20, 2) (30 ft).
	wideCorridor = senseCorridor{
		g: grid.Grid{Columns: 60, Rows: 16}, caster: sqAt(20, 8), pit: sqAt(28, 8), pit2: sqAt(24, 10), wall: sqAt(14, 8), statue: sqAt(8, 8),
		needle: sqAt(50, 8), hasNeedle: true, disarmed: sqAt(20, 2), nearEdgePit: sqAt(44, 8), outsideEdgePit: sqAt(45, 8), door: sqAt(24, 8),
	}
	// caveCorridor is the cave's map (24 x 16 squares): row 7 is open from column 0 to 18 in the combat's own terrain. The caster at (1, 7),
	// the pit at (9, 7) (40 ft), the second pit at (5, 7) (20 ft), the wall at (11, 7) and the statue at (13, 7) (60 ft), the disarmed trap at (1, 1) (30 ft).
	caveCorridor = senseCorridor{
		g: caveGridSize, caster: sqAt(1, 7), pit: sqAt(9, 7), pit2: sqAt(5, 7), wall: sqAt(11, 7), statue: sqAt(13, 7), disarmed: sqAt(1, 1),
	}
)

func sqAt(col, row int) grid.Square { return grid.Square{Col: col, Row: row} }

// bpOf is a square's center in basis points on the grid.
func bpOf(g grid.Grid, s grid.Square) (x, y int32) {
	xBP, yBP := g.CenterOf(s)
	return int32(xBP), int32(yBP) //nolint:gosec // G115: at most 10000
}

// senseRig is the cave rig with the ranger Silvia (Ana's) in the place of the wizard, a corridor on its map and the traps of the master.
type senseRig struct {
	*trapRig
	l senseCorridor
}

// corridorTraps are the traps of a rig's corridor.
type corridorTraps struct {
	pit, pit2, statue, needle, disarmed *mapsv1.MapPoint
}

// newSenseRig is the party of Toren (a fighter, Caio's), Silvia (a ranger of level 5, Ana's, a.pens) and Brisa (a cleric, Bia's) on the cave's map
// (or, for the wide corridor, a map of 60 columns that is the session's current map), with the corridor's wall painted.
func newSenseRig(t *testing.T, l senseCorridor) *senseRig {
	t.Helper()
	c := newCaveFrom(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Silvia", "class:ranger", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, nil, nil,
			[]string{findTraps}, []string{findTraps})
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil,
			[]string{cureWounds})
	})
	r := &senseRig{trapRig: newTrapRigOn(t, c), l: l}
	if l.g != caveGridSize {
		r.mapID = r.h.newMapOf(r.campaignID, l.g.Columns, l.g.Columns*50, l.g.Rows*50)
		if _, err := r.master.play.SetCurrentMap(t.Context(), connect.NewRequest(&playv1.SetCurrentMapRequest{CampaignId: r.campaignID, MapId: r.mapID})); err != nil {
			t.Fatalf("SetCurrentMap() error = %v", err)
		}
	}
	r.paint(t, mapsv1.MapLayer_MAP_LAYER_WALL, 1, l.wall)
	c.terrain.addWalls(l.wall) // the combat's own terrain source (a fake in these tests) holds the same wall
	return r
}

// paint paints squares of a layer of the map as the master.
func (r *senseRig) paint(t *testing.T, layer mapsv1.MapLayer, value int32, squares ...grid.Square) {
	t.Helper()
	req := &mapsv1.PaintMapCellsRequest{CampaignId: r.campaignID, MapId: r.mapID, Layer: layer, Value: value}
	for _, s := range squares {
		req.Squares = append(req.Squares, &mapsv1.MapSquare{Col: int32(s.Col), Row: int32(s.Row)}) //nolint:gosec // G115: a small grid
	}
	if _, err := r.mc(r.master).PaintMapCells(t.Context(), connect.NewRequest(req)); err != nil {
		t.Fatalf("PaintMapCells(layer %v) error = %v", layer, err)
	}
}

// fog sets the map's fog and base light as the master.
func (r *senseRig) fog(t *testing.T, light mapsv1.LightLevel) {
	t.Helper()
	if _, err := r.mc(r.master).SetMapFog(t.Context(), connect.NewRequest(&mapsv1.SetMapFogRequest{
		CampaignId: r.campaignID, MapId: r.mapID, FogEnabled: proto.Bool(true), BaseLight: &light,
	})); err != nil {
		t.Fatalf("SetMapFog() error = %v", err)
	}
}

// trapAt creates an armed trap of the master's on a square, with the effect, its name and no notice DC (a search is the only
// way a character finds it).
func (r *senseRig) trapAt(t *testing.T, name string, s grid.Square, effect *rulesv1.TrapEffect) *mapsv1.MapPoint {
	t.Helper()
	x, y := bpOf(r.l.g, s)
	res, err := r.mc(r.master).CreateMapPoint(t.Context(), connect.NewRequest(&mapsv1.CreateMapPointRequest{
		CampaignId: r.campaignID, MapId: r.mapID, Kind: mapsv1.MapPointKind_MAP_POINT_KIND_TRAP, Name: name, XBp: x, YBp: y,
		Trap: &mapsv1.TrapSpec{FindDc: 15, AreaSize: 1, Trigger: rulesv1.TrapTrigger_TRAP_TRIGGER_ENTER, Effect: effect},
	}))
	if err != nil {
		t.Fatalf("CreateMapPoint(%s) error = %v", name, err)
	}
	return res.Msg.GetPoint()
}

func damage(dice, key string) *rulesv1.TrapDamage {
	return &rulesv1.TrapDamage{Dice: dice, DamageTypeKey: key}
}

func condition(key string) *rulesv1.TrapCondition { return &rulesv1.TrapCondition{ConditionKey: key} }

// pitEffect is a mechanical pit: a fall (bludgeoning damage that always lands) and the prone condition.
func pitEffect() *rulesv1.TrapEffect {
	return &rulesv1.TrapEffect{
		Damage:     []*rulesv1.TrapDamage{damage("2d6", "damage-type:bludgeoning")},
		Conditions: []*rulesv1.TrapCondition{condition("condition:prone")},
	}
}

// statueEffect is a fire-breathing statue: a saving throw with fire damage on a failure.
func statueEffect() *rulesv1.TrapEffect {
	return &rulesv1.TrapEffect{Save: &rulesv1.TrapSaveEffect{
		Ability: rulesv1.Ability_ABILITY_DEXTERITY, Dc: 15, AppliesTo: rulesv1.TrapSaveApplies_TRAP_SAVE_APPLIES_CAUGHT,
		OnFail: &rulesv1.TrapOnFail{Damage: []*rulesv1.TrapDamage{damage("2d10", "damage-type:fire")}}, OnPass: rulesv1.TrapPassOutcome_TRAP_PASS_OUTCOME_HALF,
	}}
}

// needleEffect is a poison needle: a flat 1 poison damage.
func needleEffect() *rulesv1.TrapEffect {
	return &rulesv1.TrapEffect{Damage: []*rulesv1.TrapDamage{damage("1", "damage-type:poison")}}
}

// traps puts the corridor's traps on the map: the pit and the second pit (when withPit2), the statue behind the wall, the needle
// out of range and a disarmed trap in range with a danger of its own (thunder and stunned).
func (r *senseRig) traps(t *testing.T, withPit2 bool) corridorTraps {
	t.Helper()
	var ts corridorTraps
	ts.pit = r.trapAt(t, nameFirstPit, r.l.pit, pitEffect())
	if withPit2 {
		ts.pit2 = r.trapAt(t, nameSecondPit, r.l.pit2, pitEffect())
	}
	ts.statue = r.trapAt(t, nameStatue, r.l.statue, statueEffect())
	if r.l.hasNeedle {
		ts.needle = r.trapAt(t, nameNeedle, r.l.needle, needleEffect())
	}
	ts.disarmed = r.trapAt(t, nameDisarmed, r.l.disarmed, &rulesv1.TrapEffect{
		Damage: []*rulesv1.TrapDamage{damage("1d8", "damage-type:thunder")}, Conditions: []*rulesv1.TrapCondition{condition("condition:stunned")},
	})
	if _, err := r.mc(r.master).DisarmTrap(t.Context(), connect.NewRequest(&mapsv1.DisarmTrapRequest{CampaignId: r.campaignID, MapId: r.mapID, PointId: ts.disarmed.GetId()})); err != nil {
		t.Fatalf("DisarmTrap() error = %v", err)
	}
	return ts
}

// placeCaster puts Silvia's token on the corridor's caster square, as the master.
func (r *senseRig) placeCaster(t *testing.T) {
	t.Helper()
	x, y := bpOf(r.l.g, r.l.caster)
	if _, err := r.mc(r.master).PlaceMapToken(t.Context(), connect.NewRequest(&mapsv1.PlaceMapTokenRequest{
		CampaignId: r.campaignID, MapId: r.mapID, CharacterId: r.pens.GetId(), XBp: x, YBp: y,
	})); err != nil {
		t.Fatalf("PlaceMapToken() error = %v", err)
	}
}

// senseRead is what the caster's player reads of a cast: see the seams.
type senseRead struct {
	answered, sensed bool
	names            []string
}

// castOutside casts Find Traps with the 2nd-level slot outside a combat as Silvia's player; the edits change the request.
func (r *senseRig) castOutside(t *testing.T, edit ...func(*playv1.CastSpellOutsideCombatRequest)) *playv1.OutsideCast {
	t.Helper()
	return r.mustCastOut(t, r.ana, r.pens, findTraps, slotOfLevel(2), false, nil, edit...).GetCast()
}

// readOutside casts outside a combat and reads the answer.
func (r *senseRig) readOutside(t *testing.T) senseRead {
	t.Helper()
	answered, sensed, names := seamOutsideSense(t, r.castOutside(t))
	return senseRead{answered, sensed, names}
}

// wantSense checks a read: an answer, whether a trap is sensed, and the names of the danger in this order.
func (g senseRead) wantSense(t *testing.T, what string, sensed bool, names []string) {
	t.Helper()
	if !g.answered || g.sensed != sensed || !sameNames(g.names, names) {
		t.Errorf("%s: answered %v, sensed %v, names %q; want an answer, sensed %v, names %q", what, g.answered, g.sensed, g.names, sensed, names)
	}
}

// sameNames compares two lists of names in order, ignoring the case of the first letter (the damage types' names are written
// in lower case and the conditions' in upper case on the master's read).
func sameNames(got, want []string) bool {
	return len(got) == len(want) && slices.EqualFunc(got, want, strings.EqualFold)
}

// srdOrder is the keys of an SRD list in the order of the data file.
func srdOrder(t *testing.T, file string) []string {
	t.Helper()
	raw, err := os.ReadFile("../rules/srd51/data/" + file)
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	var list []struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	out := make([]string, len(list))
	for i, e := range list {
		out[i] = e.Key
	}
	return out
}

// effectDamages are the damage parts of an effect that the danger names read: the attack's, the damage that always lands and
// the damage of a failed save.
func effectDamages(e *rulesv1.TrapEffect) []*rulesv1.TrapDamage {
	out := slices.Clone(e.GetDamage())
	if d := e.GetAttack().GetDamage(); d != nil {
		out = append(out, d)
	}
	return append(out, e.GetSave().GetOnFail().GetDamage()...)
}

// effectConditions are the conditions of an effect: the ones everyone caught takes and the one of a failed save.
func effectConditions(e *rulesv1.TrapEffect) []*rulesv1.TrapCondition {
	out := slices.Clone(e.GetConditions())
	if c := e.GetSave().GetOnFail().GetCondition(); c != nil {
		out = append(out, c)
	}
	return out
}

// orderedNames are the Portuguese names, by key, in the order of the SRD list the file holds.
func orderedNames(t *testing.T, file string, names map[string]string) []string {
	t.Helper()
	var out []string
	for _, key := range srdOrder(t, file) {
		if pt, ok := names[key]; ok {
			out = append(out, pt)
		}
	}
	if len(out) != len(names) {
		t.Fatalf("the keys %v are not all in %s", names, file)
	}
	return out
}

// dangerNames are the names of the danger of the traps, as the rule orders them: the damage types of their effects each once in the
// order of the SRD's list of damage types, then the conditions each once in the order of its list of conditions. The Portuguese
// names are the master's own read of the traps, never the cast's.
func (r *senseRig) dangerNames(t *testing.T, points ...*mapsv1.MapPoint) []string {
	t.Helper()
	damages, conditions := map[string]string{}, map[string]string{}
	for _, p := range points {
		e := r.point(t, r.master, p.GetId()).GetTrap().GetEffect()
		for _, d := range effectDamages(e) {
			damages[d.GetDamageTypeKey()] = d.GetDamageTypePt()
		}
		for _, c := range effectConditions(e) {
			conditions[c.GetConditionKey()] = c.GetConditionPt()
		}
	}
	for _, named := range []map[string]string{damages, conditions} {
		for key, pt := range named {
			if pt == "" {
				t.Fatalf("the master reads no Portuguese name for %s", key)
			}
		}
	}
	return slices.Concat(orderedNames(t, "damage-types.json", damages), orderedNames(t, "conditions.json", conditions))
}

// TestST1485_OutsideCastAsksNoCreatureAndSpendsTheSlot is a contrast: outside a combat a narrated spell needs no target,
// so the cast with none is accepted today and must stay so, and it spends the slot of the cast.
func TestST1485_OutsideCastAsksNoCreatureAndSpendsTheSlot(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.placeCaster(t)
	r.castOutside(t)
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d, want 1", got)
	}
}

// TestST1485_OutsideACreatureNamedIsRefused: Find Traps targets no creature, so naming one is refused and spends nothing.
// The rule: SRD 5.1, the spell is cast on no creature ("the caster senses that a trap is present").
func TestST1485_OutsideACreatureNamedIsRefused(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.placeCaster(t)
	_, err := r.castOut(t, r.ana, r.pens, findTraps, slotOfLevel(2), false, []*charactersv1.Character{r.toren})
	wantCode(t, "a creature named for Find Traps", err, connect.CodeInvalidArgument)
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 0 {
		t.Errorf("slots of level 2 used = %d after a refused cast, want 0", got)
	}
}

// TestST1485_OutsideTheCasterSensesThePresenceAndTheNature: a ranger stands at one end of a corridor on a map with a wall layer and
// no fog. A pit (bludgeoning damage and prone) is 40 ft ahead in clear line, a statue (fire) 60 ft away behind a wall, a poison
// needle 150 ft away and a disarmed trap (thunder and stunned) 30 ft away. The cast answers "presence" with the names of the
// pit's danger and no other: the statue is hidden by the wall, the needle is out of range, the disarmed trap is no trap to sense.
func TestST1485_OutsideTheCasterSensesThePresenceAndTheNature(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	ts := r.traps(t, false)
	r.placeCaster(t)
	r.readOutside(t).wantSense(t, "the corridor", true, r.dangerNames(t, ts.pit))
}

// TestST1485_OutsideTheFogAndTheLightChangeNothing: the same cast on the same map with the fog on answers the same, bright or dark: the
// spell asks for a line of sight, not for light, and the sight is built from the walls with or without the fog.
func TestST1485_OutsideTheFogAndTheLightChangeNothing(t *testing.T) {
	t.Parallel()
	for name, light := range map[string]mapsv1.LightLevel{"fog on, bright": mapsv1.LightLevel_LIGHT_LEVEL_BRIGHT, "fog on, dark": mapsv1.LightLevel_LIGHT_LEVEL_DARK} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newSenseRig(t, wideCorridor)
			ts := r.traps(t, false)
			r.fog(t, light)
			r.placeCaster(t)
			r.readOutside(t).wantSense(t, name, true, r.dangerNames(t, ts.pit))
		})
	}
}

// TestST1485_OutsideTwoPitsReadAsOne: the answer carries no count, so a second pit of the same danger in sight gives the same
// answer as one pit, and the danger is named once.
func TestST1485_OutsideTwoPitsReadAsOne(t *testing.T) {
	t.Parallel()
	one := newSenseRig(t, wideCorridor)
	ts := one.traps(t, false)
	one.placeCaster(t)
	two := newSenseRig(t, wideCorridor)
	both := two.traps(t, true)
	two.placeCaster(t)
	wantOne, wantTwo := one.dangerNames(t, ts.pit), two.dangerNames(t, both.pit, both.pit2)
	first, second := one.readOutside(t), two.readOutside(t)
	first.wantSense(t, "one pit", true, wantOne)
	second.wantSense(t, "two pits", true, wantTwo)
	if first.answered != second.answered || first.sensed != second.sensed || !slices.Equal(first.names, second.names) {
		t.Errorf("one pit read %+v, two pits read %+v; want the same answer", first, second)
	}
}

// TestST1485_OutsideTheNamesFollowTheSRDListsNotTheTraps: the names come in the order of the SRD's own lists of damage types and of
// conditions, never the order of the traps, their distance or their creation. The near trap is poison and prone, the far one
// bludgeoning and poisoned: by distance poison comes first and prone before poisoned; by the SRD lists bludgeoning, poison, poisoned,
// prone. Two worlds create the traps in opposite orders and read the same.
func TestST1485_OutsideTheNamesFollowTheSRDListsNotTheTraps(t *testing.T) {
	t.Parallel()
	near := &rulesv1.TrapEffect{Damage: []*rulesv1.TrapDamage{damage("1", "damage-type:poison")}, Conditions: []*rulesv1.TrapCondition{condition("condition:prone")}}
	far := &rulesv1.TrapEffect{Damage: []*rulesv1.TrapDamage{damage("1d6", "damage-type:bludgeoning")}, Conditions: []*rulesv1.TrapCondition{condition("condition:poisoned")}}
	for name, nearFirst := range map[string]bool{"the near trap made first": true, "the far trap made first": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newSenseRig(t, wideCorridor)
			var a, b *mapsv1.MapPoint
			if nearFirst {
				a = r.trapAt(t, nameFirstPit, r.l.pit2, near)
				b = r.trapAt(t, nameSecondPit, r.l.pit, far)
			} else {
				b = r.trapAt(t, nameSecondPit, r.l.pit, far)
				a = r.trapAt(t, nameFirstPit, r.l.pit2, near)
			}
			r.placeCaster(t)
			want := r.dangerNames(t, a, b)
			if len(want) != 4 {
				t.Fatalf("the expected names are %q, want four", want)
			}
			r.readOutside(t).wantSense(t, name, true, want)
		})
	}
}

// TestST1485_OutsideNothingInSightSaysNone: with every trap hidden by the wall, out of range or disarmed, the answer is "none"
// with the same fields set as the answer of a presence: an answer, not sensed, no names.
func TestST1485_OutsideNothingInSightSaysNone(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.trapAt(t, nameStatue, r.l.statue, statueEffect())
	r.trapAt(t, nameNeedle, r.l.needle, needleEffect())
	gone := r.trapAt(t, nameDisarmed, r.l.disarmed, pitEffect())
	if _, err := r.mc(r.master).DisarmTrap(t.Context(), connect.NewRequest(&mapsv1.DisarmTrapRequest{CampaignId: r.campaignID, MapId: r.mapID, PointId: gone.GetId()})); err != nil {
		t.Fatalf("DisarmTrap() error = %v", err)
	}
	r.placeCaster(t)
	r.readOutside(t).wantSense(t, "no trap in sight", false, nil)
}

// TestST1485_OutsideEveryPartOfTheEffectNamesItsDanger: the nature of the danger is read from every part of a trap's effect: an attack's
// damage, the damage that always lands, the conditions given to everyone, and the damage and the condition of a failed save.
func TestST1485_OutsideEveryPartOfTheEffectNamesItsDanger(t *testing.T) {
	t.Parallel()
	for name, effect := range map[string]*rulesv1.TrapEffect{
		"an attack":                {Attack: &rulesv1.TrapAttack{Bonus: 5, Count: 1, Damage: damage("1d4", "damage-type:piercing")}},
		"damage that always lands": {Damage: []*rulesv1.TrapDamage{damage("2d6", "damage-type:slashing")}},
		"conditions":               {Conditions: []*rulesv1.TrapCondition{condition("condition:restrained"), condition("condition:blinded")}},
		"a save with damage and a condition on a failure": {Save: &rulesv1.TrapSaveEffect{
			Ability: rulesv1.Ability_ABILITY_CONSTITUTION, Dc: 13, AppliesTo: rulesv1.TrapSaveApplies_TRAP_SAVE_APPLIES_CAUGHT, OnPass: rulesv1.TrapPassOutcome_TRAP_PASS_OUTCOME_NONE,
			OnFail: &rulesv1.TrapOnFail{Damage: []*rulesv1.TrapDamage{damage("2d4", "damage-type:acid")}, Condition: condition("condition:poisoned")},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newSenseRig(t, wideCorridor)
			p := r.trapAt(t, nameFirstPit, r.l.pit, effect)
			r.placeCaster(t)
			want := r.dangerNames(t, p)
			if len(want) == 0 {
				t.Fatalf("the expected names of %s are none", name)
			}
			r.readOutside(t).wantSense(t, name, true, want)
		})
	}
}

// TestST1485_OutsideATrapWithNoStructuredEffectNamesNothing: a sensed trap with no structured effect ("so descricao") adds no name,
// and the answer says only that a trap is there.
func TestST1485_OutsideATrapWithNoStructuredEffectNamesNothing(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.trapAt(t, nameFirstPit, r.l.pit, &rulesv1.TrapEffect{})
	r.placeCaster(t)
	r.readOutside(t).wantSense(t, "a trap with no effect", true, nil)
}

// TestST1485_OutsideTheRangeIsOneHundredTwentyFeet: a trap whose square is 24 squares (120 ft) from the caster is within range, one 25
// squares (125 ft) away is not.
func TestST1485_OutsideTheRangeIsOneHundredTwentyFeet(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		at   func(senseCorridor) grid.Square
		want bool
	}{
		"120 ft": {func(l senseCorridor) grid.Square { return l.nearEdgePit }, true},
		"125 ft": {func(l senseCorridor) grid.Square { return l.outsideEdgePit }, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newSenseRig(t, wideCorridor)
			p := r.trapAt(t, nameFirstPit, tc.at(r.l), pitEffect())
			r.placeCaster(t)
			var want []string
			if tc.want {
				want = r.dangerNames(t, p)
			}
			r.readOutside(t).wantSense(t, name, tc.want, want)
		})
	}
}

// TestST1485_OutsideADoorBlocksTheLineWhenClosed: the sight is blocked by walls and by closed doors, not by an open one.
func TestST1485_OutsideADoorBlocksTheLineWhenClosed(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		door mapsv1.DoorState
		want bool
	}{
		"a closed door": {mapsv1.DoorState_DOOR_STATE_CLOSED, false},
		"an open door":  {mapsv1.DoorState_DOOR_STATE_OPEN, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newSenseRig(t, wideCorridor)
			p := r.trapAt(t, nameFirstPit, r.l.pit, pitEffect())
			r.paint(t, mapsv1.MapLayer_MAP_LAYER_DOORS, int32(tc.door), r.l.door)
			r.placeCaster(t)
			var want []string
			if tc.want {
				want = r.dangerNames(t, p)
			}
			r.readOutside(t).wantSense(t, name, tc.want, want)
		})
	}
}

// TestST1485_OutsideACasterOnNoMapGetsNoAnswer: a character with no token on the session's map casts, the cast is accepted and spends
// its slot, and it carries no answer: the master narrates it, as the search is refused there.
func TestST1485_OutsideACasterOnNoMapGetsNoAnswer(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.traps(t, false)
	cast := r.castOutside(t)
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d, want 1", got)
	}
	if answered, _, _ := seamOutsideSense(t, cast); answered {
		t.Errorf("the cast of a caster on no map carries an answer, want none")
	}
}

// TestST1485_OutsideARetryOfTheKeyGivesTheSameAnswer: the same key again returns the answer the first cast gave, and spends one slot.
func TestST1485_OutsideARetryOfTheKeyGivesTheSameAnswer(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	ts := r.traps(t, false)
	r.placeCaster(t)
	key := newKey()
	withKey := func(q *playv1.CastSpellOutsideCombatRequest) { q.IdempotencyKey = key }
	first, again := r.castOutside(t, withKey), r.castOutside(t, withKey)
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d after the cast and its retry, want 1", got)
	}
	want := r.dangerNames(t, ts.pit)
	for what, cast := range map[string]*playv1.OutsideCast{"the first cast": first, "the retry": again} {
		answered, sensed, names := seamOutsideSense(t, cast)
		(senseRead{answered, sensed, names}).wantSense(t, what, true, want)
	}
}

// leakProbe is what the other players and the master's silence are checked against: the names of the master's traps, their ids, the
// names of the pit's danger and the two sentences of the answer, none of which another player may read anywhere.
func (r *senseRig) leakProbe(t *testing.T, ts corridorTraps) []string {
	t.Helper()
	forbidden := []string{nameFirstPit, nameSecondPit, nameStatue, nameNeedle, nameDisarmed, "presença de uma armadilha", "nenhuma armadilha ao alcance"}
	for _, p := range []*mapsv1.MapPoint{ts.pit, ts.pit2, ts.statue, ts.needle, ts.disarmed} {
		if p != nil {
			forbidden = append(forbidden, p.GetId())
		}
	}
	return append(forbidden, r.dangerNames(t, ts.pit)...)
}

// wantNoLeak fails for each forbidden text a message carries.
func wantNoTrapText(t *testing.T, what string, forbidden []string, msg proto.Message) {
	t.Helper()
	text := strings.ToLower(protojson.Format(msg))
	for _, f := range forbidden {
		if strings.Contains(text, strings.ToLower(f)) {
			t.Errorf("%s carries %q, which no other player may read", what, f)
		}
	}
}

// TestST1485_OutsideNoOtherPlayerReadsTheTraps is a leak test, a contrast on main (it finds nothing there): after Silvia's cast another
// player's reads of the casts, of the map, of the live session and of the stream carry no name, id, count or danger of the master's
// traps; the cast reveals nothing on the map: the pit stays unknown to Silvia's player and unrevealed on the master's card.
func TestST1485_OutsideNoOtherPlayerReadsTheTraps(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	ts := r.traps(t, true)
	r.placeCaster(t)
	forbidden := r.leakProbe(t, ts)
	streams := map[string]heardBy{"Caio": listen(t, r.h, r.campaignID, r.caio.id, false), "Bia": listen(t, r.h, r.campaignID, r.bia.id, false)}
	r.castOutside(t)
	for name, u := range map[string]*user{"Caio": r.caio, "Bia": r.bia} {
		wantNoTrapText(t, name+"'s casts", forbidden, r.casts(t, u))
		wantNoTrapText(t, name+"'s map", forbidden, r.getMap(t, u))
		wantNoTrapText(t, name+"'s live session", forbidden, u.liveSession(t, r.campaignID))
		for _, ev := range streams[name].heard(t, r.h) {
			wantNoTrapText(t, name+"'s stream", forbidden, ev)
		}
	}
	r.wantKnows(t, "Silvia's player", r.ana, ts.pit.GetId(), false)
	if rev := r.revealedTo(t, ts.pit.GetId()); len(rev) != 0 {
		t.Errorf("the master's card says the pit is revealed to %v, want nobody: a cast reveals nothing", rev)
	}
}

// senseFight is a combat on the cave's map with Silvia on turn at the corridor's caster square, and the corridor's traps (the second
// pit too: the master's read counts two).
func senseFight(t *testing.T) (*senseRig, *playv1.Encounter, corridorTraps) {
	t.Helper()
	r := newSenseRig(t, caveCorridor)
	ts := r.traps(t, true)
	e := r.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: r.goblin.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Silvia": 20, "Toren": 10, "Brisa": 1}, reveal: []string{"Goblin"},
		at: map[string][2]int32{"Silvia": {int32(r.l.caster.Col), int32(r.l.caster.Row)}, "Toren": {0, 8}, "Brisa": {1, 8}, "Goblin": {18, 8}}, //nolint:gosec // G115: a small grid
	})
	return r, e, ts
}

// castInCombat casts Find Traps with the 2nd-level slot as u for Silvia, with no target.
func (r *senseRig) castInCombat(t *testing.T, u *user, e *playv1.Encounter) *playv1.CastSpellResponse {
	t.Helper()
	return r.mustCast(t, u, e, "Silvia", findTraps, slotOfLevel(2), nil, noCastRoll)
}

// TestST1485_CombatTheOptionsListOnlyTheCaster: in a combat the cast asks for no creature: the turn's options list the caster alone,
// take no creature and place no area. The rule: SRD 5.1, the spell has no target creature.
func TestST1485_CombatTheOptionsListOnlyTheCaster(t *testing.T) {
	t.Parallel()
	r, e, _ := senseFight(t)
	st := spellTargetsOf(r.mustOptions(t, r.ana, e, "Silvia"), findTraps)
	if st == nil || st.GetMaxTargets() != 0 || len(st.GetTargets()) != 1 {
		t.Fatalf("Find Traps targets = %v, want an entry that lists only the caster and takes no creature", st)
	}
	if st.GetPlacement() != playv1.AreaPlacement_AREA_PLACEMENT_UNSPECIFIED {
		t.Errorf("Find Traps is placed on the map: %v", st.GetPlacement())
	}
}

// TestST1485_CombatACastWithNoTargetSpendsTheSlotAndTheAction: the cast is accepted with no creature named, spends the slot and the
// action, and lists no creature but the caster.
func TestST1485_CombatACastWithNoTargetSpendsTheSlotAndTheAction(t *testing.T) {
	t.Parallel()
	r, e, _ := senseFight(t)
	res := r.castInCombat(t, r.ana, e)
	if !byLabel(t, res.GetEncounter(), "Silvia").GetActionUsed() {
		t.Error("the action is not spent")
	}
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d, want 1", got)
	}
	for _, tg := range res.GetCast().GetTargets() {
		if tg.GetCombatantId() != r.id(t, "Silvia") {
			t.Errorf("the cast lists %q, want no creature but the caster", tg.GetCombatantId())
		}
	}
}

// TestST1485_CombatACreatureNamedIsRefused: naming a creature is refused with the reason that the spell reaches the caster alone,
// and spends nothing.
func TestST1485_CombatACreatureNamedIsRefused(t *testing.T) {
	t.Parallel()
	r, e, _ := senseFight(t)
	_, err := r.cast(t, r.ana, e, "Silvia", findTraps, slotOfLevel(2), r.at(t, "Goblin"), noCastRoll)
	wantCode(t, "a creature named for Find Traps", err, connect.CodeInvalidArgument)
	if !strings.Contains(err.Error(), "reaches the caster alone") {
		t.Errorf("refused with %q, want the reason that the spell reaches the caster alone", err)
	}
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 0 {
		t.Errorf("slots of level 2 used = %d after a refused cast, want 0", got)
	}
}

// TestST1485_CombatTheCasterSensesThePresenceAndTheNature: the combat's caster reads the same two facts, from the square of its
// combatant: the pit 40 ft ahead, and not the statue behind the wall nor the disarmed trap. The second pit adds no name.
func TestST1485_CombatTheCasterSensesThePresenceAndTheNature(t *testing.T) {
	t.Parallel()
	r, e, ts := senseFight(t)
	answered, sensed, names := seamCombatSense(t, r.castInCombat(t, r.ana, e).GetCast())
	(senseRead{answered, sensed, names}).wantSense(t, "the combat's corridor", true, r.dangerNames(t, ts.pit, ts.pit2))
}

// TestST1485_CombatTheMasterReadsTheCountAndTheNames: the master casts for Silvia and reads the number of traps the cast sensed and
// the names it gave them: the two pits, and neither the statue behind the wall nor the disarmed trap.
func TestST1485_CombatTheMasterReadsTheCountAndTheNames(t *testing.T) {
	t.Parallel()
	r, e, _ := senseFight(t)
	count, names := seamMasterSense(t, r.castInCombat(t, r.master, e).GetCast())
	slices.Sort(names)
	want := []string{nameFirstPit, nameSecondPit}
	slices.Sort(want)
	if count != 2 || !slices.Equal(names, want) {
		t.Errorf("the master reads %d traps %q, want 2 traps %q", count, names, want)
	}
}

// TestST1485_CombatWithoutAMapGetsNoAnswer: in a combat with no map nobody has a square: the cast is accepted, spends the slot, and
// carries no answer: the master narrates it (RN-25).
func TestST1485_CombatWithoutAMapGetsNoAnswer(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, caveCorridor)
	r.traps(t, false)
	e := r.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: r.goblin.GetId()}}, npcRolls: []int{3}, theatre: true,
		players: map[string]int32{"Silvia": 20, "Toren": 10, "Brisa": 1}, reveal: []string{"Goblin"},
	})
	res := r.castInCombat(t, r.ana, e)
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d, want 1", got)
	}
	if answered, _, _ := seamCombatSense(t, res.GetCast()); answered {
		t.Errorf("the cast of a combat with no map carries an answer, want none")
	}
}

// TestST1485_CombatNoOtherPlayerReadsTheTraps is the leak test of a cast in a combat: after Silvia's cast the other players' reads of
// the combat, of its log, of the live session and of the stream carry no name, id or danger of the master's traps.
func TestST1485_CombatNoOtherPlayerReadsTheTraps(t *testing.T) {
	t.Parallel()
	r, e, ts := senseFight(t)
	forbidden := r.leakProbe(t, ts)
	streams := map[string]heardBy{"Caio": listen(t, r.h, r.campaignID, r.caio.id, false), "Bia": listen(t, r.h, r.campaignID, r.bia.id, false)}
	r.castInCombat(t, r.ana, e)
	for name, u := range map[string]*user{"Caio": r.caio, "Bia": r.bia} {
		wantNoTrapText(t, name+"'s combat", forbidden, r.get(t, u))
		wantNoTrapText(t, name+"'s log", forbidden, r.log(t, u, e))
		wantNoTrapText(t, name+"'s live session", forbidden, u.liveSession(t, r.campaignID))
		for _, ev := range streams[name].heard(t, r.h) {
			wantNoTrapText(t, name+"'s stream", forbidden, ev)
		}
	}
	r.wantKnows(t, "Silvia's player", r.ana, ts.pit.GetId(), false)
}
