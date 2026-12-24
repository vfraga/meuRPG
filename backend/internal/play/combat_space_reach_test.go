package play

import "testing"

// The reach of and against a creature of 2 x 2 squares is measured from its nearest square (#973), and only leaving
// the reach of its whole space provokes.

func TestSpaceMeleeReachesTheNearestSquare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, attacker, key, target string
		ogreAttacks                 bool
	}{
		{"the player attacks the ogre", "Toren", battleaxe, "Ogro", false},
		{"the ogre attacks the player", "Ogro", sword, "Toren", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			e := c.spaceFight(t)
			c.mustMove(t, c.master, "Ogro", 17, 5)
			c.mustMove(t, c.master, "Toren", 19, 5) // next to (18, 5), two squares from (17, 5)
			u := c.caio
			if tc.ogreAttacks {
				c.passTo(t, e, "Ogro")
				u = c.master
			}
			tg := targetOf(c.mustOptions(t, u, c.get(t, u), tc.attacker), tc.key, tc.target)
			if tg == nil || tg.GetDistanceFt() != 5 || tg.GetTooFar() {
				t.Errorf("%s in the targets = %v, want distance_ft 5 and not too far", tc.target, tg)
			}
			if _, err := c.attack(t, u, c.get(t, u), tc.attacker, tc.key, tc.target, d20(2)); err != nil {
				t.Errorf("RollAttack(%s on %s) error = %v, want it accepted", tc.attacker, tc.target, err)
			}
		})
	}
}

func TestSpaceOpportunityAttackFollowsTheWholeBody(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		from, to [2]int32
		offers   int
	}{
		{"along the body, staying beside it", [2]int32{16, 5}, [2]int32{16, 7}, 0},
		{"leaving every square", [2]int32{19, 6}, [2]int32{21, 6}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCave(t)
			c.spaceFight(t)
			c.mustMove(t, c.master, "Ogro", 17, 5) // covers (17..18, 5..6)
			c.mustMove(t, c.master, "Toren", tc.from[0], tc.from[1])
			res, err := c.moveResponse(t, c.caio, "Toren", tc.to[0], tc.to[1])
			if err != nil {
				t.Fatalf("MoveCombatant(Toren to %v) error = %v", tc.to, err)
			}
			offers := c.offersOf(t, c.master)
			if len(offers) != tc.offers || res.GetProvoked() != (tc.offers > 0) {
				t.Fatalf("offers = %v, provoked %v; want %d offers", offers, res.GetProvoked(), tc.offers)
			}
			for _, o := range offers {
				if o.GetReactorId() != c.id(t, "Ogro") {
					t.Errorf("the offer is for %s, want the ogre", o.GetReactorLabel())
				}
			}
		})
	}
}
