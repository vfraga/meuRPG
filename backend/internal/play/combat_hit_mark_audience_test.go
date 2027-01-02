package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Who reads the two rows of a spell that marks one creature: the mark, which is public, is on the marked creature
// alone; the caster's own row is the master's and the caster's player's. The master and a creature's own player read a
// card; the others read the spell's label. These tests need the database (MEURPG_TEST_DATABASE_URL).

// markedLabel is what the spell of these tests has the other players read.
const markedLabel = "Marcado"

// labelledMarkShape is markShape for a spell with a label of its own, which is on the public mark.
func labelledMarkShape(s *rulesv1.TableSpell) {
	markShape(s)
	s.Effect.PlayerLabelPt = markedLabel
}

// markRead is what a reader has of the spell on one combatant: cards of the effect and the spell's label.
type markRead struct{ cards, labels int }

// markReadOn is what u reads of the spell on the combatant.
func (a *armed) markReadOn(t *testing.T, u *user, label string) markRead {
	t.Helper()
	var out markRead
	for _, c := range a.get(t, u).GetCombatants() {
		if c.GetLabel() != label {
			continue
		}
		for _, ef := range c.GetEffects() {
			if ef.GetSourceKey() == tableMark {
				out.cards++
			}
		}
		for _, l := range c.GetEffectLabels() {
			if l.GetTextPt() == markedLabel {
				out.labels++
			}
		}
	}
	return out
}

// wantMarkRows checks what a reader has of the spell on Pensantus and on the Goblin.
func (a *armed) wantMarkRows(t *testing.T, when string, u *user, who string, caster, target markRead) {
	t.Helper()
	if got := a.markReadOn(t, u, "Pensantus"); got != caster {
		t.Errorf("%s: %s reads %+v on the caster, want %+v", when, who, got, caster)
	}
	if got := a.markReadOn(t, u, "Goblin"); got != target {
		t.Errorf("%s: %s reads %+v on the target, want %+v", when, who, got, target)
	}
}

var (
	noMark    = markRead{}
	cardMark  = markRead{cards: 1, labels: 1}
	labelMark = markRead{labels: 1}
)

// markedGoblin is a fight in which Pensantus has marked the Goblin.
func markedGoblin(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newHitCasters(t, labelledMarkShape, hitMod(trigMarked))
	e := a.hitFight(t)
	a.castMark(t, e, 1, "Goblin")
	return a, e
}

func TestRN10_ThePublicMarkOfACurseIsOnTheCursedCreatureAlone(t *testing.T) {
	t.Parallel()
	a, e := markedGoblin(t)
	a.wantMarkRows(t, "cast", a.master, "the master", cardMark, cardMark)
	a.wantMarkRows(t, "cast", a.ana, "Ana", cardMark, labelMark)
	for who, u := range map[string]*user{"Caio": a.caio, "Bia": a.bia} {
		a.wantMarkRows(t, "cast", u, who, noMark, labelMark)
	}

	a.undoLast(t, e)
	for who, u := range map[string]*user{"the master": a.master, "Ana": a.ana, "Caio": a.caio} {
		a.wantMarkRows(t, "after the undo", u, who, noMark, noMark)
	}
}

// The caster's row is not read by another player: their line of the spell's end names the marked creature alone.
func TestRN10_TheTableReadsTheEndOfAMarkOnItsLine(t *testing.T) {
	t.Parallel()
	a, e := markedGoblin(t)
	a.dropConcentration(t, e)
	both := []string{"Goblin", "Pensantus"}
	for who, tc := range map[string]struct {
		u    *user
		want []string
	}{"the master": {a.master, both}, "Ana": {a.ana, both}, "Caio": {a.caio, both[:1]}, "Bia": {a.bia, both[:1]}} {
		line := a.endedLine(t, tc.u, e)
		if line == nil {
			t.Errorf("%s reads no ending line", who)
			continue
		}
		if got := slices.Sorted(slices.Values(line.GetEffect().GetTargetLabels())); !slices.Equal(got, tc.want) {
			t.Errorf("%s reads the end of the mark on %v, want %v", who, got, tc.want)
		}
	}
}

// The master takes the caster's own row off alone: the line of its end is for who reads that row.
func TestRN10_TheEndOfTheCastersRowAloneIsForWhoReadsIt(t *testing.T) {
	t.Parallel()
	a, e := markedGoblin(t)
	held := a.effectsOf(t, e, "Pensantus", tableMark)
	if _, err := a.master.lasting.RemoveEffectTarget(t.Context(), connect.NewRequest(&playv1.RemoveEffectTargetRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), EffectId: held[0].GetId(), CombatantId: a.id(t, "Pensantus"),
	})); err != nil {
		t.Fatalf("RemoveEffectTarget() error = %v", err)
	}
	for who, tc := range map[string]struct {
		u     *user
		reads bool
	}{"the master": {a.master, true}, "Ana": {a.ana, true}, "Caio": {a.caio, false}, "Bia": {a.bia, false}} {
		if line := a.endedLine(t, tc.u, e); (line != nil) != tc.reads {
			t.Errorf("%s reads the ending line %v, want %v", who, line != nil, tc.reads)
		}
	}
}

func TestTheMarkAndTheCastersRowEndWithTheConcentration(t *testing.T) {
	t.Parallel()
	a, e := markedGoblin(t)
	a.wantMarkRows(t, "cast", a.master, "the master", cardMark, cardMark)
	if _, err := a.ana.combat.EndConcentration(t.Context(), connect.NewRequest(&playv1.EndConcentrationRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Pensantus"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndConcentration() error = %v", err)
	}
	for who, u := range map[string]*user{"the master": a.master, "Ana": a.ana, "Caio": a.caio} {
		a.wantMarkRows(t, "concentration ended", u, who, noMark, noMark)
	}
}

func TestRN10_NoPlayerReadsTheMarkOfAHiddenTarget(t *testing.T) {
	t.Parallel()
	a, e := markedGoblin(t)
	hideAgain(t, a, e, "Goblin")
	a.wantMarkRows(t, "hidden", a.master, "the master", cardMark, cardMark)
	a.wantMarkRows(t, "hidden", a.ana, "Ana", cardMark, noMark)
	for who, u := range map[string]*user{"Caio": a.caio, "Bia": a.bia} {
		a.wantMarkRows(t, "hidden", u, who, noMark, noMark)
	}
}
