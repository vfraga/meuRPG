package play

import (
	"fmt"
	"regexp"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The open damage of a zone or of a readied attack on its own roller's turn (#1624, #948): it is never a wait that only
// that player can end, a roller at 0 hit points or dead still has it rolled, and one on a creature the player does not
// see holds nothing of theirs. These tests need the database (MEURPG_TEST_DATABASE_URL).

// openOnToren opens a damage that Toren rolls: the zone's on a goblin or on Pensantus, or his readied axe's on the same.
type openOnToren func(t *testing.T) (*armed, *playv1.Encounter)

func zoneOnTheGoblin(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	return c.armed, e
}

func zoneOnPensantus(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	c := spikeCave(t)
	return c.armed, c.pensantusWalks(t)
}

func readiedHitOnTheGoblin(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	e := a.readyThenPass(t, nil)
	a.mustAnswer(t, a.caio, e, a.mustFire(t, e, "Toren").GetId(), useTyped(18))
	return a, e
}

func readiedHitOnPensantus(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {2, 3}, "Brisa": {8, 8}},
	})
	r := a.readyAttack(t, e)
	r.TargetCombatantId = a.id(t, "Pensantus")
	a.mustReady(t, a.caio, r)
	e = a.mustEndTurn(t, a.master, e)
	a.mustAnswer(t, a.caio, e, a.mustFire(t, e, "Toren").GetId(), useTyped(18))
	return a, e
}

// damageOfToren is the one damage u reads waiting on Toren's options.
func (a *armed) damageOfToren(t *testing.T, u *user) *playv1.PendingDamage {
	t.Helper()
	got := a.mustOptions(t, u, a.get(t, a.master), "Toren").GetPendingDamages()
	if len(got) != 1 {
		t.Fatalf("%s reads the damages %v of Toren, want one", u.id, got)
	}
	return got[0]
}

// wantTurnOfTorenEnds has u end Toren's part and checks the turn moved on.
func (a *armed) wantTurnOfTorenEnds(t *testing.T, u *user, e *playv1.Encounter) {
	t.Helper()
	out, err := a.endTurn(t, u, e, false)
	if err != nil {
		t.Fatalf("EndTurn() of Toren by %s error = %v", u.id, err)
	}
	if current(out) == "Toren" {
		t.Error("the turn is still Toren's")
	}
}

// The master ends Toren's turn with Caio away, by each thing he can do with the damage, taken from his own options.
func TestTheRollersTurnNeverWaitsForItsPlayerAlone(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		open openOnToren
		// rolled says the damage is on a character: rolled before the turn comes, it waits for the master to apply it.
		rolled, discard bool
	}{
		{name: "zone, he rolls it", open: zoneOnTheGoblin},
		{name: "zone, he applies it", open: zoneOnPensantus, rolled: true},
		{name: "zone, he passes it over", open: zoneOnTheGoblin, discard: true},
		{name: "readied attack, he rolls it", open: readiedHitOnTheGoblin},
		{name: "readied attack, he applies it", open: readiedHitOnPensantus, rolled: true},
		{name: "readied attack, he passes it over", open: readiedHitOnTheGoblin, discard: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, e := tt.open(t)
			if tt.rolled {
				a.h.roller.queue(1, 1, 1, 1)
				a.mustDamage(t, a.master, e, a.damageOfToren(t, a.master).GetId(), inAppDamage)
			}
			e = a.passTo(t, a.get(t, a.master), "Toren")
			_, err := a.endTurn(t, a.master, e, false)
			wantBlockedBy(t, "EndTurn with the damage open", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_PENDING_DAMAGE)
			if tt.discard {
				if _, err := a.endTurn(t, a.master, e, true); err != nil {
					t.Fatalf("EndTurn() passing the damage over error = %v", err)
				}
				return
			}
			a.settleAsMaster(t, e, tt.rolled)
			a.wantTurnOfTorenEnds(t, a.master, e)
		})
	}
}

