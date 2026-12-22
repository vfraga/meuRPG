package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #962: Eldritch Spear makes Eldritch Blast reach 300 feet (SRD 5.1, Warlock, Eldritch Invocations), and on a map a
// player's target is held to that reach. Without the invocation the reach stays 120 feet. These tests need the
// database (MEURPG_TEST_DATABASE_URL).

// spearColumns is the grid of the fight's map: 80 x 40 squares (400 ft x 200 ft), wide enough for a target past 300 ft.
const spearColumns = 80

// spearTable is a warlock of level 5 (Pensantus, two beams, Eldritch Blast), with the invocation when spear is true,
// and two fighters, on a map of spearColumns. Pensantus plays first at (2,10); the goblin stands at (52,10), 250 ft away.
func spearTable(t *testing.T, spear bool) (*armed, *playv1.Encounter) {
	defer costBuild(t)()

	t.Helper()
	var choices []string
	if spear {
		choices = []string{"feature:eldritch-invocation-eldritch-spear"}
	}
	a := newArmedWith(t, func(a *armed) {
		fighter := abilities(14, 14, 14, 10, 8)
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, fighter, []string{battleaxe}, nil)
		a.pens = a.ana.heroWith(t, a.campaignID, "Pensantus", classLevel("class:warlock", 5, ""), abilities(10, 14, 12, 10, 16), nil, []string{blast}, choices)
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 2, fighter, []string{rapier}, nil)
	})
	mapID := a.h.newMap(a.campaignID, spearColumns)
	if _, err := a.master.play.SetCurrentMap(t.Context(), connect.NewRequest(&playv1.SetCurrentMapRequest{CampaignId: a.campaignID, MapId: mapID})); err != nil {
		t.Fatalf("SetCurrentMap() error = %v", err)
	}
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1}, reveal: []string{"Goblin"},
		players: map[string]int32{"Pensantus": 20, "Brisa": 15, "Toren": 10},
		at:      map[string][2]int32{"Pensantus": {2, 10}, "Goblin": {52, 10}, "Brisa": {2, 12}, "Toren": {2, 8}},
	})
	return a, e
}

// With Eldritch Spear a player's Eldritch Blast reaches a target 250 ft away with each of its two beams, and refuses
// one past 300 ft by the feet it lacks (on main both are refused, the reach being 120 ft).
func TestIssue962_EldritchSpearLetsAPlayersBlastReach300FeetOnAMap(t *testing.T) {
	t.Parallel()
	a, e := spearTable(t, true)
	for beam := 1; beam <= 2; beam++ {
		if _, err := a.attack(t, a.ana, e, "Pensantus", blast, "Goblin", d20(15)); err != nil {
			t.Fatalf("beam %d at a target 250 ft away error = %v, want it accepted", beam, err)
		}
	}
	e = a.turnOf(t, "Pensantus")
	a.put(t, "Goblin", 63, 10) // 61 squares: 305 ft
	_, err := a.attack(t, a.ana, e, "Pensantus", blast, "Goblin", d20(15))
	if b := wantBlockedBy(t, "Eldritch Blast at 305 ft with the invocation", err, blockedOutOfReach); b.GetMissingFt() != 5 {
		t.Errorf("Eldritch Blast misses %d ft, want 5 (305 - 300)", b.GetMissingFt())
	}
}

// Contrast: without the invocation the same target 250 ft away is refused, 130 ft past the 120 ft reach.
func TestIssue962_WithoutEldritchSpearABlastStaysAt120Feet(t *testing.T) {
	t.Parallel()
	a, e := spearTable(t, false)
	_, err := a.attack(t, a.ana, e, "Pensantus", blast, "Goblin", d20(15))
	if b := wantBlockedBy(t, "Eldritch Blast at 250 ft with no invocation", err, blockedOutOfReach); b.GetMissingFt() != 130 {
		t.Errorf("Eldritch Blast misses %d ft, want 130 (250 - 120)", b.GetMissingFt())
	}
}

// The turn options agree with the attack: with the invocation the goblin 250 ft away is a target within reach.
func TestIssue962_TheOptionsListATargetWithinTheSpearsReach(t *testing.T) {
	t.Parallel()
	a, e := spearTable(t, true)
	tg := targetOf(a.mustOptions(t, a.ana, e, "Pensantus"), blast, "Goblin")
	if tg == nil || tg.GetDistanceFt() != 250 || tg.GetTooFar() {
		t.Errorf("Eldritch Blast's target = %v, want the goblin 250 ft away and not too far", tg)
	}
}
