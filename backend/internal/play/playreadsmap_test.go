package play

import (
	"slices"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The reads of positions, speeds, terrain, doors, movement costs, sight and zones.

// selSquare is a square a selector names, written [column, row].
func selSquare(sel map[string]any, key string) (col, row int) {
	pair, _ := sel[key].([]any)
	if len(pair) != 2 {
		playFail("selector %s is a square [column, row]", key)
	}
	c, _ := pair[0].(float64)
	r, _ := pair[1].(float64)
	return int(c), int(r)
}

func playReadPosition(p *playRun, sel map[string]any) observed {
	c := p.combatant(selString(sel, "who"))
	return observed{"value": []int{int(c.GetCol()), int(c.GetRow())}}
}

var speedKinds = map[string]func(*playv1.Combatant) int32{
	"walk": (*playv1.Combatant).GetSpeedFt, "fly": (*playv1.Combatant).GetSpeedFlyFt, "swim": (*playv1.Combatant).GetSpeedSwimFt,
	"climb": (*playv1.Combatant).GetSpeedClimbFt, "burrow": (*playv1.Combatant).GetSpeedBurrowFt,
}

func playReadSpeed(p *playRun, sel map[string]any) observed {
	get, ok := speedKinds[selString(sel, "kind")]
	if !ok {
		playFail("the runner does not read the speed %q", selString(sel, "kind"))
	}
	return observed{"value": int(get(p.combatant(selString(sel, "who"))))}
}

// layers are the layers of the scenario's map as the master reads them.
func (p *playRun) layers() (grid.Grid, *mapsv1.GetMapLayersResponse) {
	if p.mapID == "" {
		playFail("the scenario has no map")
	}
	res := playCall(p, p.h.mapsAs(p.master).GetMapLayers, &mapsv1.GetMapLayersRequest{CampaignId: p.camp, MapId: p.mapID})
	return grid.Grid{Columns: int(res.GetGridColumns()), Rows: int(res.GetGridRows())}, res
}

// layerSet says whether a square of a one-bit layer is set; a layer nobody painted is empty.
func layerSet(g grid.Grid, b []byte, col, row int) bool {
	if len(b) == 0 {
		return false
	}
	l, err := grid.DecodeLayer(g, b)
	if err != nil {
		playFail("decode a layer: %v", err)
	}
	return l.Get(col, row)
}

var coverWords = map[grid.Cover]string{grid.CoverNone: "none", grid.CoverHalf: "half", grid.CoverThreeQuarters: "three_quarters"}

func coverAt(g grid.Grid, b []byte, col, row int) string {
	if len(b) == 0 {
		return coverWords[grid.CoverNone]
	}
	l, err := grid.DecodeCoverLayer(g, b)
	if err != nil {
		playFail("decode the cover layer: %v", err)
	}
	return coverWords[l.Get(col, row)]
}

var surfaceWords = map[grid.Surface]string{grid.SurfaceFloor: "floor", grid.SurfaceWater: "water", grid.SurfaceClimb: "climbable"}

func surfaceAt(g grid.Grid, b []byte, col, row int) string {
	if len(b) == 0 {
		return surfaceWords[grid.SurfaceFloor]
	}
	l, err := grid.DecodeSurfaceLayer(g, b)
	if err != nil {
		playFail("decode the surface layer: %v", err)
	}
	return surfaceWords[l.Get(col, row)]
}

var doorWords = map[grid.Door]string{
	grid.DoorNone: "none", grid.DoorOpen: "open", grid.DoorClosed: "closed", grid.DoorLocked: "locked", grid.DoorBarred: "barred", grid.DoorSecret: "secret",
}

func doorAt(g grid.Grid, b []byte, col, row int) string {
	if len(b) == 0 {
		return doorWords[grid.DoorNone]
	}
	l, err := grid.DecodeDoorLayer(g, b)
	if err != nil {
		playFail("decode the doors layer: %v", err)
	}
	return doorWords[l.Get(col, row)]
}

func playReadTerrain(p *playRun, sel map[string]any) observed {
	col, row := selSquare(sel, "at")
	g, res := p.layers()
	return observed{
		"difficult": layerSet(g, res.GetDifficultTerrain(), col, row), "wall": layerSet(g, res.GetWall(), col, row),
		"no_pass": layerSet(g, res.GetNoPass(), col, row), "cover": coverAt(g, res.GetCover(), col, row),
		"surface": surfaceAt(g, res.GetSurface(), col, row), "door": doorAt(g, res.GetDoors(), col, row),
	}
}

func playReadDoor(p *playRun, sel map[string]any) observed {
	col, row := selSquare(sel, "at")
	g, res := p.layers()
	return observed{"value": doorAt(g, res.GetDoors(), col, row)}
}

// playReadMoveCost reads what the mover pays to reach a square, or why it cannot, from the move options.
func playReadMoveCost(p *playRun, sel map[string]any) observed {
	col, row := selSquare(sel, "to")
	res := playCall(p, p.master.combat.GetMoveOptions, &playv1.GetMoveOptionsRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(selString(sel, "who")),
	})
	for _, r := range res.GetReachable() {
		if int(r.GetCol()) == col && int(r.GetRow()) == row {
			return observed{
				"cost": int(r.GetCostDft()), "path": int(r.GetPathDft()), "swim": int(r.GetSwimExtraDft()),
				"climb": int(r.GetClimbExtraDft()), "crawl": int(r.GetCrawlExtraDft()), "left_after": int(r.GetLeftAfterDft()),
			}
		}
	}
	for _, r := range res.GetRefused() {
		if int(r.GetCol()) == col && int(r.GetRow()) == row {
			return observed{"refused": enumWord(r.GetReason(), "MOVE_REFUSAL_")}
		}
	}
	playFail("the square (%d, %d) is in neither list of the move options", col, row)
	return nil
}

