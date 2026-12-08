package rules

import "testing"

// The target of the SRD spells whose cast does not reach a creature (#1360 and its comment). These tests need no
// database. SRD 5.1: Illusory Script, Instant Summons and Magic Mouth are cast on an object; Floating Disk, Gate,
// Demiplane and Rope Trick on a place or a rope; Goodberry on nothing; Sending reaches a creature wherever it is;
// Transport via Plants links two plants; Move Earth reshapes the ground. No creature of a combat is their target,
// and for the ones with a cast of a minute or more the combat cannot start them yet, so the target the "Magias" page
// and the cast read is the only place where the gap shows.

// TestST1360_SpellsOfNoCreatureTargetNone: each of the spells reaches no creature, so the caster alone is listed.
func TestST1360_SpellsOfNoCreatureTargetNone(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, key := range []string{
		"spell:gate", "spell:demiplane", "spell:floating-disk", "spell:goodberry", "spell:illusory-script", "spell:instant-summons",
		"spell:magic-mouth", "spell:move-earth", "spell:rope-trick", "spell:sending", "spell:transport-via-plants",
	} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			d, ok := c.SpellDetails(key)
			if !ok {
				t.Fatalf("%s is not in the content", key)
			}
			if d.Target.Kind != TargetNone {
				t.Errorf("%s target kind = %q, want %q: no creature is its target", key, d.Target.Kind, TargetNone)
			}
			if !d.Target.CasterOnly() {
				t.Errorf("%s has somebody to pick: %+v", key, d.Target)
			}
			if d.Target.IsArea() {
				t.Errorf("%s is an area: %+v", key, d.Target)
			}
		})
	}
}

// TestST1360_IdentifyKeepsItsCreature is a contrast: Identify touches an object or a creature, and on a creature it
// learns the spells affecting it, so its target stays one creature (SRD 5.1, Identify).
func TestST1360_IdentifyKeepsItsCreature(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	d, ok := c.SpellDetails("spell:identify")
	if !ok {
		t.Fatal("spell:identify is not in the content")
	}
	if d.Target.Kind != TargetCreature {
		t.Errorf("spell:identify target kind = %q, want %q", d.Target.Kind, TargetCreature)
	}
}
