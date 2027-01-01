package leaktest

import (
	"slices"
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// bandRead hides the seen creature and the one far in the dark on a fog map, shows both in one call and
// reads what everyone is told. With no band, only the seen one is shown, by the single call.
func bandRead(t *testing.T, band bool) map[string]string {
	t.Helper()
	q := newQuietSaveTable(t, true)
	seen := q.seenNPC(t)
	q.w.encounter = q.read()
	// The dragon goes into the dark while it is hidden, so Ana has read no line of it.
	q.w.setHidden(&playv1.Combatant{Id: q.dragon}, true)
	must(q.w.master.maps.SetMapFog(t.Context(), rq(&mapsv1.SetMapFogRequest{
		CampaignId: q.w.campaign, MapId: q.w.fogMap, FogEnabled: new(true), GroupVision: new(false), BaseLight: mapsv1.LightLevel_LIGHT_LEVEL_DARK.Enum(),
	})))
	q.w.placeForced(q.w.master, q.encounter, placement{q.dragon, 20, 5})
	q.w.setHidden(&playv1.Combatant{Id: seen}, true)
	req := &playv1.SetCombatantHiddenRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey()}
	if band {
		req.CombatantIds = []string{seen, q.dragon}
	} else {
		req.CombatantId = seen
	}
	must(q.w.master.combat.SetCombatantHidden(t.Context(), rq(req)))
	if !slices.ContainsFunc(q.w.ana.currentEncounter(q.w).GetCombatants(), func(c *playv1.Combatant) bool { return c.GetId() == seen }) {
		t.Fatal("Ana does not see the creature shown beside her")
	}
	return q.reads(t)
}

func TestRN10_ABandShownTellsNothingOfTheOneInTheDark(t *testing.T) {
	sameReads(t, bandRead(t, false), bandRead(t, true), "after the band is shown")
}
