package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A damage that waits for its roll (#1624, #948): the one a zone with no saving throw opens, and the one a readied
// attack leaves off its turn. Whoever rolls it may do it at once, on anyone's turn, and the line of the zone's meeting
// waits with it. These tests need the database (MEURPG_TEST_DATABASE_URL). In the cave, Toren (the druid of spikeCave,
// Caio's) puts the spikes on columns 10 to 18; the goblin, placed at (18,7), walks to (15,7): three squares, 6d4.

// goblinInTheSpikes has Toren cast the spikes and puts the goblin, on its own turn, inside them.
func (c *cave) goblinInTheSpikes(t *testing.T) *playv1.Encounter {
	t.Helper()
	c.castSpikes(t, 14, 7)
	c.passTo(t, c.get(t, c.master), "Goblin")
	c.mustMove(t, c.master, "Goblin", 18, 7) // a placement: it travels nowhere
	return c.get(t, c.master)
}

// walkGoblin walks the goblin three squares through the spikes, on its turn.
func (c *cave) walkGoblin(t *testing.T) {
	t.Helper()
	if _, err := c.move(t, c.master, "Goblin", 15, 7); err != nil {
		t.Fatalf("MoveCombatant(Goblin through the spikes) error = %v", err)
	}
}

// pensantusWalks has Pensantus, a player's character, walk two squares inside the spikes on his own turn: 4d4.
func (c *cave) pensantusWalks(t *testing.T) *playv1.Encounter {
	t.Helper()
	c.castSpikes(t, 14, 7)
	c.passTo(t, c.get(t, c.master), "Pensantus")
	if _, err := c.move(t, c.ana, "Pensantus", 15, 8); err != nil {
		t.Fatalf("MoveCombatant(Pensantus through the spikes) error = %v", err)
	}
	return c.get(t, c.master)
}

// openSpikes is the only damage u reads waiting on the caster's options.
func (c *cave) openSpikes(t *testing.T, u *user, caster string) *playv1.PendingDamage {
	t.Helper()
	got := c.mustOptions(t, u, c.get(t, c.master), caster).GetPendingDamages()
	if len(got) != 1 {
		t.Fatalf("%s reads the damages %v of %s, want one", u.id, got, caster)
	}
	return got[0]
}

// spikeLines are the DAMAGE lines of the spikes u reads.
func (c *cave) spikeLines(t *testing.T, u *user) []*playv1.CombatLogEffect {
	t.Helper()
	var out []*playv1.CombatLogEffect
	for _, en := range c.zoneLines(t, u, spikeGrowthKey) {
		if en.GetEffect().GetChange() == playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_DAMAGE {
			out = append(out, en.GetEffect())
		}
	}
	return out
}

// wantSpikeLine checks that each reader has exactly one DAMAGE line, waiting or with the amount.
func (c *cave) wantSpikeLine(t *testing.T, step string, awaits bool, amount int32, readers ...*user) {
	t.Helper()
	for _, u := range readers {
		lines := c.spikeLines(t, u)
		if len(lines) != 1 {
			t.Errorf("%s: %s reads %d damage lines, want 1: %v", step, u.id, len(lines), lines)
			continue
		}
		if l := lines[0]; l.GetAwaitsRoll() != awaits || l.GetAmount() != amount {
			t.Errorf("%s: %s reads awaits_roll %v and amount %d, want %v and %d", step, u.id, l.GetAwaitsRoll(), l.GetAmount(), awaits, amount)
		}
	}
}

func TestTheCastersPlayerRollsAZonesDamageOffTurn(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	p := c.openSpikes(t, c.caio, "Toren")
	if p.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL || p.GetDiceCount() != 6 || p.GetDiceSides() != 4 ||
		p.GetTargetId() != c.id(t, "Goblin") {
		t.Fatalf("the open damage = %v, want 6d4 on the goblin, to roll", p)
	}
	c.h.roller.queue(1, 1, 1, 1, 1, 1)
	if got := c.mustDamage(t, c.caio, e, p.GetId(), inAppDamage).GetPendingDamage().GetAmount(); got != 6 {
		t.Errorf("the amount rolled = %d, want 6", got)
	}
	if _, err := c.endTurn(t, c.master, e, false); err != nil {
		t.Errorf("EndTurn() of the goblin after the roll error = %v", err)
	}
}

func TestAZonesOpenDamageDoesNotHoldTheMoversTurn(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	if _, err := c.endTurn(t, c.master, e, false); err != nil {
		t.Errorf("EndTurn() of the goblin with the damage open error = %v", err)
	}
	if got := c.spikeDamagesOf(t, "Goblin"); len(got) != 1 {
		t.Errorf("the damages after the turn = %v, want the one still open", got)
	}
}

func TestTheLineOfAZonesDamageWaitsForTheRoll(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	readers := []*user{c.master, c.caio, c.ana}
	c.wantSpikeLine(t, "before the roll", true, 0, readers...)
	p := c.openSpikes(t, c.caio, "Toren")
	c.h.roller.queue(1, 1, 1, 1, 1, 1)
	c.mustDamage(t, c.caio, e, p.GetId(), inAppDamage)
	c.wantSpikeLine(t, "after the roll", false, 6, readers...)
}

// A player's character's damage waits for the master, who may apply another amount: the line reads what an attack's line
// gives (the rolled amount while it waits, the applied one after).
func TestTheLineOfAZonesDamageOnACharacter(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.pensantusWalks(t)
	readers := []*user{c.master, c.caio, c.ana, c.bia}
	c.wantSpikeLine(t, "before the roll", true, 0, readers...)
	p := c.openSpikes(t, c.caio, "Toren")
	c.h.roller.queue(3, 3, 3, 3)
	c.mustDamage(t, c.caio, e, p.GetId(), inAppDamage)
	c.wantSpikeLine(t, "rolled, waiting for the master", false, 12, readers...)
	if _, err := c.master.combat.ApplyPendingDamage(t.Context(), connect.NewRequest(&playv1.ApplyPendingDamageRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), PendingDamageId: p.GetId(), IdempotencyKey: newKey(), Amount: new(int32(5)),
	})); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	c.wantSpikeLine(t, "applied with another amount", false, 5, readers...)
}

