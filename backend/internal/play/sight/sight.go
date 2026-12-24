// Package sight answers whether one creature sees another now (SRD 5.1, "Vision and Light", "Senses" and the conditions),
// over plain values: the observer's senses, what it and its subject are under, the distance and the map's own answer.
package sight

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/vision"
)

// Look is one creature looking at another.
type Look struct {
	// Senses are the observer's special senses.
	Senses link.Senses
	// Blinded and Deafened are the observer's conditions.
	Blinded, Deafened bool
	// Invisible, Outlined (Faerie Fire), Unnoticed (a hide the observer did not notice) and Airborne are the subject's.
	Invisible, Outlined, Unnoticed, Airborne bool
	// DistanceSqFt is the squared distance between their squares' centers, as the fog map measures it (vision.DistSqFt); it
	// counts only when Measured, when both have a square on a map.
	DistanceSqFt int
	Measured     bool
}

// Sees says whether the observer sees the subject. onMap says whether the map's light, walls and clouds let these senses
// see the subject's square; it is nil where there is no fog, and then they do not count. A creature that the master hides
// from a player is the caller's to leave out first: no sense passes that.
func (l Look) Sees(onMap func(vision.Senses) bool) bool {
	// Tremorsense feels through walls, light and clouds, but not what is in the air.
	if l.feels() {
		return true
	}
	senses, ok := l.sensesLeft()
	return ok && (onMap == nil || onMap(senses))
}

// WithoutSight says the observer reaches the subject by something other than ordinary sight: it is blinded, or has
// tremorsense, blindsight or truesight that reaches it (SRD 5.1, Blur). onMap is as in Sees.
func (l Look) WithoutSight(onMap func(vision.Senses) bool) bool {
	return l.Blinded || l.unsighted().Sees(onMap)
}

// WithoutSightFromAny is WithoutSight for an observer that looks out of several squares, as in SeesFromAny.
func (l Look) WithoutSightFromAny(from []grid.Square, to grid.Space, onMap func(grid.Space, vision.Senses) bool) bool {
	return l.Blinded || l.unsighted().SeesFromAny(from, to, onMap)
}

// unsighted is the look at a subject no eye can see: what still reaches it is not ordinary sight.
func (l Look) unsighted() Look {
	l.Invisible, l.Outlined, l.Unnoticed = true, false, false
	return l
}

// Pair is what the two sides of an attack perceive of each other.
type Pair struct {
	// AttackerPerceived says the target perceives the attacker, TargetPerceived that the attacker perceives the target.
	AttackerPerceived, TargetPerceived bool
	// AttackerNeedsNoSight says the attacker reaches the target without relying on sight (Look.WithoutSight).
	AttackerNeedsNoSight bool
}

// SeesFromAny is Sees for an observer that looks out of several squares (from): tremorsense goes by l's own distance,
// that of its whole space, and every other sense by the distance from one of those squares to the subject's space (to)
// and the map's answer from that square.
func (l Look) SeesFromAny(from []grid.Square, to grid.Space, onMap func(grid.Space, vision.Senses) bool) bool {
	if l.feels() {
		return true
	}
	l.Senses.TremorsenseFt = 0
	return slices.ContainsFunc(from, func(sq grid.Square) bool {
		one := grid.Space{At: sq}
		dc, dr := grid.Gap(one, to)
		l.DistanceSqFt = vision.DistSqFt(grid.Square{}, grid.Square{Col: dc, Row: dr})
		return l.Sees(func(v vision.Senses) bool { return onMap(one, v) })
	})
}

// feels says whether tremorsense reaches the subject.
func (l Look) feels() bool { return !l.Airborne && l.inRange(l.Senses.TremorsenseFt) }

// sensesLeft are the senses that can see this subject; false when none can.
func (l Look) sensesLeft() (vision.Senses, bool) {
	blindsight := l.Senses.BlindsightFt
	if l.Deafened && l.Senses.BlindsightNeedsHearing {
		blindsight = 0
	}
	switch {
	case l.Unnoticed || l.Blinded:
		return vision.Senses{BlindsightFt: blindsight}, l.inRange(blindsight)
	case l.Invisible && !l.Outlined:
		senses := vision.Senses{BlindsightFt: blindsight, TruesightFt: l.Senses.TruesightFt}
		return senses, l.inRange(blindsight) || l.inRange(l.Senses.TruesightFt)
	}
	return vision.Senses{
		DarkvisionFt: l.Senses.DarkvisionFt, BlindsightFt: blindsight,
		TruesightFt: l.Senses.TruesightFt, DevilsSightFt: l.Senses.DevilsSightFt,
	}, true
}

// inRange says a sense of this range reaches the subject. A distance that is not measured is in every range.
func (l Look) inRange(ft int) bool {
	return ft > 0 && (!l.Measured || l.DistanceSqFt <= ft*ft)
}
