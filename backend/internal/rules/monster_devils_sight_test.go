package rules

import "testing"

// Devil's Sight (SRD 5.1, devils' trait): magical darkness does not hinder the devil's darkvision, so
// the stat block gives a "devils-sight" sense with the range of its darkvision (#1044).
func TestMonsterDerivedGivesEveryDevilDevilsSight(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, key := range []string{
		"monster:barbed-devil", "monster:bearded-devil", "monster:bone-devil", "monster:chain-devil",
		"monster:horned-devil", "monster:ice-devil", "monster:imp", "monster:lemure",
	} {
		d := monsterDerived(t, c, key)
		if got, want := senseRangeOf(d, "devils-sight"), senseRangeOf(d, "darkvision"); want == 0 || got != want {
			t.Errorf("%s: devils-sight %d ft, darkvision %d ft, want the same range above 0", key, got, want)
		}
	}
	if got := senseRangeOf(monsterDerived(t, c, "monster:goblin"), "devils-sight"); got != 0 {
		t.Errorf("monster:goblin has devils-sight %d ft, want none", got)
	}
}

// senseRangeOf is the range of the sense of that key, 0 when the creature lacks it.
func senseRangeOf(d Derived, key string) int {
	for _, s := range d.Senses {
		if s.Key == key {
			return s.RangeFt
		}
	}
	return 0
}
