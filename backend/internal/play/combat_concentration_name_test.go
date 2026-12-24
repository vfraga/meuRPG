package play

import (
	"strings"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master's choice of who reads the name of a combatant's concentration (RN-22). These tests need the
// database (MEURPG_TEST_DATABASE_URL).

const teiaName = "Teia"

// nameSeen calls SetConcentrationNameSeen as u, with the key.
func (a *armed) nameSeen(t *testing.T, u *user, e *playv1.Encounter, combatantID, key string, seen bool) error {
	t.Helper()
	_, err := u.combat.SetConcentrationNameSeen(t.Context(), connect.NewRequest(&playv1.SetConcentrationNameSeenRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: combatantID, IdempotencyKey: key, Seen: seen,
	}))
	return err
}

func (a *armed) mustNameSeen(t *testing.T, e *playv1.Encounter, label string, seen bool) {
	t.Helper()
	if err := a.nameSeen(t, a.master, e, a.id(t, label), newKey(), seen); err != nil {
		t.Fatalf("SetConcentrationNameSeen(%s, %v) error = %v", label, seen, err)
	}
}

func (a *armed) mustSide(t *testing.T, e *playv1.Encounter, label string, side playv1.CombatantSide) {
	t.Helper()
	if _, err := a.master.combat.SetCombatantSide(t.Context(), connect.NewRequest(&playv1.SetCombatantSideRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(), Side: side,
	})); err != nil {
		t.Fatalf("SetCombatantSide(%s) error = %v", label, err)
	}
}

// wantConcentration checks what u reads of the combatant's concentration: whether it concentrates, and the
// name (empty for none).
func (a *armed) wantConcentration(t *testing.T, when string, u *user, label string, concentrating bool, name string) {
	t.Helper()
	c := byLabel(t, a.get(t, u), label)
	key := ""
	if name == teiaName {
		key = webSpell
	}
	if c.GetConcentrating() != concentrating || c.GetConcentrationSpellNamePt() != name || (name == "" || name == teiaName) && c.GetConcentrationSpell() != key {
		t.Errorf("%s: %s reads concentrating %v, key %q, name %q; want %v and %q",
			when, label, c.GetConcentrating(), c.GetConcentrationSpell(), c.GetConcentrationSpellNamePt(), concentrating, name)
	}
	if u != a.master && c.ConcentrationNameSeen != nil {
		t.Errorf("%s: a player reads whether the name is seen, %v, of %s", when, c.GetConcentrationNameSeen(), label)
	}
}

// wantSeenNow checks what the master reads of whether the players read the name (nil for no field).
func (a *armed) wantSeenNow(t *testing.T, when, label string, want *bool) {
	t.Helper()
	got := byLabel(t, a.get(t, a.master), label).ConcentrationNameSeen
	if (got == nil) != (want == nil) || got != nil && *got != *want {
		t.Errorf("%s: the master reads that the players read the name of %s: %v, want %v", when, label, got, want)
	}
}

