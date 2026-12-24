package play

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The undo of an attack puts the grip back, takes the offer of a hit with no damage, and a swarm's half comes back with
// the hit points. These tests need the database (MEURPG_TEST_DATABASE_URL).

func TestUndoFigure_AGripChoice(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, true, "monster:hobgoblin", false)
	key := a.keyOfLine(t, e, who, hobgoblinLongsword, "Espada longa")
	w := newUndoWatch(t, a)
	w.run(t, "a miss with two hands", nil, func() { a.mustAttack(t, a.master, e, who, key, "Toren", withFigure(1, figureTwo)) })
}

func TestUndoFigure_AHitWithNoDamage(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, true, "monster:roper", false)
	w := newUndoWatch(t, a)
	w.run(t, "a tendril's hit", nil, func() { a.mustAttack(t, a.master, e, who, roperTendril, "Toren", d20(20)) })
}

func TestUndoFigure_AHitThatCrossesASwarmsHalf(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, true, "monster:swarm-of-rats", false)
	e, err := a.adjustHP(t, e, who, damageHP(11)) // 13 of 24
	if err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	e = a.passTo(t, e, "Toren")
	pending := a.mustAttack(t, a.caio, e, "Toren", battleaxe, who, d20(19)).GetPendingDamage()
	key := a.keyOfLine(t, e, who, swarmBites, "Mordidas")
	inForce := func() rulesv1.DamageFigureKind {
		return figureLine(a.mustOptions(t, a.master, a.get(t, a.master), who), key, "").GetFigureInForce().GetKind()
	}
	w := newUndoWatch(t, a)
	// The damage of an in-app roll on an NPC is applied by the roll itself.
	w.run(t, "the hit applied", nil, func() {
		a.mustDamage(t, a.caio, e, pending.GetId(), inAppDamage)
		if got := inForce(); got != figureHalf {
			t.Fatalf("in force after the hit = %v, want the half", got)
		}
	})
	if got := inForce(); got != rulesv1.DamageFigureKind_DAMAGE_FIGURE_KIND_UNSPECIFIED {
		t.Errorf("in force after the undo = %v, want the first", got)
	}
}

