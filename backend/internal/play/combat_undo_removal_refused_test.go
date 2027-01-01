package play

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The undo of a removal is refused, with nothing written, when whoever left changed outside the fight since, and the
// way is closed by a creature dismissed in the fight or by its end (#2087).

// removed is a fight from which somebody was just taken out, with the undo the master is offered.
type removed struct {
	a       *armed
	e       *playv1.Encounter
	id      string   // the event the master is offered to undo
	leavers []string // the IDs of who left
	w       *undoWatch
	before  []string // the picture before the removal
}

// takenOut removes the label and keeps who left with it (leavers, by label).
func takenOut(t *testing.T, a *armed, e *playv1.Encounter, label string, leavers ...string) removed {
	t.Helper()
	r := removed{a: a, e: e, w: newUndoWatch(t, a)}
	for _, l := range append([]string{label}, leavers...) {
		r.leavers = append(r.leavers, a.id(t, l))
	}
	r.before = r.w.picture(t)
	a.mustRemove(t, e, label)
	if r.id = a.log(t, a.master, e).GetUndoableEventId(); r.id == "" {
		t.Fatalf("nothing to undo after the removal of %s", label)
	}
	return r
}

// wantRefused requires the undo refused because its target changed, naming who left, with no number and nothing written.
func (r removed) wantRefused(t *testing.T) {
	t.Helper()
	events := r.a.countOf(t, `SELECT count(*) FROM session_events`)
	before := r.w.picture(t)
	err := r.a.undo(t, r.a.master, r.e, r.id)
	b := wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_UNDO_TARGET_CHANGED)
	got := b.GetCombatantIds()
	if len(got) == 0 || slices.ContainsFunc(got, func(id string) bool { return !slices.Contains(r.leavers, id) }) {
		t.Errorf("combatant_ids = %v, want who left (%v)", got, r.leavers)
	}
	var ce *connect.Error
	if !errors.As(err, &ce) || strings.ContainsAny(ce.Message(), "0123456789") { // canary-ok: the refusal is a fixed sentence, and no digit at all may be in it
		t.Errorf("message = %v, want one with no number", err)
	}
	if n := r.a.countOf(t, `SELECT count(*) FROM session_events`); n != events {
		t.Errorf("session events = %d, want %d: the refusal wrote", n, events)
	}
	wantNoDifference(t, "after the refusal", before, r.w.picture(t))
}

// wantClosed requires that the master is not offered the undo, that the call answers so and that nothing is written.
func (r removed) wantClosed(t *testing.T) {
	t.Helper()
	if got := r.a.log(t, r.a.master, r.e).GetUndoableEventId(); got != "" {
		t.Errorf("the log offers the undo of %q, want none", got)
	}
	events := r.a.countOf(t, `SELECT count(*) FROM session_events`)
	before := r.w.picture(t)
	wantEncounterBlocked(t, r.a.undo(t, r.a.master, r.e, r.id), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOTHING_TO_UNDO)
	if n := r.a.countOf(t, `SELECT count(*) FROM session_events`); n != events {
		t.Errorf("session events = %d, want %d: the refusal wrote", n, events)
	}
	wantNoDifference(t, "after the refusal", before, r.w.picture(t))
}

// write changes a row directly.
func (r removed) write(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := r.a.h.pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatalf("write the row: %v", err)
	}
}

// wantPasses requires the undo to work and the fight to be as before the removal.
func (r removed) wantPasses(t *testing.T) {
	t.Helper()
	if err := r.a.undo(t, r.a.master, r.e, r.id); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	wantNoDifference(t, "after the undo", r.before, r.w.picture(t))
}

// lower is the character's hit points less one.
func (a *armed) lower(t *testing.T, c *charactersv1.Character) func(*playv1.AdjustCharacterVitalsRequest) {
	t.Helper()
	return hpIs(a.vitals(t, c).GetHitPointsCurrent() - 1)
}