// settleAsMaster applies the rolled damage of Toren, or rolls the one that was not.
func (a *armed) settleAsMaster(t *testing.T, e *playv1.Encounter, rolled bool) {
	t.Helper()
	id := a.damageOfToren(t, a.master).GetId()
	if rolled {
		if _, err := a.settle(t, a.master, e, id, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		return
	}
	a.h.roller.queue(1, 1, 1, 1, 1, 1)
	a.mustDamage(t, a.master, e, id, inAppDamage)
}

// saveAndRoll makes the death save and the damage roll of Toren as by, in the order asked; between the two the turn is held.
func (a *armed) saveAndRoll(t *testing.T, e *playv1.Encounter, by *user, saveFirst bool) {
	t.Helper()
	save := func() {
		a.h.roller.queue(14)
		if _, err := a.deathSave(t, by, e, "Toren", rollApp); err != nil {
			t.Fatalf("RollDeathSave() by %s error = %v", by.id, err)
		}
	}
	roll := func() {
		a.h.roller.queue(1, 1, 1, 1, 1, 1)
		a.mustDamage(t, by, e, a.damageOfToren(t, by).GetId(), inAppDamage)
	}
	first, second, held := save, roll, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_PENDING_DAMAGE
	if !saveFirst {
		first, second, held = roll, save, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DEATH_SAVE_DUE
	}
	first()
	_, err := a.endTurn(t, by, e, false)
	wantBlockedBy(t, "EndTurn with one of the two still owed", err, held)
	second()
}

// At 0 hit points when its turn comes, Toren owes the death save and the damage, in either order.
func TestARollerAtZeroOwesTheDeathSaveAndTheDamageInEitherOrder(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name                string
		open                openOnToren
		byMaster, saveFirst bool
	}{
		{"zone, player, save first", zoneOnTheGoblin, false, true},
		{"zone, player, damage first", zoneOnTheGoblin, false, false},
		{"zone, master, save first", zoneOnTheGoblin, true, true},
		{"zone, master, damage first", zoneOnTheGoblin, true, false},
		{"readied attack, player, save first", readiedHitOnTheGoblin, false, true},
		{"readied attack, player, damage first", readiedHitOnTheGoblin, false, false},
		{"readied attack, master, save first", readiedHitOnTheGoblin, true, true},
		{"readied attack, master, damage first", readiedHitOnTheGoblin, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, _ := tt.open(t)
			a.correct(t, a.toren, hpIs(0))
			e := a.passTo(t, a.get(t, a.master), "Toren")
			by := a.caio
			if tt.byMaster {
				by = a.master
			}
			a.damageOfToren(t, a.caio) // his player reads it, down as he is
			a.damageOfToren(t, a.master)
			a.saveAndRoll(t, e, by, tt.saveFirst)
			a.wantTurnOfTorenEnds(t, by, e)
		})
	}
}

// killToren has Toren fail three death saves and the master confirm the death.
func (a *armed) killToren(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	a.correct(t, a.toren, hpIs(0))
	a.execToren(t, `UPDATE combatants SET death_failures = 3 WHERE id = $1`)
	if _, err := a.master.combat.ConfirmDeath(t.Context(), connect.NewRequest(&playv1.ConfirmDeathRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Toren"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ConfirmDeath() error = %v", err)
	}
}

func (a *armed) execToren(t *testing.T, sql string) {
	t.Helper()
	if _, err := a.h.pool.Exec(t.Context(), sql, a.id(t, "Toren")); err != nil {
		t.Fatalf("exec on Toren: %v", err)
	}
}

// Dead, Toren takes no turn: the turns go round without him, and the damage is still rolled.
func TestADeadRollersDamageIsStillRolled(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name             string
		open             openOnToren
		byMaster, onTurn bool
	}{
		{"zone, player, dies before its turn", zoneOnTheGoblin, false, false},
		{"zone, master, dies on its turn", zoneOnTheGoblin, true, true},
		{"readied attack, player, dies on its turn", readiedHitOnTheGoblin, false, true},
		{"readied attack, master, dies before its turn", readiedHitOnTheGoblin, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, e := tt.open(t)
			if tt.onTurn {
				e = a.passTo(t, a.get(t, a.master), "Toren")
			}
			a.killToren(t, e)
			a.wantNoTurnOfToren(t)
			by := a.caio
			if tt.byMaster {
				by = a.master
			}
			a.rollOpenDamageOfToren(t, e, by)
		})
	}
}