func TestRN22_WhoReadsTheNameUntilTheMasterChooses(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	a.wantConcentration(t, "with none", a.caio, "Goblin", false, "")
	a.concentrate(t, "Goblin", webSpell)
	a.concentrate(t, "Toren", webSpell)

	a.wantConcentration(t, "an enemy", a.caio, "Goblin", true, "")
	a.wantConcentration(t, "an enemy, for the master", a.master, "Goblin", true, teiaName)
	a.wantConcentration(t, "the party's", a.ana, "Toren", true, teiaName)
	a.wantSeenNow(t, "before any choice", "Goblin", new(false))

	a.mustSide(t, e, "Goblin", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	a.wantConcentration(t, "once an ally", a.caio, "Goblin", true, teiaName)
	a.mustSide(t, e, "Goblin", playv1.CombatantSide_COMBATANT_SIDE_ENEMY)
	a.wantConcentration(t, "an enemy again", a.caio, "Goblin", true, "")
}

func TestRN22_TheMastersChoiceOfTheNameWins(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	a.concentrate(t, "Goblin", webSpell)
	a.concentrate(t, "Toren", webSpell)

	a.mustNameSeen(t, e, "Goblin", true)
	a.mustNameSeen(t, e, "Toren", false)
	a.wantConcentration(t, "an enemy set to seen", a.caio, "Goblin", true, teiaName)
	a.wantConcentration(t, "the party's set to not seen", a.ana, "Toren", true, "")
	a.wantConcentration(t, "their own character", a.caio, "Toren", true, teiaName)
	a.wantConcentration(t, "the master", a.master, "Toren", true, teiaName)
	a.wantSeenNow(t, "chosen", "Goblin", new(true))
	a.wantSeenNow(t, "chosen", "Toren", new(false))

	a.mustSide(t, e, "Goblin", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	a.mustNameSeen(t, e, "Goblin", false)
	a.wantConcentration(t, "an ally set to not seen", a.caio, "Goblin", true, "")
	a.mustSide(t, e, "Goblin", playv1.CombatantSide_COMBATANT_SIDE_ENEMY)
	a.mustNameSeen(t, e, "Goblin", true)
	a.mustSide(t, e, "Goblin", playv1.CombatantSide_COMBATANT_SIDE_PARTY)
	a.mustSide(t, e, "Goblin", playv1.CombatantSide_COMBATANT_SIDE_ENEMY)
	a.wantConcentration(t, "after the side moved", a.caio, "Goblin", true, teiaName)

	// The choice holds for a later concentration.
	a.mustNameSeen(t, e, "Goblin", false)
	a.concentrate(t, "Goblin", "spell:hold-person")
	a.wantConcentration(t, "a new concentration", a.caio, "Goblin", true, "")
	a.wantSeenNow(t, "a new concentration", "Goblin", new(false))
}

func TestRN10_TheConcentrationOfAReadiedSpellStaysTheOwnersWhateverIsChosen(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.mustReady(t, a.ana, a.readySpell(t, e, "Pensantus", magicMissileSpell, 1, "Goblin"))
	held := byLabel(t, a.get(t, a.master), "Pensantus").GetConcentrationSpellNamePt()
	if held == "" {
		t.Fatal("the master reads no held spell: the rows below would compare nothing")
	}
	for _, seen := range []bool{true, false} {
		a.mustNameSeen(t, e, "Pensantus", seen)
		a.wantConcentration(t, "another player", a.caio, "Pensantus", false, "")
		a.wantConcentration(t, "the owner", a.ana, "Pensantus", true, held)
		a.wantConcentration(t, "the master", a.master, "Pensantus", true, held)
		a.wantSeenNow(t, "a readied spell", "Pensantus", nil)
	}
}

func TestRN22_ChoosingWhoReadsTheNameIsTheMastersAndRunsOnce(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	goblin := a.id(t, "Goblin")
	if err := a.nameSeen(t, a.caio, e, goblin, newKey(), true); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("a player = %v, want permission_denied", err)
	}
	if err := a.nameSeen(t, a.master, e, newKey(), newKey(), true); connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("a combatant of no combat = %v, want not_found", err)
	}
	if err := a.nameSeen(t, a.master, e, "goblin", newKey(), true); connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("a malformed id = %v, want not_found", err)
	}
	a.concentrate(t, "Goblin", webSpell)
	a.wantSeenNow(t, "after the refusals", "Goblin", new(false))

	key := newKey()
	for range 2 {
		if err := a.nameSeen(t, a.master, e, goblin, key, true); err != nil {
			t.Fatalf("SetConcentrationNameSeen() error = %v", err)
		}
	}
	var events int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM session_events WHERE kind = 'concentration_name_set'`).Scan(&events); err != nil {
		t.Fatalf("count the events: %v", err)
	}
	if events != 1 {
		t.Errorf("events = %d, want 1 for a repeated key", events)
	}

	if _, err := a.master.combat.EndEncounter(t.Context(), connect.NewRequest(&playv1.EndEncounterRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey()})); err != nil {
		t.Fatalf("EndEncounter() error = %v", err)
	}
	if err := a.nameSeen(t, a.master, e, goblin, newKey(), false); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("an ended combat = %v, want failed_precondition", err)
	}
}

// TestUndoKindConcentrationNameSet: the undo passes over the choice and takes back the attack before it; the
// choice stays, and it writes no line of anybody's log.
func TestUndoKindConcentrationNameSet(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.threeAndAGoblin(t)
	w := newUndoWatch(t, a)
	before := w.picture(t)

	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(15))
	attack := a.log(t, a.master, e).GetUndoableEventId()
	lines := func(u *user) int {
		n := 0
		for _, r := range a.log(t, u, e).GetRounds() {
			n += len(r.GetEntries())
		}
		return n
	}
	masters, players := lines(a.master), lines(a.caio)
	a.mustNameSeen(t, e, "Goblin", true)
	if m, p := lines(a.master), lines(a.caio); m != masters || p != players {
		t.Errorf("the logs have %d and %d lines after the choice, want %d and %d", m, p, masters, players)
	}
	if got := a.log(t, a.master, e).GetUndoableEventId(); got != attack {
		t.Fatalf("the action to undo after the choice = %q, want the attack %q", got, attack)
	}
	if err := a.undo(t, a.master, e, attack); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}

	left := difference(before, w.picture(t))
	if len(left) == 0 {
		t.Error("the undo took the choice back with the attack")
	}
	for _, l := range left {
		if !strings.Contains(strings.ToLower(l), "concentration") {
			t.Errorf("the undo left %s", l)
		}
	}
	a.concentrate(t, "Goblin", webSpell)
	a.wantSeenNow(t, "after the undo", "Goblin", new(true))
}
