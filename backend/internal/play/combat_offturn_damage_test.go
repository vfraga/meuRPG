package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The damage of a creature's hit on somebody else's turn (#1623): the master reads it in the turn options of whoever is
// on turn and settles it from there, while a player goes on reading only their own combatant's damage. These tests need
// the database (MEURPG_TEST_DATABASE_URL).

// reachScene is a combat where Toren, on turn, left the reach of a goblin that is offered its opportunity attack.
type reachScene struct {
	name  string
	build func(t *testing.T) (a *armed, e *playv1.Encounter, goblin string)
}

// reachScenes are the two ways to leave a reach: by moving on a map, and by the master's offer in a combat without one.
func reachScenes() []reachScene {
	return []reachScene{
		{"with a map", func(t *testing.T) (*armed, *playv1.Encounter, string) {
			t.Helper()
			c := newCave(t)
			e := c.oppFight(t)
			c.leaveGoblin(t)
			return c.armed, e, "Goblin 1"
		}},
		{"without a map", func(t *testing.T) (*armed, *playv1.Encounter, string) {
			t.Helper()
			a := newArmed(t)
			e := a.theatreThree(t)
			a.mustOffer(t, e, "Toren", "Goblin")
			return a, e, "Goblin"
		}},
	}
}

// hitByOffer is the master answering the reactor's offer with a hit on Toren; it answers the pending damage's id.
func (a *armed) hitByOffer(t *testing.T, e *playv1.Encounter, reactor string) string {
	t.Helper()
	offers := a.get(t, a.master).GetOpportunityOffers()
	if len(offers) != 1 || offers[0].GetReactorId() != a.id(t, reactor) || len(offers[0].GetAttacks()) == 0 {
		t.Fatalf("the offers = %v, want %s's with an attack", offers, reactor)
	}
	res := a.mustAttack(t, a.master, e, reactor, offers[0].GetAttacks()[0].GetKey(), "Toren", func(r *playv1.RollAttackRequest) {
		d20(19)(r)
		r.OpportunityOfferId = offers[0].GetId()
	})
	if res.GetPendingDamage() == nil {
		t.Fatalf("%s's opportunity attack = %v, want a hit", reactor, res.GetRoll())
	}
	return res.GetPendingDamage().GetId()
}

// listedDamage is the damage of the attacker's hit as the master reads it in the turn options of onTurn.
func (a *armed) listedDamage(t *testing.T, e *playv1.Encounter, onTurn, attacker string) *playv1.PendingDamage {
	t.Helper()
	got := a.mustOptions(t, a.master, e, onTurn).GetPendingDamages()
	id := a.id(t, attacker)
	for _, p := range got {
		if p.GetAttackerId() == id {
			return p
		}
	}
	t.Fatalf("the master's turn options of %s, on turn, list no damage of %s's hit (pending_damages = %v): nobody can apply it", onTurn, attacker, got)
	return nil
}

// applyAndEnd has the master apply the damage and then u end the turn.
func (a *armed) applyAndEnd(t *testing.T, u *user, e *playv1.Encounter, pendingID string) {
	t.Helper()
	if _, err := a.settle(t, a.master, e, pendingID, true); err != nil {
		t.Fatalf("ApplyPendingDamage() of the listed damage error = %v", err)
	}
	if _, err := a.endTurn(t, u, e, false); err != nil {
		t.Errorf("EndTurn after the damage was applied error = %v", err)
	}
}

// The master applies, from the turn options of the character on turn, the rolled damage of an opportunity attack.
func TestTheMasterAppliesAnOpportunityAttacksDamageFromTheTurnOptions(t *testing.T) {
	t.Parallel()
	for _, s := range reachScenes() {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			a, e, goblin := s.build(t)
			a.mustDamage(t, a.master, e, a.hitByOffer(t, e, goblin), typedDamage(3))
			p := a.listedDamage(t, e, "Toren", goblin)
			if p.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED {
				t.Errorf("the listed damage is %v, want rolled", p.GetStatus())
			}
			a.applyAndEnd(t, a.caio, e, p.GetId())
		})
	}
}

