package play

import (
	"bytes"
	"encoding/json"
	"os"
	"regexp"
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
// (two 2nd-level slots) with Find Traps; Toren is a ranger of level 5 with Fog Cloud; the master's traps carry names
// with "Zq" so that a leak is found by name. A square is 5 ft, and the map's distances along a row or a column are exact.

const (
	findTraps = "spell:find-traps"
	// The names of the master's traps, which no player may read.
	nameFirstPit  = "Fosso Zq-Um"
	nameSecondPit = "Fosso Zq-Dois"
	nameStatue    = "Estatua Zq-Fogo"
	nameNeedle    = "Agulha Zq-Veneno"
	nameDisarmed  = "Laco Zq-Desarmado"
	nameTriggered = "Laco Zq-Disparado"
)

// senseCorridor is where the traps and the caster stand: the caster at one end of a row, a pit 40 ft ahead in a clear line, a second
// pit nearer, a fire-breathing statue 60 ft away behind a wall, a poison needle 150 ft away in a clear line (when hasNeedle), and a
// disarmed trap 30 ft away.
type senseCorridor struct {
	g                               grid.Grid
	caster, pit, pit2, wall, statue grid.Square
	needle, disarmed                grid.Square
	hasNeedle                       bool
	// door is a square between the caster and the pit; offLine and onLine are squares for one more wall, off the
	// line from the caster to the pit and on it.
	door, offLine, onLine grid.Square
	// areaWall is a square on the row of the pit, next to the 3 x 3 block that a pit of area 3 would cover and two squares before its point.
	areaWall grid.Square
	// oldest, nearest and farthest are the squares of the three traps of the many-traps world of the caster's whole reads: they share no square
	// with the pit, and differ from it in distance, direction and area.
	oldest, nearest, farthest grid.Square
	// edge is the column of the 120 ft limit on the caster's row: a trap point on it is exactly 120 ft away.
	edge int
}

var (
	// wideCorridor is a map of 60 x 16 squares (3000 x 800 px): the caster at (20, 8), the pit at (28, 8) (40 ft), the second pit at (24, 10)
	// (about 22.4 ft), the wall at (14, 8) and the statue at (8, 8) (60 ft), the needle at (50, 8) (150 ft), the disarmed trap at (20, 2) (30 ft).
	wideCorridor = senseCorridor{
		g: grid.Grid{Columns: 60, Rows: 16}, caster: sqAt(20, 8), pit: sqAt(28, 8), pit2: sqAt(24, 10), wall: sqAt(14, 8), statue: sqAt(8, 8),
		needle: sqAt(50, 8), hasNeedle: true, disarmed: sqAt(20, 2), door: sqAt(24, 8), offLine: sqAt(24, 12), onLine: sqAt(24, 8), areaWall: sqAt(26, 8), edge: 44,
		oldest: sqAt(20, 3), nearest: sqAt(23, 9), farthest: sqAt(4, 12),
	}
	// caveCorridor is the cave's map (24 x 16 squares): row 7 is open from column 0 to 18 in the combat's own terrain. The caster at (1, 7),
	// the pit at (9, 7) (40 ft), the second pit at (5, 7) (20 ft), the wall at (11, 7) and the statue at (13, 7) (60 ft), the disarmed trap at (1, 1) (30 ft).
	caveCorridor = senseCorridor{
		g: caveGridSize, caster: sqAt(1, 7), pit: sqAt(9, 7), pit2: sqAt(5, 7), wall: sqAt(11, 7), statue: sqAt(13, 7), disarmed: sqAt(1, 1),
		offLine: sqAt(2, 5), onLine: sqAt(2, 7),
		oldest: sqAt(6, 11), nearest: sqAt(3, 9), farthest: sqAt(9, 11),
	}
)

func sqAt(col, row int) grid.Square { return grid.Square{Col: col, Row: row} }

// bpOf is a square's center in basis points on the grid.
func bpOf(g grid.Grid, s grid.Square) (x, y int32) {
	xBP, yBP := g.CenterOf(s)
	return int32Of(xBP), int32Of(yBP)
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

// newSenseRig is the party of Toren (a ranger of level 5 with Fog Cloud, Caio's), Silvia (a ranger of level 5, Ana's, a.pens) and Brisa (a
// cleric, Bia's) on the cave's map (or, for the wide corridor, a map of 60 columns that is the session's current map), with the
// corridor's wall painted.
func newSenseRig(t *testing.T, l senseCorridor) *senseRig {
	t.Helper()
	c := newCaveFrom(t, func(a *armed) {
		a.toren = a.caio.caster(t, a.campaignID, "Toren", "class:ranger", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 14, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 14, Charisma: 8}, nil, nil,
			[]string{fogCloudKey}, []string{fogCloudKey})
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
	r.wall(t, l.wall)
	return r
}

// wall paints a wall on a square of the map, and in the combat's own terrain source (a fake in these tests), so that a fix that reads
// the walls from either one senses the same; the real service reads the map's layer.
func (r *senseRig) wall(t *testing.T, s grid.Square) {
	t.Helper()
	r.paint(t, mapsv1.MapLayer_MAP_LAYER_WALL, 1, s)
	r.terrain.addWalls(s)
}

// paint paints squares of a layer of the map as the master.
func (r *senseRig) paint(t *testing.T, layer mapsv1.MapLayer, value int32, squares ...grid.Square) {
	t.Helper()
	req := &mapsv1.PaintMapCellsRequest{CampaignId: r.campaignID, MapId: r.mapID, Layer: layer, Value: value}
	for _, s := range squares {
		req.Squares = append(req.Squares, &mapsv1.MapSquare{Col: int32Of(s.Col), Row: int32Of(s.Row)})
	}
	if _, err := r.mc(r.master).PaintMapCells(t.Context(), connect.NewRequest(req)); err != nil {
		t.Fatalf("PaintMapCells(layer %v) error = %v", layer, err)
	}
}

// trapAt creates an armed trap of the master's on a square, with the effect, its name and no notice DC (a search is the only
// way a character finds it); the edits change its spec.
func (r *senseRig) trapAt(t *testing.T, name string, s grid.Square, effect *rulesv1.TrapEffect, edit ...func(*mapsv1.TrapSpec)) *mapsv1.MapPoint {
	t.Helper()
	x, y := bpOf(r.l.g, s)
	spec := &mapsv1.TrapSpec{FindDc: 15, AreaSize: 1, Trigger: rulesv1.TrapTrigger_TRAP_TRIGGER_ENTER, Effect: effect}
	for _, e := range edit {
		e(spec)
	}
	res, err := r.mc(r.master).CreateMapPoint(t.Context(), connect.NewRequest(&mapsv1.CreateMapPointRequest{
		CampaignId: r.campaignID, MapId: r.mapID, Kind: mapsv1.MapPointKind_MAP_POINT_KIND_TRAP, Name: name, XBp: x, YBp: y, Trap: spec,
	}))
	if err != nil {
		t.Fatalf("CreateMapPoint(%s) error = %v", name, err)
	}
	return res.Msg.GetPoint()
}

// disarm disarms a trap as the master.
func (r *senseRig) disarm(t *testing.T, p *mapsv1.MapPoint) {
	t.Helper()
	if _, err := r.mc(r.master).DisarmTrap(t.Context(), connect.NewRequest(&mapsv1.DisarmTrapRequest{CampaignId: r.campaignID, MapId: r.mapID, PointId: p.GetId()})); err != nil {
		t.Fatalf("DisarmTrap() error = %v", err)
	}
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

// thunderEffect is a danger no other trap of the corridor has: thunder damage and stunned.
func thunderEffect() *rulesv1.TrapEffect {
	return &rulesv1.TrapEffect{Damage: []*rulesv1.TrapDamage{damage("1d8", "damage-type:thunder")}, Conditions: []*rulesv1.TrapCondition{condition("condition:stunned")}}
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
	ts.disarmed = r.trapAt(t, nameDisarmed, r.l.disarmed, thunderEffect())
	r.disarm(t, ts.disarmed)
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
	raw              []byte
}

// castOutsideFull casts Find Traps with the 2nd-level slot outside a combat as Silvia's player; the edits change the request.
func (r *senseRig) castOutsideFull(t *testing.T, edit ...func(*playv1.CastSpellOutsideCombatRequest)) *playv1.CastSpellOutsideCombatResponse {
	t.Helper()
	return r.mustCastOut(t, r.ana, r.pens, findTraps, slotOfLevel(2), false, nil, edit...)
}

// castOutside is castOutsideFull's cast.
func (r *senseRig) castOutside(t *testing.T, edit ...func(*playv1.CastSpellOutsideCombatRequest)) *playv1.OutsideCast {
	t.Helper()
	return r.castOutsideFull(t, edit...).GetCast()
}

// outsideRead reads the answer of an outside cast.
func outsideRead(t *testing.T, cast *playv1.OutsideCast) senseRead {
	t.Helper()
	answered, sensed, names, raw := seamOutsideSense(t, cast)
	return senseRead{answered, sensed, names, raw}
}

// readOutside casts outside a combat and reads the answer.
func (r *senseRig) readOutside(t *testing.T) senseRead {
	t.Helper()
	return outsideRead(t, r.castOutside(t))
}

// combatRead reads the answer of a combat cast.
func combatRead(t *testing.T, cast *playv1.SpellCast) senseRead {
	t.Helper()
	answered, sensed, names, raw := seamCombatSense(t, cast)
	return senseRead{answered, sensed, names, raw}
}

// wantSense checks a read: an answer, whether a trap is sensed, and the names of the danger in this order.
func (g senseRead) wantSense(t *testing.T, what string, sensed bool, names []string) {
	t.Helper()
	if !g.answered || g.sensed != sensed || !sameNames(g.names, names) {
		t.Errorf("%s: answered %v, sensed %v, names %q; want an answer, sensed %v, names %q", what, g.answered, g.sensed, g.names, sensed, names)
	}
}

// wantSame checks that two reads are the same answer, byte for byte.
func (g senseRead) wantSame(t *testing.T, what string, other senseRead) {
	t.Helper()
	if g.answered != other.answered || g.sensed != other.sensed || !slices.Equal(g.names, other.names) || !bytes.Equal(g.raw, other.raw) {
		t.Errorf("%s: %+v and %+v, want the same answer byte for byte", what, g, other)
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

// trapActivity is the list of trap activity u reads, as a message.
func (r *senseRig) trapActivity(t *testing.T, u *user) *playv1.ListTrapActivityResponse {
	t.Helper()
	res, err := u.play.ListTrapActivity(t.Context(), connect.NewRequest(&playv1.ListTrapActivityRequest{CampaignId: r.campaignID}))
	if err != nil {
		t.Fatalf("ListTrapActivity() error = %v", err)
	}
	return res.Msg
}

// trapNames are the names the master gave the traps.
func trapNames(points ...*mapsv1.MapPoint) []string {
	out := make([]string, len(points))
	for i, p := range points {
		out[i] = p.GetName()
	}
	return out
}

// TestST1485_OutsideACastWithNoTargetIsAcceptedAndSpendsTheSlot is a contrast: outside a combat a narrated spell needs no target,
// so the cast with none is accepted today and must stay so, and it spends the slot of the cast.
func TestST1485_OutsideACastWithNoTargetIsAcceptedAndSpendsTheSlot(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.placeCaster(t)
	r.castOutside(t)
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d, want 1", got)
	}
}

// TestST1485_OutsideACreatureNamedIsRefused: Find Traps targets no creature, so naming one is refused with the reason that the spell
// reaches the caster alone, and spends nothing. The rule: SRD 5.1, the spell is cast on no creature ("the caster senses that a trap is
// present").
func TestST1485_OutsideACreatureNamedIsRefused(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.placeCaster(t)
	_, err := r.castOut(t, r.ana, r.pens, findTraps, slotOfLevel(2), false, []*charactersv1.Character{r.toren})
	wantCode(t, "a creature named for Find Traps", err, connect.CodeInvalidArgument)
	if !strings.Contains(err.Error(), "reaches the caster alone") {
		t.Errorf("refused with %q, want the reason that the spell reaches the caster alone", err)
	}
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
// answer as one pit, byte for byte, and the danger is named once.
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
	first.wantSame(t, "one pit and two pits", second)
}

// TestST1485_OutsideTheNamesFollowTheSRDListsNotTheTraps: the names come in the order of the SRD's own lists of damage types and of
// conditions, never the order of the traps, their distance or their creation. The near trap is poison and prone, the far one
// bludgeoning and poisoned: by distance poison comes first and prone before poisoned; by the SRD lists bludgeoning, poison, poisoned,
// prone. Two worlds create the traps in opposite orders and read the same answer, byte for byte.
func TestST1485_OutsideTheNamesFollowTheSRDListsNotTheTraps(t *testing.T) {
	t.Parallel()
	near := &rulesv1.TrapEffect{Damage: []*rulesv1.TrapDamage{damage("1", "damage-type:poison")}, Conditions: []*rulesv1.TrapCondition{condition("condition:prone")}}
	far := &rulesv1.TrapEffect{Damage: []*rulesv1.TrapDamage{damage("1d6", "damage-type:bludgeoning")}, Conditions: []*rulesv1.TrapCondition{condition("condition:poisoned")}}
	world := func(nearFirst bool) (*senseRig, []*mapsv1.MapPoint) {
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
		return r, []*mapsv1.MapPoint{a, b}
	}
	r1, pts1 := world(true)
	r2, pts2 := world(false)
	want := r1.dangerNames(t, pts1...)
	if len(want) != 4 {
		t.Fatalf("the expected names are %q, want four", want)
	}
	first, second := r1.readOutside(t), r2.readOutside(t)
	first.wantSense(t, "the near trap made first", true, want)
	second.wantSense(t, "the far trap made first", true, r2.dangerNames(t, pts2...))
	first.wantSame(t, "the two creation orders", second)
}

// TestST1485_OutsideNothingInSightSaysNone: with every trap hidden by the wall, out of range or disarmed, the answer is "none"
// with the same fields set as the answer of a presence: an answer, not sensed, no names.
func TestST1485_OutsideNothingInSightSaysNone(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.trapAt(t, nameStatue, r.l.statue, statueEffect())
	r.trapAt(t, nameNeedle, r.l.needle, needleEffect())
	r.disarm(t, r.trapAt(t, nameDisarmed, r.l.disarmed, pitEffect()))
	r.placeCaster(t)
	r.readOutside(t).wantSense(t, "no trap in sight", false, nil)
}

// TestST1485_OutsideAMapWithNoTrapAtAllSaysNone: the answer comes from the same code path whether the map holds traps or not: on a map with
// no trap point at all, the caster placed, the answer is the same "none": an answer, not sensed, no names.
func TestST1485_OutsideAMapWithNoTrapAtAllSaysNone(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	r.placeCaster(t)
	r.readOutside(t).wantSense(t, "no trap on the map", false, nil)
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

// TestST1485_OutsideOnlyAnArmedTrapIsSensed: a trap that was triggered, in sight and in range, with a danger of its own, adds nothing: only
// an armed trap is sensed.
func TestST1485_OutsideOnlyAnArmedTrapIsSensed(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	pit := r.trapAt(t, nameFirstPit, r.l.pit, pitEffect())
	r.trapAt(t, nameTriggered, r.l.pit2, thunderEffect(), func(s *mapsv1.TrapSpec) { s.State = mapsv1.TrapState_TRAP_STATE_TRIGGERED })
	r.placeCaster(t)
	r.readOutside(t).wantSense(t, "an armed pit and a triggered trap", true, r.dangerNames(t, pit))
}

// TestST1485_OutsideTheRangeCountsASquareOfTheTrapsArea: a trap is within range when a square of its area is within 120 ft of the caster's
// square. A single square at 24 squares (120 ft) is within, one at 25 (125 ft) is not; a block of 3 x 3 squares around the point (as
// the maps module lays it: the point's square in the middle) is within when its nearest square is at 120 ft, and not when it is at 125 ft.
func TestST1485_OutsideTheRangeCountsASquareOfTheTrapsArea(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		colOffset, size int
		want            bool
	}{
		"one square at 120 ft":            {0, 1, true},
		"one square at 125 ft":            {1, 1, false},
		"a block whose nearest is 120 ft": {1, 3, true},
		"a block whose nearest is 125 ft": {2, 3, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newSenseRig(t, wideCorridor)
			p := r.trapAt(t, nameFirstPit, sqAt(r.l.edge+tc.colOffset, r.l.caster.Row), pitEffect(), func(s *mapsv1.TrapSpec) { s.AreaSize = int32Of(tc.size) })
			r.placeCaster(t)
			var want []string
			if tc.want {
				want = r.dangerNames(t, p)
			}
			r.readOutside(t).wantSense(t, name, tc.want, want)
		})
	}
}

// TestST1485_OutsideADoorBlocksTheLineWhenClosed: the sight is blocked by walls and by closed doors, not by an open one, with the fog off and
// with the fog on.
func TestST1485_OutsideADoorBlocksTheLineWhenClosed(t *testing.T) {
	t.Parallel()
	for _, fog := range []bool{false, true} {
		for name, door := range map[string]mapsv1.DoorState{"a closed door": mapsv1.DoorState_DOOR_STATE_CLOSED, "an open door": mapsv1.DoorState_DOOR_STATE_OPEN} {
			fogName := map[bool]string{false: "fog off", true: "fog on"}[fog]
			t.Run(name+", "+fogName, func(t *testing.T) {
				t.Parallel()
				r := newSenseRig(t, wideCorridor)
				p := r.trapAt(t, nameFirstPit, r.l.pit, pitEffect())
				r.paint(t, mapsv1.MapLayer_MAP_LAYER_DOORS, int32(door), r.l.door)
				if fog {
					r.fog(t, mapsv1.LightLevel_LIGHT_LEVEL_BRIGHT)
				}
				r.placeCaster(t)
				var want []string
				if door == mapsv1.DoorState_DOOR_STATE_OPEN {
					want = r.dangerNames(t, p)
				}
				r.readOutside(t).wantSense(t, name+", "+fogName, door == mapsv1.DoorState_DOOR_STATE_OPEN, want)
			})
		}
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
	if got := outsideRead(t, cast); got.answered {
		t.Errorf("the cast of a caster on no map carries an answer %+v, want none", got)
	}
}

// TestST1485_OutsideARetryOfTheKeyGivesTheStoredAnswer: the same key again returns the answer the first cast gave, from the event the cast
// stored: the master disarms the pit between the cast and its retry, and the retry still reads the pit's names, and spends no second slot.
func TestST1485_OutsideARetryOfTheKeyGivesTheStoredAnswer(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	ts := r.traps(t, false)
	r.placeCaster(t)
	key := newKey()
	withKey := func(q *playv1.CastSpellOutsideCombatRequest) { q.IdempotencyKey = key }
	want := r.dangerNames(t, ts.pit)
	first := r.castOutside(t, withKey)
	r.disarm(t, ts.pit)
	again := r.castOutside(t, withKey)
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d after the cast and its retry, want 1", got)
	}
	a, b := outsideRead(t, first), outsideRead(t, again)
	a.wantSense(t, "the first cast", true, want)
	b.wantSense(t, "the retry after the disarm", true, want)
	a.wantSame(t, "the cast and its retry", b)
}

// TestST1485_OutsideTheMasterReadsThePlayersCast: after a player's cast the master's read of that cast (in the casts of the session) gives
// the number of traps it sensed and their names: the two pits, neither the statue behind the wall nor the disarmed trap.
func TestST1485_OutsideTheMasterReadsThePlayersCast(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	ts := r.traps(t, true)
	r.placeCaster(t)
	id := r.castOutside(t).GetId()
	list := r.casts(t, r.master)
	i := slices.IndexFunc(slices.Concat(list.GetActive(), list.GetLog()), func(c *playv1.OutsideCast) bool { return c.GetId() == id })
	if i < 0 {
		t.Fatalf("the master's casts hold no cast %s", id)
	}
	count, names := seamMasterOutsideSense(t, slices.Concat(list.GetActive(), list.GetLog())[i])
	slices.Sort(names)
	want := trapNames(ts.pit, ts.pit2)
	slices.Sort(want)
	if count != 2 || !slices.Equal(names, want) {
		t.Errorf("the master reads %d traps %q, want 2 traps %q", count, names, want)
	}
}

// leakProbe is what the other players are checked against: the names of the master's traps, their ids, the names of the pit's danger and
// the two sentences of the answer, none of which another player may read anywhere. The count is not probed by text: the same-reads
// tests compare what the others read after a cast that senses a trap with what they read after one that senses none.
func (r *senseRig) leakProbe(t *testing.T, ts corridorTraps) []string {
	t.Helper()
	forbidden := slices.Concat(r.traceProbe(ts), []string{"presença de uma armadilha", "nenhuma armadilha ao alcance"})
	return append(forbidden, r.dangerNames(t, ts.pit)...)
}

// traceProbe is what not even the caster's own reads carry: the names of the master's traps and their ids.
func (r *senseRig) traceProbe(ts corridorTraps) []string {
	forbidden := []string{nameFirstPit, nameSecondPit, nameStatue, nameNeedle, nameDisarmed}
	for _, p := range []*mapsv1.MapPoint{ts.pit, ts.pit2, ts.statue, ts.needle, ts.disarmed} {
		if p != nil {
			forbidden = append(forbidden, p.GetId())
		}
	}
	return forbidden
}

// wantNoTrapText fails for each forbidden text a message carries.
func wantNoTrapText(t *testing.T, what string, forbidden []string, msg proto.Message) {
	t.Helper()
	text := strings.ToLower(protojson.Format(msg))
	for _, f := range forbidden {
		if strings.Contains(text, strings.ToLower(f)) {
			t.Errorf("%s carries %q, which it may not read", what, f)
		}
	}
}

// idOrTime matches the ids and the times of a message, which differ from one world to another.
var idOrTime = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|\d{4}-\d\d-\d\dT[\d:.]+Z`)

// senseShape is a message as text with the ids and the times set aside and the spaces collapsed.
func senseShape(msg proto.Message) string {
	return strings.Join(strings.Fields(idOrTime.ReplaceAllString(protojson.Format(msg), "#")), " ")
}

// eventShapes are the shapes of the events a stream heard, sorted, and their number first.
func eventShapes(evs []*playv1.WatchGameSessionResponse) []string {
	out := make([]string, len(evs))
	for i, ev := range evs {
		out[i] = senseShape(ev)
	}
	slices.Sort(out)
	return out
}

// wantSameReads fails unless two lists of shapes are the same: what the others read after a cast that senses a trap is what they read after
// one that senses none.
func wantSameReads(t *testing.T, what string, sensed, none []string) {
	t.Helper()
	if len(sensed) != len(none) {
		t.Errorf("%s: %d reads after a cast that senses a trap, %d after one that senses none", what, len(sensed), len(none))
		return
	}
	for i := range sensed {
		if sensed[i] != none[i] {
			t.Errorf("%s: read %d differs between a cast that senses a trap and one that senses none:\n%s\n%s", what, i, sensed[i], none[i])
		}
	}
}

// listeners are the streams of Caio and Bia, listening before the cast.
func (r *senseRig) listeners(t *testing.T) map[string]heardBy {
	t.Helper()
	return map[string]heardBy{"Caio": listen(t, r.h, r.campaignID, r.caio.id, false), "Bia": listen(t, r.h, r.campaignID, r.bia.id, false)}
}

// othersOutside is what Caio and Bia read after Silvia's cast outside a combat, as shapes: the casts, the map, the live session and the
// events of the stream. The extra wall is the one square the worlds differ by.
func othersOutside(t *testing.T, extraWall func(senseCorridor) grid.Square) []string {
	t.Helper()
	r := newSenseRig(t, wideCorridor)
	r.traps(t, false)
	r.wall(t, extraWall(r.l))
	r.placeCaster(t)
	streams := r.listeners(t)
	r.castOutside(t)
	var out []string
	for _, name := range []string{"Caio", "Bia"} {
		u := map[string]*user{"Caio": r.caio, "Bia": r.bia}[name]
		out = append(out, senseShape(r.casts(t, u)), senseShape(r.getMap(t, u)), senseShape(u.liveSession(t, r.campaignID)), senseShape(r.trapActivity(t, u)))
		out = append(out, eventShapes(streams[name].heard(t, r.h))...)
	}
	return out
}

// TestST1485_OutsideTheOthersReadTheSameWhetherATrapIsSensedOrNot: what the other players read after a cast that senses a trap (their casts,
// map, live session and the events of their stream, in their fields and their number) is what they read after a cast that senses none,
// with the ids and the times set aside; so no read tells how many traps there are, or whether there is one. A contrast on main.
func TestST1485_OutsideTheOthersReadTheSameWhetherATrapIsSensedOrNot(t *testing.T) {
	t.Parallel()
	sensed := othersOutside(t, func(l senseCorridor) grid.Square { return l.offLine })
	none := othersOutside(t, func(l senseCorridor) grid.Square { return l.onLine })
	wantSameReads(t, "the others outside a combat", sensed, none)
}

// TestST1485_OutsideTheCasterReadsNoTrapButTheAnswer: the caster's own reads carry nothing of the traps but the answer: the response of the
// cast and the casts of Silvia's player hold no trap name and no point id (a contrast on main; the answer's own bytes are compared in
// the tests of one pit and two pits and of the two creation orders).
func TestST1485_OutsideTheCasterReadsNoTrapButTheAnswer(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	ts := r.traps(t, true)
	r.placeCaster(t)
	forbidden := r.traceProbe(ts)
	wantNoTrapText(t, "Silvia's cast response", forbidden, r.castOutsideFull(t))
	wantNoTrapText(t, "Silvia's casts", forbidden, r.casts(t, r.ana))
	wantNoTrapText(t, "Silvia's map", forbidden, r.getMap(t, r.ana))
	wantNoTrapText(t, "Silvia's trap activity", forbidden, r.trapActivity(t, r.ana))
}

// TestST1485_OutsideNoOtherPlayerReadsTheTraps is a leak test, a contrast on main (it finds nothing there): after Silvia's cast another
// player's reads of the casts, of the map, of the live session and of the stream carry no name, id or danger of the master's traps, nor
// the answer's sentences; the cast reveals nothing on the map: the pit stays unknown to Silvia's player and unrevealed on the master's card.
func TestST1485_OutsideNoOtherPlayerReadsTheTraps(t *testing.T) {
	t.Parallel()
	r := newSenseRig(t, wideCorridor)
	ts := r.traps(t, true)
	r.placeCaster(t)
	forbidden := r.leakProbe(t, ts)
	streams := r.listeners(t)
	r.castOutside(t)
	for name, u := range map[string]*user{"Caio": r.caio, "Bia": r.bia} {
		wantNoTrapText(t, name+"'s casts", forbidden, r.casts(t, u))
		wantNoTrapText(t, name+"'s map", forbidden, r.getMap(t, u))
		wantNoTrapText(t, name+"'s trap activity", forbidden, r.trapActivity(t, u))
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

// senseFightOf is a combat on the cave's map with Silvia on turn at the corridor's caster square, and the corridor's traps (the second
// pit too: the master's read counts two). tokenFirst puts Silvia's token on the session's map before the combat starts; theatre starts
// the combat with no map.
func senseFightOf(t *testing.T, tokenFirst, theatre bool) (*senseRig, *playv1.Encounter, corridorTraps) {
	t.Helper()
	r := newSenseRig(t, caveCorridor)
	ts := r.traps(t, true)
	e := r.fightOf(t, tokenFirst, theatre)
	return r, e, ts
}

// fightOf starts the combat of senseFightOf on a rig whose traps are made.
func (r *senseRig) fightOf(t *testing.T, tokenFirst, theatre bool) *playv1.Encounter {
	t.Helper()
	if tokenFirst {
		r.placeCaster(t)
	}
	p := plan{
		npcs: []*playv1.Participant{{CharacterId: r.goblin.GetId()}}, npcRolls: []int{3}, theatre: theatre,
		players: map[string]int32{"Silvia": 20, "Toren": 10, "Brisa": 1}, reveal: []string{"Goblin"},
	}
	if !theatre {
		p.at = map[string][2]int32{"Silvia": {int32Of(r.l.caster.Col), int32Of(r.l.caster.Row)}, "Toren": {0, 8}, "Brisa": {1, 8}, "Goblin": {18, 8}}
	}
	return r.start(t, p)
}

// senseFight is senseFightOf on the map with no token.
func senseFight(t *testing.T) (*senseRig, *playv1.Encounter, corridorTraps) {
	t.Helper()
	return senseFightOf(t, false, false)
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
	if got := st.GetTargets()[0].GetCombatantId(); got != r.id(t, "Silvia") {
		t.Errorf("Find Traps lists %q, want the caster %q", got, r.id(t, "Silvia"))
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
	if got := res.GetCast().GetTargets(); len(got) != 1 || got[0].GetCombatantId() != r.id(t, "Silvia") {
		t.Errorf("the cast lists %v, want exactly one target, the caster", got)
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
	combatRead(t, r.castInCombat(t, r.ana, e).GetCast()).wantSense(t, "the combat's corridor", true, r.dangerNames(t, ts.pit, ts.pit2))
}

// TestST1485_CombatAFogCloudOnTheLineBlocksIt: in a combat the clouds the fog treats as blocking block the line. Toren, a player, casts
// Fog Cloud on open floor of the cave (so that his point is taken as asked: a player's point that a wall hides comes into being on the
// near side). The sphere is the squares within 4 of it. On the line it is at (5, 9): it covers (2..8, 7) and neither end of the line from
// Silvia (1, 7) to the pit (9, 7), and Silvia's cast senses nothing. Off the line it is at (9, 12): it covers (9, 8) at most of row 8 and
// nothing of row 7 between the ends, and the pit is sensed (a fix that answers "none" whenever there is a cloud fails). The contrast row
// has no cloud. The test asserts each cloud from the map's zones before Silvia casts, so a cloud that lands elsewhere is a failed setup.
func TestST1485_CombatAFogCloudOnTheLineBlocksIt(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		cloud    bool
		at       *playv1.SpellOrigin
		onTheRow bool
	}{
		"no cloud (a contrast)": {false, nil, false},
		"a cloud on the line":   {true, at(5, 9), true},
		"a cloud off the line":  {true, at(9, 12), false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, e, ts := senseFight(t)
			if tc.cloud {
				r.passTo(t, e, "Toren")
				r.mustCastArea(t, r.caio, "Toren", fogCloudKey, slotOfLevel(1), tc.at, nil)
				zs := zonesOf(r.get(t, r.master), fogCloudKey)
				if len(zs) != 1 || !zoneHas(zs[0], tc.at.GetCol(), tc.at.GetRow()) {
					t.Fatalf("setup: the cloud = %v, want one zone holding %v", zs, tc.at)
				}
				for col := int32(1); col <= 9; col++ {
					inside := zoneHas(zs[0], col, 7)
					if inside != (tc.onTheRow && col >= 2 && col <= 8) {
						t.Fatalf("setup: (%d, 7) inside the cloud = %v, want %v", col, inside, tc.onTheRow && col >= 2 && col <= 8)
					}
				}
				r.passTo(t, e, "Silvia")
			}
			read := combatRead(t, r.castInCombat(t, r.ana, e).GetCast())
			if tc.onTheRow {
				read.wantSense(t, name, false, nil)
				return
			}
			read.wantSense(t, name, true, r.dangerNames(t, ts.pit, ts.pit2))
		})
	}
}

// TestST1485_CombatTheCasterReadsNoTrapButTheAnswer: in a combat the caster's own reads carry nothing of the traps but the answer: the
// cast's response and the combat and log Silvia's player reads hold no trap name and no point id.
func TestST1485_CombatTheCasterReadsNoTrapButTheAnswer(t *testing.T) {
	t.Parallel()
	r, e, ts := senseFight(t)
	forbidden := r.traceProbe(ts)
	wantNoTrapText(t, "Silvia's cast response", forbidden, r.castInCombat(t, r.ana, e))
	wantNoTrapText(t, "Silvia's combat", forbidden, r.get(t, r.ana))
	wantNoTrapText(t, "Silvia's log", forbidden, r.log(t, r.ana, e))
	wantNoTrapText(t, "Silvia's trap activity", forbidden, r.trapActivity(t, r.ana))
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
// carries no answer: the master narrates it (RN-25). Silvia's token stands on the session's map, so that a cast that falls back to the
// token (and answers from it) fails.
func TestST1485_CombatWithoutAMapGetsNoAnswer(t *testing.T) {
	t.Parallel()
	r, e, _ := senseFightOf(t, true, true)
	res := r.castInCombat(t, r.ana, e)
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d, want 1", got)
	}
	if got := combatRead(t, res.GetCast()); got.answered {
		t.Errorf("the cast of a combat with no map carries an answer %+v, want none", got)
	}
}

// TestST1485_CombatACombatantWithNoSquareGetsNoAnswer: a caster whose combatant has no square on a map with a grid is answered as no map:
// the cast is accepted and carries no answer, though Silvia's token stands on the session's map.
func TestST1485_CombatACombatantWithNoSquareGetsNoAnswer(t *testing.T) {
	t.Parallel()
	r, e, _ := senseFightOf(t, true, false)
	r.execTrapSearchSQL(t, `UPDATE combatants SET grid_col = NULL, grid_row = NULL WHERE id = $1`, r.id(t, "Silvia"))
	res := r.castInCombat(t, r.ana, e)
	if got := combatRead(t, res.GetCast()); got.answered {
		t.Errorf("the cast of a combatant with no square carries an answer %+v, want none", got)
	}
}

// TestST1485_CombatNoOtherPlayerReadsTheTraps is the leak test of a cast in a combat: after Silvia's cast the other players' reads of
// the combat, of its log, of the live session and of the stream carry no name, id or danger of the master's traps.
func TestST1485_CombatNoOtherPlayerReadsTheTraps(t *testing.T) {
	t.Parallel()
	r, e, ts := senseFight(t)
	forbidden := r.leakProbe(t, ts)
	streams := r.listeners(t)
	r.castInCombat(t, r.ana, e)
	for name, u := range map[string]*user{"Caio": r.caio, "Bia": r.bia} {
		wantNoTrapText(t, name+"'s combat", forbidden, r.get(t, u))
		wantNoTrapText(t, name+"'s log", forbidden, r.log(t, u, e))
		wantNoTrapText(t, name+"'s trap activity", forbidden, r.trapActivity(t, u))
		wantNoTrapText(t, name+"'s live session", forbidden, u.liveSession(t, r.campaignID))
		for _, ev := range streams[name].heard(t, r.h) {
			wantNoTrapText(t, name+"'s stream", forbidden, ev)
		}
	}
	r.wantKnows(t, "Silvia's player", r.ana, ts.pit.GetId(), false)
}

// othersInCombat is what Caio and Bia read after Silvia's cast in a combat, as shapes: the combat, its log, the live session and the events
// of the stream. The extra wall is the one square the worlds differ by.
func othersInCombat(t *testing.T, extraWall func(senseCorridor) grid.Square) []string {
	t.Helper()
	r, e, _ := senseFight(t)
	r.wall(t, extraWall(r.l))
	streams := r.listeners(t)
	r.castInCombat(t, r.ana, e)
	var out []string
	for _, name := range []string{"Caio", "Bia"} {
		u := map[string]*user{"Caio": r.caio, "Bia": r.bia}[name]
		out = append(out, senseShape(r.get(t, u)), senseShape(r.log(t, u, e)), senseShape(u.liveSession(t, r.campaignID)), senseShape(r.trapActivity(t, u)))
		out = append(out, eventShapes(streams[name].heard(t, r.h))...)
	}
	return out
}

// TestST1485_CombatTheOthersReadTheSameWhetherATrapIsSensedOrNot: in a combat, what the other players read after a cast that senses traps
// (the combat, its log, the live session and the events of their stream, in their fields and their number) is what they read after a cast
// that senses none, with the ids and the times set aside.
func TestST1485_CombatTheOthersReadTheSameWhetherATrapIsSensedOrNot(t *testing.T) {
	t.Parallel()
	sensed := othersInCombat(t, func(l senseCorridor) grid.Square { return l.offLine })
	none := othersInCombat(t, func(l senseCorridor) grid.Square { return l.onLine })
	wantSameReads(t, "the others in a combat", sensed, none)
}

// TestST1485_OutsideTheLineToASquareOfTheAreaIsEnough: a trap is sensed when a square of its area is within range and in a clear line from
// the caster's square. A wall stands at (26, 8): the line from the caster (20, 8) to the trap's own point (28, 8) crosses it, the line to
// the block's square (27, 9) does not. A trap of area 3 is sensed; the same trap with a one-square area is not (a contrast in effect:
// the line to its only square is the blocked one).
func TestST1485_OutsideTheLineToASquareOfTheAreaIsEnough(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		size int32
		want bool
	}{"an area of 3 x 3": {3, true}, "an area of one square": {1, false}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newSenseRig(t, wideCorridor)
			p := r.trapAt(t, nameFirstPit, r.l.pit, pitEffect(), func(s *mapsv1.TrapSpec) { s.AreaSize = tc.size })
			r.wall(t, r.l.areaWall)
			r.placeCaster(t)
			var want []string
			if tc.want {
				want = r.dangerNames(t, p)
			}
			r.readOutside(t).wantSense(t, name, tc.want, want)
		})
	}
}

// onePitWorld is the world of one trap: the pit, on the corridor's pit square, of area 1 and find DC 15, which is the oldest, the nearest and
// the farthest trap in sight.
func onePitWorld(t *testing.T) func(r *senseRig) {
	t.Helper()
	return func(r *senseRig) { r.trapAt(t, nameFirstPit, r.l.pit, pitEffect()) }
}

// manyTrapsWorld is the world of three traps of the same danger as the pit, in sight, on no square of the pit's: the oldest (area 4, find
// DC 25, preset "trap:simple-pit"), the nearest (area 3, find DC 8) and the farthest (area 2, find DC 30), in other directions and at other
// distances than the pit, which differ from each other too.
func manyTrapsWorld(t *testing.T) func(r *senseRig) {
	t.Helper()
	return func(r *senseRig) {
		r.trapAt(t, nameFirstPit, r.l.oldest, pitEffect(), func(s *mapsv1.TrapSpec) { s.FindDc, s.AreaSize, s.PresetKey = 25, 4, "trap:simple-pit" })
		r.trapAt(t, nameSecondPit, r.l.nearest, pitEffect(), func(s *mapsv1.TrapSpec) { s.FindDc, s.AreaSize = 8, 3 })
		r.trapAt(t, nameStatue, r.l.farthest, pitEffect(), func(s *mapsv1.TrapSpec) { s.FindDc, s.AreaSize = 30, 2 })
	}
}

// blockedWorld is the world where nothing is in sight: the statue behind the wall, and a trap that is not on the map's square line.
func blockedWorld(t *testing.T) func(r *senseRig) {
	t.Helper()
	return func(r *senseRig) { r.trapAt(t, nameStatue, r.l.statue, statueEffect()) }
}

// casterReadsOutside is what Silvia's player reads in a world outside a combat after the cast: the cast's response, her casts and
// her trap activity, as shapes (ids and times set aside).
func casterReadsOutside(t *testing.T, build func(r *senseRig)) []string {
	t.Helper()
	r := newSenseRig(t, wideCorridor)
	build(r)
	r.placeCaster(t)
	res := r.castOutsideFull(t)
	return []string{senseShape(res), senseShape(r.casts(t, r.ana)), senseShape(r.trapActivity(t, r.ana))}
}

// casterReadsInCombat is the same in a combat: the cast's response, the combat's log, her casts and her trap activity.
func casterReadsInCombat(t *testing.T, build func(r *senseRig)) []string {
	t.Helper()
	r := newSenseRig(t, caveCorridor)
	build(r)
	e := r.fightOf(t, false, false)
	res := r.castInCombat(t, r.ana, e)
	return []string{senseShape(res), senseShape(r.log(t, r.ana, e)), senseShape(r.casts(t, r.ana)), senseShape(r.trapActivity(t, r.ana))}
}

// TestST1485_OutsideTheCasterReadsTheSameWhateverTheTrapsAre: the caster's whole reads (the cast's response, her casts, her trap activity)
// are the same in two worlds that differ in the number of traps, in every trap's square, find DC, preset and area, and in the distance and
// direction of the oldest, the nearest and the farthest, with the same danger names and every trap in sight: so nothing of a count, a square,
// a direction, a distance, a DC, a preset or a size is in what she reads. A contrast on main (nothing is told there); after the fix it holds
// only if the answer carries nothing else.
func TestST1485_OutsideTheCasterReadsTheSameWhateverTheTrapsAre(t *testing.T) {
	t.Parallel()
	one := casterReadsOutside(t, onePitWorld(t))
	many := casterReadsOutside(t, manyTrapsWorld(t))
	wantSameReads(t, "one trap and three traps", one, many)
}

// TestST1485_OutsideTheNoneReadsTheSameWhateverIsOnTheMap: the caster's whole reads after a cast that senses nothing in sight (the statue
// behind the wall) are those on a map with no trap at all. A contrast on main.
func TestST1485_OutsideTheNoneReadsTheSameWhateverIsOnTheMap(t *testing.T) {
	t.Parallel()
	wantSameReads(t, "nothing in sight and no trap at all", casterReadsOutside(t, blockedWorld(t)), casterReadsOutside(t, func(*senseRig) {}))
}

// TestST1485_CombatTheCasterReadsTheSameWhateverTheTrapsAre is the same in a combat, through the same reads (the cast's response, the
// combat's log, her casts and her trap activity). On main it fails at mustCast of the first world (the cast is refused); after the fix it
// compares the reads.
func TestST1485_CombatTheCasterReadsTheSameWhateverTheTrapsAre(t *testing.T) {
	t.Parallel()
	wantSameReads(t, "one trap and three traps, in a combat", casterReadsInCombat(t, onePitWorld(t)), casterReadsInCombat(t, manyTrapsWorld(t)))
}

// TestST1485_CombatTheNoneReadsTheSameWhateverIsOnTheMap: in a combat too, the caster's whole reads after a cast that senses nothing in
// sight equal those on a map with no trap at all. On main it fails at mustCast of the first world.
func TestST1485_CombatTheNoneReadsTheSameWhateverIsOnTheMap(t *testing.T) {
	t.Parallel()
	wantSameReads(t, "nothing in sight and no trap at all, in a combat", casterReadsInCombat(t, blockedWorld(t)), casterReadsInCombat(t, func(*senseRig) {}))
}

// TestST1485_CombatARetryOfTheKeyGivesTheStoredAnswer: in a combat too, the same key again gives the caster the stored answer: the master
// disarms the traps between the cast and its retry, both reads give the same names, and one 2nd-level slot is spent.
func TestST1485_CombatARetryOfTheKeyGivesTheStoredAnswer(t *testing.T) {
	t.Parallel()
	r, e, ts := senseFight(t)
	want := r.dangerNames(t, ts.pit, ts.pit2)
	key := newKey()
	first, err := r.castKey(t, r.ana, e, "Silvia", findTraps, slotOfLevel(2), nil, noCastRoll, key)
	if err != nil {
		t.Fatalf("the cast error = %v", err)
	}
	for _, p := range []*mapsv1.MapPoint{ts.pit, ts.pit2, ts.statue} {
		r.disarm(t, p)
	}
	again, err := r.castKey(t, r.ana, e, "Silvia", findTraps, slotOfLevel(2), nil, noCastRoll, key)
	if err != nil {
		t.Fatalf("the retry error = %v", err)
	}
	if got := usedSlots(r.vitals(t, r.pens), 2); got != 1 {
		t.Errorf("slots of level 2 used = %d after the cast and its retry, want 1", got)
	}
	a, b := combatRead(t, first.GetCast()), combatRead(t, again.GetCast())
	a.wantSense(t, "the first cast", true, want)
	b.wantSense(t, "the retry after the disarm", true, want)
	a.wantSame(t, "the cast and its retry", b)
}
