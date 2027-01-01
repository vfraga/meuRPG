package leaktest

import (
	"regexp"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A push and a drag of a big creature that a hidden one stops (#973), from each side of its space, and the save a push
// that leaves a hidden mount squeezed asks.

// winContest has the master start the contest of Pensantus against target and the goblin lose it.
func (w *world) winContest(target string, purpose playv1.ContestPurpose) string {
	w.t.Helper()
	w.toTurnOf(w.pens.GetId())
	w.dice.ScriptFor(w.t, 20, 19, 2)
	started := must(w.master.contests.StartContest(w.t.Context(), rq(&playv1.StartContestRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), Roll: appRoll(),
		InitiatorId: w.combatant(w.pens).GetId(), TargetId: target, Purpose: purpose,
		ConfirmedRules: []playv1.MasterRule{playv1.MasterRule_MASTER_RULE_GRAPPLE_SIZE},
	}))).GetContest()
	return must(w.master.contests.RespondContest(w.t.Context(), rq(&playv1.RespondContestRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), ContestId: started.GetId(),
		Skill: playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, Roll: appRoll(),
	}))).GetContest().GetId()
}

// sharedTurns is the field of an encounter with the shared turns a player reads, which has its own leak rows.
var sharedTurns = regexp.MustCompile(`"sharedTurnGroups": ?\[(\{"combatantIds": ?\[[^\]]*\]\}(, ?)?)*\]`)

// namesWho says whether a player's text names the needle. A list of combatants is one only outside the shared turns: a
// refusal or an answer that lists who was in the way. An id or a label is looked for in the whole text.
func namesWho(text, needle string) bool {
	if needle == "combatantIds" {
		text = sharedTurns.ReplaceAllString(text, "")
	}
	return strings.Contains(text, needle)
}

// unnamed fails when what Ana reads, the answer and her combat, names the hidden creature, which the master reads.
func (w *world) unnamed(t *testing.T, hidden *playv1.Combatant, answer string) {
	t.Helper()
	if got := w.squeezeRead(t, w.master, hidden.GetId()); !strings.Contains(got, hidden.GetLabel()) {
		t.Fatalf("the positive control failed: the master reads no %q: %s", hidden.GetLabel(), got)
	}
	seen := jsonOf(must(w.ana.combat.GetEncounter(t.Context(), rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))))
	for _, needle := range []string{hidden.GetId(), hidden.GetLabel(), "combatantIds"} {
		if namesWho(answer, needle) || namesWho(seen, needle) {
			t.Errorf("Ana reads %q", needle)
		}
	}
}

// The goblin, Large in the corridor or in the passage south of it, is shoved toward a hidden creature standing just past the side it goes to.
func TestSqueezeAPushStoppedByAHiddenCreatureTellsNothingOnEachSide(t *testing.T) {
	for name, tc := range map[string]struct{ goblin, shover, hidden [2]int32 }{
		"east":  {[2]int32{9, 7}, [2]int32{8, 7}, [2]int32{11, 7}},
		"west":  {[2]int32{9, 7}, [2]int32{11, 7}, [2]int32{8, 7}},
		"south": {[2]int32{8, 10}, [2]int32{8, 9}, [2]int32{8, 12}},
		"north": {[2]int32{8, 10}, [2]int32{8, 12}, [2]int32{8, 9}},
	} {
		t.Run(name, func(t *testing.T) {
			w, hidden := walkerWorld(t, tc.shover, tc.hidden, false)
			goblin := w.combatant(w.seenNPC).GetId()
			w.large(t, goblin, tc.goblin[0], tc.goblin[1])
			contest := w.winContest(goblin, playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE)
			res, err := w.ana.contests.ResolveShove(t.Context(), rq(&playv1.ResolveShoveRequest{
				CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), ContestId: contest, Outcome: playv1.ShoveOutcome_SHOVE_OUTCOME_PUSH,
			}))
			if err != nil {
				t.Fatalf("ResolveShove: %v", err)
			}
			w.unnamed(t, hidden, jsonOf(res.Msg))
			for _, c := range w.encounterOf(w.master).GetCombatants() {
				if c.GetId() == goblin && [2]int32{c.GetCol(), c.GetRow()} != tc.goblin {
					t.Errorf("the goblin stands on (%d, %d), want kept on %v", c.GetCol(), c.GetRow(), tc.goblin)
				}
			}
		})
	}
}

// Pensantus drags the goblin, Large, on a walk; a hidden creature stands on a square of the space it would follow to,
// off her own way. Her walk is refused with the sentence of any blocked one.
func TestSqueezeADragStoppedByAHiddenCreatureTellsNothingOnEachSide(t *testing.T) {
	for name, tc := range map[string]struct{ goblin, to, hidden [2]int32 }{
		"east, bottom left":  {[2]int32{7, 7}, [2]int32{12, 7}, [2]int32{10, 8}},
		"east, bottom right": {[2]int32{7, 7}, [2]int32{12, 7}, [2]int32{11, 8}},
		"south, top left":    {[2]int32{9, 5}, [2]int32{9, 10}, [2]int32{8, 8}},
		"south, bottom left": {[2]int32{9, 5}, [2]int32{9, 10}, [2]int32{8, 9}},
	} {
		t.Run(name, func(t *testing.T) {
			w, hidden := walkerWorld(t, [2]int32{9, 7}, tc.hidden, false)
			goblin := w.combatant(w.seenNPC).GetId()
			w.large(t, goblin, tc.goblin[0], tc.goblin[1])
			w.winContest(goblin, playv1.ContestPurpose_CONTEST_PURPOSE_GRAPPLE)
			pens := w.combatant(w.pens).GetId()
			res, err := w.ana.combat.MoveCombatant(t.Context(), rq(&playv1.MoveCombatantRequest{
				CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: pens, IdempotencyKey: newKey(), Col: tc.to[0], Row: tc.to[1],
			}))
			answer := ""
			if err == nil {
				t.Errorf("the walk went: %s", jsonOf(res.Msg))
			} else {
				answer = err.Error()
			}
			w.unnamed(t, hidden, answer)
		})
	}
}

// A shove that pushes a hidden mount into a smaller space asks its rider the save: the master reads the squeeze, and no
// player reads it of the rider or the mount, in the combat, the save or the log.
func TestSqueezeTheSaveAPushAsksOfARiderOnAHiddenMountTellsNothing(t *testing.T) {
	w, rider, mount := pairWorld(t, "mount")
	w.paint(w.fogMap, mapsv1.MapLayer_MAP_LAYER_WALL, 1, [][2]int32{{10, 8}})
	w.shovePushes(mount)
	if got := w.squeezeRead(t, w.master, mount.GetId()); !strings.Contains(got, "Espremido") {
		t.Fatalf("the positive control failed: the master reads no Espremido of the pushed mount: %s", got)
	}
	if asked := w.encounterOf(w.master).GetMountSave(); asked.GetRiderId() != rider.GetId() {
		t.Fatalf("the positive control failed: the master reads the save %v, want the rider's", asked)
	}
	copies := w.copies(w.encounter.GetId())
	for _, p := range []*person{w.ana, w.caio} {
		noSqueeze(t, p, "the rider's card", w.squeezeRead(t, p, rider.GetId()))
		noSqueeze(t, p, "the combat and the log", copies[p.name])
		if got := jsonOf(w.encounterOf(p).GetMountSave()); proto.Size(w.encounterOf(p).GetMountSave()) > 0 {
			noSqueeze(t, p, "the save", got)
		}
	}
}
