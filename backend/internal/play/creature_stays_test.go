package play

import "testing"

// The line that says until when a character's creature stays (#874). These tests need the database
// (MEURPG_TEST_DATABASE_URL).

func TestStays_TheOwnerAndTheMasterReadHowLongASummonedCreatureStays(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.summonBefore(t)
	for who, u := range map[string]*user{"owner": f.ana, "master": f.master} {
		if got := f.mustCreatures(t, u, f.gaia)[0].GetStaysPt(); got != cannonStays {
			t.Errorf("%s reads stays_pt %q, want %q", who, got, cannonStays)
		}
	}
}

// Passes today: a guard. A creature the master gives by hand has no summon, so no time.
func TestStays_ACreatureGivenByTheMasterHasNoLine(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.give(t, f.gaia, f.cannonKey, "Presente")
	if got := f.mustCreatures(t, f.ana, f.gaia)[0].GetStaysPt(); got != "" {
		t.Errorf("stays_pt = %q, want none", got)
	}
}

// Passes today: a guard. Find Familiar is instantaneous.
func TestStays_AnInstantaneousSummonHasNoLine(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustCastSummon(t, a.ana, a.pens, findFamiliar, nil, 0, []string{"monster:owl"}, "Nanquim")
	if got := a.mustCreatures(t, a.ana, a.pens)[0].GetStaysPt(); got != "" {
		t.Errorf("stays_pt = %q, want none", got)
	}
}
