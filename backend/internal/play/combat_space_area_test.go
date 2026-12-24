package play

import (
	"slices"
	"testing"
)

// Spell areas and a creature of 2 x 2 squares (#973).

func TestSpaceAnAreaOverOnlyAFarSquareCatchesTheOgre(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	e := c.spaceFight(t)
	c.passTo(t, e, "Pensantus")
	c.aim(t, map[string][2]int32{"Ogro": {17, 5}, "Pensantus": {17, 7}})
	// The cube of Thunderwave toward the east holds columns 18 to 20, rows 6 to 8: of the ogre, only (18, 6).
	res, err := c.preview(t, c.ana, "Pensantus", thunderwave, slotOfLevel(1), nil, toward(1, 0))
	if err != nil {
		t.Fatalf("PreviewSpellArea() error = %v", err)
	}
	if !squareIn(res, 18, 6) || squareIn(res, 17, 5) || squareIn(res, 18, 5) || squareIn(res, 17, 6) {
		t.Fatalf("the cube is not over (18, 6) alone of the ogre's squares: %v", res.GetSquares())
	}
	if got := labelsOfTargets(res); !slices.Contains(got, "Ogro") {
		t.Errorf("the area holds %v, want the ogre", got)
	}
}

func TestSpaceSilenceNeedsEverySquareOfTheOgre(t *testing.T) {
	t.Parallel()
	c := silenceCave(t)
	c.castSilence(t, 12, 7)
	// The sphere of radius 4 reaches (16, 7) and not (17, 7): the ogre stored on (16, 7) is only partly in.
	c.mustMove(t, c.master, "Ogro", 16, 7)
	z := c.oneZone(t, c.master, silenceKey)
	if !zoneHas(z, 16, 7) || zoneHas(z, 17, 7) {
		t.Fatalf("the sphere does not split the ogre's space: %v", z.GetSquares())
	}
	if hasCondition(c.get(t, c.master), t, "Ogro", conditionDeafened) {
		t.Error("the ogre partly in the sphere is deafened, want not silenced")
	}
}