// wantWalkUndone checks that the goblin is back where it started and nothing of the spikes is left.
func (c *cave) wantWalkUndone(t *testing.T) {
	t.Helper()
	if g := c.who(t, c.master, "Goblin"); g.GetCol() != 18 || g.GetRow() != 7 {
		t.Errorf("the goblin stands on (%d,%d), want (18,7)", g.GetCol(), g.GetRow())
	}
	if got := c.spikeDamagesOf(t, "Goblin"); len(got) != 0 {
		t.Errorf("the damages of the goblin = %v, want none", got)
	}
	if got := c.mustOptions(t, c.caio, c.get(t, c.master), "Toren").GetPendingDamages(); len(got) != 0 {
		t.Errorf("Caio still reads the damages %v", got)
	}
	for _, u := range []*user{c.master, c.caio, c.ana} {
		if lines := c.spikeLines(t, u); len(lines) != 0 {
			t.Errorf("%s still reads the lines %v", u.id, lines)
		}
	}
}

func TestUndoOfAWalkTakesTheZonesOpenDamage(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	c.undoLast(t)
	c.wantWalkUndone(t)
}

func TestUndoOfAZonesRolledDamageThenOfTheWalk(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	p := c.openSpikes(t, c.caio, "Toren")
	c.h.roller.queue(1, 1, 1, 1, 1, 1)
	c.mustDamage(t, c.caio, e, p.GetId(), inAppDamage)

	c.undoLast(t) // the roll
	c.wantSpikeLine(t, "the roll undone", true, 0, c.master, c.caio, c.ana)
	if got := c.spikeDamagesOf(t, "Goblin"); len(got) != 1 || got[0] != 6 {
		t.Errorf("the damages after the roll is undone = %v, want the 6d4 again", got)
	}
	c.undoLast(t) // the walk
	c.wantWalkUndone(t)
}

// wantNothingOfTheDamage checks that the player reads nothing of a damage: no line, no damage to roll, no wait.
func (c *cave) wantNothingOfTheDamage(t *testing.T, step string) {
	t.Helper()
	for _, u := range []*user{c.caio, c.ana} {
		if lines := c.spikeLines(t, u); len(lines) != 0 {
			t.Errorf("%s: %s reads the lines %v", step, u.id, lines)
		}
		if w := c.get(t, u).GetReactionWait(); w != nil {
			t.Errorf("%s: %s reads the wait %v", step, u.id, w)
		}
	}
	if got := c.mustOptions(t, c.caio, c.get(t, c.master), "Toren").GetPendingDamages(); len(got) != 0 {
		t.Errorf("%s: Caio reads the damages %v", step, got)
	}
}

