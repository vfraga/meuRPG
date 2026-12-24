package play

import "testing"

// The duplicates do nothing against a creature that cannot see, that relies on a sense other than
// sight (blindsight, tremorsense), or that perceives illusions as false (truesight): SRD 5.1,
// Mirror Image.

type mirrorSense struct {
	name, key string
	theatre   bool
	blinded   bool
	spared    bool
}

func runMirrorSense(t *testing.T, tc mirrorSense) {
	t.Helper()
	c := newCaveFrom(t, mirrorHeroes(t))
	b := beast{"Vigia", tc.key, 5, 9} // beside Pensantus at (5,8), with room for a Large creature
	e := c.bestiaryFight(t, tc.theatre, b)
	e = c.passTo(t, e, "Pensantus")
	c.mirror(t, e)
	c.mustMirror(t)
	e = c.passTo(t, e, b.label)
	if tc.blinded {
		c.setConditions(t, e, b.label, "condition:blinded")
	}
	lists := c.mustOptions(t, c.master, e, b.label).GetAttackTargets()
	if len(lists) == 0 {
		t.Fatalf("%s has no attack", b.label)
	}
	// The dice in the order they would be rolled, then a sentinel that must stay in the queue.
	switch {
	case !tc.spared:
		c.h.roller.queue(14, 15, heldSentinel)
	case tc.blinded:
		c.h.roller.queue(15, 12, heldSentinel)
	default:
		c.h.roller.queue(15, heldSentinel)
	}
	res := c.mustAttack(t, c.master, e, b.label, lists[0].GetAttackKey(), "Pensantus", inAppRoll)
	c.wantOneFaceLeft(t)
	got := res.GetRoll().GetDuplicateRoll()
	if !tc.spared {
		wantFace(t, tc.name, got, 14, 6, false)
		if !got.GetStruck() {
			t.Errorf("duplicate_roll = %v, want the attack on a duplicate", got)
		}
		return
	}
	if got != nil {
		t.Errorf("duplicate_roll = %v, want none", got)
	}
	c.wantDuplicates(t, tc.name, 3)
}

// The orc, with darkvision alone, is the control: a creature's attack meets the duplicates.
func TestMirrorImageDoesNothingAgainstAnAttackerThatDoesNotRelyOnSight(t *testing.T) {
	t.Parallel()
	for _, tc := range []mirrorSense{
		{name: "blindsight in range", key: "monster:giant-bat", spared: true},
		{name: "truesight in range", key: "monster:pit-fiend", spared: true},
		{name: "tremorsense in range", key: "monster:ankheg", spared: true},
		{name: "a blinded attacker", key: "monster:orc", blinded: true, spared: true},
		{name: "blindsight and no map", key: "monster:giant-bat", theatre: true, spared: true},
		{name: "darkvision alone", key: "monster:orc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runMirrorSense(t, tc)
		})
	}
}

func TestAnOpportunityAttackMeetsTheDuplicates(t *testing.T) {
	t.Parallel()
	a := newMirrorers(t)
	e := a.castersFight(t, 1)
	a.put(t, "Goblin", 5, 4) // within the sword's reach
	a.mirror(t, e)
	a.mustMirror(t)
	a.h.roller.queue(14, 15)
	res := a.mustAttackAsReaction(t, e, "Goblin", sword, "Pensantus")
	wantStruck(t, "the reaction", res.GetRoll().GetDuplicateRoll(), true, true, 2)
	if res.GetPendingDamage() != nil {
		t.Errorf("pending damage = %v, want none", res.GetPendingDamage())
	}
}

// Desfazer of the attack gives the duplicate back; of the one that destroyed the last, the effect
// with the time it had.
func TestUndoKindAttackOnADuplicate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		destroyed int32
	}{{"a duplicate", 0}, {"the last duplicate", 2}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newMirrorers(t)
			e := a.destroyDuplicates(t, a.mirrorFight(t), tc.destroyed)
			before := a.mustMirror(t).GetRoundsLeft()
			newUndoWatch(t, a).run(t, tc.name, nil, func() {
				wantStruck(t, tc.name, a.axePensantus(t, e, 20, 15).GetRoll().GetDuplicateRoll(), true, true, 2-tc.destroyed)
				a.wantDuplicates(t, "after the attack", 2-tc.destroyed)
			})
			a.wantDuplicates(t, "after the undo", 3-tc.destroyed)
			if got := a.mustMirror(t).GetRoundsLeft(); got != before {
				t.Errorf("rounds left after the undo = %d, want %d", got, before)
			}
		})
	}
}
