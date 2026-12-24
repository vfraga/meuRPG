package play

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// turnSave is a saving throw that waits, made by the combatant.
func turnSave(t *testing.T, kind reaction.Kind, by string, quiet bool) playdb.ReactionWindow {
	t.Helper()
	trigger, err := json.Marshal(windowTrigger{Quiet: quiet})
	if err != nil {
		t.Fatal(err)
	}
	return playdb.ReactionWindow{Kind: string(kind), ReactorID: &by, Trigger: trigger}
}

// turnTable is a combat whose group on turn is members.
func turnTable(members []playdb.Combatant, open ...playdb.ReactionWindow) *encounterData {
	return &encounterData{enc: playdb.Encounter{ID: "enc-t", Status: statusActive, Round: 1}, cs: members, openWindows: open}
}

func turnNPC(id, turn string, hidden bool) playdb.Combatant {
	c := cviewCombatant(id, id, kindNPC, turn, 10)
	c.Hidden = hidden
	return c
}

func turnPC(turn string) playdb.Combatant {
	c := cviewCombatant("pc", "pc", kindPlayer, turn, 10)
	c.UserID = cviewStr("u1")
	return c
}

// The turn of a creature a player does not see lasts, for that player, until the saving throws that hold it are answered.
// (A save that holds nothing, as the one a player's damage asks of a creature they do not see, may still be open when
// the turn passes.)
func TestTheTurnAPlayerIsToldWhileASaveHoldsIt(t *testing.T) {
	player := combatViewer{userID: "u1"}
	fogged := combatViewer{userID: "u1", unseen: map[string]bool{"a": true}}
	hidden, shown := turnNPC("a", turnEnded, true), turnNPC("a", turnEnded, false)
	other := turnNPC("b", turnEnded, false)
	saveA := turnSave(t, reaction.EffectSave, "a", false)
	saveB := turnSave(t, reaction.Concentration, "b", false)
	masters := turnView{masterTurn: true}
	cases := map[string]struct {
		d    *encounterData
		v    combatViewer
		want turnView
	}{
		"no save":                  {turnTable([]playdb.Combatant{hidden}), player, turnView{}},
		"hidden by the master":     {turnTable([]playdb.Combatant{hidden}, saveA), player, masters},
		"a concentration save":     {turnTable([]playdb.Combatant{hidden}, turnSave(t, reaction.Concentration, "a", false)), player, masters},
		"unseen in the fog":        {turnTable([]playdb.Combatant{shown}, saveA), fogged, masters},
		"seen":                     {turnTable([]playdb.Combatant{shown}, saveA), player, turnView{}},
		"a quiet window":           {turnTable([]playdb.Combatant{hidden}, turnSave(t, reaction.EffectSave, "a", true)), player, turnView{}},
		"a window of another kind": {turnTable([]playdb.Combatant{hidden}, turnSave(t, reaction.MountSave, "a", false)), player, turnView{}},
		"the master":               {turnTable([]playdb.Combatant{hidden}, saveA), combatViewer{master: true}, turnView{}},
		"a seen save, an unseen member ended": {
			turnTable([]playdb.Combatant{hidden, other}, saveB), player, turnView{},
		},
		"a seen save and an unseen one": {turnTable([]playdb.Combatant{hidden, other}, saveA, saveB), player, turnView{}},
		"the seen save answered": {
			turnTable([]playdb.Combatant{hidden, other}, saveA), player,
			turnView{masterTurn: true, groupIDs: []string{"b"}},
		},
		"an unseen maker outside the group, a seen group that ended": {
			turnTable([]playdb.Combatant{other, turnNPC("a", turnIdle, true)}, saveA), player,
			turnView{masterTurn: true, groupIDs: []string{"b"}},
		},
		"a seen maker outside the group, an unseen group that ended": {
			turnTable([]playdb.Combatant{hidden, turnNPC("b", turnIdle, false)}, saveB), player, turnView{},
		},
		"a character still acts": {
			turnTable([]playdb.Combatant{hidden, turnPC(turnActing)}, saveA), player,
			turnView{currentID: "pc", groupIDs: []string{"pc"}, flags: true},
		},
		"a character ended its part": {
			turnTable([]playdb.Combatant{hidden, turnPC(turnEnded)}, saveA), player,
			turnView{masterTurn: true, groupIDs: []string{"pc"}, flags: true},
		},
	}
	for name, tc := range cases {
		if got := tc.d.turnFor(tc.v); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: the turn = %+v, want %+v", name, got, tc.want)
		}
	}
}
