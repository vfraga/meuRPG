package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master takes a spell out of the prepared list in a combat: a cast already declared (readied, or held for a
// reaction or a die) goes on, and so does its concentration; a cast not yet declared is refused.

// takeOut has the master save the character's prepared list without the spell.
func (a *armed) takeOut(t *testing.T, characterID, spell string) []string {
	t.Helper()
	return a.savePrepared(t, a.master, characterID, spell)
}

// savePrepared has u save the character's prepared list without the spell.
func (a *armed) savePrepared(t *testing.T, u *user, characterID, spell string) []string {
	t.Helper()
	got, err := u.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: characterID}))
	if err != nil {
		t.Fatalf("GetCharacter() error = %v", err)
	}
	c := got.Msg.GetCharacter()
	keys := c.GetSheet().GetFull().GetPreparedSpellKeys()
	if !slices.Contains(keys, spell) {
		t.Fatalf("%s is not prepared: %v", spell, keys)
	}
	keys = slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return k == spell })
	if _, err := u.characters.SetPreparedSpells(t.Context(), connect.NewRequest(&charactersv1.SetPreparedSpellsRequest{
		CampaignId: a.campaignID, CharacterId: characterID, PreparedSpellKeys: keys, Revision: c.GetRevision(),
	})); err != nil {
		t.Fatalf("SetPreparedSpells() error = %v", err)
	}
	return keys
}

func TestAReadiedSpellTakenOutByTheMasterIsStillReleased(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.readyHoldPerson(t)
	a.takeOut(t, a.pens.GetId(), holdPerson)
	w := a.mustFire(t, e, "Pensantus")
	a.h.roller.queue(1)
	res := a.mustAnswer(t, a.ana, e, w.GetId(), useSpellAnswer)
	if !res.GetResult().GetUsed() || a.readiedStatus(t, "Pensantus") != readiedFired || a.heldEffects(t, holdPerson) == 0 {
		t.Errorf("result %v, rows %q, effects %d; want the readied spell released", res.GetResult(), a.readiedStatus(t, "Pensantus"), a.heldEffects(t, holdPerson))
	}
}

func TestAHeldCastOfASpellTakenOutStillHappens(t *testing.T) {
	t.Parallel()
	a, e := mageFight(t)
	a.pensantusTurn(t, e)
	if _, err := a.castMissile(t, e); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	a.takeOut(t, a.pens.GetId(), magicMissileSpell)
	a.mustAnswer(t, a.master, e, w.GetId(), passAnswer)
	if !byLabel(t, a.get(t, a.master), "Pensantus").GetActionUsed() {
		t.Error("the held cast was dropped: the action is not spent")
	}
}

func TestACastHeldForADieOfASpellTakenOutStillHappens(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Pensantus": {10, 3}, "Brisa": {4, 9}},
	})
	a.passTo(t, e, "Brisa")
	e = a.get(t, a.master)
	a.giveCombatantDie(t, "Brisa", e)
	res, err := a.cast(t, a.bia, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, "Goblin"),
		func(r *playv1.CastSpellRequest) { r.Roll = &playv1.CastSpellRequest_D20Face{D20Face: 4} })
	if err != nil || res.GetHeldRollOffer() == nil {
		t.Fatalf("CastSpell() = %v, %v; want the question about the die", res, err)
	}
	a.takeOut(t, a.bri.GetId(), guidingBolt)
	out, err := a.answerOutside(t, a.bia, res.GetHeldRollOffer().GetHoldId(), true, false, 8)
	if err != nil || len(out.GetSpellCast().GetCast().GetTargets()) != 1 {
		t.Fatalf("answer = %v, %v; want the held cast made", out, err)
	}
}

// A readied area spell taken out is previewed for its release, by the caster and by the master, and released. Before the
// master fires it there is no open window of its own, and another spell taken out is never previewed.
func TestAReadiedAreaSpellTakenOutIsPreviewedAndReleased(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	e := c.areaFight(t)
	c.mustReady(t, c.ana, c.readySpell(t, e, "Pensantus", fireball, 3, ""))
	c.takeOut(t, c.pens.GetId(), fireball)
	c.takeOut(t, c.pens.GetId(), lightningBolt)
	e = c.mustEndTurn(t, c.master, e)
	refused := func(when, spell string) {
		t.Helper()
		_, err := c.preview(t, c.ana, "Pensantus", spell, slotOfLevel(3), at(20, 7), nil)
		wantCode(t, when, err, connect.CodeInvalidArgument)
	}
	refused("the held spell before its window opens", fireball)
	c.mustFire(t, e, "Pensantus")
	refused("another spell taken out, with the window open", lightningBolt)
	for name, u := range map[string]*user{"the caster": c.ana, "the master": c.master} {
		if res, err := c.preview(t, u, "Pensantus", fireball, nil, at(20, 7), nil); err != nil || len(res.GetTargets()) == 0 {
			t.Errorf("the preview of %s = %v, %v; want the creatures of the area", name, res, err)
		}
	}
	c.h.roller.queue(10, 10, 10, 10)
	c.mustCastArea(t, c.ana, "Pensantus", fireball, nil, at(20, 7), nil)
	if got := c.readiedStatus(t, "Pensantus"); got != readiedFired {
		t.Errorf("rows %q, want the readied spell released", got)
	}
}