func TestAHiddenCreaturesZoneDamageTellsThePlayersNothing(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	if _, err := c.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), CombatantId: c.id(t, "Goblin"), IdempotencyKey: newKey(), Hidden: true,
	})); err != nil {
		t.Fatalf("SetCombatantHidden() error = %v", err)
	}
	c.walkGoblin(t)
	c.wantNothingOfTheDamage(t, "waiting")
	c.wantSpikeLine(t, "waiting", true, 0, c.master)
	p := c.openSpikes(t, c.master, "Toren")
	c.h.roller.queue(1, 1, 1, 1, 1, 1)
	c.mustDamage(t, c.master, e, p.GetId(), inAppDamage)
	c.wantNothingOfTheDamage(t, "rolled")
}

const darkDruid = "Druida Sombrio"

// darkDruidCharacter creates the master's druid who knows the spikes and answers its ID.
func (c *cave) darkDruidCharacter(t *testing.T) string {
	t.Helper()
	res, err := c.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: c.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: darkDruid,
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: abilities(10, 12, 12, 16, 10), RaceKey: "race:human",
			Classes: []*charactersv1.ClassLevel{classLevel("class:druid", 5, "")}, PreparedSpellKeys: []string{spikeGrowthKey},
		}}},
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(%s) error = %v", darkDruid, err)
	}
	return res.Msg.GetCharacter().GetId()
}

// npcSpikes has the master's druid cast the spikes and the goblin walk through them on its turn.
func (c *cave) npcSpikes(t *testing.T) *playv1.Encounter {
	t.Helper()
	druid := c.darkDruidCharacter(t)
	c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: druid}, {CharacterId: c.goblins.GetId()}},
		npcRolls: []int{2, 2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5},
		reveal:   []string{darkDruid, "Goblin"},
		at:       map[string][2]int32{"Toren": {5, 7}, "Pensantus": {3, 7}, "Brisa": {2, 7}, darkDruid: {22, 7}, "Goblin": {20, 7}},
	})
	c.passTo(t, c.get(t, c.master), darkDruid)
	c.mustCastArea(t, c.master, darkDruid, spikeGrowthKey, slotOfLevel(2), at(14, 7), nil)
	c.passTo(t, c.get(t, c.master), "Goblin")
	c.mustMove(t, c.master, "Goblin", 18, 7)
	c.walkGoblin(t)
	return c.get(t, c.master)
}

func TestTheMasterRollsTheDamageOfHisCastersZoneOffTurn(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.npcSpikes(t)
	c.wantSpikeLine(t, "before the roll", true, 0, c.master, c.ana)
	p := c.openSpikes(t, c.master, darkDruid)
	if got := c.mustOptions(t, c.caio, e, "Toren").GetPendingDamages(); len(got) != 0 {
		t.Errorf("Caio reads the NPC caster's damages %v", got)
	}
	_, err := c.damage(t, c.caio, e, p.GetId(), inAppDamage)
	wantCode(t, "a player's roll of the NPC's damage", err, connect.CodePermissionDenied)
	c.h.roller.queue(1, 1, 1, 1, 1, 1)
	c.mustDamage(t, c.master, e, p.GetId(), inAppDamage)
	c.wantSpikeLine(t, "after the roll", false, 6, c.master, c.ana)
}

// A readied attack, weapon or spell, that hits off its turn (#948): the readier's player reads the damage at once and
// rolls it, or the master does, and it holds nobody else's turn.
func TestAReadiedHitsDamageIsRolledOffTurn(t *testing.T) {
	t.Parallel()
	weapon := func(t *testing.T) (*armed, *playv1.Encounter, *user, string) {
		t.Helper()
		a := newArmed(t)
		e := a.readyThenPass(t, nil)
		a.mustAnswer(t, a.caio, e, a.mustFire(t, e, "Toren").GetId(), useTyped(18))
		return a, e, a.caio, "Toren"
	}
	spell := func(t *testing.T) (*armed, *playv1.Encounter, *user, string) {
		t.Helper()
		a := newCasters(t)
		e := a.readyForRelease(t, fireBolt, 0, "Goblin")
		w := a.mustFire(t, e, "Pensantus")
		a.h.roller.queue(19)
		a.mustAnswer(t, a.ana, e, w.GetId(), useSpellAnswer)
		return a, e, a.ana, "Pensantus"
	}
	for _, c := range []struct {
		name     string
		hit      func(t *testing.T) (*armed, *playv1.Encounter, *user, string)
		byMaster bool
	}{
		{"weapon, the player rolls", weapon, false},
		{"weapon, the master rolls", weapon, true},
		{"spell attack, the player rolls", spell, false},
		{"spell attack, the master rolls", spell, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e, player, readier := c.hit(t)
			by := player
			if c.byMaster {
				by = a.master
			}
			a.wantRolledOffTurn(t, e, player, by, readier)
		})
	}
}