func TestUndoRemovalRefused_TheCharacterChangedOutsideTheFight(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(t *testing.T, r removed){
		"its hit points, corrected by the master": func(t *testing.T, r removed) {
			t.Helper()
			r.a.correct(t, r.a.toren, r.a.lower(t, r.a.toren))
		},
		"its temporary hit points": func(t *testing.T, r removed) {
			t.Helper()
			r.a.correct(t, r.a.toren, setTempHP(5))
		},
		// Every call that changes these two writes a newer step of the session, which closes the way first: the rows are
		// written directly, so that the comparison alone refuses.
		"its exhaustion level": func(t *testing.T, r removed) {
			t.Helper()
			r.write(t, `UPDATE character_vitals SET exhaustion_level = 1 WHERE character_id = $1`, r.a.toren.GetId())
		},
		"what it holds outside the fight": func(t *testing.T, r removed) {
			t.Helper()
			r.write(t, `INSERT INTO character_inspiration (character_id, campaign_id, sides, seconds_left) VALUES ($1, $2, 8, 60)`, r.a.toren.GetId(), r.a.campaignID)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			r := takenOut(t, a, a.closeFight(t), "Toren")
			change(t, r)
			r.wantRefused(t)
		})
	}
}

// A newer step of the session closes the way, as for any undo: a spell cast outside the fight is one.
func TestUndoRemovalRefused_ASpellCastOutsideTheFightClosesTheWay(t *testing.T) {
	t.Parallel()
	a := newBlessParty(t)
	r := takenOut(t, a, a.closeFight(t), "Brisa")
	a.mustCastOut(t, a.bia, a.bri, shieldOfFaithKey, slotOfLevel(1), false, []*charactersv1.Character{a.bri})
	r.wantClosed(t)
}

// The end of an effect it took home is a newer step of the session too.
func TestUndoRemovalRefused_AnEffectItTookHomeEndedOutsideTheFightClosesTheWay(t *testing.T) {
	t.Parallel()
	a := newBlessParty(t)
	e := a.closeFight(t)
	a.catalogEffect(t, e, "spell:longstrider", "Pensantus", "")
	r := takenOut(t, a, e, "Pensantus")
	res, err := a.master.lasting.ListCharacterEffects(t.Context(), connect.NewRequest(&playv1.ListCharacterEffectsRequest{CampaignId: a.campaignID}))
	if err != nil {
		t.Fatalf("ListCharacterEffects() error = %v", err)
	}
	i := slices.IndexFunc(res.Msg.GetEffects(), func(f *playv1.CharacterEffect) bool { return f.GetSourceKey() == "spell:longstrider" })
	if i < 0 {
		t.Fatalf("effects after the removal = %v, want the one it took home", res.Msg.GetEffects())
	}
	if _, err := a.master.lasting.EndLastingEffect(t.Context(), connect.NewRequest(&playv1.EndLastingEffectRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), EffectId: res.Msg.GetEffects()[i].GetId(), Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS,
	})); err != nil {
		t.Fatalf("EndLastingEffect() error = %v", err)
	}
	r.wantClosed(t)
}

// wolfOut removes Pensantus, whose wolf Presa leaves with him, and returns the wolf's creature ID.
func wolfOut(t *testing.T) (removed, string) {
	t.Helper()
	a := newSummoners(t)
	wolf := a.give(t, a.pens, "monster:wolf", "Presa")
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{1}, reveal: []string{"Goblin"},
		players: map[string]int32{"Toren": 20, "Pensantus": 15, "Presa": 12, "Sálvia": 3},
		at:      map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Presa": {3, 4}, "Pensantus": {4, 4}, "Sálvia": {8, 8}},
	})
	return takenOut(t, a, e, "Pensantus", "Presa"), wolf.GetId()
}

func (a *armed) adjustCreature(t *testing.T, id string, edit func(*charactersv1.AdjustCreatureHitPointsRequest)) {
	t.Helper()
	req := &charactersv1.AdjustCreatureHitPointsRequest{CampaignId: a.campaignID, CreatureId: id}
	edit(req)
	if _, err := a.master.characters.AdjustCreatureHitPoints(t.Context(), connect.NewRequest(req)); err != nil {
		t.Fatalf("AdjustCreatureHitPoints() error = %v", err)
	}
}

