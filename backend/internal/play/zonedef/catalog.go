// Package zonedef is the catalog of the spells that keep an area on the map while they last, over plain values: what each
// zone does, its size, how the cast places it and how it moves, the zone of a table spell and the form a zone row stores.
package zonedef

import (
	"encoding/json"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/wall"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The spells that keep an area on the map while they last (SRD 5.1):
// Spirit Guardians, Moonbeam, Cloudkill, Web, Grease, Entangle, Fog Cloud, Darkness, Stinking Cloud, Silence,
// Spike Growth and Wall of Fire.
// The cast puts a zone on the map (the spell_zones table).
// What the zone does, where it stands and how it moves is written here, one row for each spell, in our own words:
//
//   - Spirit Guardians: an aura around the caster that goes where the caster goes. A creature that
//     comes into it or begins its turn in it makes a Wisdom saving throw and takes radiant damage
//     (half on a pass). The table spares the caster and the caster's allies: the spell lets the
//     caster name who is not affected, and this is the usual choice.
//   - Moonbeam: a narrow column of light at a point. Whoever enters it or begins a turn in it makes a
//     Constitution save for radiant damage (half on a pass). The caster can spend an action on a later
//     turn to move it.
//   - Cloudkill: a fog sphere at a point, which creeps away from the caster by two squares at the start
//     of each of the caster's turns. A Constitution save for poison damage, half on a pass.
//   - Web: a cube of sticky strands at a point. The cast puts its effect on who is inside;
//     the zone adds who comes in later: a Dexterity save on entering or beginning a turn there, and
//     a failure restrains.
//   - Grease: a 10-foot square at a point, with no concentration. Who stands in it at the cast, comes in
//     or ends a turn there makes a Dexterity save or falls prone.
//   - Entangle: a 20-foot square at a point. Only who stands in it at the cast makes a Strength save,
//     and a failure restrains until the spell ends.
//   - Fog Cloud: a sphere of 20 feet of radius at a point, heavily obscured, 20 feet more for each slot above
//     the 1st. It asks nobody; it blocks the sight of the players on a fog map.
//   - Darkness: a sphere of 15 feet of radius at a point, magical darkness. It asks nobody; no light and no
//     darkvision see into it.
//   - Stinking Cloud: a sphere of 20 feet of radius at a point, heavily obscured. A creature completely within
//     it at the start of its turn makes a Constitution save, and a failure spends its action.
//   - Silence: a sphere of 20 feet of radius at a point, ruling sound. It asks nobody. A creature entirely
//     inside it is immune to thunder damage and deafened, and a caster there cannot cast a spell with a verbal
//     component (play/zones_silence.go).
//   - Spike Growth: a cylinder of 20 feet of radius at a point, difficult terrain. It asks no save: a creature
//     that moves through it takes piercing damage for each step ending with a square of it inside (a ride is one).
//   - Wall of Fire: a wall of fire, a line or a ring that the caster lays from a point (play/zones_wall.go). A Dexterity save
//     at the cast for the creatures inside it, fire damage, half on a pass.
//     Later hits ask no save: a creature that enters the wall, or ends its turn inside it or within 10 feet of its
//     damaging side, takes the damage dice.
//
// A creature is hit at most once on a turn by the same zone, whether it came in or began the turn
// inside.
// A wall hits twice when a creature enters it and ends the turn there.
// Spike Growth has no count: it hits on every move.
// For Spirit Guardians, Moonbeam, Cloudkill and Stinking Cloud the cast itself hits nobody: a creature standing in the area when the spell is cast is hit
// when it begins its turn there or comes back in.

// Kind says what a zone does to the creature it catches.
type Kind int

const (
	// Damage is a saving throw, damage on a failure and half of it on a pass.
	Damage Kind = iota
	// Restrain is a saving throw whose failure restrains the creature (Web, Entangle).
	Restrain
	// Prone is a saving throw whose failure knocks the creature prone (Grease).
	Prone
	// open: no save and no trigger; the zone only changes what is seen (Fog Cloud, Darkness) or what is heard
	// (Silence).
	open
	// Retch is a saving throw at the start of a turn of a creature completely inside; a failure spends its action
	// (Stinking Cloud).
	Retch
	// Spikes asks no save: a creature takes damage for each step with a square of it inside, a ride one (Spike Growth).
	Spikes
	// Wall is a wall of squares the caster lays from the point of origin (play/zones_wall.go). The creatures inside it make a
	// saving throw for damage at the cast, half on a pass (Wall of Fire).
	Wall
)

// Sight says how a zone changes what is seen on the map.
type Sight int

const (
	// SightNone changes nothing that is seen.
	SightNone Sight = iota
	// sightCloud: heavily obscured; a line that crosses it is blocked (Fog Cloud, Stinking Cloud).
	sightCloud
	// SightDark is magical darkness; light does not light it and darkvision does not see in it (Darkness).
	SightDark
)

// Def is what a spell's zone is.
type Def struct {
	Kind  Kind
	Shape grid.Shape
	// SizeFt is the radius of a sphere or a cylinder, the side of a cube, the length of a line.
	SizeFt int
	// Placement is how the cast puts the area on the map.
	Placement playv1.AreaPlacement
	// Movement is how the zone changes place, if it does.
	Movement playv1.SpellZoneMovement
	// Save is the ability of the saving throw.
	Save string
	// SparesAllies says the zone does not touch the caster or the caster's allies.
	SparesAllies bool
	// Dice and DType are the damage of a zone whose spell does not give it as a table the cast can read (the
	// zone of a spell with no saving throw: the damage just lands); empty: the cast's own.
	Dice, DType string
	// OnEnter and OnStart say when the zone catches a creature: when it comes in the first time on a turn,
	// when it starts its turn inside.
	OnEnter, OnStart bool
	// OnCast says the zone catches the creatures standing in the area when the spell is cast, and OnTurnEnd the
	// creature that ends its turn inside (Grease) or, for a wall, within 10 feet of its damaging side (Wall of Fire).
	OnCast, OnTurnEnd bool
	// Sight is what the zone does to what is seen (rules/vision).
	Sight Sight
	// growsFt is how much the size grows for each slot level above the spell's own (Fog Cloud).
	growsFt int
	// Level is the spell's own level: the slot of that level adds nothing, and each level above it adds growsFt.
	Level int
	// RestrainKey is the effect a failed save puts on the creature of a restraining zone.
	RestrainKey string
	// Slows says a creature the zone catches moves at half speed for the turn (Spirit Guardians), and
	// Difficult says the squares are difficult terrain (Web, Grease, Entangle); FillsAir that the area fills its volume
	// (Web), so a flier pays it too.
	Slows, Difficult, FillsAir bool
	// Corners says the area spreads around corners: it is the part of the shape the origin reaches.
	Corners bool
	// KeepsCastHits says the cast still hits the creatures inside the area when the spell is cast (the
	// effect Web puts on them).
	KeepsCastHits bool
	// Silences says the creatures inside the zone are deafened and immune to thunder damage, and that no spell with a
	// verbal component is cast from inside it (Silence).
	Silences bool
	// Wholly says a creature is inside only with every square of its space that is on the grid (the SRD's "completely"
	// and "entirely": Stinking Cloud, Silence); else with any square.
	Wholly bool
	// call is the key of the master's call the spell leaves to the table (a line on the master's zone card).
	call string
}

// The sizes the spells give their areas, in feet.
const (
	spiritGuardiansFt = 15
	moonbeamFt        = 5
	cloudkillFt       = 20
	webFt             = 20
	greaseFt          = 10
	entangleFt        = 20
	fogCloudFt        = 20
	darknessFt        = 15
	stinkingCloudFt   = 20
	silenceFt         = 20
	spikeGrowthFt     = 20
)

// The damage Spike Growth deals for each square a creature enters in its area.
const (
	spikeDice   = "2d4"
	spikeDamage = "damage-type:piercing"
)

// MoveRangeFt is how far the caster moves an area with an action (Moonbeam), and DriftFt how far a
// drifting area goes at the start of each of the caster's turns (Cloudkill).
const (
	MoveRangeFt = 60
	DriftFt     = 10
)

// The effects the restraining zones put on a creature (combat_effects.json).
const (
	webRestrainedKey      = "effect:web-restrained"
	entangleRestrainedKey = "effect:entangle-restrained"
)

// Defs is the table of the SRD zones, by the spell's key.
var Defs = map[string]Def{
	"spell:fog-cloud": {
		Kind: open, Shape: grid.ShapeSphere, SizeFt: fogCloudFt, growsFt: fogCloudFt, Level: 1, Corners: true, Sight: sightCloud, call: "master_wind",
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
	"spell:darkness": {
		Kind: open, Shape: grid.ShapeSphere, SizeFt: darknessFt, Corners: true, Sight: SightDark, call: "master_light",
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
	"spell:stinking-cloud": {
		Kind: Retch, OnStart: true, Wholly: true, Shape: grid.ShapeSphere, SizeFt: stinkingCloudFt, Save: "con", Corners: true, Sight: sightCloud, call: "master_breath",
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
	"spell:spike-growth": {
		Kind: Spikes, Shape: grid.ShapeCylinder, SizeFt: spikeGrowthFt, Difficult: true, Dice: spikeDice, DType: spikeDamage,
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
	"spell:silence": {
		Kind: open, Shape: grid.ShapeSphere, SizeFt: silenceFt, Silences: true, Wholly: true,
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
	"spell:wall-of-fire": {
		Kind: Wall, OnCast: true, OnEnter: true, OnTurnEnd: true, Shape: grid.ShapeLine, SizeFt: wall.LineFt, Save: "dex", Sight: sightCloud,
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
	"spell:spirit-guardians": {
		Kind: Damage, OnEnter: true, OnStart: true, Shape: grid.ShapeSphere, SizeFt: spiritGuardiansFt, Save: "wis", SparesAllies: true, Slows: true,
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_CASTER, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FOLLOWS_CASTER,
	},
	"spell:moonbeam": {
		Kind: Damage, OnEnter: true, OnStart: true, Shape: grid.ShapeCylinder, SizeFt: moonbeamFt, Save: "con",
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_ACTION, call: "master_moonlight",
	},
	"spell:cloudkill": {
		Kind: Damage, OnEnter: true, OnStart: true, Shape: grid.ShapeSphere, SizeFt: cloudkillFt, Save: "con", Corners: true,
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_DRIFTS,
	},
	"spell:web": {
		Kind: Restrain, OnEnter: true, OnStart: true, Shape: grid.ShapeCube, SizeFt: webFt, Save: "dex", KeepsCastHits: true, Difficult: true, FillsAir: true,
		RestrainKey: webRestrainedKey, call: "master_webs",
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
	"spell:grease": {
		Kind: Prone, OnCast: true, OnEnter: true, OnTurnEnd: true, Shape: grid.ShapeCube, SizeFt: greaseFt, Save: "dex", Difficult: true,
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
	"spell:entangle": {
		Kind: Restrain, OnCast: true, Shape: grid.ShapeCube, SizeFt: entangleFt, Save: "str", Difficult: true, RestrainKey: entangleRestrainedKey,
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	},
}

// Of is the zone one of the twelve SRD spells keeps.
func Of(spellKey string) (Def, bool) {
	d, ok := Defs[spellKey]
	return d, ok
}

// OfSpell is the zone a spell keeps, if it keeps one: the row of the twelve SRD spells, or the table spell's own
// area, which the master wrote as the model says. Both are the same value, so the zone is made and worked the
// same way from either.
func OfSpell(sp link.Spell) (Def, bool) {
	if d, ok := Of(sp.Key); ok {
		return d, true
	}
	if sp.Zone == nil {
		return Def{}, false
	}
	return ofRule(sp), true
}

// ofRule is the definition of a table spell's zone: the spell's area, saving throw and damage, and the
// trigger and the following the master chose.
func ofRule(sp link.Spell) Def {
	d := Def{
		Kind: Damage, Shape: grid.Shape(sp.AreaShape), SizeFt: sp.AreaSizeFt, Save: sp.SaveAbility, Corners: sp.SpreadsAroundCorners,
		OnStart: sp.Zone.Trigger != rules.ZoneFirstEntry, OnEnter: sp.Zone.Trigger != rules.ZoneStartOfTurn,
		Placement: playv1.AreaPlacement_AREA_PLACEMENT_POINT, Movement: playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FIXED,
	}
	if sp.Zone.FollowsCaster {
		d.Placement, d.Movement = playv1.AreaPlacement_AREA_PLACEMENT_CASTER, playv1.SpellZoneMovement_SPELL_ZONE_MOVEMENT_FOLLOWS_CASTER
	}
	return d
}

// storedJSON is what a zone row keeps of the definition of a table spell's zone.
type storedJSON struct {
	Shape     string `json:"shape"`
	SizeFt    int    `json:"size_ft"`
	Placement int32  `json:"placement"`
	Movement  int32  `json:"movement"`
	Save      string `json:"save,omitempty"`
	OnEnter   bool   `json:"on_enter,omitempty"`
	OnStart   bool   `json:"on_start,omitempty"`
	Corners   bool   `json:"corners,omitempty"`
}

// Stored is the definition as the zone row keeps it, nil for one of the twelve SRD spells (the code's table is its truth).
func Stored(spellKey string, d Def) []byte {
	if _, srd := Of(spellKey); srd {
		return nil
	}
	body, _ := json.Marshal(storedJSON{ // plain values: they cannot fail to encode
		Shape: string(d.Shape), SizeFt: d.SizeFt, Placement: int32(d.Placement), Movement: int32(d.Movement), Save: d.Save,
		OnEnter: d.OnEnter, OnStart: d.OnStart, Corners: d.Corners,
	})
	return body
}

// FromStored reads the definition a zone row keeps.
func FromStored(raw []byte) (Def, bool) {
	var j storedJSON
	if json.Unmarshal(raw, &j) != nil || j.Shape == "" {
		return Def{}, false
	}
	return Def{
		Kind: Damage, Shape: grid.Shape(j.Shape), SizeFt: j.SizeFt, Placement: playv1.AreaPlacement(j.Placement),
		Movement: playv1.SpellZoneMovement(j.Movement), Save: j.Save, OnEnter: j.OnEnter, OnStart: j.OnStart, Corners: j.Corners,
	}, true
}

// Burns says the zone deals the damage of its spell to a creature it catches, half of it on a passed save.
func (d Def) Burns() bool { return d.Kind == Damage || d.Kind == Wall }

// OnGround says the area's difficult terrain lies on the ground: a creature in the air is spared that terrain and Spike
// Growth's damage; its saves are as for any creature.
func (d Def) OnGround() bool { return d.Difficult && !d.FillsAir }

// Area is the zone's shape and size for the geometry of the map.
func (d Def) Area() grid.Area { return grid.Area{Shape: d.Shape, SizeFt: d.SizeFt} }

// SizeAt is the size of the zone cast with a slot: the catalog's, plus growsFt for each level above the spell's own.
func (d Def) SizeAt(spellLevel, slotLevel int) int {
	return d.SizeFt + d.growsFt*max(slotLevel-spellLevel, 0)
}

// WithSize gives the spell the size its zone has at the slot of the cast.
func WithSize(sp link.Spell, slotLevel int) link.Spell {
	if d, ok := OfSpell(sp); ok && d.growsFt > 0 {
		sp.ZoneSizeFt = d.SizeAt(sp.Level, slotLevel)
	}
	return sp
}

// Notes are the keys of what else the zone does, for the screens. The master's calls are the master's alone: the caster's
// player gets the other notes and no call.
func (d Def) Notes(master bool) []string {
	var out []string
	if d.Slows {
		out = append(out, "speed_halved")
	}
	if d.Difficult {
		out = append(out, "difficult_terrain")
	}
	if d.Kind == Restrain {
		out = append(out, "restrains")
	}
	if d.call != "" && master {
		out = append(out, d.call)
	}
	return out
}
