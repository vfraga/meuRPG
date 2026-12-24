package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The end of turn of a creature whose owner leaves the fight (#874): in Grease, which asks at the end of a turn.

// greaseUnderCannon puts the cannon in Grease on Sálvia's turn.
func (f *cannoneers) greaseUnderCannon(t *testing.T) *cave {
	t.Helper()
	f.turnOf(t, "Sálvia")
	f.putCannon(t, 15, 8)
	c := &cave{armed: f.armed}
	c.mustCastArea(t, f.bia, "Sálvia", greaseKey, slotOfLevel(1), at(15, 8), nil)
	return c
}

// greaseEnds are the rounds of the master's lines of Grease catching the cannon at the end of a turn.
func greaseEnds(t *testing.T, c *cave) []int32 {
	t.Helper()
	var out []int32
	for _, r := range c.log(t, c.master, c.get(t, c.master)).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_EFFECT && en.GetEffect().GetSourceKey() == greaseKey &&
				en.GetEffect().GetReason() == "zone_end" && slices.Contains(en.GetEffect().GetTargetLabels(), "Canhão") {
				out = append(out, r.GetRound())
			}
		}
	}
	slices.Sort(out)
	return out
}

func wantGreaseEnds(t *testing.T, c *cave, when string, want ...int32) {
	t.Helper()
	if got := greaseEnds(t, c); !slices.Equal(got, want) {
		t.Errorf("%s: rounds of the cannon's ends of turn = %v, want %v", when, got, want)
	}
}

func TestCannonOfAnOwnerWhoDiesOnItsTurnEndsWithIt(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	c := f.greaseUnderCannon(t)
	f.turnOf(t, cannonOwner)
	f.killOwner(t)
	if got := current(f.get(t, f.master)); got != "Sálvia" {
		t.Errorf("current after the death = %q, want Sálvia", got)
	}
	wantGreaseEnds(t, c, "at the death", 2)
	f.turnOf(t, "Goblin")
	wantGreaseEnds(t, c, "later in the round", 2)
	f.turnOf(t, "Sálvia")
	wantGreaseEnds(t, c, "as the order passes the place", 2, 3)
}

func TestCannonOfAnOwnerWhoDiesInAJointTurnEndsWithIt(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.summonBefore(t)
	p := f.cannonPlan(false)
	p.setup, p.players = true, map[string]int32{cannonOwner: 15, "Toren": 15, "Sálvia": 10}
	e := f.start(t, p)
	f.orderTie(t, e, cannonOwner, "Toren")
	f.begin(t, e)
	c := f.greaseUnderCannon(t)
	f.turnOf(t, cannonOwner)
	f.killOwner(t)
	cannon := f.cannonOf(t, f.master).GetId()
	if got := f.turnStateOf(t, cannon); got != turnEnded {
		t.Errorf("the cannon's turn state = %q, want %q", got, turnEnded)
	}
	wantGreaseEnds(t, c, "at the death", 2)
	f.mustEndPart(t, f.caio, f.get(t, f.master), "Toren")
	if got := current(f.get(t, f.master)); got != "Sálvia" {
		t.Errorf("current after the partner's part = %q, want Sálvia", got)
	}
	wantGreaseEnds(t, c, "after the joint turn", 2)
}

// The owner is first in the order: the pass over its place belongs to the next round, and so does what it does.
func TestCannonOfADeadOwnerEndsItsTurnInTheRoundItsPlaceIsPassed(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.fightWithCannon(t)
	c := f.greaseUnderCannon(t)
	f.turnOf(t, "Toren")
	f.killOwner(t)
	wantGreaseEnds(t, c, "with the owner dead")
	f.turnOf(t, "Sálvia")
	wantGreaseEnds(t, c, "after the order passed the owner's place", 2)
}