// playReadSees reads whether the creature is in the combat as the character's player receives it.
func playReadSees(p *playRun, sel map[string]any) observed {
	who := selString(sel, "who")
	player, ok := p.players[who]
	if !ok {
		playFail("%q is no character of the party: only its player sees through the fog", who)
	}
	res := playCall(p, player.combat.GetEncounter, &playv1.GetEncounterRequest{CampaignId: p.camp})
	target := p.id(selString(sel, "target"))
	return observed{"value": slices.ContainsFunc(res.GetEncounter().GetCombatants(), func(c *playv1.Combatant) bool { return c.GetId() == target })}
}

// playReadZone reads the zone of a spell, optionally of one owner; it is absent when there is none.
func playReadZone(p *playRun, sel map[string]any) observed {
	spell, owner := selString(sel, "spell"), selString(sel, "owner")
	requireSpell(p.h.content, spell)
	var found []*playv1.SpellZone
	for _, z := range p.encounter().GetZones() {
		if z.GetSpellKey() == spell && (owner == "" || z.GetOwnerCombatantId() == p.id(owner)) {
			found = append(found, z)
		}
	}
	switch len(found) {
	case 0:
		return observed{"absent": true}
	case 1:
		return p.zoneOf(found[0])
	}
	playFail("%d zones of %s: name the owner", len(found), spell)
	return nil
}

// requireSpell fails a read whose spell key is no spell of the content: such a key names nothing, and is not absent.
func requireSpell(content *rules.Content, key string) {
	if _, ok := content.SpellDetails(key); !ok {
		playFail("%q is no spell of the content", key)
	}
}

func (p *playRun) zoneOf(z *playv1.SpellZone) observed {
	squares := [][]int{}
	for _, s := range z.GetSquares() {
		squares = append(squares, []int{int(s.GetCol()), int(s.GetRow())})
	}
	occupants := []string{}
	for _, id := range z.GetOccupantIds() {
		occupants = append(occupants, p.labelOf(id))
	}
	slices.Sort(occupants)
	return observed{"shape": enumWord(z.GetShape(), "SPELL_AREA_SHAPE_"), "size_ft": int(z.GetSizeFt()), "squares": squares, "occupants": occupants}
}
