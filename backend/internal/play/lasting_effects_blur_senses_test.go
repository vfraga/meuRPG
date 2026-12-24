package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// An attacker is immune to Blur "if it doesn't rely on sight, as with blindsight, or can see
// through illusions, as with truesight" (SRD 5.1, Blur); tremorsense and being blinded do not
// rely on sight either. The fixture is blurHeroes in the cave, against creatures of the bestiary
// at the master's hand.

// newBlurCave is the cave with the heroes of the Blur fixture.
func newBlurCave(t *testing.T) *cave {
	t.Helper()
	return newCaveFrom(t, blurHeroes(t))
}

// blurredFight casts Blur with Pensantus against one creature of the bestiary, then passes to it.
func (c *cave) blurredFight(t *testing.T, theatre bool, b beast) *playv1.Encounter {
	t.Helper()
	e := c.bestiaryFight(t, theatre, b)
	e = c.passTo(t, e, "Pensantus")
	c.blur(t, e)
	c.mustBlur(t)
	return c.passTo(t, e, b.label)
}

// firstAttackOn is the creature's first attack against the label, as the master reads its options.
func (c *cave) firstAttackOn(t *testing.T, e *playv1.Encounter, attacker, label string) *playv1.TargetInReach {
	t.Helper()
	lists := c.mustOptions(t, c.master, e, attacker).GetAttackTargets()
	if len(lists) == 0 {
		t.Fatalf("%s has no attack", attacker)
	}
	tg := targetOf(c.mustOptions(t, c.master, e, attacker), lists[0].GetAttackKey(), label)
	if tg == nil {
		t.Fatalf("%s's attack has no target %s", attacker, label)
	}
	return tg
}

type blurredCase struct {
	name, key string
	col, row  int32
	theatre   bool
	blinded   bool
	spared    bool
}

func runBlurred(t *testing.T, tc blurredCase) {
	t.Helper()
	c := newBlurCave(t)
	e := c.blurredFight(t, tc.theatre, beast{"Vigia", tc.key, tc.col, tc.row})
	if tc.blinded {
		c.setConditions(t, e, "Vigia", "condition:blinded")
	}
	tg := c.firstAttackOn(t, e, "Vigia", "Pensantus")
	if !tc.spared {
		wantBlurred(t, tc.name, tg.GetRollMode(), tg.GetSources())
		return
	}
	if carriesKind(tg.GetSources(), targetEffectSource) {
		t.Errorf("sources = %v, want none of the blur", tg.GetSources())
	}
	want := playv1.RollMode_ROLL_MODE_NORMAL
	if tc.blinded {
		want = playv1.RollMode_ROLL_MODE_DISADVANTAGE
		if !carriesKind(tg.GetSources(), playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_BLINDED_ATTACKER) {
			t.Errorf("sources = %v, want the blinded attacker's own", tg.GetSources())
		}
	}
	if tg.GetRollMode() != want {
		t.Errorf("mode = %v, want %v (sources %v)", tg.GetRollMode(), want, tg.GetSources())
	}
}

// Pensantus stands at (5,8); (7,7) is 10 ft from him and (20,8) is 75 ft, past the giant bat's
// 60 ft of blindsight. A combat without a map counts every range.
func TestBlurDoesNothingAgainstAnAttackerThatDoesNotRelyOnSight(t *testing.T) {
	t.Parallel()
	for _, tc := range []blurredCase{
		{name: "blindsight in range", key: "monster:giant-bat", col: 7, row: 7, spared: true},
		{name: "truesight in range", key: "monster:pit-fiend", col: 7, row: 7, spared: true},
		{name: "tremorsense in range", key: "monster:ankheg", col: 7, row: 7, spared: true},
		{name: "a blinded attacker", key: "monster:orc", col: 7, row: 7, blinded: true, spared: true},
		{name: "blindsight out of range", key: "monster:giant-bat", col: 20, row: 8},
		{name: "blindsight and no map", key: "monster:giant-bat", theatre: true, spared: true},
		{name: "darkvision alone", key: "monster:orc", col: 7, row: 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runBlurred(t, tc)
		})
	}
}
