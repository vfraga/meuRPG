package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Toque Chocante itself takes the familiar's reaction, so its attack, until the familiar's own turn starts (SRD 5.1,
// "Shocking Grasp"). This test needs the database (MEURPG_TEST_DATABASE_URL).

// newShockedFamiliarTable is a fight where Pensantus, who knows Toque Chocante, is on turn next to the imp Fagulha, and
// Brisa, the imp's warlock, comes after him.
func newShockedFamiliarTable(t *testing.T) *chainTable {
	t.Helper()
	s := loneWarlock()
	a := newArmedWith(t, func(a *armed) {
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 3, abilities(10, 14, 12, 16, 10),
			nil, []string{shockingGrasp}, nil, nil)
		a.bri = a.bia.heroSheet(t, a.campaignID, "Brisa", &charactersv1.FullSheet{
			BaseScores: abilities(14, 14, 14, 10, 16), RaceKey: "race:human", Classes: s.classes, WeaponKeys: s.weapons,
			CantripKeys: []string{eldritchBlast}, FeatureChoiceKeys: []string{"feature:pact-of-the-chain"},
		})
	})
	a.mustCastSummon(t, a.bia, a.bri, findFamiliar, nil, 0, []string{"monster:imp"}, "Fagulha")
	c := &chainTable{armed: a, e: a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{5},
		players:  map[string]int32{"Pensantus": 20, "Brisa": 12, "Fagulha": 2},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Pensantus": {6, 3}, "Goblin": {4, 3}, "Brisa": s.warlock, "Fagulha": {5, 3}},
	})}
	c.key = a.mustOptions(t, a.bia, c.e, "Fagulha").GetOptions().GetAttacks()[0].GetAttack().GetKey()
	return c
}

func TestAShockingGraspStopsThePactFamiliarsAttackUntilItsTurn(t *testing.T) {
	t.Parallel()
	c := newShockedFamiliarTable(t)
	c.mustAttack(t, c.ana, c.e, "Pensantus", shockingGrasp, "Fagulha", d20(19))
	c.wantEffects(t, c.e, "after the hit", "Fagulha", shockingGrasp, 1)

	c.e = c.passTo(t, c.e, "Brisa")
	_, err := c.familiar(t, c.bia, 15)
	wantBlockedBy(t, "the shocked familiar's attack", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED)
	c.wantSpent(t, "after the refusal", spent{logged: 1}) // the one line is the cantrip's

	c.e = c.passTo(t, c.e, "Fagulha")
	c.wantEffects(t, c.e, "at the start of the familiar's turn", "Fagulha", shockingGrasp, 0)
	c.e = c.passTo(t, c.e, "Brisa")
	c.mustFamiliar(t, 15)
	c.wantSpent(t, "after the familiar's attack", spent{action: true, attacks: 1, reaction: true, logged: 2})
}
