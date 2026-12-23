package leaktest

import (
	"slices"
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Who sees a Feather Fall's line follows the fog (RN-10): on a map with fog and "Visão do grupo" off, each creature it saved keeps
// who could see it then. A player reads the line with the ones they saw, and has no line, and no hint, when they saw none of them;
// what comes into their sight later adds nothing to it.

// The squares of the cave: from hers, Ana sees the corridor and not the south room; Caio, in the room, sees both.
var (
	inAnasSight  = [2]int32{9, 8}
	outOfSight   = [2]int32{13, 14}
	alsoOut      = [2]int32{12, 14}
	belowHim     = [2]int32{9, 13} // seen from the corridor above, not from Ana's square
	farBelowHim  = [2]int32{9, 14}
	inTheRoom    = [2]int32{9, 12}
	inTheWestern = [2]int32{6, 8}
)

// ownEyes turns the fog on with "Visão do grupo" off.
func (w *world) ownEyes() {
	w.t.Helper()
	must(w.master.maps.SetMapFog(w.t.Context(), rq(&mapsv1.SetMapFogRequest{
		CampaignId: w.campaign, MapId: w.fogMap, FogEnabled: new(true), GroupVision: new(false), BaseLight: mapsv1.LightLevel_LIGHT_LEVEL_DIM.Enum(),
	})))
}

// featherFogCase is a Feather Fall on the fog map: where the caster and the two goblins stand, and what Ana has of its line.
type featherFogCase struct {
	npc    bool // the caster is the master's wizard, else Toren
	at     [2]int32
	first  [2]int32
	second [2]int32
	names  []int // the ones Ana reads; none is no line and no hint
}

func TestRN10_WhoSeesAFeatherFallsLineFollowsTheFog(t *testing.T) {
	for name, tc := range map[string]featherFogCase{
		"both in Ana's sight":                             {at: inTheRoom, first: inAnasSight, second: [2]int32{8, 8}, names: []int{0, 1}},
		"one of the two in Ana's sight":                   {at: inTheRoom, first: inAnasSight, second: outOfSight, names: []int{0}},
		"none in Ana's sight":                             {at: inTheRoom, first: alsoOut, second: outOfSight},
		"an NPC's, none in Ana's sight":                   {npc: true, at: inAnasSight, first: belowHim, second: farBelowHim},
		"an NPC's, one of the two in her sight":           {npc: true, at: inAnasSight, first: [2]int32{8, 8}, second: belowHim, names: []int{0}},
		"an NPC's in her sight, on one out of it":         {npc: true, at: inAnasSight, first: outOfSight, second: alsoOut},
		"an NPC's in her sight, on one in it and one out": {npc: true, at: inAnasSight, first: [2]int32{8, 8}, second: outOfSight, names: []int{0}},
		"an NPC's out of her sight":                       {npc: true, at: inTheRoom, first: inAnasSight, second: outOfSight},
	} {
		t.Run(name, func(t *testing.T) { tc.check(t) })
	}
}

func (tc featherFogCase) check(t *testing.T) {
	t.Helper()
	w := newWorld(t)
	w.ownEyes()
	saved := []*playv1.Combatant{w.combatant(w.seenNPC), w.combatant(w.bandit)}
	for _, c := range saved {
		w.setHidden(c, false)
	}
	w.placeForced(w.master, w.encounter.GetId(), placement{w.combatant(w.pens).GetId(), 5, 8}, placement{w.combatant(w.toren).GetId(), 9, 11})
	win := w.fallWithAWizard(tc.npc, tc.at, placement{saved[0].GetId(), tc.first[0], tc.first[1]}, placement{saved[1].GetId(), tc.second[0], tc.second[1]})
	who := w.caio
	if tc.npc {
		who = w.master
	}
	if told := w.castFeather(who, win, saved); told != (len(tc.names) > 0) {
		t.Errorf("Ana is told the log changed = %v, want %v", told, len(tc.names) > 0)
	}
	tc.checkReaders(t, w, saved, "at the cast")
	w.placeForced(w.master, w.encounter.GetId(), placement{saved[1].GetId(), inTheWestern[0], inTheWestern[1]}, placement{saved[0].GetId(), alsoOut[0], alsoOut[1] - 1})
	tc.checkReaders(t, w, saved, "after the two changed places")
	w.setHidden(saved[0], true) // who had seen only this one has no line left
	line, named := w.featherReads(w.ana, saved[0].GetLabel(), saved[1].GetLabel())
	if left := slices.Contains(tc.names, 1); line != left || slices.Contains(named, saved[0].GetLabel()) {
		t.Errorf("with the first hidden: Ana reads the line = %v naming %q, want %v without the first", line, named, left)
	}
}

// checkReaders checks what Ana reads, and that the master and Caio, who saw both, read all of it.
func (tc featherFogCase) checkReaders(t *testing.T, w *world, saved []*playv1.Combatant, when string) {
	t.Helper()
	labels := []string{saved[0].GetLabel(), saved[1].GetLabel()}
	var hers []string
	for _, i := range tc.names {
		hers = append(hers, labels[i])
	}
	for _, r := range []struct {
		p    *person
		want []string
	}{{w.ana, hers}, {w.caio, labels}, {w.master, labels}} {
		if line, named := w.featherReads(r.p, labels...); line != (len(r.want) > 0) || !slices.Equal(named, r.want) {
			t.Errorf("%s: %s reads the line = %v naming %q, want %v naming %q", when, r.p.name, line, named, len(r.want) > 0, r.want)
		}
	}
}

// A player's character among the saved is every player's to read; the goblin beside her is not. The caster is asked blinded too,
// because the spell asks for no sight (RN-31), and who reads which name stays the same.
func TestRN10_AFeatherFallThatSavedACharacterOnTheFogMapNamesTheOnesEachPlayerSaw(t *testing.T) {
	for name, conditions := range map[string][]string{"a caster who sees": nil, "a blinded caster": {"condition:blinded"}} {
		t.Run(name, func(t *testing.T) { checkFeatherOverACharacter(t, conditions) })
	}
}

func checkFeatherOverACharacter(t *testing.T, conditions []string) {
	t.Helper()
	w := newWorld(t)
	w.ownEyes()
	goblin, pens := w.combatant(w.bandit), w.combatant(w.pens)
	w.setHidden(goblin, false)
	must(w.master.combat.SetCombatantConditions(t.Context(), rq(&playv1.SetCombatantConditionsRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: w.combatant(w.toren).GetId(), IdempotencyKey: newKey(), Conditions: &playv1.ConditionList{Keys: conditions},
	})))
	win := w.fallWithAWizard(false, inAnasSight, placement{pens.GetId(), 5, 8}, placement{goblin.GetId(), farBelowHim[0], farBelowHim[1]})
	if !w.castFeather(w.caio, win, []*playv1.Combatant{pens, goblin}) {
		t.Error("Ana is not told the log changed")
	}
	for p, want := range map[*person][]string{w.ana: {pens.GetLabel()}, w.caio: {pens.GetLabel(), goblin.GetLabel()}} {
		if line, named := w.featherReads(p, pens.GetLabel(), goblin.GetLabel()); !line || !slices.Equal(named, want) {
			t.Errorf("%s reads the line = %v naming %q, want true naming %q", p.name, line, named, want)
		}
	}
}