// wantRolledOffTurn checks that the player finds the readier's one damage to roll, that another's turn passes with it open, and
// that by's roll lands it and leaves nothing.
func (a *armed) wantRolledOffTurn(t *testing.T, e *playv1.Encounter, player, by *user, readier string) {
	t.Helper()
	got := a.mustOptions(t, player, e, readier).GetPendingDamages()
	if len(got) != 1 || got[0].GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
		t.Fatalf("the player's damages = %v, want one to roll", got)
	}
	if _, err := a.endTurn(t, a.master, e, false); err != nil {
		t.Fatalf("EndTurn() of another's turn with the damage open error = %v", err)
	}
	a.h.roller.queue(1)
	rolled := a.mustDamage(t, by, e, got[0].GetId(), inAppDamage).GetPendingDamage()
	if rolled.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
		t.Errorf("the damage on the goblin = %v, want it applied with the roll", rolled)
	}
	if left := a.mustOptions(t, player, e, readier).GetPendingDamages(); len(left) != 0 {
		t.Errorf("the player still reads %v", left)
	}
}

// Discarded (discarded = 23): the line says so, never waits, and has the amount of an attack's discarded damage, 0 for one
// that was never rolled. Every road that can discard a zone's open damage is below. The master's RemoveCombatant cannot:
// it refuses a combatant a damage still names (mayLeave).

// wantDiscardedLine checks that each reader has exactly one DAMAGE line, discarded, not waiting, with the amount.
func (c *cave) wantDiscardedLine(t *testing.T, step string, amount int32, readers ...*user) {
	t.Helper()
	for _, u := range readers {
		lines := c.spikeLines(t, u)
		if len(lines) != 1 {
			t.Errorf("%s: %s reads %d damage lines, want 1: %v", step, u.id, len(lines), lines)
			continue
		}
		if l := lines[0]; !l.GetDiscarded() || l.GetAwaitsRoll() || l.GetAmount() != amount {
			t.Errorf("%s: %s reads discarded %v, awaits_roll %v and amount %d, want discarded with %d", step, u.id, l.GetDiscarded(), l.GetAwaitsRoll(), l.GetAmount(), amount)
		}
	}
}

// discardSpikes has the master discard the one open damage of the caster.
func (c *cave) discardSpikes(t *testing.T, e *playv1.Encounter, caster string) {
	t.Helper()
	p := c.openSpikes(t, c.master, caster)
	if _, err := c.settle(t, c.master, e, p.GetId(), false); err != nil {
		t.Fatalf("DiscardPendingDamage() error = %v", err)
	}
}

// wantNeverZeroOrWaiting checks a discarded damage: no reader's line waits, and none says an amount of 0 unless it says
// it was discarded.
func (c *cave) wantNeverZeroOrWaiting(t *testing.T, readers ...*user) {
	t.Helper()
	for _, u := range readers {
		for _, l := range c.spikeLines(t, u) {
			if l.GetAwaitsRoll() || (l.GetAmount() == 0 && !l.GetDiscarded()) {
				t.Errorf("%s reads awaits_roll %v, discarded %v and amount %d on a discarded damage", u.id, l.GetAwaitsRoll(), l.GetDiscarded(), l.GetAmount())
			}
		}
	}
}

func TestADiscardedZonesDamageNeverReadsZeroNorWaiting(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	c.discardSpikes(t, e, "Toren")
	c.wantNeverZeroOrWaiting(t, c.master, c.caio, c.ana, c.bia)
	c.wantDiscardedLine(t, "discarded before the roll", 0, c.master, c.caio, c.ana, c.bia)
}

