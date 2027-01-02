package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The reach the master types on an attack of an NPC with a stat block, in the fight. This test needs the database
// (MEURPG_TEST_DATABASE_URL).

// Issue #2090: the goblin's scimitar typed at 10 ft offers no opportunity attack while the creature stays within 10 ft,
// and offers it on the step past that.
func TestIssue2090_NoOpportunityAttackInsideTheTypedReach(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_MINION, Name: "Lanceiro",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Basic{Basic: &charactersv1.BasicSheet{
			MonsterKey: "monster:goblin", HitPointsMax: 7, ArmorClass: 15, SpeedFt: 30,
			Attacks: []*charactersv1.BasicAttack{{
				Name: "Cimitarra", AttackBonus: 4, DamageDiceCount: 1, DamageDiceSides: 6, DamageType: charactersv1.DamageType_DAMAGE_TYPE_SLASHING, RangeFt: 10,
			}},
		}}},
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(Lanceiro) error = %v", err)
	}
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: res.Msg.GetCharacter().GetId()}}, npcRolls: []int{1}, reveal: []string{"Lanceiro"},
		players: map[string]int32{"Toren": 20, "Pensantus": 5, "Brisa": 4},
		at:      map[string][2]int32{"Lanceiro": {5, 5}, "Toren": {6, 5}, "Pensantus": {10, 9}, "Brisa": {1, 1}},
	})
	a.passTo(t, e, "Toren") // a move provokes only on the mover's own turn
	a.place(t, e, "Toren", 7, 5)
	if offers := a.get(t, a.master).GetOpportunityOffers(); len(offers) != 0 {
		t.Fatalf("offers at 10 ft = %v, want none", offers)
	}
	a.place(t, e, "Toren", 8, 5)
	offers := a.get(t, a.master).GetOpportunityOffers()
	if len(offers) != 1 || offers[0].GetReactorId() != a.id(t, "Lanceiro") {
		t.Errorf("offers at 15 ft = %v, want the Lanceiro's", offers)
	}
}