func TestUndoRemovalRefused_ACreatureThatLeftChangedOnItsSheet(t *testing.T) {
	t.Parallel()
	t.Run("hurt, and healed back", func(t *testing.T) {
		t.Parallel()
		r, wolf := wolfOut(t)
		r.a.adjustCreature(t, wolf, func(q *charactersv1.AdjustCreatureHitPointsRequest) {
			q.Change = &charactersv1.AdjustCreatureHitPointsRequest_Damage{Damage: 1}
		})
		r.wantRefused(t)
		r.a.adjustCreature(t, wolf, func(q *charactersv1.AdjustCreatureHitPointsRequest) {
			q.Change = &charactersv1.AdjustCreatureHitPointsRequest_Heal{Heal: 1}
		})
		r.wantPasses(t)
	})
	t.Run("dismissed, so its sheet is gone", func(t *testing.T) {
		t.Parallel()
		r, wolf := wolfOut(t)
		if err := r.a.dismissCall(t, r.a.master, wolf)(); err != nil {
			t.Fatalf("DismissCreature() error = %v", err)
		}
		r.wantRefused(t)
	})
}

func TestUndoRemovalRefused_ACreatureDismissedInTheFightClosesTheWay(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	a.mustCastSummon(t, a.ana, a.pens, findFamiliar, nil, 0, []string{"monster:owl"}, "Nanquim")
	e := a.familiarFight(t, map[string]int32{"Toren": 18, "Pensantus": 10, "Sálvia": 5, "Nanquim": 2})
	a.hurts(e, "Goblin")(t)
	if err := a.dismissCall(t, a.master, a.mustCreatures(t, a.ana, a.pens)[0].GetId())(); err != nil {
		t.Fatalf("DismissCreature() error = %v", err)
	}
	wantEndNotOffered(t, a, e)
}

func TestUndoRemovalRefused_TheFightEnded(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	r := takenOut(t, a, a.closeFight(t), "Toren")
	a.endCombat(t, r.e)
	wantEncounterBlocked(t, a.undo(t, a.master, r.e, r.id), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ENCOUNTER_ENDED)
}

// The copy goes with the account of the player whose character left, and its undo with it.
func TestUndoRemovalRefused_TheAccountOfThePlayerIsErased(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	r := takenOut(t, a, a.closeFight(t), "Toren")
	const copies = `SELECT count(*) FROM removed_rows`
	if n := a.countOf(t, copies); n != 1 {
		t.Fatalf("copies after the removal = %d, want 1", n)
	}
	r.write(t, `DELETE FROM users WHERE id = $1`, a.caio.id) // as the operator erases an account
	if n := a.countOf(t, copies); n != 0 {
		t.Errorf("copies after the account was erased = %d, want 0", n)
	}
	events := a.countOf(t, `SELECT count(*) FROM session_events`)
	combatants := a.countOf(t, `SELECT count(*) FROM combatants`)
	wantEncounterBlocked(t, a.undo(t, a.master, r.e, r.id), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOTHING_TO_UNDO)
	if n := a.countOf(t, `SELECT count(*) FROM session_events`); n != events {
		t.Errorf("session events = %d, want %d: the refusal wrote", n, events)
	}
	if n := a.countOf(t, `SELECT count(*) FROM combatants`); n != combatants {
		t.Errorf("combatants = %d, want %d: the refusal wrote", n, combatants)
	}
}

// Whoever came back by "Adicionar combatentes" is a step above the removal: that entry goes first.
func TestUndoRemoval_AfterTheCharacterCameBackTheEntryGoesFirst(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	r := takenOut(t, a, a.closeFight(t), "Toren")
	a.mustJoinLate(t, r.e, a.toren)
	if got := a.log(t, a.master, r.e).GetUndoableEventId(); got == r.id || got == "" {
		t.Fatalf("offered %q after the entry, want the entry", got)
	}
	a.undoLast(t, r.e)
	if got := a.log(t, a.master, r.e).GetUndoableEventId(); got != r.id {
		t.Fatalf("offered %q after the entry was taken back, want the removal %q", got, r.id)
	}
	r.wantPasses(t)
}