// Discarded after its roll, the line keeps the rolled amount, as an attack's "N de dano descartado" does.
func TestTheLineOfAZonesDamageDiscardedAfterItsRoll(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.pensantusWalks(t)
	p := c.openSpikes(t, c.caio, "Toren")
	c.h.roller.queue(3, 3, 3, 3)
	c.mustDamage(t, c.caio, e, p.GetId(), inAppDamage)
	if _, err := c.settle(t, c.master, e, p.GetId(), false); err != nil {
		t.Fatalf("DiscardPendingDamage() error = %v", err)
	}
	c.wantDiscardedLine(t, "discarded after the roll", 12, c.master, c.caio, c.ana, c.bia)
}

// The end of the caster's own turn with the discard flag drops the zone's damage.
func TestTheEndOfTheCastersTurnDiscardsTheZonesDamage(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	e := c.passTo(t, c.get(t, c.master), "Toren")
	c.wantSpikeLine(t, "on the caster's turn", true, 0, c.master, c.caio, c.ana)
	if _, err := c.endTurn(t, c.master, e, true); err != nil {
		t.Fatalf("EndTurn() with the discard error = %v", err)
	}
	c.wantDiscardedLine(t, "the turn passed over it", 0, c.master, c.caio, c.ana, c.bia)
}

// linesAfterTheFight are the DAMAGE lines of the spikes u reads in the combat e, which may have ended.
func (c *cave) linesAfterTheFight(t *testing.T, u *user, e *playv1.Encounter) []*playv1.CombatLogEffect {
	t.Helper()
	var out []*playv1.CombatLogEffect
	for _, r := range c.log(t, u, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if fx := en.GetEffect(); fx.GetSourceKey() == spikeGrowthKey && fx.GetChange() == playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_DAMAGE {
				out = append(out, fx)
			}
		}
	}
	return out
}

// The end of the fight leaves no damage to roll or to apply: the line does not wait forever.
func TestTheEndOfTheFightDiscardsTheZonesDamage(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name   string
		rolled bool
		amount int32
	}{{"never rolled", false, 0}, {"rolled and waiting for the master", true, 12}} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := spikeCave(t)
			e := c.pensantusWalks(t)
			if tt.rolled {
				p := c.openSpikes(t, c.caio, "Toren")
				c.h.roller.queue(3, 3, 3, 3)
				c.mustDamage(t, c.caio, e, p.GetId(), inAppDamage)
			}
			if _, err := c.master.combat.EndEncounter(t.Context(), connect.NewRequest(&playv1.EndEncounterRequest{
				CampaignId: c.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(),
			})); err != nil {
				t.Fatalf("EndEncounter() error = %v", err)
			}
			for _, u := range []*user{c.master, c.caio, c.ana, c.bia} {
				lines := c.linesAfterTheFight(t, u, e)
				if len(lines) != 1 || !lines[0].GetDiscarded() || lines[0].GetAwaitsRoll() || lines[0].GetAmount() != tt.amount {
					t.Errorf("%s reads the lines %v, want one discarded with %d", u.id, lines, tt.amount)
				}
			}
		})
	}
}

// A creature of a character, the target of the spikes, that its owner or the master sends away from the sheet. It leaves
// the combat with its row, so only the master still reads its line.
func TestACreatureSentAwayDiscardsTheZonesDamageOnIt(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	c.give(t, c.pens, "monster:wolf", "Presa")
	c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: c.ogre.GetId()}},
		npcRolls: []int{2},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5, "Presa": 3},
		reveal:   []string{"Ogro"},
		at:       map[string][2]int32{"Toren": {5, 7}, "Pensantus": {2, 7}, "Brisa": {3, 7}, "Ogro": {7, 7}, "Presa": {20, 7}},
	})
	c.mustCastArea(t, c.caio, "Toren", spikeGrowthKey, slotOfLevel(2), at(14, 7), nil)
	c.passTo(t, c.get(t, c.master), "Presa")
	c.mustMove(t, c.master, "Presa", 18, 7)
	if _, err := c.move(t, c.master, "Presa", 15, 7); err != nil {
		t.Fatalf("MoveCombatant(Presa through the spikes) error = %v", err)
	}
	var creature string
	if err := c.h.pool.QueryRow(t.Context(), `SELECT creature_id::text FROM combatants WHERE id = $1`, c.id(t, "Presa")).Scan(&creature); err != nil {
		t.Fatalf("read the wolf's creature: %v", err)
	}
	c.wantSpikeLine(t, "before it leaves", true, 0, c.master)
	if err := c.dismissCall(t, c.master, creature)(); err != nil {
		t.Fatalf("DismissCreature() error = %v", err)
	}
	c.wantDiscardedLine(t, "the creature left", 0, c.master)
	c.wantNeverZeroOrWaiting(t, c.caio, c.ana)
}

