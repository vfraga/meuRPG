package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// #1103: the turn's options list the targets of a spell by its own range, so a target between the range and the range
// doubled by Distant Spell is "too far" and the cast screen blocks it, though the server accepts the cast. SRD 5.1,
// Sorcerer, Metamagic, Distant Spell: for 1 sorcery point, a spell of range 5 feet or more has its range doubled.
// The fix adds TargetInReach.too_far_distant (beyond the doubled range); for a caster who cannot use Distant Spell
// (no such Metamagic, or no sorcery point) it equals too_far. These tests need the database (MEURPG_TEST_DATABASE_URL).

// distantTable is a sorcerer (Nael, level 5, with the given Metamagic) in a combat on a map of 40 columns: Nael at
// column 1, the goblin at column 25 (120 ft away) and the Capitao at column 27 (130 ft away), Hold Person range 60 ft.
func distantTable(t *testing.T, metamagic ...string) (*armed, *playv1.Encounter) {
	defer costBuild(t)()

	t.Helper()
	a := newResourceTableWith(t, metamagic)
	wide := a.h.newMap(a.campaignID, 40)
	if _, err := a.master.play.SetCurrentMap(t.Context(), connect.NewRequest(&playv1.SetCurrentMapRequest{CampaignId: a.campaignID, MapId: wide})); err != nil {
		t.Fatalf("SetCurrentMap() error = %v", err)
	}
	e := a.sorcererFight(t, map[string][2]int32{"Nael": {1, 1}, "Tavo": {5, 3}, "Orla": {6, 3}, "Goblin": {25, 1}, "Capitão Goblin": {27, 1}})
	return a, e
}

// holdPersonTarget is the entry of the options' Hold Person list for a combatant.
func (a *armed) holdPersonTarget(t *testing.T, e *playv1.Encounter, label string) *playv1.TargetInReach {
	t.Helper()
	st := spellTargetsOf(a.mustOptions(t, a.ana, e, "Nael"), holdPerson)
	if st == nil {
		t.Fatalf("the options have no targets for Hold Person")
	}
	for _, tg := range st.GetTargets() {
		if tg.GetCombatantId() == a.id(t, label) {
			return tg
		}
	}
	t.Fatalf("Hold Person lists no %s", label)
	return nil
}

// A target at 120 ft is too far for Hold Person (60 ft) but within the doubled range: it is not too_far_distant.
func TestIssue1103_ATargetWithinTheDoubledRangeIsNotTooFarDistant(t *testing.T) {
	t.Parallel()
	a, e := distantTable(t, rules.MetamagicDistant, rules.MetamagicSubtle)
	tg := a.holdPersonTarget(t, e, "Goblin")
	if !tg.GetTooFar() {
		t.Errorf("the goblin at 120 ft is not too_far for a range of 60 ft")
	}
	if seamTooFarDistant(t, tg) {
		t.Errorf("the goblin at 120 ft is too_far_distant, want within the doubled range of 120 ft")
	}
}

// A target beyond the doubled range (130 ft) is too_far_distant as well.
func TestIssue1103_ATargetBeyondTheDoubledRangeIsTooFarDistant(t *testing.T) {
	t.Parallel()
	a, e := distantTable(t, rules.MetamagicDistant, rules.MetamagicSubtle)
	tg := a.holdPersonTarget(t, e, "Capitão Goblin")
	if !seamTooFarDistant(t, tg) {
		t.Errorf("the Capitao at 130 ft is not too_far_distant, want beyond the doubled range of 120 ft")
	}
}

// The server accepts Hold Person at 120 ft with Distant Spell (it does on main: a contrast to the list), and refuses it without.
func TestIssue1103_TheServerAcceptsTheDoubledRange(t *testing.T) {
	t.Parallel()
	a, e := distantTable(t, rules.MetamagicDistant, rules.MetamagicSubtle)
	_, err := a.castWith(t, a.ana, e, "Nael", holdPerson, slotOfLevel(2), a.at(t, "Goblin"))
	wantEncounterBlocked(t, err, blockedOutOfReach)
	if _, err := a.castWith(t, a.ana, e, "Nael", holdPerson, slotOfLevel(2), a.at(t, "Goblin"), choice(rules.MetamagicDistant)); err != nil {
		t.Fatalf("CastSpell(Distant Spell at 120 ft) error = %v", err)
	}
}

// A sorcerer without Distant Spell cannot use the doubled range: too_far_distant equals too_far.
func TestIssue1103_WithoutDistantSpellTooFarDistantEqualsTooFar(t *testing.T) {
	t.Parallel()
	a, e := distantTable(t, rules.MetamagicSubtle)
	tg := a.holdPersonTarget(t, e, "Goblin")
	distant := seamTooFarDistant(t, tg)
	if !tg.GetTooFar() || !distant {
		t.Errorf("the goblin at 120 ft: too_far = %v, too_far_distant = %v, want both true without Distant Spell", tg.GetTooFar(), distant)
	}
}

// A readied spell's release takes no Metamagic (ReadyAction), so the held entry of the options is never Distant:
// too_far_distant equals too_far for it, though the sorcerer knows Distant Spell and has the point.
func TestIssue1103_AHeldSpellIsNeverTooFarDistantApart(t *testing.T) {
	t.Parallel()
	a, e := distantTable(t, rules.MetamagicDistant, rules.MetamagicSubtle)
	a.mustReady(t, a.ana, a.readySpell(t, e, "Nael", holdPerson, 2, ""))
	e = a.mustEndTurn(t, a.master, e)
	var held *playv1.SpellTargets
	for _, st := range a.mustOptions(t, a.ana, e, "Nael").GetSpellTargets() {
		if st.GetSpellKey() == holdPerson {
			held = st // the held entry is the last of the key
		}
	}
	if held == nil {
		t.Fatalf("the options list no targets for the held Hold Person")
	}
	for _, tg := range held.GetTargets() {
		if seamTooFarDistant(t, tg) != tg.GetTooFar() {
			t.Errorf("%s of the held Hold Person: too_far = %v, too_far_distant = %v, want them equal", tg.GetLabel(), tg.GetTooFar(), seamTooFarDistant(t, tg))
		}
	}
}