// wantNoTurnOfToren passes a whole round and checks none of it is Toren's.
func (a *armed) wantNoTurnOfToren(t *testing.T) {
	t.Helper()
	for range 4 {
		out, err := a.endTurn(t, a.master, a.get(t, a.master), false)
		if err != nil {
			t.Fatalf("EndTurn() with a dead roller's damage open error = %v", err)
		}
		if current(out) == "Toren" {
			t.Fatal("the dead one has a turn")
		}
	}
}

// rollOpenDamageOfToren has by roll the damage Toren left, and checks nothing is left.
func (a *armed) rollOpenDamageOfToren(t *testing.T, e *playv1.Encounter, by *user) {
	t.Helper()
	a.h.roller.queue(1, 1, 1, 1, 1, 1)
	a.mustDamage(t, by, e, a.damageOfToren(t, by).GetId(), inAppDamage)
	if left := a.mustOptions(t, by, a.get(t, a.master), "Toren").GetPendingDamages(); len(left) != 0 {
		t.Errorf("the damage is still open: %v", left)
	}
}

var (
	idInRead   = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	timeInRead = regexp.MustCompile(`\d{4}-\d\d-\d\dT[\d:.]+Z`)
)

// sameRead makes the reads of two fights comparable: each id becomes its place of first appearance, each time is blanked.
func sameRead(s string) string {
	seen := map[string]string{}
	s = idInRead.ReplaceAllStringFunc(s, func(id string) string {
		if _, ok := seen[id]; !ok {
			seen[id] = fmt.Sprintf("id%d", len(seen))
		}
		return seen[id]
	})
	return timeInRead.ReplaceAllString(s, "time")
}

// playersReads is everything of the fight Toren's player and another player read, on Toren's turn and after ending it.
func playersReads(t *testing.T, damage bool) (before, after string) {
	t.Helper()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	if _, err := c.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), CombatantId: c.id(t, "Goblin"), IdempotencyKey: newKey(), Hidden: true,
	})); err != nil {
		t.Fatalf("SetCombatantHidden() error = %v", err)
	}
	if damage {
		c.walkGoblin(t)
	} else {
		c.mustMove(t, c.master, "Goblin", 15, 7) // a placement ends on the same square with no damage
	}
	e = c.passTo(t, c.get(t, c.master), "Toren")
	read := func() string {
		return asJSON(t, c.mustOptions(t, c.caio, c.get(t, c.master), "Toren")) +
			asJSON(t, c.get(t, c.caio)) + asJSON(t, c.log(t, c.caio, e)) +
			asJSON(t, c.get(t, c.ana)) + asJSON(t, c.log(t, c.ana, e))
	}
	before = sameRead(read())
	if _, err := c.endTurn(t, c.caio, e, false); err != nil {
		t.Fatalf("the player's EndTurn (damage %v) error = %v", damage, err)
	}
	after = sameRead(read())
	if damage {
		c.damageOfToren(t, c.master) // it stays for the master
	}
	return before, after
}

func TestAHiddenCreaturesZoneDamageDoesNotShowOnTheRollersTurn(t *testing.T) {
	t.Parallel()
	before, after := playersReads(t, true)
	plainBefore, plainAfter := playersReads(t, false)
	if before != plainBefore {
		t.Errorf("on Toren's turn the players read a difference:\n with    %s\n without %s", before, plainBefore)
	}
	if after != plainAfter {
		t.Errorf("after Toren's turn the players read a difference:\n with    %s\n without %s", after, plainAfter)
	}
}

// The readied hit was made while Toren saw the goblin, so its attack is his to know; the damage left holds nothing of his.
func TestAHiddenCreaturesReadiedDamageDoesNotHoldTheRollersTurn(t *testing.T) {
	t.Parallel()
	a, e := readiedHitOnTheGoblin(t)
	if _, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey(), Hidden: true,
	})); err != nil {
		t.Fatalf("SetCombatantHidden() error = %v", err)
	}
	e = a.passTo(t, a.get(t, a.master), "Toren")
	if got := a.mustOptions(t, a.caio, e, "Toren").GetPendingDamages(); len(got) != 0 {
		t.Errorf("Caio reads the damages %v on a hidden creature", got)
	}
	if w := a.get(t, a.caio).GetReactionWait(); w != nil {
		t.Errorf("Caio reads the wait %v", w)
	}
	a.wantTurnOfTorenEnds(t, a.caio, e)
	a.damageOfToren(t, a.master)
}