// spikesAndWolves is a cave where Toren keeps the spikes and Sálvia, a druid too, the wolves of Conjurar Animais.
func spikesAndWolves(t *testing.T) *cave {
	t.Helper()
	return newCaveFrom(t, func(a *armed) {
		a.toren = a.caio.caster(t, a.campaignID, "Toren", "class:druid", "race:human", 7, abilities(12, 12, 14, 16, 10),
			nil, nil, nil, []string{spikeGrowthKey})
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 5, abilities(10, 14, 12, 16, 10),
			nil, []string{fireBolt}, nil, nil)
		a.bri = a.bia.caster(t, a.campaignID, "Sálvia", "class:druid", "race:human", 5, abilities(10, 12, 14, 10, 16),
			nil, nil, nil, []string{conjureAnimals})
	})
}

// wolfInTheSpikes has Toren cast the spikes and one of Sálvia's conjured wolves, on the wolf's turn, walk three squares
// through them: a damage waits on a creature that a concentration keeps in the fight.
func wolfInTheSpikes(t *testing.T, npcs ...*playv1.Participant) (*cave, *playv1.Encounter) {
	t.Helper()
	c := spikesAndWolves(t)
	rolls := []int{2}
	for range npcs {
		rolls = append(rolls, 2)
	}
	e := c.start(t, plan{
		npcs:     append([]*playv1.Participant{{CharacterId: c.ogre.GetId()}}, npcs...),
		npcRolls: rolls,
		players:  map[string]int32{"Toren": 18, "Sálvia": 15, "Pensantus": 5},
		reveal:   []string{"Ogro"},
		at:       map[string][2]int32{"Toren": {5, 7}, "Pensantus": {2, 7}, "Sálvia": {3, 7}, "Ogro": {7, 7}},
	})
	c.mustCastArea(t, c.caio, "Toren", spikeGrowthKey, slotOfLevel(2), at(14, 7), nil)
	c.summonAndWalkTheWolf(t, e)
	return c, e
}

const conjuredWolf = "Lobo atroz 1"

// summonAndWalkTheWolf has Sálvia conjure the wolves on her turn, and walks the first one through the spikes on its own.
func (c *cave) summonAndWalkTheWolf(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	c.passTo(t, c.get(t, c.master), "Sálvia")
	if _, err := c.summonWolves(t, c.bia, e, 11); err != nil {
		t.Fatalf("CastSpell(Conjurar Animais) error = %v", err)
	}
	c.passTo(t, c.get(t, c.master), conjuredWolf)
	c.mustMove(t, c.master, conjuredWolf, 18, 7)
	if _, err := c.move(t, c.master, conjuredWolf, 15, 7); err != nil {
		t.Fatalf("MoveCombatant(%s through the spikes) error = %v", conjuredWolf, err)
	}
}

// endSalviasConcentration has the master end it: the wolves leave the fight, their rows kept.
func (c *cave) endSalviasConcentration(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := c.conditions(t, c.master, e, "Sálvia", nil, false, true); err != nil {
		t.Fatalf("SetCombatantConditions(end the concentration) error = %v", err)
	}
}

// A conjured creature that its caster's concentration takes out of the fight keeps its row, and nobody can roll a damage
// on it: the line says discarded, and waits again when the master undoes the end of the concentration.
func TestACreatureTheConcentrationTakesAwayLeavesNoDamageWaiting(t *testing.T) {
	t.Parallel()
	c, e := wolfInTheSpikes(t)
	c.wantSpikeLine(t, "before it leaves", true, 0, c.master)
	c.endSalviasConcentration(t, e)
	c.wantDiscardedLine(t, "the concentration ended", 0, c.master, c.caio, c.ana)
	c.undoLast(t)
	c.wantSpikeLine(t, "the concentration back", true, 0, c.master, c.caio, c.ana)
}

