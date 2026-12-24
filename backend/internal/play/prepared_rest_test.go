package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A long rest that changes no number of a character still opens its window to prepare spells: its vitals go to the master
// and its player, so an open page shows it, and to nobody else.
func TestALongRestThatOnlyOpensTheWindowTellsTheVitals(t *testing.T) {
	t.Parallel()
	a := newPreparingParty(t) // Brisa is at full hit points, with no slot used
	a.h.hints.Settle(t)
	master, bia, ana := a.master.watch(t, a.campaignID), a.bia.watch(t, a.campaignID), a.ana.watch(t, a.campaignID)
	for _, w := range []*watcher{master, bia, ana} {
		w.ready(t)
	}
	a.longRest(t)
	a.master.markCurrentMap(t, a.campaignID, a.mapID, master, bia, ana)

	for name, c := range map[string]struct {
		w    *watcher
		told bool
	}{"the master": {master, true}, "the player": {bia, true}, "another player": {ana, false}} {
		var got *playv1.CharacterVitals
		for _, ev := range c.w.beforeMarker(t) {
			if v := ev.GetVitalsChanged().GetVitals(); v.GetCharacterId() == a.bri.GetId() {
				got = v
			}
		}
		if (got != nil) != c.told || (c.told && !got.GetPrepareOpen()) {
			t.Errorf("%s was told %v; want Brisa's vitals with the window open: %v", name, got, c.told)
		}
	}
}
