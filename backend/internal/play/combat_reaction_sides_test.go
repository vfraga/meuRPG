package play

import (
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// A reaction's line follows the log's rule when the other side of it is hidden, when it happened or now: it is the line of the
// reactor's own player, without the other's name, and of the master, marked as hidden from the players. It needs no database.
func TestAReactionLineWithAHiddenOtherSideIsTheReactorsAndTheMasters(t *testing.T) {
	t.Parallel()
	owner := "user-owner"
	reactor := playdb.Combatant{ID: "reactor", Kind: kindPlayer, Label: "Vereda", UserID: &owner}
	lines := map[string]*reactionEvent{
		"a counterspell":      {Kind: string(reaction.CounterspellKind), Used: true, Countered: true},
		"missiles deflected":  {Kind: string(reaction.DeflectKind), Used: true, Die: 4, Before: 9, After: 2},
		"a damage maneuver":   {Kind: string(reaction.ManeuverReduceKind), Used: true, Die: 4, DieSides: 8, Before: 9, After: 5},
		"a missile caught":    {Kind: string(reaction.DeflectKind), Used: true, Caught: true},
		"a counter that held": {Kind: string(reaction.CounterspellKind), Used: true},
	}
	for what, re := range lines {
		for when, c := range map[string]struct{ hiddenNow, hiddenThen bool }{"hidden now": {hiddenNow: true}, "hidden then": {hiddenThen: true}} {
			t.Run(what+", "+when, func(t *testing.T) {
				t.Parallel()
				other := playdb.Combatant{ID: "other", Kind: "npc", Label: "Sombra", Hidden: c.hiddenNow}
				byID := map[string]playdb.Combatant{reactor.ID: reactor, other.ID: other}
				e := &logEntry{kind: playv1.CombatLogKind_COMBAT_LOG_KIND_REACTION_WINDOW, ev: actionEvent{Actor: reactor.ID, Target: other.ID, AttackerHidden: c.hiddenThen, Reaction: re}}
				checkReactionReaders(t, e, byID, owner, other.Label)
			})
		}
	}
}

// checkReactionReaders checks who reads the line: the reactor's player without the other's name, the master with the hidden mark,
// and no one else.
func checkReactionReaders(t *testing.T, e *logEntry, byID map[string]playdb.Combatant, owner, otherLabel string) {
	t.Helper()
	names := &keyNames{content: func(string) string { return "" }}
	for who, v := range map[string]combatViewer{"another player": {userID: "user-other"}, "the table screen": {userID: "user-screen"}} {
		if got, ok := e.reactionEntry(t.Context(), v, byID, names); ok {
			t.Errorf("%s reads %q", who, got.GetReactionTextPt())
		}
	}
	got, ok := e.reactionEntry(t.Context(), combatViewer{userID: owner}, byID, names)
	if !ok || strings.Contains(got.GetReactionTextPt(), otherLabel) {
		t.Errorf("the reactor's player reads %q, want the line without the other's name", got.GetReactionTextPt())
	}
	master, ok := e.reactionEntry(t.Context(), combatViewer{master: true}, byID, names)
	if !ok || !master.GetHidden() {
		t.Errorf("the master reads %v, want the line marked as hidden", master)
	}
}

// The two lines of a missile that was caught and then kept name one attacker: once the master hides it, both are the monk's
// player's and the master's.
func TestTheLinesOfAKeptMissileFollowTheAttackerTheMasterHidLater(t *testing.T) {
	t.Parallel()
	a, e := reactorFight(t, monkThree)
	hit := a.mustAttack(t, a.master, e, "Goblin", shortBow, "Reator", disadvantage(15))
	a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(6))
	w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_DEFLECT_MISSILES)
	a.mustAnswer(t, a.ana, e, w.GetId(), typedAnswer(8))
	a.mustAnswer(t, a.ana, e, w.GetId(), passAnswer)
	lines := func(u *user) int {
		n := 0
		for _, l := range a.logEntries(t, u, e) {
			if strings.Contains(l.GetReactionTextPt(), "Defletir Projéteis") {
				n++
			}
		}
		return n
	}
	for name, u := range map[string]*user{"the master": a.master, "the monk's player": a.ana, "another player": a.caio} {
		if got := lines(u); got != 2 {
			t.Errorf("with the goblin shown, %s reads %d lines, want 2", name, got)
		}
	}
	setHidden(t, a, e, "Goblin", true)
	for name, r := range map[string]struct {
		u    *user
		want int
	}{"the master": {a.master, 2}, "the monk's player": {a.ana, 2}, "another player": {a.caio, 0}} {
		if got := lines(r.u); got != r.want {
			t.Errorf("with the goblin hidden, %s reads %d lines, want %d", name, got, r.want)
		}
	}
}
