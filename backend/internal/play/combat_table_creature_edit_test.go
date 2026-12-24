package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// These tests need the database (MEURPG_TEST_DATABASE_URL).

// ossuda is the table creature of the test: an SRD skeleton, which lists no saving throw.
func ossuda(dex, walkFt int32) *rulesv1.TableCreature {
	return &rulesv1.TableCreature{
		NamePt: "Guarda Ossuda", BaseKey: "monster:skeleton", HitPoints: 200,
		AbilityScores: &rulesv1.AbilityScores{Dexterity: dex}, Speeds: &rulesv1.TableCreatureSpeeds{WalkFt: &walkFt},
	}
}

// houndsAgainst starts a fight without a map with two hell hounds and Toren's creatures, named in guards. The
// answer has the hounds' labels.
func (a *armed) houndsAgainst(t *testing.T, guards ...string) (e *playv1.Encounter, hounds []string) {
	t.Helper()
	players := map[string]int32{"Toren": 10, "Pensantus": 5, "Brisa": 1}
	for _, g := range guards {
		players[g] = 3
	}
	e = a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1},
		players: players, reveal: []string{"Goblin"}, setup: true, theatre: true,
	})
	res := a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Hidden = houndKey, 2, new(false)
	})
	for _, id := range res.GetCombatantIds() {
		for _, c := range res.GetEncounter().GetCombatants() {
			if c.GetId() == id {
				hounds = append(hounds, c.GetLabel())
			}
		}
	}
	return a.begin(t, a.get(t, a.master)), hounds
}

// wantGuard has the hound breathe at the creature with a d20 of 8, and checks the total of its Dexterity save and
// its speed.
func (a *armed) wantGuard(t *testing.T, e *playv1.Encounter, hound, guard string, total, speedFt int32) {
	t.Helper()
	e = a.passTo(t, e, hound)
	a.h.roller.queue(8)
	res := a.mustUseAction(t, a.master, e, hound, fireBreath, []string{guard})
	if got := hitOn(res, a.id(t, guard)).GetSave().GetRoll().GetTotal(); got != total {
		t.Errorf("%s: saving throw total = %d, want %d", guard, got, total)
	}
	if got := byLabel(t, a.get(t, a.master), guard).GetSpeedFt(); got != speedFt {
		t.Errorf("%s: speed = %d ft, want %d", guard, got, speedFt)
	}
}

// An entry edited during a fight changes the saving throw of a creature already in it, and not the speed it joined
// with; the creature given again after the fight has both new values.
func TestATableCreatureEditedInAFightChangesItsSaveAndKeepsItsSpeed(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	created, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
		CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableCreature{TableCreature: ossuda(10, 30)},
	}))
	if err != nil {
		t.Fatalf("CreateTableEntry(creature) error = %v", err)
	}
	entry := created.Msg.GetEntry()
	a.give(t, a.toren, entry.GetKey(), "Guarda")
	e, hounds := a.houndsAgainst(t, "Guarda")
	a.wantGuard(t, e, hounds[0], "Guarda", 8, 30)

	if _, err := a.master.table.UpdateTableEntry(t.Context(), connect.NewRequest(&rulesv1.UpdateTableEntryRequest{
		CampaignId: a.campaignID, Key: entry.GetKey(), ExpectedRevision: entry.GetRevision(),
		Body: &rulesv1.UpdateTableEntryRequest_TableCreature{TableCreature: ossuda(30, 10)},
	})); err != nil {
		t.Fatalf("UpdateTableEntry(creature) error = %v", err)
	}
	a.wantGuard(t, e, hounds[1], "Guarda", 18, 30)

	a.endCombat(t, e)
	a.give(t, a.toren, entry.GetKey(), "Guarda Nova")
	e, hounds = a.houndsAgainst(t, "Guarda", "Guarda Nova")
	a.wantGuard(t, e, hounds[0], "Guarda Nova", 18, 10)
}
