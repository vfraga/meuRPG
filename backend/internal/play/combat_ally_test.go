package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

const (
	allySide  = playv1.CombatantSide_COMBATANT_SIDE_PARTY
	enemySide = playv1.CombatantSide_COMBATANT_SIDE_ENEMY
)

// wantSide checks the side and the hiding of a combatant as the master reads it.
func wantSide(t *testing.T, e *playv1.Encounter, label string, side playv1.CombatantSide, hidden bool) {
	t.Helper()
	if c := byLabel(t, e, label); c.GetSide() != side || c.GetHidden() != hidden {
		t.Errorf("%s: side %v, hidden %v; want %v, %v", label, c.GetSide(), c.GetHidden(), side, hidden)
	}
}

// wantBeside checks that the combatant stands on a square next to a player's character.
func wantBeside(t *testing.T, e *playv1.Encounter, label string) {
	t.Helper()
	at := func(o *playv1.Combatant) grid.Space {
		return grid.Space{At: grid.Square{Col: int(o.GetCol()), Row: int(o.GetRow())}, Side: 1}
	}
	c := byLabel(t, e, label)
	for _, o := range e.GetCombatants() {
		if c.GetPlaced() && o.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER && o.GetPlaced() && grid.SpaceRangeSquares(at(o), at(c)) == 1 {
			return
		}
	}
	t.Errorf("%s (placed %v at %d, %d) is beside no player's character", label, c.GetPlaced(), c.GetCol(), c.GetRow())
}

func TestRN21_AnAllyStartsShownOnThePartysSide(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.placeTokenOn(a.toren.GetId(), 3, 3)
	start := func(parts []*playv1.Participant, mons []*playv1.MonsterGroup) (*playv1.Encounter, error) {
		a.h.roller.queue(10, 10, 10, 10)
		res, err := a.master.combat.StartEncounter(t.Context(), connect.NewRequest(&playv1.StartEncounterRequest{
			CampaignId: a.campaignID, IdempotencyKey: newKey(), Name: "Ponte", Participants: parts,
			Monsters: mons, MonstersHidden: new(true),
		}))
		if err != nil {
			return nil, err
		}
		return res.Msg.GetEncounter(), nil
	}
	_, err := start([]*playv1.Participant{{CharacterId: a.toren.GetId(), Side: enemySide}}, nil)
	wantCode(t, "a player's character as an enemy", err, connect.CodeInvalidArgument)

	e, err := start([]*playv1.Participant{
		{CharacterId: a.toren.GetId(), Side: allySide}, {CharacterId: a.capitao.GetId(), Side: allySide}, {CharacterId: a.goblin.GetId()},
	}, []*playv1.MonsterGroup{{CreatureKey: "monster:wolf", Name: "Lobo", Side: allySide}, {CreatureKey: "monster:bandit", Name: "Bandido"}})
	if err != nil {
		t.Fatalf("StartEncounter() error = %v", err)
	}
	wantSide(t, e, "Capitão Goblin", allySide, false)
	wantSide(t, e, "Lobo", allySide, false)
	wantSide(t, e, "Goblin", enemySide, true)
	wantSide(t, e, "Bandido", enemySide, true)
	// Whoever has no token is placed when the fight begins: the allies beside the party, the enemies away from it.
	a.submitFaceKeepingTheD20(t, e, "Toren", 15)
	begun, err := a.master.combat.BeginCombat(t.Context(), connect.NewRequest(&playv1.BeginCombatRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey()}))
	if err != nil {
		t.Fatalf("BeginCombat() error = %v", err)
	}
	e = begun.Msg.GetEncounter()
	wantBeside(t, e, "Capitão Goblin")
	wantBeside(t, e, "Lobo")
	wantApart(t, e, byLabel(t, e, "Goblin"))
	wantApart(t, e, byLabel(t, e, "Bandido"))
}

func TestRN21_AnAllyJoinsARunningFightBesideTheParty(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.lateParty(t)
	if _, err := a.master.combat.AddCombatants(t.Context(), connect.NewRequest(&playv1.AddCombatantsRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(),
		Participants: []*playv1.Participant{{CharacterId: a.capitao.GetId(), Side: allySide, Hidden: new(true)}},
	})); err != nil {
		t.Fatalf("AddCombatants() error = %v", err)
	}
	got := a.get(t, a.master)
	wantSide(t, got, "Capitão Goblin", allySide, true) // the master may hide an ally
	wantBeside(t, got, "Capitão Goblin")

	key := newKey()
	ally := func(r *playv1.AddMonstersRequest) { r.Side = allySide }
	if _, err := a.addMonsters(t, e, key, ally); err != nil {
		t.Fatalf("AddMonsters() error = %v", err)
	}
	got = a.get(t, a.master)
	wantSide(t, got, "Bandido 1", allySide, false)
	wantBeside(t, got, "Bandido 1")
	if _, err := a.addMonsters(t, e, key, ally); err != nil {
		t.Errorf("the same add again = %v, want the same answer", err)
	}
	_, err := a.addMonsters(t, e, key, func(r *playv1.AddMonstersRequest) { r.Hidden = new(false) })
	wantCode(t, "a retry as an enemy", err, connect.CodeInvalidArgument)

	key = newKey()
	if _, err := a.addMonsters(t, e, key, nil); err != nil {
		t.Fatalf("AddMonsters() error = %v", err)
	}
	if _, err := a.addMonsters(t, e, key, func(r *playv1.AddMonstersRequest) { r.Side = enemySide }); err != nil {
		t.Errorf("the enemy's side written out = %v, want the same request", err)
	}
}
