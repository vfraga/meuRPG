package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Web asks its save at the start of the turn, and a failure adds another effect (RN-22): the added one has the
// audience of its own entry in the catalog (public, the web's being its owner's), and is hidden with a hidden web (RN-10).
func TestWhatAFailedSaveAddsHasItsOwnAudienceAndIsHiddenWithAHiddenEffect(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		visible  bool
		audience playv1.EffectAudience
	}{
		"hidden":                {false, playv1.EffectAudience_EFFECT_AUDIENCE_OWNER},
		"visible to its owner":  {true, playv1.EffectAudience_EFFECT_AUDIENCE_OWNER},
		"visible to all":        {true, playv1.EffectAudience_EFFECT_AUDIENCE_ALL},
		"hidden though for all": {false, playv1.EffectAudience_EFFECT_AUDIENCE_ALL},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkAddedEffectReaders(t, tc.visible, tc.audience)
		})
	}
}

// failedWebSave has Toren start his turn in a web and the master fail the save for him.
func failedWebSave(t *testing.T, visible bool, audience playv1.EffectAudience) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newCasters(t)
	e := a.closeFight(t)
	rounds := a.rounds(t, 10, "Pensantus")
	a.mustAddEffect(t, e, webSpell, []string{"Toren"}, func(r *playv1.AddLastingEffectRequest) {
		rounds(r)
		r.PlayerVisible, r.Audience = &visible, audience
	})
	const kind = playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE
	for range 8 { // the turns pass until Toren's starts and his save is asked
		if a.windowOf(t, a.master, kind) != nil {
			break
		}
		if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
			t.Fatalf("EndTurn() error = %v", err)
		}
	}
	w := a.windowOf(t, a.master, kind)
	if w == nil {
		t.Fatal("Toren's save of the web is not asked")
	}
	if _, err := a.rollEffectSave(t, a.master, e, w.GetId(), effectSaveFace(2)); err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	return a, e
}

func checkAddedEffectReaders(t *testing.T, visible bool, audience playv1.EffectAudience) {
	t.Helper()
	const restrained = "effect:web-restrained"
	a, e := failedWebSave(t, visible, audience)
	card := cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), restrained)
	if card == nil {
		t.Fatal("the master reads no added effect")
	}
	for name, who := range map[string]struct {
		u    *user
		want bool
	}{"Toren's player": {a.caio, visible}, "another player": {a.ana, visible}} {
		labels := byLabel(t, a.get(t, who.u), "Toren").GetEffectLabels() // the card is the owner's; the label is every reader's
		if got := slices.ContainsFunc(labels, func(l *playv1.EffectLabel) bool { return l.GetEffectId() == card.GetId() }); got != who.want {
			t.Errorf("%s reads the label of the added effect = %v, want %v", name, got, who.want)
		}
		read := slices.ContainsFunc(logEntries(a.log(t, who.u, e)), func(l *playv1.CombatLogEntry) bool { return l.GetEffect().GetSourceKey() == restrained })
		if read != who.want {
			t.Errorf("%s has a line of the added effect = %v, want %v", name, read, who.want)
		}
	}
}

// quietHold is a fighter table that shows the DC of a save, with a Hold Person the master hides on
// Toren and his save asked.
func quietHold(t *testing.T, race string) (*armed, *playv1.Encounter, *playv1.ReactionWindow) {
	t.Helper()
	a := fighterTable(t, race)
	a.setRules(t, showSaveDC)
	e := a.closeFight(t)
	rounds := a.rounds(t, 10, "Toren")
	a.mustAddEffect(t, e, holdPerson, []string{"Toren"}, func(r *playv1.AddLastingEffectRequest) {
		rounds(r)
		r.PlayerVisible = new(false)
	})
	a.passTo(t, e, "Toren")
	if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	w := a.windowOf(t, a.caio, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatal("Toren's save is not asked")
	}
	return a, e, w
}

// Indomitable on the save of a hidden effect is asked after a failed roll and after a passed one, in the
// same words, which say neither (RN-10).
func TestRN10_IndomitableOnAHiddenEffectsSaveAsksTheSameAfterAPassAndAFailure(t *testing.T) {
	t.Parallel()
	for name, face := range map[string]int32{"a failure": indomitableDC - 5, "a pass": indomitableDC + 5} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, w := quietHold(t, "")
			res, err := a.rollEffectSave(t, a.caio, e, w.GetId(), effectSaveFace(face))
			question := res.GetHeldRollOffer().GetIndomitable()
			if err != nil || res.GetResult() != nil || question == nil || question.GetFailed() {
				t.Fatalf("RollEffectSave() = %v, %v; want Indomitable's question alone, saying no result", res, err)
			}
		})
	}
}

// The table's Inspiration on the save of a hidden spell is taken from a gnome, whose advantage is against
// what the effect is, as from a human, who has none (RN-10).
func TestRN10_InspirationOnAHiddenSpellsSaveIsTakenWhateverTheRollersRace(t *testing.T) {
	t.Parallel()
	for name, race := range map[string]string{"human": "", "gnome": "race:gnome"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, w := quietHold(t, race)
			a.correct(t, a.toren, func(r *playv1.AdjustCharacterVitalsRequest) { // no Indomitable left to ask about
				r.ResourcesUsed = []*playv1.ResourceUsed{{Key: "indomitable", Used: 1}}
			})
			f := favorFightOf(t, a, e)
			f.give(t, a.toren)
			res, err := f.rollEffectSave(t, a.caio, e, w.GetId(), func(r *playv1.RollEffectSaveRequest) {
				r.Roll, r.SpendFavor = &playv1.RollEffectSaveRequest_RollInApp{RollInApp: true}, true
			})
			if err != nil || len(res.GetResult().GetD20Faces()) != 2 || f.favorHolds(t) {
				t.Errorf("RollEffectSave() = %v, %v; want the two dice and the Inspiration spent", res, err)
			}
		})
	}
}
