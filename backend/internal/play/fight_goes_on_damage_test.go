package play

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The damages left open in a fight: who reads them and who settles them (#1623, #1624, #948). These tests need the database
// (MEURPG_TEST_DATABASE_URL).

// attackersOf are the attackers and attack keys of the damages, in the order read.
func attackersOf(ps []*playv1.PendingDamage) (ids, keys []string) {
	for _, p := range ps {
		ids = append(ids, p.GetAttackerId())
		keys = append(keys, p.GetAttackKey())
	}
	return ids, keys
}

// hitWithOffer offers the reactor's opportunity attack on Toren and has the master hit with it.
func (a *armed) hitWithOffer(t *testing.T, e *playv1.Encounter, reactor string) {
	t.Helper()
	offer := a.mustOffer(t, e, "Toren", reactor).GetOpportunityOfferId()
	res, err := a.attackWithOffer(t, a.master, e, reactor, sword, "Toren", offer, d20(19))
	if err != nil || res.GetPendingDamage() == nil {
		t.Fatalf("%s's attack = %v, %v; want a hit", reactor, res.GetRoll(), err)
	}
}

func TestTheMasterReadsTheDamagesOfTwoAttackersOldestFirst(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId(), Count: 2}},
		npcRolls: []int{3, 2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		reveal:   []string{"Goblin 1", "Goblin 2"},
		theatre:  true,
	})
	a.hitWithOffer(t, e, "Goblin 2")
	a.hitWithOffer(t, e, "Goblin 1")
	ids, _ := attackersOf(a.mustOptions(t, a.master, e, "Toren").GetPendingDamages())
	if want := []string{a.id(t, "Goblin 2"), a.id(t, "Goblin 1")}; !slices.Equal(ids, want) {
		t.Errorf("attackers of the listed damages = %v, want %v", ids, want)
	}
}

func TestTheAttackerStaysUntilItsDamageIsSettled(t *testing.T) {
	t.Parallel()
	for name, apply := range map[string]bool{"applied": true, "discarded": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			e := a.theatreThree(t)
			a.mustOffer(t, e, "Toren", "Goblin")
			id := a.hitByOffer(t, e, "Goblin")
			a.mustDamage(t, a.master, e, id, typedDamage(3))
			wantBlockedBy(t, "RemoveCombatant(attacker)", a.removeAsMaster(t, e, "Goblin"), blockedPendingDamage)
			if _, err := a.settle(t, a.master, e, id, apply); err != nil {
				t.Fatalf("settling the damage error = %v", err)
			}
			if err := a.removeAsMaster(t, e, "Goblin"); err != nil {
				t.Errorf("RemoveCombatant(attacker) after the damage was settled error = %v", err)
			}
		})
	}
}

// wantSettled has the master apply or discard the damage and checks it waits no more.
func (a *armed) wantSettled(t *testing.T, e *playv1.Encounter, id string, apply bool) {
	t.Helper()
	got, err := a.settle(t, a.master, e, id, apply)
	if err != nil {
		t.Fatalf("settling (apply %v) error = %v", apply, err)
	}
	want := playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED
	if apply {
		want = playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED
	}
	if got.GetStatus() != want {
		t.Errorf("the settled damage is %v, want %v", got.GetStatus(), want)
	}
}

func TestADamageOnACharacterThatFellIsStillSettledByTheMaster(t *testing.T) {
	t.Parallel()
	for name, apply := range map[string]bool{"applied": true, "discarded": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			e := a.theatreThree(t)
			a.mustOffer(t, e, "Toren", "Goblin")
			id := a.hitByOffer(t, e, "Goblin")
			a.mustDamage(t, a.master, e, id, typedDamage(3))
			a.correct(t, a.toren, hpIs(0))
			p := a.listedDamage(t, e, current(a.get(t, a.master)), "Goblin")
			a.wantSettled(t, e, p.GetId(), apply)
		})
	}
}

