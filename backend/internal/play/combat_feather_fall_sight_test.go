package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Feather Fall asks for no sight (SRD 5.1: "falling creatures within range"): a player's wizard is asked about a companion
// of the party that falls within 60 feet, whatever it sees, and never about a creature of the master's its player does not
// know of (RN-10).

var featherKind = playv1.ReactionKind_REACTION_KIND_FEATHER_FALL

// humanWizardCave is the cave with a human wizard: no darkvision, so it sees nothing in the dark.
func humanWizardCave(t *testing.T) *cave {
	t.Helper()
	spells := []string{featherFallSpell, shieldSpell}
	return newCaveFrom(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, abilities(15, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:halfling", 2,
			&rulesv1.AbilityScores{Strength: 8, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil, []string{cureWounds})
	})
}

// darkTraps is the dark fog cave with the traps wired, a pit on (12, 7), the combat begun and the wizard 40 feet from it.
func darkTraps(t *testing.T) (*trapRig, *playv1.Encounter, *mapsv1.MapPoint) {
	t.Helper()
	f := darkCave(t, humanWizardCave(t))
	f.h.svc.SetTraps(f.msvc)
	f.msvc.SetTrapFirer(f.h.svc)
	r := &trapRig{cave: f.cave, msvc: f.msvc, server: f.server}
	pt := r.trap(t, "Fosso", 12, 7, pit("1d6"), func(s *mapsv1.TrapSpec) { s.PresetKey = "trap:simple-pit" })
	e := r.fight(t)
	r.mustMoveTo(t, "Pensantus", 4, 8)
	return r, e, pt
}

// mustMoveTo is a move of the master's that must work.
func (r *trapRig) mustMoveTo(t *testing.T, label string, col, row int32) {
	t.Helper()
	if _, err := r.moveResult(t, r.master, label, col, row); err != nil {
		t.Fatalf("MoveCombatant(%s to %d,%d) error = %v", label, col, row, err)
	}
}

// saveToren checks the wizard's window names Toren alone, 40 feet away, and that the answer saves it.
func (r *trapRig) saveToren(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	w := r.windowOf(t, r.ana, featherKind)
	if w == nil {
		t.Fatal("the wizard has no Feather Fall window for a companion 40 feet away")
	}
	falling := w.GetFeatherFall().GetFalling()
	if len(falling) != 1 || falling[0].GetLabel() != "Toren" || falling[0].GetDistanceFt() != 40 {
		t.Fatalf("the wizard's window names %v, want Toren alone at 40 ft", falling)
	}
	res := r.mustAnswer(t, r.ana, e, w.GetId(), useWith(func(q *playv1.AnswerReactionRequest) {
		q.Slot, q.CreatureIds = slotOfLevel(1), []string{r.id(t, "Toren")}
	}))
	if got := res.GetResult().GetFeatherFall().GetSavedIds(); !slices.Equal(got, []string{r.id(t, "Toren")}) {
		t.Errorf("the result saves %v, want Toren", got)
	}
	if status, _ := r.fallOf(t, "Toren"); status != "discarded" {
		t.Errorf("Toren's fall damage is %s, want it discarded", status)
	}
}

func TestFeatherFallAsksForNoSightOfACompanion(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		conditions []string
	}{
		{name: "in the dark"},
		{name: "blinded", conditions: []string{"condition:blinded"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r, e, _ := darkTraps(t)
			if len(tc.conditions) > 0 {
				r.setConditions(t, e, "Pensantus", tc.conditions...)
			}
			r.h.roller.queue(4)
			r.mustMoveTo(t, "Toren", 12, 7)
			r.saveToren(t, e)
		})
	}
}

// hideFrom hides the NPC from the players.
func (r *trapRig) hideFrom(t *testing.T, e *playv1.Encounter, label string) {
	t.Helper()
	if _, err := r.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: r.campaignID, EncounterId: e.GetId(), CombatantId: r.id(t, label), IdempotencyKey: newKey(), Hidden: true,
	})); err != nil {
		t.Fatalf("SetCombatantHidden(%s) error = %v", label, err)
	}
}

// A creature of the master's that the player does not see, hidden or only in the dark, opens no window of its own, and is
// neither named in one opened for a companion nor accepted in its answer.
func TestFeatherFallNeverNamesACreatureThePlayerDoesNotSee(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		hidden, lit bool
	}{
		{name: "a hidden creature in the dark", hidden: true},
		{name: "a hidden creature in the light", hidden: true, lit: true},
		{name: "a creature on a square the player does not see"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runFallOfTheUnseen(t, tc.hidden, tc.lit)
		})
		t.Run(tc.name+" beside a companion", func(t *testing.T) {
			t.Parallel()
			runFallBesideTheUnseen(t, tc.hidden, tc.lit)
		})
	}
}

// unseenGoblin is darkTraps with a goblin 30 feet from the wizard: hidden, in the dark, or both. With lit, a light
// shows the goblin's square to the wizard's player, so only the hidden mark keeps the goblin from them.
func unseenGoblin(t *testing.T, hidden, lit bool) (*trapRig, *playv1.Encounter, *mapsv1.MapPoint) {
	t.Helper()
	r, e, pt := darkTraps(t)
	r.mustMoveTo(t, "Goblin 1", 10, 8)
	if hidden {
		r.hideFrom(t, e, "Goblin 1")
	}
	if lit {
		f := &fogCave{cave: r.cave, msvc: r.msvc, server: r.server}
		f.light(t, 10, 8, 5, 0)
		if !f.seesSquare(t, f.ana, 10, 8) {
			t.Fatal("the wizard's player does not see the lit square of the goblin")
		}
	}
	return r, e, pt
}

func runFallOfTheUnseen(t *testing.T, hidden, lit bool) {
	t.Helper()
	r, _, pt := unseenGoblin(t, hidden, lit)
	r.h.roller.queue(4)
	if _, err := r.fireByHand(t, pt, r.id(t, "Goblin 1")); err != nil {
		t.Fatalf("FireTrap(the goblin) error = %v", err)
	}
	if w := r.windowOf(t, r.ana, featherKind); w != nil {
		t.Errorf("the wizard has a window for a creature its player does not see: %v", w)
	}
}

func runFallBesideTheUnseen(t *testing.T, hidden, lit bool) {
	t.Helper()
	r, e, pt := unseenGoblin(t, hidden, lit)
	r.mustMoveTo(t, "Toren", 10, 7) // 30 feet from the wizard, off the pit
	r.h.roller.queue(4, 4)
	if _, err := r.fireByHand(t, pt, r.id(t, "Toren"), r.id(t, "Goblin 1")); err != nil {
		t.Fatalf("FireTrap(Toren and the goblin) error = %v", err)
	}
	w := r.windowOf(t, r.ana, featherKind)
	if w == nil {
		t.Fatal("the wizard has no window for its companion")
	}
	if falling := w.GetFeatherFall().GetFalling(); len(falling) != 1 || falling[0].GetLabel() != "Toren" {
		t.Errorf("the window names %v, want Toren alone", falling)
	}
	_, err := r.answerReaction(t, r.ana, e, w.GetId(), useWith(func(q *playv1.AnswerReactionRequest) {
		q.Slot, q.CreatureIds = slotOfLevel(1), []string{r.id(t, "Goblin 1")}
	}))
	wantRefusal(t, "Feather Fall on the unseen goblin", err, connect.CodeInvalidArgument, "creature_ids must be creatures of the fall")
}
