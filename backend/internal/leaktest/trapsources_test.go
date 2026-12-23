package leaktest

import (
	"testing"

	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The log of a trap fired in a combat names the condition behind a circumstance of the roll only when the master does not hide
// the effect it comes from: the target's own player and the others read "Outra fonte", and the master reads the condition.
func TestRN10_ATrapsLogReadsASourceAsTheOtherRollsDo(t *testing.T) {
	w := newWorld(t)
	toren := w.combatantOf(w.encounter, w.toren.GetId())
	w.putHiddenTableEffect(toren, &rulesv1.TableSpellEffect{
		Visibility: rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_PUBLIC, Conditions: []string{"condition:restrained"},
	})
	fireByHand(w, toren.GetId())
	firedTrapIsPublic(w)

	// The sentence of the circumstance Restrained puts on a Dexterity save.
	const named = "testes de resistência de Destreza"
	if r := trapLog(w, w.master); !contains(r.body, named) {
		t.Fatalf("the master's log does not name the source, so the check proves nothing: %s", r.body)
	}
	for _, p := range []*person{w.caio, w.ana} {
		if r := trapLog(w, p); contains(r.body, named) {
			t.Errorf("%s reads the condition of an effect the master hides: %s", p.name, r.body)
		}
	}
	if r := trapLog(w, w.caio); !contains(r.body, "Outra fonte") {
		t.Errorf("Caio, the target's player, reads no source at all: %s", r.body)
	}
}
