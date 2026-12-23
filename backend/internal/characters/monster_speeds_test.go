package characters

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
)

// These tests need no database.

// monsterSpeeds are the speeds a combatant joins with, in feet.
type monsterSpeeds struct{ walk, fly, swim, climb, burrow int }

// The NPC of a stat block moves as the stat block says (SRD 5.1, "Speed"): the sheet holds only the
// walking speed, which the master may edit, and the others come from the creature it names.
func TestBasicSheetOfACreatureJoinsWithItsOtherSpeeds(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	for _, tc := range []struct {
		name, key string
		walk      int32
		want      monsterSpeeds
	}{
		{"a flier", "monster:giant-eagle", 10, monsterSpeeds{walk: 10, fly: 80}},
		{"an edited walking speed wins", "monster:giant-eagle", 5, monsterSpeeds{walk: 5, fly: 80}},
		{"a swimmer", "monster:crocodile", 20, monsterSpeeds{walk: 20, swim: 30}},
		{"a climber", "monster:giant-spider", 30, monsterSpeeds{walk: 30, climb: 30}},
		{"a burrower", "monster:ankheg", 30, monsterSpeeds{walk: 30, burrow: 10}},
		{"one that does not walk", "monster:reef-shark", 40, monsterSpeeds{walk: 40, swim: 40}},
		{"a hand-made sheet", "", 30, monsterSpeeds{walk: 30}},
		{"a key the content does not know", "monster:nope", 30, monsterSpeeds{walk: 30}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			doc, err := storeJSON.Marshal(&charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Basic{Basic: &charactersv1.BasicSheet{
				HitPointsMax: 10, ArmorClass: 12, SpeedFt: tc.walk, MonsterKey: tc.key,
			}}})
			if err != nil {
				t.Fatalf("encode the sheet: %v", err)
			}
			c, err := combatCharacter(content, "id", kindMinion, "Bicho", nil, doc, nil, nil)
			if err != nil {
				t.Fatalf("combatCharacter() error = %v", err)
			}
			got := monsterSpeeds{c.SpeedFt, c.SpeedFlyFt, c.SpeedSwimFt, c.SpeedClimbFt, c.SpeedBurrowFt}
			if got != tc.want {
				t.Errorf("speeds = %+v, want %+v", got, tc.want)
			}
		})
	}
}
