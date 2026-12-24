// Package landing judges the square a teleport is to put its caster on, over plain values.
package landing

const mistyStepReachFt = 30

// ReachFt is how far each teleport spell takes the caster, in feet.
var ReachFt = map[string]int{"spell:misty-step": mistyStepReachFt}

// Why is what keeps the caster off a square, as an event keeps it.
type Why string

const (
	// Far is a square farther than the spell reaches.
	Far Why = "far"
	// Unseen is a square the caster does not see.
	Unseen Why = "unseen"
	// Wall is a wall on the square.
	Wall Why = "wall"
	// Creature is a creature on the square.
	Creature Why = "creature"
	// Unavailable is a cause no reader is told: a refusal that names none, or a space past the edge.
	Unavailable Why = "unavailable"
)

var sentencesPt = map[Why]string{
	Far:      "O espaço escolhido ficou longe demais.",
	Unseen:   "O espaço escolhido ficou fora de vista.",
	Wall:     "Havia uma parede no espaço escolhido.",
	Creature: "Havia uma criatura no espaço escolhido.",
}

// Facts is what is true of a square and of who casts.
type Facts struct {
	// Master says the master casts.
	Master bool
	// Accepted says the cast was already accepted and only now takes place: nothing refuses it any more.
	Accepted bool
	// Far and Unseen are the reach and the sight of the caster.
	Far, Unseen bool
	// OffMap is a part of the caster's space past the edge of the map, which everybody sees.
	OffMap bool
	// Wall is a wall that is there; KnownWall one on the terrain the player knows.
	Wall, KnownWall bool
	// Taken is a creature that is there; SeenTaken one the player sees.
	Taken, SeenTaken bool
}

// Judge answers one of three: free (false, ""), refused (true, why), with nothing spent, or a cast that fails
// (false, why). A refusal is Wall or Creature for the master, whom the caller warns of the reach and for whom it never
// sets Far, and Far or Unavailable for a player. A space past the edge is Unavailable for both.
func Judge(f Facts) (refused bool, why Why) {
	switch {
	case f.Accepted:
		return false, f.blocks()
	case f.Far:
		return true, Far
	case f.OffMap:
		return true, Unavailable
	case f.Master:
		why = f.blocks()
		return why == Wall || why == Creature, why
	case f.Unseen || f.KnownWall || f.SeenTaken:
		return true, Unavailable
	}
	return false, f.blocks()
}

// blocks is the first thing that keeps the caster off the square, or "". The master is not held to sight.
func (f Facts) blocks() Why {
	switch {
	case f.Far:
		return Far
	case f.Unseen && !f.Master:
		return Unseen
	case f.OffMap:
		return Unavailable
	case f.Wall:
		return Wall
	case f.Taken:
		return Creature
	}
	return ""
}

// Miss is what an event keeps of a cast that failed; the zero value is a cast that did not.
type Miss struct {
	Failed    bool `json:"failed,omitempty"`
	FailedWhy Why  `json:"failed_why,omitempty"`
}

// MissOf is what is kept of a cast that why keeps from its square: nothing for "".
func MissOf(why Why) Miss { return Miss{Failed: why != "", FailedWhy: why} }

// Read is the failure as a reader gets it: that the cast failed, and the sentence of the cause for who reads it.
func (o Miss) Read(cause bool) (failed bool, whyPt string) {
	if cause {
		whyPt = sentencesPt[o.FailedWhy]
	}
	return o.Failed, whyPt
}
