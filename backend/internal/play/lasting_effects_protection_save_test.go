package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The ward gives advantage on a new save against a charm or a fright already on its bearer, when one of its six kinds gave
// it. The effect is the master's Hold Person with its condition swapped for the one under test.

type wardedSave struct {
	name, monster, condition string
	cast, advantage          bool
}

// openWardedSave wards Toren, puts the effect on him and ends his turn, which asks the save.
func openWardedSave(t *testing.T, tc wardedSave) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e, foe := wardFight(t, newWarders(t), "monster:"+tc.monster, "Toren")
	a.mustAddEffect(t, e, holdPerson, []string{"Toren"}, func(r *playv1.AddLastingEffectRequest) {
		a.rounds(t, 10, "Toren")(r)
		if tc.cast {
			r.CasterId = a.id(t, foe)
		}
	})
	a.execSQL(t, `UPDATE combatant_states SET condition_keys = $2 WHERE encounter_id = $1 AND source_key = 'spell:hold-person'`, e.GetId(), []string{tc.condition})
	a.passTo(t, e, "Toren")
	if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	return a, e
}

func TestProtectionGivesAdvantageOnANewSaveAgainstCharmAndFright(t *testing.T) {
	t.Parallel()
	for _, tc := range []wardedSave{
		{"fright of the undead", "mummy", "condition:frightened", true, true},
		{"charm of the undead", "mummy", "condition:charmed", true, true},
		{"charm of a monstrosity", "harpy", "condition:charmed", true, false},
		{"fright with no caster", "mummy", "condition:frightened", false, false},
	} {
		for who, byMaster := range map[string]bool{"the master answers": true, "the bearer's player answers": false} {
			t.Run(tc.name+", "+who, func(t *testing.T) {
				t.Parallel()
				wantWardedSave(t, tc, byMaster)
			})
		}
	}
}

// wantWardedSave reads the question as the master and as the bearer's player, and answers it in the app.
func wantWardedSave(t *testing.T, tc wardedSave, byMaster bool) {
	t.Helper()
	a, e := openWardedSave(t, tc)
	wantWardedPrompt(t, a, a.master, tc, "Proteção contra o Bem e Mal: vantagem")
	wantWardedPrompt(t, a, a.caio, tc, "Outra fonte: vantagem")
	u := a.caio
	if byMaster {
		u = a.master
	}
	w := a.windowOf(t, u, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	a.h.roller.queue(3, 18)
	res, err := a.rollEffectSave(t, u, e, w.GetId(), func(r *playv1.RollEffectSaveRequest) {
		r.Roll = &playv1.RollEffectSaveRequest_RollInApp{RollInApp: true}
	})
	if err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	a.h.roller.drain()
	d20, dice := int32(3), 1
	if tc.advantage {
		d20, dice = 18, 2
	}
	if got := res.GetResult(); got.GetD20() != d20 || len(got.GetD20Faces()) != dice {
		t.Errorf("the answer = d20 %d of %v, want %d of %d dice", got.GetD20(), got.GetD20Faces(), d20, dice)
	}
}

func wantWardedPrompt(t *testing.T, a *armed, u *user, tc wardedSave, sentence string) {
	t.Helper()
	w := a.windowOf(t, u, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatalf("no save is asked: %v", a.windows(t, u))
	}
	p := w.GetEffectSave()
	mode, sources := "normal", []string{}
	if tc.advantage {
		mode, sources = "advantage", []string{sentence}
	}
	if p.GetMode() != mode || !slices.Equal(p.GetModeSourcesPt(), sources) {
		t.Errorf("the prompt = %s %q, want %s %q", p.GetMode(), p.GetModeSourcesPt(), mode, sources)
	}
}
