// Package moving is the arithmetic of a combatant's movement over plain values (SRD 5.1): its speed on each surface, how it
// moves on the grid, the cost of standing up and mounting and the limits of its jumps, the squares it can go to, is placed on or
// is pushed to, and the area a step enters, a wall's included. It reads
// no store: play fills a Body from the combatant.
package moving

import (
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Body is what a combatant's movement is worked out from. Speeds are in feet, distances in tenths of a foot.
type Body struct {
	WalkFt, FlyFt, SwimFt, ClimbFt int32
	// Airborne says the creature is in the air, as the combat keeps it, and Hovers that its fly speed hovers (SRD 5.1,
	// stat block).
	Airborne, Hovers bool
	// Prone is the Prone condition; Stopped a condition or effect that takes the speed away.
	Prone, Stopped, Dashed bool
	// SpeedAddFt and SpeedPct are what the effects add to each speed and leave of it (a percent; 0 changes nothing).
	SpeedAddFt, SpeedPct int32
	// UsedDFt is what was spent this turn and RunDFt what was walked just before (the running start).
	UsedDFt, RunDFt int32
	Size            grid.Size
	// The jump numbers copied from the sheet when the combatant joined; JumpDoubled is Step of the Wind's turn.
	JumpLongDFt, JumpLongBonusDFt, JumpHighDFt int32
	JumpDoubled                                bool
}

// Using different speeds (#819, SRD 5.1 "Using Different Speeds"): each speed is the limit on its surface. A step is allowed while
// what was spent this turn plus the cost up to it is within the speed of the surface it enters; switching from one speed to
// another takes what was spent from the new one, and with nothing left the move ends.
//
// The floor's speed is the flying one in the air and the walking one on the ground, and with neither the best of swimming and
// climbing. The water's is the swim speed and the climbable surface's the climb speed, when the combatant has them; without
// one the surface is held to the floor's speed and keeps its extra cost. In the air a creature flies over every surface (see
// docs/architecture/play/movement.md). Dash, the effects and the conditions that take the speed away apply to each
// speed alike.

// Two questions, two methods. "Is it in the air now" is InTheAir, the fact the combat keeps: crawling, the terrain, the
// zones, the pushes and the running start read it, with or without a map. "Does it fly at its best" is FliesBest, which only
// the speeds answer: GetMoveOptions reports it as the flier of a combat without a map.

// ClimbingAsWalk is the creature with a climbing speed equal to its walking speed when on says an effect gives it one
// (Spider Climb): a better climbing speed of its own stays, and a walking speed of 0 gives none.
func (b Body) ClimbingAsWalk(on bool) Body {
	if on {
		b.ClimbFt = max(b.ClimbFt, b.WalkFt)
	}
	return b
}

// InTheAir says the creature is in the air.
func (b Body) InTheAir() bool { return b.Airborne }

// FliesBest says the creature has a fly speed and it is the better of its speeds: one that walks faster than it flies (walk 60,
// fly 10) does not.
func (b Body) FliesBest() bool { return b.FlyFt > 0 && b.FlyFt >= b.WalkFt }

// MayChoose says the creature may walk or fly: it has both speeds and does not hover.
func (b Body) MayChoose() bool { return b.WalkFt > 0 && b.FlyFt > 0 && !b.Hovers }

// Crawls says the creature moves by crawling: Prone and on the ground.
func (b Body) Crawls() bool { return b.Prone && !b.InTheAir() }

// MustStandUpFirst says a player may not jump until the creature stands up: it is Prone, in the air or not (SRD 5.1, "Being
// Prone": its only movement option is to crawl). The master is never refused.
func (b Body) MustStandUpFirst(master bool) bool { return b.Prone && !master }

// crawlFactor is what a crawl costs per foot (SRD 5.1, "Being Prone": 1 extra foot for each).
const crawlFactor = 2

// CrawlFactor is what a foot of a move costs a creature, where there is no square to price it on: crawlFactor when it crawls, else 1.
func (b Body) CrawlFactor() int {
	if b.Crawls() {
		return crawlFactor
	}
	return 1
}

// Mover says how the creature moves on the grid: one in the air is a flier (difficult terrain, water and
// climbing cost it nothing); one with a swimming or a climbing speed swims or climbs for free (SRD 5.1: otherwise each foot costs
// 1 extra); a prone one on foot crawls (1 extra foot per foot). Any creature squeezes; only one bigger than a square
// (grid.Mover.Side) ever does.
func (b Body) Mover() grid.Mover {
	return grid.Mover{Flier: b.InTheAir(), Swims: b.SwimFt > 0, Climbs: b.ClimbFt > 0, Crawls: b.Crawls(), Size: b.Size, Squeezes: true}
}

// floorFt is the floor's speed, in feet: the one of the way the creature moves now, else the other, else BestFt.
func (b Body) floorFt() int32 {
	switch {
	case b.InTheAir() && b.FlyFt > 0:
		return b.FlyFt
	case b.WalkFt > 0:
		return b.WalkFt
	}
	return b.BestFt()
}

// BestFt is the best speed on the floor, in feet: the better of walking and flying, and for a creature with neither (a shark, a spider on
// its web) the better of swimming and climbing. A swim or climb speed is the speed of its own surface (Speeds, SRD 5.1 "Using
// Different Speeds") and lifts the extra cost of the water and the climb (SRD 5.1, "Climbing, Swimming, and Crawling").
func (b Body) BestFt() int32 {
	if speed := max(b.WalkFt, b.FlyFt); speed > 0 {
		return speed
	}
	return max(b.SwimFt, b.ClimbFt)
}

// speedAtDFt is a speed in feet as the turn's speed in tenths of a foot: what the Dash, the effects and the conditions leave of it.
func (b Body) speedAtDFt(ft int32) int {
	if b.Stopped {
		return 0 // grappled, restrained and the like; the lethargy of a Velocidade that ended (RN-22)
	}
	speed := max(0, int(ft)+int(b.SpeedAddFt)) * 10
	if b.Dashed {
		speed *= 2
	}
	if b.SpeedPct > 0 {
		speed = speed * int(b.SpeedPct) / 100
	}
	return speed
}

// At is a speed in feet as the creature has it now, in tenths of a foot, 0 for a kind it does not have (0 ft): the one the counters
// are taken from.
func (b Body) At(ft int32) int {
	if ft <= 0 {
		return 0
	}
	return b.speedAtDFt(ft)
}

// Speeds is the speed on each surface and what was spent this turn.
func (b Body) Speeds() grid.Speeds {
	floor := b.speedAtDFt(b.floorFt())
	sp := grid.Speeds{UsedDFt: int(b.UsedDFt), FloorDFt: floor, WaterDFt: floor, ClimbDFt: floor}
	if !b.InTheAir() {
		if b.SwimFt > 0 {
			sp.WaterDFt = b.speedAtDFt(b.SwimFt)
		}
		if b.ClimbFt > 0 {
			sp.ClimbDFt = b.speedAtDFt(b.ClimbFt)
		}
	}
	return sp
}

// FreshSpeeds is Speeds at the start of a turn: nothing spent and no Dash.
func (b Body) FreshSpeeds() grid.Speeds {
	b.UsedDFt, b.Dashed = 0, false
	return b.Speeds()
}

// ReadiedSpeeds are the speeds of a readied move (SRD 5.1 Ready): each surface's fresh speed, held to the limit the readier
// chose. The turn's own movement and its Dash do not count.
func (b Body) ReadiedSpeeds(limit int) grid.Speeds {
	sp := b.FreshSpeeds()
	sp.FloorDFt, sp.WaterDFt, sp.ClimbDFt = min(sp.FloorDFt, limit), min(sp.WaterDFt, limit), min(sp.ClimbDFt, limit)
	return sp
}

// halfSpeedDivisor: standing up, mounting and dismounting cost half the speed (SRD 5.1, "Being Prone", "Mounting and Dismounting").
const halfSpeedDivisor = 2

// HalfSpeedDFt is half the speed of the surface the creature is on, in tenths of a foot and rounded down: what standing up from
// Prone (SRD 5.1, "Being Prone") and mounting or dismounting (SRD 5.1, "Mounting and Dismounting") cost. The Dash does not count: it
// adds movement, not speed (SRD 5.1, "Dash").
func (b Body) HalfSpeedDFt(on grid.Surface) int {
	b.Dashed = false
	return b.Speeds().Limit(on) / halfSpeedDivisor
}

// jumps are the creature's limits, doubled for the turn the monk used Step of the Wind (the standing jump is half of the running
// one, without the Thief's bonus).
func (b Body) jumps() combat.Jumps {
	return combat.FromRunning(int(b.JumpLongDFt), int(b.JumpLongBonusDFt), int(b.JumpHighDFt)).WithStepOfTheWind(b.JumpDoubled)
}

// LongJumpDFt is the limit of a long jump, with or without a running start.
func (b Body) LongJumpDFt(running bool) int { return b.jumps().Long(running) }

// HighJumpDFt is the limit of a high jump, with or without a running start.
func (b Body) HighJumpDFt(running bool) int { return b.jumps().High(running) }

// MostLeftDFt is the most left on any surface: the circle the options look at, and where a move can possibly end.
func MostLeftDFt(sp grid.Speeds) int {
	return max(sp.LeftAt(grid.SurfaceFloor), sp.LeftAt(grid.SurfaceWater), sp.LeftAt(grid.SurfaceClimb))
}

// WithSpeeds is the mover with its speeds set, for a move whose cost is `factor` times the length of its line (a drag at half speed
// is 2). The line's cost is checked against what is left on each surface divided by the factor, rounded down, so that the cost it
// charges (the line times the factor) never goes past what is left, whatever the amount spent.
func WithSpeeds(m grid.Mover, sp grid.Speeds, factor int) grid.Mover {
	factor = max(factor, 1)
	used := sp.UsedDFt / factor
	left := func(limit int) int { return used + max(limit-sp.UsedDFt, 0)/factor }
	sp.FloorDFt, sp.WaterDFt, sp.ClimbDFt = left(sp.FloorDFt), left(sp.WaterDFt), left(sp.ClimbDFt)
	sp.UsedDFt = used
	m.Speeds = &sp
	return m
}

// StandUpCostDFt is what standing up costs, in tenths of a foot: half the speed of the surface it stands on, and 0 when it is not
// Prone or has no speed (the call is then refused).
func (b Body) StandUpCostDFt(standing grid.Surface) int {
	if !b.Prone {
		return 0
	}
	return b.HalfSpeedDFt(standing)
}

// NoSpeed are the conditions that leave a creature with no speed (SRD 5.1):
// grappled and restrained set it to 0, and a paralyzed, petrified, stunned or
// unconscious creature cannot move at all. (Prone does not set the speed to 0: standing
// up costs half of it, see combat_standup.go.)
var NoSpeed = []string{
	"condition:grappled", "condition:restrained", "condition:paralyzed", "condition:petrified", "condition:stunned", "condition:unconscious",
}