// The master rolls and applies, from the turn options of the character on turn, the damage still to be rolled.
func TestTheMasterRollsAnOpportunityAttacksDamageFromTheTurnOptions(t *testing.T) {
	t.Parallel()
	for _, s := range reachScenes() {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			a, e, goblin := s.build(t)
			a.hitByOffer(t, e, goblin)
			p := a.listedDamage(t, e, "Toren", goblin)
			if p.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
				t.Errorf("the listed damage is %v, want awaiting its roll", p.GetStatus())
			}
			a.mustDamage(t, a.master, e, p.GetId(), typedDamage(3))
			a.applyAndEnd(t, a.caio, e, p.GetId())
		})
	}
}

// A damage left open when the master ends the mover's turn is listed on the next turn, which cannot end before it is
// applied.
func TestTheMasterReadsTheDamageLeftOpenOnTheNextTurn(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.oppFight(t)
	c.leaveGoblin(t)
	c.mustDamage(t, c.master, e, c.hitByOffer(t, e, "Goblin 1"), typedDamage(3))
	c.mustEndTurn(t, c.master, e)
	next := current(c.get(t, c.master))
	if next == "Toren" {
		t.Fatal("Toren is still on turn after the master ended it")
	}
	p := c.listedDamage(t, e, next, "Goblin 1")
	_, err := c.endTurn(t, c.master, e, false)
	wantBlockedBy(t, "EndTurn of "+next+" with the damage open", err, reasonOpportunityPending)
	c.applyAndEnd(t, c.master, e, p.GetId())
}

// The damage of a legendary action's hit on a player's turn is listed in the turn options of who is on turn.
func TestTheMasterReadsALegendaryActionsDamageFromTheTurnOptions(t *testing.T) {
	t.Parallel()
	a, e := onToren(t)
	res, err := a.legendaryAttack(t, e, "Draco", "tail-attack", dragonTail, "Toren", 19)
	if err != nil || res.GetPendingDamage() == nil {
		t.Fatalf("the legendary attack = (%v, %v), want a hit", res.GetRoll(), err)
	}
	a.mustDamage(t, a.master, e, res.GetPendingDamage().GetId(), typedDamage(5))
	p := a.listedDamage(t, e, "Toren", "Draco")
	a.applyAndEnd(t, a.caio, e, p.GetId())
}

// The damage of a readied creature's attack that hits on a player's turn is listed in the turn options of who is on turn.
func TestTheMasterReadsAReadiedCreaturesDamageFromTheTurnOptions(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	e = a.onTurnOf(t, e, "Goblin")
	a.readyGoblinAttack(t, e)
	e = a.onTurnOf(t, a.mustEndTurn(t, a.master, e), "Toren")
	w := a.mustFire(t, e, "Goblin")
	a.mustAnswer(t, a.master, e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
		useTyped(18)(r)
		r.CreatureIds = []string{a.id(t, "Toren")}
	})
	if n := a.pendingCount(t); n != 1 {
		t.Fatalf("pending damages after the readied attack = %d, want its hit's one", n)
	}
	p := a.listedDamage(t, e, "Toren", "Goblin")
	a.mustDamage(t, a.master, e, p.GetId(), typedDamage(3))
	a.applyAndEnd(t, a.caio, e, p.GetId())
}

// A player reads only their own combatant's damage: a creature's hit is in no player's turn options (RN-10).
func TestPlayersReadNoDamageOfACreaturesHitOffItsTurn(t *testing.T) {
	t.Parallel()
	for _, s := range reachScenes() {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			a, e, goblin := s.build(t)
			a.mustDamage(t, a.master, e, a.hitByOffer(t, e, goblin), typedDamage(3))
			if n := a.pendingCount(t); n != 1 {
				t.Fatalf("pending damages = %d, want the goblin's one", n)
			}
			for label, u := range map[string]*user{"Toren": a.caio, "Pensantus": a.ana} {
				if got := a.mustOptions(t, u, e, label).GetPendingDamages(); len(got) != 0 {
					t.Errorf("%s's player reads the pending damages %v, want none", label, got)
				}
			}
		})
	}
}