// defeatedGoblin is a readied hit of Toren's on a goblin that something else then defeats.
func defeatedGoblin(t *testing.T) (*armed, *playv1.Encounter, *playv1.PendingDamage) {
	t.Helper()
	a, e := readiedHitOnTheGoblin(t)
	if _, err := a.adjustHP(t, e, "Goblin", damageHP(99)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	if !byLabel(t, a.get(t, a.master), "Goblin").GetDefeated() {
		t.Fatal("the goblin is not defeated")
	}
	damage := a.listedDamage(t, e, current(a.get(t, a.master)), "Toren")
	return a, e, damage
}

func TestTheMasterDiscardsADamageOnADefeatedTarget(t *testing.T) {
	t.Parallel()
	a, e, p := defeatedGoblin(t)
	a.wantSettled(t, e, p.GetId(), false)
}

func TestTheMasterRollsADamageOnADefeatedTarget(t *testing.T) {
	t.Parallel()
	a, e, p := defeatedGoblin(t)
	a.mustDamage(t, a.master, e, p.GetId(), typedDamage(3))
}

// A refused use gives the Inspiration back once: the later roads of the same window give nothing more.
func TestARefusedReadiedUseGivesTheInspirationBackOnlyOnce(t *testing.T) {
	t.Parallel()
	q := askReadied(t, readiedAxe)
	refusedUses[0].refuse(t, q)
	if _, err := q.answerHeldRoll(t, q.caio, q.holdID, luckyAnswer(2)); err == nil {
		t.Fatal("the answer was accepted, want the use refused")
	}
	if n := q.party.rows(t); n != 1 {
		t.Fatalf("Inspiration rows after the refusal = %d, want 1", n)
	}
	// Taken away, so that a second give back would show.
	q.execSQL(t, `DELETE FROM character_favor WHERE campaign_id = $1`, q.campaignID)
	if _, err := q.answerHeldRoll(t, q.caio, q.holdID, luckyAnswer(2)); err == nil {
		t.Error("the ended question was answered again")
	}
	windowWays[0].do(t, q)
	wantMasterPassesTheTurn(t, q.armed, q.e)
	if n := q.party.rows(t); n != 0 {
		t.Errorf("Inspiration rows = %d, want none: it was given back once already", n)
	}
}

// druidWithAnAxe is spikeCave's druid with a weapon to ready.
func druidWithAnAxe(t *testing.T) *cave {
	t.Helper()
	return newCaveOf(t, 9, []string{thunderwave, spikeGrowthKey}, func(a *armed) *charactersv1.Character {
		return a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 7, abilities(12, 12, 14, 16, 10),
			[]string{battleaxe}, nil, nil, []string{spikeGrowthKey})
	})
}

func TestThePlayerReadsBothDamagesOfTheirCharacterThatWaitOffTurnOldestFirst(t *testing.T) {
	t.Parallel()
	c := druidWithAnAxe(t)
	c.castSpikes(t, 14, 7)
	e := c.passTo(t, c.get(t, c.master), "Pensantus")
	e = c.passTo(t, e, "Toren")
	c.mustMove(t, c.caio, "Toren", 6, 7) // beside the ogre
	r := c.readyAttack(t, e)
	r.TargetCombatantId = c.id(t, "Ogro")
	c.mustReady(t, c.caio, r)
	c.mustEndTurn(t, c.caio, e)
	e = c.passTo(t, c.get(t, c.master), "Goblin")
	c.mustMove(t, c.master, "Goblin", 18, 7)
	c.walkGoblin(t)
	c.mustAnswer(t, c.caio, e, c.mustFire(t, e, "Toren").GetId(), useTyped(18))
	ids, keys := attackersOf(c.mustOptions(t, c.caio, c.get(t, c.master), "Toren").GetPendingDamages())
	if want := []string{spikeGrowthKey, battleaxe}; !slices.Equal(keys, want) {
		t.Errorf("Toren's player reads the damages of %v, want %v", keys, want)
	}
	toren := c.id(t, "Toren")
	if !slices.Equal(ids, []string{toren, toren}) {
		t.Errorf("attackers = %v, want Toren for both", ids)
	}
}

func TestThePlayerReadsTheDamageOfTheirCreatureWithTheCreatureAsAttacker(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.give(t, a.toren, "monster:wolf", "Presa")
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1, "Presa": 5},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {10, 3}, "Brisa": {8, 8}, "Presa": {4, 4}},
	})
	a.passTo(t, e, "Goblin")
	offer := a.mustOffer(t, e, "Goblin", "Presa").GetOpportunityOfferId()
	offers := a.get(t, a.caio).GetOpportunityOffers()
	if len(offers) != 1 || len(offers[0].GetAttacks()) == 0 {
		t.Fatalf("Toren's player's offers = %v, want the wolf's with an attack", offers)
	}
	res, err := a.attackWithOffer(t, a.caio, e, "Presa", offers[0].GetAttacks()[0].GetKey(), "Goblin", offer, twoD20(19)) // Pack Tactics: two d20
	if err != nil || res.GetPendingDamage() == nil {
		t.Fatalf("the wolf's attack = %v, %v; want a hit", res.GetRoll(), err)
	}
	ids, _ := attackersOf(a.mustOptions(t, a.caio, a.get(t, a.master), "Presa").GetPendingDamages())
	if want := []string{a.id(t, "Presa")}; !slices.Equal(ids, want) {
		t.Errorf("attackers = %v, want the wolf", ids)
	}
}
