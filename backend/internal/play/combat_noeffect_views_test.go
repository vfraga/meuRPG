package play

import (
	"context"
	"encoding/json"
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The lines of a condition kept off, as each reader gets them (RN-39, RN-10): no database.

// noEffectReaders are the readers of the lines: the master, the target's player and another player. A target a player does
// not see is checked through the real log (combat_noeffect_unseen_test.go).
func noEffectReaders() map[string]combatViewer {
	return map[string]combatViewer{
		"master": {master: true},
		"owner":  {userID: "u1"},
		"other":  {userID: "u2"},
	}
}

func noEffectTarget(ownedByPlayer bool) playdb.Combatant {
	if ownedByPlayer {
		return playdb.Combatant{ID: "pc", Label: "Toren", Kind: kindPlayer, UserID: new("u1")}
	}
	return playdb.Combatant{ID: "npc", Label: "Goblin", Kind: kindNPC}
}

// actionViews is the line of an action whose one target kept the condition off, as the viewer reads it.
func actionViews(v combatViewer, condition, why string, target playdb.Combatant) (*playv1.CombatLogSpell, *playv1.CombatLogCreatureAction) {
	e := &logEntry{ev: actionEvent{
		CreatureAct: &creatureActionEvent{Name: "Garras", ConditionKey: condition, ConditionName: "Condição", Duration: "1 minute", RepeatSave: true},
		Hits:        []castHit{{Target: target.ID, NoEffectWhy: why}},
	}}
	byID := map[string]playdb.Combatant{target.ID: target}
	return e.spellView(v, byID), e.creatureActionView(v, byID)
}

func TestRN39_TheActionsLineSaysNoEffectToWhoReadsTheCondition(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		condition string
		owned     bool
		reads     map[string]bool
	}{
		"an outward sign":         {"condition:paralyzed", false, map[string]bool{"master": true, "owner": true, "other": true}},
		"no outward sign":         {"condition:frightened", true, map[string]bool{"master": true, "owner": true}},
		"no outward sign, an NPC": {"condition:frightened", false, map[string]bool{"master": true}},
	} {
		for who, v := range noEffectReaders() {
			t.Run(name+"/"+who, func(t *testing.T) {
				t.Parallel()
				wantActionKeptOff(t, who, v, tc.condition, noEffectTarget(tc.owned), tc.reads[who])
			})
		}
	}
}

// wantActionKeptOff says what one viewer reads of a ward's refusal in an action's line, and that a player reads an
// immunity's the same.
func wantActionKeptOff(t *testing.T, who string, v combatViewer, condition string, target playdb.Combatant, reads bool) {
	t.Helper()
	spell, action := actionViews(v, condition, whyWarded, target)
	var got *playv1.CombatLogSpellTarget
	if len(spell.GetTargets()) > 0 {
		got = spell.GetTargets()[0]
	}
	why := ""
	if who == "master" {
		why = whyWarded
	}
	wantKeptOff(t, who, got, reads, why)
	if action.GetDurationText() != "" || action.GetRepeatSave() {
		t.Errorf("the line keeps the duration of a condition nobody got: %v", action)
	}
	immuneSpell, immuneAction := actionViews(v, condition, whyImmune, target)
	if who != "master" && (!proto.Equal(spell, immuneSpell) || !proto.Equal(action, immuneAction)) {
		t.Errorf("a player tells a ward from an immunity: %v and %v", spell, immuneSpell)
	}
}

// riderLine is the line of a creature's rider whose save failed and gave nothing, as the viewer reads it.
func riderLine(t *testing.T, v combatViewer, why string, target playdb.Combatant) *playv1.CombatLogHitRider {
	t.Helper()
	var re riderEvent
	stored := `{"choice":"apply","result":"failed","action_key":"monster:ghoul#claws","action_name":"Garras","condition_key":"condition:paralyzed","condition_name":"Paralisado","duration":"1 minute","repeat_save":true,"no_effect_why":` + jsonString(t, why) + `}`
	if err := json.Unmarshal([]byte(stored), &re); err != nil {
		t.Fatalf("read the event: %v", err)
	}
	e := &logEntry{ev: actionEvent{Target: target.ID, Rider: &re}}
	out := &playv1.CombatLogEntry{}
	e.fillHitRider(&logViewing{ctx: context.Background(), v: v, byID: map[string]playdb.Combatant{target.ID: target}}, out)
	return out.GetHitRider()
}

func jsonString(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("write %q: %v", s, err)
	}
	return string(b)
}

func TestRN40_TheRidersLineSaysNoEffectWithoutTheCondition(t *testing.T) {
	t.Parallel()
	for who, v := range noEffectReaders() {
		t.Run(who, func(t *testing.T) {
			t.Parallel()
			line := riderLine(t, v, whyWarded, noEffectTarget(false))
			wantWardedRiderLine(t, who, line)
			if who != "master" && !proto.Equal(line, riderLine(t, v, whyImmune, noEffectTarget(false))) {
				t.Errorf("a player tells a ward from an immunity: %v", line)
			}
		})
	}
}

// wantWardedRiderLine says the rider's line reads no effect and nothing of the condition, with the reason for the master alone.
func wantWardedRiderLine(t *testing.T, who string, line *playv1.CombatLogHitRider) {
	t.Helper()
	want := ""
	if who == "master" {
		want = whyWarded
	}
	if !line.GetNoEffect() || line.GetNoEffectReasonMaster() != want {
		t.Errorf("the line = %v; want no effect, reason %q", line, want)
	}
	if line.GetConditionKey() != "" || line.GetDurationText() != "" || line.GetRepeatSave() {
		t.Errorf("the line = %v, of a condition that was not given", line)
	}
}

// A spell's cast that did nothing to a target: the master reads why in the log, a player nothing, and no_effect stays a
// creature action's alone.
func TestRN20_ASpellsNoEffectReasonIsTheMastersInTheLog(t *testing.T) {
	t.Parallel()
	target := noEffectTarget(false)
	byID := map[string]playdb.Combatant{target.ID: target}
	view := func(v combatViewer, why string) *playv1.CombatLogSpell {
		e := &logEntry{ev: actionEvent{Hits: []castHit{{Target: target.ID, NoEffectWhy: why}}}}
		return e.spellView(v, byID)
	}
	for who, v := range noEffectReaders() {
		got := view(v, whyImmune)
		if who == "master" {
			wantKeptOff(t, who, got.GetTargets()[0], false, whyImmune)
		} else if !proto.Equal(got, view(v, "")) {
			t.Errorf("%s reads %v, want the same as a hit nothing refused", who, got)
		}
	}
}