// The damage on a creature that left holds nobody's turn: the caster's passes for the master too, with no discard, and the
// row stays.
func TestADismissedTargetsDamageHoldsNoTurn(t *testing.T) {
	t.Parallel()
	for name, byMaster := range map[string]bool{"the master ends the turn": true, "the caster's player ends the turn": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, e := wolfInTheSpikes(t)
			wolf := c.id(t, conjuredWolf)
			c.endSalviasConcentration(t, e)
			e = c.passTo(t, c.get(t, c.master), "Toren")
			by := c.caio
			if byMaster {
				by = c.master
			}
			if _, err := c.endTurn(t, by, e, false); err != nil {
				t.Fatalf("EndTurn() with the damage of a creature that left error = %v", err)
			}
			var status string
			if err := c.h.pool.QueryRow(t.Context(), `SELECT status FROM pending_damages WHERE target_id = $1`, wolf).Scan(&status); err != nil || status != "awaiting_roll" {
				t.Errorf("the damage of the wolf = %q (%v), want it kept, to roll", status, err)
			}
		})
	}
}

// Nor does it keep its attacker in the fight: no list offers it to anyone, so the master removes the NPC caster.
func TestADismissedTargetsDamageLetsItsAttackerLeave(t *testing.T) {
	t.Parallel()
	c := spikesAndWolves(t)
	druid := c.darkDruidCharacter(t)
	e := c.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: druid}},
		npcRolls: []int{2},
		players:  map[string]int32{"Toren": 18, "Sálvia": 15, "Pensantus": 5},
		reveal:   []string{darkDruid},
		at:       map[string][2]int32{"Toren": {5, 7}, "Pensantus": {2, 7}, "Sálvia": {3, 7}, darkDruid: {22, 7}},
	})
	c.passTo(t, c.get(t, c.master), darkDruid)
	c.mustCastArea(t, c.master, darkDruid, spikeGrowthKey, slotOfLevel(2), at(14, 7), nil)
	c.summonAndWalkTheWolf(t, e)
	c.endSalviasConcentration(t, e)
	if _, err := c.master.combat.RemoveCombatant(t.Context(), connect.NewRequest(&playv1.RemoveCombatantRequest{
		CampaignId: c.campaignID, EncounterId: e.GetId(), CombatantId: c.id(t, darkDruid), IdempotencyKey: newKey(),
	})); err != nil {
		t.Errorf("RemoveCombatant(the caster) error = %v", err)
	}
}

// A hit of a weapon whose damage was never rolled is discarded by the end of the fight, and its line says so.
func TestTheEndOfTheFightDiscardsAnAttacksDamage(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.capitao.GetId()}}, npcRolls: []int{3}, reveal: []string{"Capitão Goblin"},
		players: map[string]int32{"Toren": 18, "Pensantus": 5, "Brisa": 4},
		at:      map[string][2]int32{"Toren": {3, 3}, "Capitão Goblin": {4, 3}},
	})
	if res := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Capitão Goblin", d20(18)); res.GetPendingDamage() == nil {
		t.Fatalf("the attack = %v, want a hit", res.GetRoll())
	}
	if _, err := a.master.combat.EndEncounter(t.Context(), connect.NewRequest(&playv1.EndEncounterRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndEncounter() error = %v", err)
	}
	for _, u := range []*user{a.master, a.caio, a.ana} {
		var got []playv1.PendingDamageStatus
		for _, en := range logEntries(a.log(t, u, e)) {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK {
				got = append(got, en.GetDamage().GetStatus())
			}
		}
		if len(got) != 1 || got[0] != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED {
			t.Errorf("%s reads the attack's damage as %v, want discarded", u.id, got)
		}
	}
}

