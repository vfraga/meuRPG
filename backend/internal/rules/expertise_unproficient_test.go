package rules

import (
	"slices"
	"testing"
)

// Expertise doubles the proficiency bonus of a skill the character is proficient in (SRD 5.1, Rogue and Bard,
// Expertise). On a skill without the proficiency it adds nothing, and the sheet keeps its notice. Jack of All Trades
// (SRD 5.1, Bard) still adds half the bonus there.

func expertiseBuild(class, skill string, proficient bool) Build {
	b := standard(class, 6) // Strength 16 (+3) and Wisdom 11 (+0); proficiency +3
	b.Expertise = []string{skill}
	if proficient {
		b.SkillProficiencies = []string{skill}
	}
	return b
}

func skillBonus(t *testing.T, d Derived, key string) int {
	t.Helper()
	for _, s := range d.Skills {
		if s.Key == key {
			return s.Bonus
		}
	}
	t.Fatalf("no skill %s", key)
	return 0
}

// The "with the proficiency" rows hold what must stay unchanged.
func TestExpertiseWithoutTheProficiencyDoublesNothing(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, tc := range []struct {
		name       string
		class      string
		proficient bool
		want       int
		notice     bool
	}{
		{"a rogue without the proficiency", "class:rogue", false, 3, true},
		{"guard: a rogue with the proficiency", "class:rogue", true, 9, false},
		{"a bard without it adds half the bonus", "class:bard", false, 4, true},
		{"guard: a bard with the proficiency", "class:bard", true, 9, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := Derive(expertiseBuild(tc.class, "skill:athletics", tc.proficient), c)
			if got := skillBonus(t, d, "skill:athletics"); got != tc.want {
				t.Errorf("athletics = %+d, want %+d", got, tc.want)
			}
			if got := slices.ContainsFunc(d.Issues, func(is Issue) bool { return is.Code == IssueExpertise }); got != tc.notice {
				t.Errorf("expertise notice = %v, want %v (%v)", got, tc.notice, d.Issues)
			}
		})
	}
}

// The proficiency may come from the background (the Acolyte's Insight), not from the picked skills alone.
func TestExpertiseReadsTheProficiencyOfTheBackground(t *testing.T) {
	t.Parallel()
	b := expertiseBuild("class:rogue", "skill:insight", false)
	b.Expertise = append(b.Expertise, "skill:athletics")
	d := Derive(b, loadForTest(t))
	if insight, athletics := skillBonus(t, d, "skill:insight"), skillBonus(t, d, "skill:athletics"); insight != 6 || athletics != 3 {
		t.Errorf("insight = %+d and athletics = %+d, want +6 with the background's proficiency and +3 without one", insight, athletics)
	}
}

func TestPassivePerceptionIgnoresExpertiseWithoutTheProficiency(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, tc := range []struct {
		name       string
		class      string
		proficient bool
		want       int
	}{
		{"a rogue without the proficiency", "class:rogue", false, 10},
		{"guard: a rogue with the proficiency", "class:rogue", true, 16},
		{"a bard without it adds half the bonus", "class:bard", false, 11},
		{"guard: a bard with the proficiency", "class:bard", true, 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := Derive(expertiseBuild(tc.class, "skill:perception", tc.proficient), c)
			if d.PassivePerception != tc.want {
				t.Errorf("passive perception = %d, want %d", d.PassivePerception, tc.want)
			}
		})
	}
}
