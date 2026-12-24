package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Whose wait names a saving throw: a player's only when they see who makes it, or when a player's combatant does. These tests
// need the database (MEURPG_TEST_DATABASE_URL).

func (a *armed) wantWaits(t *testing.T, title string, players ...*user) {
	t.Helper()
	for _, u := range players {
		if got := a.get(t, u).GetReactionWait(); got.GetTitlePt() != title || (title == "") != (got == nil) {
			t.Errorf("a player reads the wait %v, want %q", got, title)
		}
	}
	if a.get(t, a.master).GetReactionWait() == nil {
		t.Error("the master reads no wait")
	}
}

func TestTheWaitForASaveFollowsWhoSeesItsCreature(t *testing.T) {
	t.Parallel()
	titles := map[string]string{
		"a creature the roller sees":        "Esperando o mestre",
		"a player's hidden character":       "Esperando o mestre",
		"a damage of the master's creature": "",
	}
	for _, tc := range holdingSaves() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _ := tc.damage(t)
			players := []*user{a.ana, a.caio}
			if tc.name == "a player's hidden character" {
				players = players[:1] // the other one is the character's own player
			}
			a.wantWaits(t, titles[tc.name], players...)
		})
	}
}

// The save an effect asks at the end of the turn of a creature holds the turn, seen or not.
func TestTheWaitForAnEndOfTurnSaveFollowsWhoSeesItsCreature(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		hidden bool
		title  string
	}{{"seen", false, "Esperando o mestre"}, {"unseen", true, ""}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := ogreFight(t, tc.hidden)
			a.mustAddEffect(t, e, holdPerson, []string{"Draco"}, a.rounds(t, 10, "Draco"))
			e = a.passTo(t, e, "Draco")
			if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
				t.Fatalf("EndTurn() error = %v", err)
			}
			w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
			if w == nil || w.GetHoldsNothing() {
				t.Fatalf("window = %v, want one that holds", w)
			}
			a.wantWaits(t, tc.title, a.ana, a.caio)
			_, err := a.endTurnRaw(t, a.master, e, true)
			wantBlockedBy(t, "EndTurn", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_PENDING)
		})
	}
}
