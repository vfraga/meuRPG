package play

import "testing"

// PublishOpenEncounterChanged follows a change that does not move the combat's revision (Cutting Words settings), so its hint
// says revision 0, "no number to compare": a screen that held the real revision would otherwise never read again.
func TestPublishOpenEncounterChangedSaysNoNumberToCompare(t *testing.T) {
	x := newCoreFixture(t)
	ears := openEars(t, x.armed)
	if combatOf(t, x.armed, x.e.GetId()).Revision == 0 {
		t.Fatal("the combat's revision is 0: the hint could not be told from the real one")
	}
	x.h.svc.PublishOpenEncounterChanged(t.Context(), x.campaignID)
	m, a, b := ears.heard(t)
	want(t, "the master", m, "encounter_changed rev=0")
	want(t, "Toren's player", a, "encounter_changed rev=0")
	want(t, "Pensantus's player", b, "encounter_changed rev=0")
}