// Concentration on a spell taken out goes on; casting it again, not yet declared, is refused.
func TestConcentrationGoesOnAndANewCastOfASpellTakenOutIsRefused(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.h.roller.queue(1)
	a.mustCast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.at(t, "Capitão Goblin"), noCastRoll)
	a.takeOut(t, a.pens.GetId(), holdPerson)
	e = a.nextTurnOf(t, e, "Pensantus")
	if a.concentrationAs(t, a.ana, "Pensantus") != holdPerson || a.heldEffects(t, holdPerson) == 0 {
		t.Errorf("concentration %q, effects %d; want Hold Person kept", a.concentrationAs(t, a.ana, "Pensantus"), a.heldEffects(t, holdPerson))
	}
	slots := a.slotsUsed(t, "Pensantus", 2)
	_, err := a.cast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.at(t, "Capitão Goblin"), noCastRoll)
	if connect.CodeOf(err) != connect.CodeInvalidArgument || a.slotsUsed(t, "Pensantus", 2) != slots {
		t.Errorf("a new cast = %v, slots %d; want invalid_argument and nothing spent", err, a.slotsUsed(t, "Pensantus", 2))
	}
}

// The master changes the list after an action: the undo takes the action back, and leaves the list and the window as
// the master left them.
func TestTheUndoLeavesThePreparedListAsTheMasterLeftIt(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	a.longRest(t)
	e := a.castersFight(t, 1)
	e = a.passTo(t, e, "Brisa")
	a.h.roller.queue(2)
	a.mustCast(t, a.bia, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, "Capitão Goblin"),
		func(r *playv1.CastSpellRequest) { r.Roll = &playv1.CastSpellRequest_D20Face{D20Face: 2} })
	before := a.log(t, a.master, e).GetUndoableEventId()
	want := a.takeOut(t, a.bri.GetId(), cureWounds)
	if got := a.log(t, a.master, e).GetUndoableEventId(); got == "" || got != before {
		t.Errorf("undoable event after the master's change = %q, want %q", got, before)
	}
	a.mustUndo(t, e)
	if got := a.slotsUsed(t, "Brisa", 1); got != 0 {
		t.Errorf("slots used after the undo = %d, want 0", got)
	}
	got, err := a.master.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: a.bri.GetId()}))
	if err != nil || !slices.Equal(got.Msg.GetCharacter().GetSheet().GetFull().GetPreparedSpellKeys(), want) {
		t.Errorf("list after the undo = %v, %v; want %v", got.Msg.GetCharacter().GetSheet().GetFull().GetPreparedSpellKeys(), err, want)
	}
	if !a.vitals(t, a.bri).GetPrepareOpen() {
		t.Error("the window closed with the master's change or the undo")
	}
}

// A player whose character is in no combat saves while a combat runs: the history line closes no undo chain either.
func TestAPlayerOutOfTheCombatPreparingBreaksNoUndo(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	a.longRest(t)
	// Brisa is left out of the fight: only the listed player characters join it.
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId(), Count: 1}, {CharacterId: a.capitao.GetId()}, {CharacterId: a.pens.GetId()}, {CharacterId: a.toren.GetId()}},
		npcRolls: []int{1, 1},
		players:  map[string]int32{"Pensantus": 20, "Toren": 15},
		reveal:   []string{"Capitão Goblin", "Goblin"},
		at:       map[string][2]int32{"Pensantus": {5, 5}, "Toren": {6, 5}, "Capitão Goblin": {4, 4}, "Goblin": {7, 5}},
	})
	e = a.passTo(t, e, "Pensantus")
	a.h.roller.queue(1)
	a.mustCast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.at(t, "Capitão Goblin"), noCastRoll)
	before := a.log(t, a.master, e).GetUndoableEventId()
	a.savePrepared(t, a.bia, a.bri.GetId(), cureWounds)
	if got := a.log(t, a.master, e).GetUndoableEventId(); got == "" || got != before {
		t.Errorf("undoable event after the player's save = %q, want %q", got, before)
	}
	a.mustUndo(t, e)
}
