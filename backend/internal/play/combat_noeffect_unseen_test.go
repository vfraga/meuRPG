package play

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A target a player does not see (RN-10): that player's log is the same whether a condition was kept off it or nothing was,
// and no entry of it says so. These tests need the database (MEURPG_TEST_DATABASE_URL).

// unseenRoad is a creature's road to a condition against a shield guardian, which is immune to it. The squares are the far
// cave's: the victim's is dark for every player on the fog map.
type unseenRoad struct {
	creature       string
	actorAt, atFog [2]int32
	ally           bool // the victim is of the party: a rider is for a creature of the other side
	use            func(t *testing.T, c *cave, e *playv1.Encounter, actor, victim string, face int)
}

func unseenRoads() map[string]unseenRoad {
	return map[string]unseenRoad{
		// The ghost stands in Toren's torchlight.
		"a creature action": {creature: "monster:ghost", actorAt: [2]int32{8, 7}, atFog: [2]int32{18, 7}, use: func(t *testing.T, c *cave, e *playv1.Encounter, actor, victim string, face int) {
			t.Helper()
			c.h.roller.queue(face)
			c.mustUseAction(t, c.master, e, actor, visageKey, []string{victim})
		}},
		// The guardian takes columns 18 and 19: the ghoul stands east of it, past every darkvision.
		"a rider": {creature: "monster:ghoul", actorAt: [2]int32{20, 7}, atFog: [2]int32{18, 7}, ally: true, use: func(t *testing.T, c *cave, e *playv1.Encounter, actor, victim string, face int) {
			t.Helper()
			c.land(t, e, c.hitFor(t, c.master, e, actor, "basic:1", victim).GetId())
			offers := ridersOfKind(c.get(t, c.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE)
			if len(offers) != 1 {
				t.Fatalf("creature offers = %v, want one", offers)
			}
			c.h.roller.queue(face)
			if _, err := c.useRider(t, c.master, e, offers[0].GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY); err != nil {
				t.Fatalf("UseHitRider(apply) error = %v", err)
			}
		}},
	}
}

// unseenLogs plays the road once, with the target hidden by the master or in the dark of a fog map, the target's save
// rolling face, and returns each reader's whole log.
func unseenLogs(t *testing.T, road unseenRoad, fog bool, face int) (master string, players map[string]string) {
	t.Helper()
	c := newCave(t)
	if fog {
		newFogCaveWith(t, c)
	}
	e := c.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: c.goblins.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5},
		at:      map[string][2]int32{"Toren": {6, 7}, "Pensantus": {5, 8}, "Brisa": {4, 7}},
		setup:   true,
	})
	add := func(key string, hidden bool) string {
		added := c.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
			r.CreatureKey, r.Count, r.Hidden = key, 1, &hidden
		})
		return byLabelID(t, c.get(t, c.master), added.GetCombatantIds()[0])
	}
	actor, victim := add(road.creature, false), add(guardKey, !fog)
	e = c.begin(t, c.get(t, c.master))
	c.castStand(t, map[string][2]int32{actor: road.actorAt, victim: road.atFog})
	if road.ally {
		c.side(t, victim, playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	}
	e = c.passTo(t, e, actor)
	road.use(t, c, e, actor, victim, face)

	players = map[string]string{}
	for name, who := range map[string]*user{"Toren's player": c.caio, "Pensantus's player": c.ana, "Brisa's player": c.bia} {
		players[name] = logWithoutIDs(t, c.log(t, who, e))
	}
	return logWithoutIDs(t, c.log(t, c.master, e)), players
}

var idsAndTimes = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|\d{4}-\d\d-\d\dT[0-9:.]+Z`)

// logWithoutIDs is the whole answer as JSON, keys in order, with the IDs and the times blanked.
func logWithoutIDs(t *testing.T, res *playv1.ListCombatLogResponse) string {
	t.Helper()
	raw, err := protojson.Marshal(res)
	if err != nil {
		t.Fatalf("write the log: %v", err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("read the log back: %v", err)
	}
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("write the log: %v", err)
	}
	return idsAndTimes.ReplaceAllString(string(out), "x")
}

// wantKeptOffLikeASave says the players read the same log when the immunity kept the condition off as when the save did.
func wantKeptOffLikeASave(t *testing.T, road unseenRoad, fog bool) {
	t.Helper()
	keptMaster, kept := unseenLogs(t, road, fog, 1)    // failed: the immunity keeps the condition off
	savedMaster, saved := unseenLogs(t, road, fog, 20) // saved: nothing to keep off
	if !strings.Contains(keptMaster, `"noEffect"`) || strings.Contains(savedMaster, `"noEffect"`) {
		t.Fatalf("the master's logs do not tell the two apart, so the rest proves nothing: %s and %s", keptMaster, savedMaster)
	}
	for who, got := range kept {
		if got != saved[who] {
			t.Errorf("%s reads %s, want %s", who, got, saved[who])
		}
		if strings.Contains(got, `"noEffect`) {
			t.Errorf("%s reads that something was kept off: %s", who, got)
		}
	}
}

func TestRN10_AnUnseenTargetsKeptOffLeavesAPlayersLogAsItWas(t *testing.T) {
	t.Parallel()
	for name, road := range unseenRoads() {
		for way, fog := range map[string]bool{"hidden by the master": false, "in the dark": true} {
			t.Run(name+", "+way, func(t *testing.T) {
				t.Parallel()
				wantKeptOffLikeASave(t, road, fog)
			})
		}
	}
}
