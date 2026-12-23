package rules

import (
	"slices"
	"testing"
)

// The high elf's cantrip is cast with Intelligence, whatever the class casts with (SRD 5.1, Elf, High Elf, Cantrip:
// "Intelligence is your spellcasting ability for it"). It reaches the sheet as a granted spell of the trait, at will.

const highElfCantrip = "trait:high-elf-cantrip"

// highElfOf is a high elf with Intelligence 16 (+3), Wisdom 14 and the fire bolt of the trait.
func highElfOf(class, subclass string) Build {
	b := choiceBuild("race:elf", "subrace:high-elf", ClassLevel{Class: class, Subclass: subclass, Level: 1},
		ScopedChoice(highElfCantrip, "spell:fire-bolt"))
	b.BaseScores[INT] = 15
	return b
}

func TestTheHighElfsCantripIsCastWithIntelligence(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, tc := range []struct {
		name, class, subclass string
		cantrips              []string
	}{
		{"a fighter", "class:fighter", "", nil},
		{"a rogue", "class:rogue", "", nil},
		{"a cleric with all of the class's cantrips", "class:cleric", "subclass:life", []string{"spell:guidance", "spell:light", "spell:sacred-flame"}},
		{"a wizard with all of the class's cantrips", "class:wizard", "", []string{"spell:light", "spell:mage-hand", "spell:ray-of-frost"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := highElfOf(tc.class, tc.subclass)
			b.Cantrips = tc.cantrips
			d := Derive(b, c)
			if slices.ContainsFunc(d.Issues, func(is Issue) bool { return is.Code == IssueSpellCount }) {
				t.Errorf("issues = %v, want the elf's cantrip outside the class's count", d.Issues)
			}
			for _, k := range tc.cantrips {
				if !slices.ContainsFunc(d.Spells, func(s CharacterSpell) bool { return s.Spell.Key == k }) {
					t.Errorf("the class's cantrip %s left the sheet", k)
				}
			}
			wantElfGrant(t, d)
		})
	}
}

// wantElfGrant checks that the sheet grants the trait's fire bolt and nothing else, with Intelligence's numbers, and
// that a wizard's own numbers stay.
func wantElfGrant(t *testing.T, d Derived) {
	t.Helper()
	attack, dc := d.ProficiencyBonus+3, 8+d.ProficiencyBonus+3
	for _, sc := range d.Spellcasting {
		if sc.Class == "class:wizard" && (sc.Ability != INT || sc.AttackBonus != attack) {
			t.Errorf("wizard spellcasting = %+v, want the wizard's own numbers", sc)
		}
		if sc.Class == "class:cleric" && (sc.Ability != WIS || sc.AttackBonus != d.ProficiencyBonus+2) {
			t.Errorf("cleric spellcasting = %+v, want the cleric's own numbers", sc)
		}
	}
	if len(d.GrantedSpells) != 1 || d.GrantedSpells[0].Spell.Key != "spell:fire-bolt" {
		t.Fatalf("granted spells = %+v, want the fire bolt of the trait alone", d.GrantedSpells)
	}
	if g := d.GrantedSpells[0]; g.Source != highElfCantrip || !g.AtWill || g.Ability != INT || g.AttackBonus != attack || g.SaveDC != dc {
		t.Errorf("grant = %+v, want at will, Intelligence, +%d and DC %d from %s", g, attack, dc, highElfCantrip)
	}
}

// A spell focus counts for every spell attack of the character, so the granted cantrip attacks as the class's do.
func TestASpellFocusAddsToTheHighElfsCantrip(t *testing.T) {
	t.Parallel()
	c := withOverlay(t, infusionRulesOverlay())
	derive := func(focus bool) Derived {
		b := infBuild(5, append(slices.Clone(infAll), ScopedChoice(highElfCantrip, "spell:fire-bolt"))...)
		b.Race, b.Subrace = "race:elf", "subrace:high-elf"
		b.Cantrips = []string{"spell:ray-of-frost"}
		if focus {
			rec := infObject("f1", infFoco, "Cajado de Prata")
			rec.Attuned = true
			b.Infusions = []InfusionRecord{rec}
		}
		return Derive(b, c)
	}
	plain, focused := derive(false), derive(true)
	for _, tc := range []struct {
		name  string
		d     Derived
		bonus int
	}{
		{"no focus", plain, 0},
		{"a +1 focus", focused, 1},
	} {
		if len(tc.d.GrantedSpells) != 1 || len(tc.d.Spellcasting) != 1 {
			t.Fatalf("%s: granted %+v, spellcasting %+v", tc.name, tc.d.GrantedSpells, tc.d.Spellcasting)
		}
		g, sc := tc.d.GrantedSpells[0], tc.d.Spellcasting[0]
		if want := tc.d.ProficiencyBonus + tc.d.Abilities[slices.IndexFunc(tc.d.Abilities, func(a AbilityScore) bool { return a.Ability == INT })].Modifier + tc.bonus; g.AttackBonus != want || sc.AttackBonus != want {
			t.Errorf("%s: the fire bolt attacks at %d and the class's spells at %d, want %d", tc.name, g.AttackBonus, sc.AttackBonus, want)
		}
		if g.SaveDC != sc.SaveDC {
			t.Errorf("%s: the grant's save DC is %d, want %d", tc.name, g.SaveDC, sc.SaveDC)
		}
	}
}
