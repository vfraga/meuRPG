package play

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Who reads what of the ward (RN-10). The only attacker of the six kinds that a player runs is a
// creature of their character: here, a zombie the master gave to Toren.

const wardServant = "Servo"

// servantFight has Brisa cast the spell on herself and brings the zombie's turn.
func servantFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newWarders(t)
	a.give(t, a.toren, "monster:zombie", wardServant)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1}, reveal: []string{"Goblin"},
		players: map[string]int32{"Brisa": 20, wardServant: 15, "Toren": 10, "Pensantus": 5}, theatre: true,
	})
	e = a.ward(t, e, "Brisa")
	e = a.passTo(t, e, wardServant)
	return a, e
}

// wantNoKind fails when the answer a player reads names the ward or the attacker's kind.
func wantNoKind(t *testing.T, what string, answer proto.Message) {
	t.Helper()
	raw, err := protojson.Marshal(answer)
	if err != nil {
		t.Fatalf("%s: Marshal() error = %v", what, err)
	}
	for _, word := range []string{"TARGET_WARD", "undead", "Morto-vivo", "morto-vivo"} {
		if strings.Contains(string(raw), word) {
			t.Errorf("%s: the player's answer names the ward or the kind (%q)", what, word)
		}
	}
}

// The player reads "Outra fonte"; with a known advantage that cancels it, the list still gives the
// mode they read.
func TestAPlayerReadsTheWardAsAnotherSource(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		restrained bool
		list       listCase
	}{
		"alone":                  {false, listCase{want: playv1.RollMode_ROLL_MODE_DISADVANTAGE, lines: []string{otherLine}}},
		"bearer restrained, too": {true, listCase{want: playv1.RollMode_ROLL_MODE_NORMAL, lines: []string{restrainedLine, otherLine}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := servantFight(t)
			if tc.restrained {
				a.setConditions(t, e, "Brisa", "condition:restrained")
			}
			key, _ := a.strikeOn(t, e, wardServant, "Brisa")
			options := a.mustOptions(t, a.caio, e, wardServant)
			tg := targetOf(options, key, "Brisa")
			wantPlayerRead(t, "options", tc.list, tg.GetRollMode(), tg.GetSources(), options)
			wantNoKind(t, "options", options)
			res := a.mustAttack(t, a.caio, e, wardServant, key, "Brisa", inAppRoll)
			wantPlayerRead(t, "RollAttack", tc.list, res.GetRoll().GetMode(), res.GetRoll().GetSources(), res)
			wantNoKind(t, "RollAttack", res)
		})
	}
}

// The master reads the ward as the source.
func TestTheMasterReadsTheWardAsTheSource(t *testing.T) {
	t.Parallel()
	a, e := servantFight(t)
	_, tg := a.strikeOn(t, e, wardServant, "Brisa")
	if tg.GetRollMode() != playv1.RollMode_ROLL_MODE_DISADVANTAGE || !carriesKind(tg.GetSources(), protectionKind) {
		t.Errorf("the master reads %v %v, want disadvantage with the kind %v", tg.GetRollMode(), tg.GetSources(), protectionKind)
	}
}