// The end of the session ends the fight, and with it the zone's open damage. Nobody reads the log of a
// session that is over, so the row is what tells.
func TestTheEndOfTheSessionDiscardsTheZonesDamage(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.pensantusWalks(t)
	sessions, err := c.master.play.ListGameSessions(t.Context(), connect.NewRequest(&playv1.ListGameSessionsRequest{CampaignId: c.campaignID}))
	if err != nil {
		t.Fatalf("ListGameSessions() error = %v", err)
	}
	c.master.end(t, sessions.Msg.GetGameSessions()[0])
	var open int
	if err := c.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM pending_damages WHERE encounter_id = $1 AND status <> 'discarded'`, e.GetId()).Scan(&open); err != nil || open != 0 {
		t.Errorf("damages left open = %d (%v), want none", open, err)
	}
}

// The undo of the discard gives the line back as it was.
func TestUndoOfAZonesDiscardedDamage(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.pensantusWalks(t)
	readers := []*user{c.master, c.caio, c.ana, c.bia}
	c.discardSpikes(t, e, "Toren")
	c.wantDiscardedLine(t, "discarded before the roll", 0, readers...)
	c.undoLast(t)
	c.wantSpikeLine(t, "the discard undone", true, 0, readers...)
	p := c.openSpikes(t, c.caio, "Toren")
	c.h.roller.queue(3, 3, 3, 3)
	c.mustDamage(t, c.caio, e, p.GetId(), inAppDamage)
	c.discardSpikes(t, e, "Toren")
	c.undoLast(t)
	c.wantSpikeLine(t, "the discard of the roll undone", false, 12, readers...)
}

// A walk whose damage was discarded is undone after the discard, and leaves nothing.
func TestUndoOfAWalkWhoseDamageWasDiscarded(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	e := c.goblinInTheSpikes(t)
	c.walkGoblin(t)
	c.discardSpikes(t, e, "Toren")
	c.undoLast(t) // the discard
	c.wantSpikeLine(t, "the discard undone", true, 0, c.master, c.caio, c.ana)
	c.undoLast(t) // the walk
	c.wantWalkUndone(t)
}

// wantNoSpikes checks that no damage of the spikes waits for the creatures and nobody reads a line of them.
func (c *cave) wantNoSpikes(t *testing.T, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if got := c.spikeDamagesOf(t, label); len(got) != 0 {
			t.Errorf("the damages of %s = %v, want none", label, got)
		}
	}
	for _, u := range []*user{c.master, c.caio, c.ana} {
		if lines := c.spikeLines(t, u); len(lines) != 0 {
			t.Errorf("%s still reads the lines %v", u.id, lines)
		}
	}
}

func TestUndoOfACastThatPushedIntoTheSpikes(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	c.castSpikes(t, 6, 7)                       // columns 2 to 10
	c.mustMove(t, c.master, "Pensantus", 13, 7) // just east of the ogre to be
	c.mustMove(t, c.master, "Ogro", 11, 7)
	c.passTo(t, c.get(t, c.master), "Pensantus")
	c.h.roller.queue(1)
	c.mustCastArea(t, c.ana, "Pensantus", thunderwave, slotOfLevel(1), nil, toward(-1, 0))
	if got := c.spikeDamagesOf(t, "Ogro"); len(got) != 1 {
		t.Fatalf("the damages of the pushed ogre = %v, want one", got)
	}
	c.undoLast(t)
	c.wantNoSpikes(t, "Ogro")
}

// A drag writes a line for the grappler and one for who is dragged.
func TestUndoOfADragThroughTheSpikes(t *testing.T) {
	t.Parallel()
	c := spikeCave(t)
	c.castSpikes(t, 14, 7)
	c.mustMove(t, c.master, "Ogro", 17, 2) // out of the drag's way
	c.mustMove(t, c.master, "Toren", 8, 7)
	c.mustMove(t, c.master, "Brisa", 7, 8)
	c.setConditions(t, c.get(t, c.master), "Brisa", "condition:grappled")
	c.execSQL(t, `INSERT INTO combat_holds (grappled_id, encounter_id, grappler_id, escape_dc, created_at) SELECT $1, encounter_id, $2, 10, now() FROM combatants WHERE id = $1`, c.id(t, "Brisa"), c.id(t, "Toren"))
	c.execSQL(t, `UPDATE combatants SET speed_ft = 90 WHERE id = $1`, c.id(t, "Toren"))
	if _, err := c.move(t, c.caio, "Toren", 11, 7); err != nil {
		t.Fatalf("MoveCombatant(Toren drags Brisa) error = %v", err)
	}
	if got := c.spikeLines(t, c.master); len(got) != 2 {
		t.Fatalf("the master reads the lines %v, want one for each creature", got)
	}
	c.undoLast(t)
	c.wantNoSpikes(t, "Toren", "Brisa")
}

// The undo of the entry into a wall takes the wall's mark too: entering again on the same turn hurts again.
func TestUndoOfAnEntryIntoTheWallTakesItsMark(t *testing.T) {
	t.Parallel()
	c := wallCave(t)
	c.layNorthWallWithOgreAt(t, 12, 7, 4, false)
	c.mustMove(t, c.master, "Ogro", 9, 7)
	c.undoLast(t)
	if got := c.wallHitsOn(t, "Ogro"); len(got) != 0 {
		t.Fatalf("hits after the undo = %v, want none", got)
	}
	c.mustMove(t, c.master, "Ogro", 9, 7)
	if got := c.wallHitsOn(t, "Ogro"); !slices.Equal(got, []int{5}) {
		t.Errorf("hits after entering again = %v, want one", got)
	}
}