// figuresOf are the damage figures the combatant has chosen.
func (a *armed) figuresOf(t *testing.T, who string) []string {
	t.Helper()
	var out []string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT attack_figures FROM combatants WHERE id = $1`, a.id(t, who)).Scan(&out); err != nil {
		t.Fatalf("read the damage figures: %v", err)
	}
	return out
}

// undoneFigure does the action, which changes the choice of figure, takes back each event it wrote and requires the
// choice to be the one from before. It returns what the combat differs by from before the action.
func (w *undoWatch) undoneFigure(t *testing.T, who string, do func()) []string {
	t.Helper()
	a := w.a
	undoable := func() (*playv1.Encounter, string) {
		e := a.get(t, a.master)
		return e, a.log(t, a.master, e).GetUndoableEventId()
	}
	before, figures := w.picture(t), a.figuresOf(t, who)
	_, stop := undoable()
	do()
	if slices.Equal(a.figuresOf(t, who), figures) {
		t.Fatalf("the action left the figures %v, want a change", figures)
	}
	for range 4 {
		e, id := undoable()
		if id == "" || id == stop {
			break
		}
		if err := a.undo(t, a.master, e, id); err != nil {
			t.Fatalf("UndoLastAction() error = %v", err)
		}
	}
	if got := a.figuresOf(t, who); !slices.Equal(got, figures) {
		t.Errorf("the figures after the undo = %v, want %v", got, figures)
	}
	return difference(before, w.picture(t))
}

// figureLines are the lines of a difference that are about the damage figure.
func figureLines(diff []string) []string {
	return slices.DeleteFunc(diff, func(l string) bool { return !strings.Contains(strings.ToLower(l), "figure") })
}

// hobgoblinTurn is a hobgoblin's turn, with the key of its longsword.
func hobgoblinTurn(t *testing.T) (*armed, *playv1.Encounter, string, string) {
	t.Helper()
	a, e, who := creatureFight(t, true, "monster:hobgoblin", false)
	key := a.keyOfLine(t, e, who, hobgoblinLongsword, "Espada longa")
	return a, e, who, key
}

func TestUndoFigure_AHitUndoneBeforeItsDamage(t *testing.T) {
	t.Parallel()
	a, e, who, key := hobgoblinTurn(t)
	w := newUndoWatch(t, a)
	w.run(t, "a hit with two hands", nil, func() { a.mustAttack(t, a.master, e, who, key, "Toren", withFigure(19, figureTwo)) })
	if got := a.figuresOf(t, who); len(got) != 0 {
		t.Errorf("the figures after the undo = %v, want none", got)
	}
}

func TestUndoFigure_AHitUndoneAfterItsDamage(t *testing.T) {
	t.Parallel()
	a, e, who, key := hobgoblinTurn(t)
	diff := newUndoWatch(t, a).undoneFigure(t, who, func() {
		pending := a.mustAttack(t, a.master, e, who, key, "Toren", withFigure(19, figureTwo)).GetPendingDamage()
		a.mustDamage(t, a.master, e, pending.GetId(), inAppDamage)
	})
	if len(diff) != 0 {
		t.Errorf("after the two undos the combat differs by\n%s", strings.Join(diff, "\n"))
	}
}

func TestUndoFigure_AnOpportunityAttack(t *testing.T) {
	t.Parallel()
	a, _, who, key := hobgoblinTurn(t)
	e := a.passTo(t, a.get(t, a.master), "Toren")
	offer := a.mustOffer(t, e, "Toren", who).GetOpportunityOfferId()
	diff := newUndoWatch(t, a).undoneFigure(t, who, func() {
		if _, err := a.attackAs(t, a.master, e, who, key, "Toren", func(r *playv1.RollAttackRequest) {
			withFigure(19, figureTwo)(r)
			r.OpportunityOfferId = offer
		}, true); err != nil {
			t.Fatalf("RollAttack(on the offer) error = %v", err)
		}
	})
	if got := figureLines(diff); len(got) != 0 {
		t.Errorf("after the undo the figure differs by\n%s", strings.Join(got, "\n"))
	}
}

// A readied attack takes no figure of its own, so it rolls the one chosen and its undo leaves it.
func TestUndoFigure_AReadiedAttackKeepsTheChoice(t *testing.T) {
	t.Parallel()
	a, e, who, key := hobgoblinTurn(t)
	a.mustAttack(t, a.master, e, who, key, "Toren", withFigure(1, figureTwo))
	chosen := a.figuresOf(t, who)
	e = a.ownTurnAgain(t, a.get(t, a.master), who)
	a.mustReady(t, a.master, &playv1.ReadyActionRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, who), IdempotencyKey: newKey(),
		TriggerText: readyTrigger, Kind: playv1.ReadiedKind_READIED_KIND_ATTACK, ActionKey: key, TargetCombatantId: a.id(t, "Toren"),
	})
	e = a.mustEndTurn(t, a.master, e)
	a.mustAnswer(t, a.master, e, a.mustFire(t, e, who).GetId(), useTyped(19))
	now := a.get(t, a.master)
	if err := a.undo(t, a.master, now, a.log(t, a.master, now).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	if got := a.figuresOf(t, who); !slices.Equal(got, chosen) {
		t.Errorf("the figures after the undo = %v, want %v", got, chosen)
	}
}

// A roll held for a bard's Cutting Words runs later: the event of its replay, and not the one that was held, keeps the
// choice from before. The answer to the window closes the chain, so no undo is offered there.
func TestUndoFigure_AHeldRollKeepsTheChoiceFromBefore(t *testing.T) {
	t.Parallel()
	party := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:fighter", "race:human", 5, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.bri = a.bia.heroWith(t, a.campaignID, "Brisa", classLevel("class:bard", 3, "subclass:lore"), abilities(10, 14, 12, 10, 16), []string{rapier}, nil, nil)
	})
	a, e, who := creatureFightOf(t, party, false, "monster:hobgoblin", false)
	a.castStand(t, map[string][2]int32{"Toren": {9, 5}}) // next to the hobgoblin
	key := a.keyOfLine(t, e, who, hobgoblinLongsword, "Espada longa")
	held := a.mustAttack(t, a.master, e, who, key, "Toren", withFigure(19, figureTwo))
	if !held.GetRoll().GetHeldForReaction() {
		t.Fatalf("the attack = %v, want it held for the bard", held)
	}
	window := a.windowOf(t, a.bia, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
	if window == nil {
		t.Fatal("the bard has no Cutting Words window")
	}
	a.mustAnswer(t, a.bia, e, window.GetId(), func(r *playv1.AnswerReactionRequest) {
		r.Answer = playv1.ReactionChoice_REACTION_CHOICE_PASS
	})
	if got := a.figuresOf(t, who); len(got) != 1 {
		t.Errorf("the figures after the replay = %v, want the two hands", got)
	}
	rows, err := a.h.pool.Query(t.Context(), `SELECT COALESCE(payload->>'figures_before', 'none') FROM session_events WHERE encounter_id = $1 AND kind = 'attack_rolled' ORDER BY seq`, e.GetId())
	if err != nil {
		t.Fatalf("read the attack's events: %v", err)
	}
	before, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("read the attack's events: %v", err)
	}
	if want := []string{"none", "[]"}; !slices.Equal(before, want) {
		t.Errorf("the choice from before, held and replayed = %q, want %q", before, want)
	}
	if id := a.log(t, a.master, a.get(t, a.master)).GetUndoableEventId(); id != "" {
		t.Errorf("an undo is offered after the window's answer: %s", id)
	}
}
