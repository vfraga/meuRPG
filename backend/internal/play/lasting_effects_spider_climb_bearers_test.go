package play

import "testing"

// Spider Climb on creatures that are not a player's hero: a beast form, a familiar and an NPC.

// A beast form's walking speed is the one that counts (the wolf walks 40 ft, the half-elf 30).
func TestSpiderClimbInABeastForm(t *testing.T) {
	t.Parallel()
	s := newShapers(t)
	e := s.fight(t)
	s.mustAddEffect(t, e, spiderClimbKey, []string{"Sálvia"}, nil)
	s.wantClimbNow(t, "Sálvia", 300, 300, 0)
	s.mustAssume(t, s.bia, s.bri, wolfKey)
	s.wantClimbNow(t, "Sálvia", 400, 400, 0)
	wantSpiderCard(t, cardOf(t, byLabel(t, s.get(t, s.master), "Sálvia"), spiderClimbKey))
	s.mustLeave(t, s.bia, s.bri)
	s.wantClimbNow(t, "Sálvia", 300, 300, 0)
}

// The owl walks 5 ft and flies 60: it climbs 5 ft.
func TestSpiderClimbOnAFamiliar(t *testing.T) {
	t.Parallel()
	a, e := familiarFight(t, false)
	a.mustAddEffect(t, e, spiderClimbKey, []string{"Nanquim"}, nil)
	a.wantClimbNow(t, "Nanquim", 50, 50, 0)
}

func TestSpiderClimbCastOnAnNPC(t *testing.T) {
	t.Parallel()
	c, e := newClimbCave(t)
	c.put(t, "Goblin 1", 6, 8) // beside Pensantus
	c.spider(t, e, "Goblin 1")
	walk := c.who(t, c.master, "Goblin 1").GetSpeedsNow().GetWalkDft()
	c.wantClimbNow(t, "Goblin 1", walk, walk, 0)
	wantSpiderCard(t, cardOf(t, c.who(t, c.master, "Goblin 1"), spiderClimbKey))
}
