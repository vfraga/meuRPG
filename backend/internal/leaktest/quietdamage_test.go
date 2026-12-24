package leaktest

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The save a damage asks of a creature the roller's player does not see (RN-10): two tables that differ only in the
// creature's concentration, or in what its effect asks on damage, read alike to the players and the table screen before,
// during and after the master's answer, and the roller's turn ends in both.

// quietDamageSave is one of the saves a damage asks: how it is set on the hidden creature and how the master answers it.
type quietDamageSave struct {
	kind   playv1.ReactionKind
	setUp  func(t *testing.T, q *quietSaveTable, asks bool)
	answer func(t *testing.T, q *quietSaveTable, window string)
}

var quietConcentrationSave = quietDamageSave{
	kind: playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE,
	setUp: func(t *testing.T, q *quietSaveTable, asks bool) {
		t.Helper()
		if !asks {
			return
		}
		if _, err := q.w.pool.Exec(t.Context(), `UPDATE combatants SET concentration_spell = 'spell:web' WHERE id = $1`, q.dragon); err != nil {
			t.Fatal(err)
		}
	},
	answer: func(t *testing.T, q *quietSaveTable, window string) {
		t.Helper()
		must(q.w.master.combat.ResolveConcentrationSave(t.Context(), rq(&playv1.ResolveConcentrationSaveRequest{
			CampaignId: q.w.campaign, EncounterId: q.encounter, WindowId: window, IdempotencyKey: newKey(),
			Roll: &playv1.ResolveConcentrationSaveRequest_D20Face{D20Face: 1},
		})))
	},
}

var quietEffectDamageSave = quietDamageSave{
	kind: playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE,
	// The effect is put on the creature in both tables, so that both write the same events; in one of them it asks no save.
	setUp: func(t *testing.T, q *quietSaveTable, asks bool) {
		t.Helper()
		must(q.w.master.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
			CampaignId: q.w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey(), CatalogKey: "spell:hideous-laughter", TargetIds: []string{q.dragon},
			Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: q.dragon},
		})))
		if asks {
			return
		}
		if _, err := q.w.pool.Exec(t.Context(), `UPDATE combatant_states SET end_save_ability = NULL WHERE combatant_id = $1`, q.dragon); err != nil {
			t.Fatal(err)
		}
	},
	answer: func(t *testing.T, q *quietSaveTable, window string) {
		t.Helper()
		must(q.w.master.lasting.RollEffectSave(t.Context(), rq(&playv1.RollEffectSaveRequest{
			CampaignId: q.w.campaign, EncounterId: q.encounter, WindowId: window, IdempotencyKey: newKey(),
			Roll: &playv1.RollEffectSaveRequest_D20Face{D20Face: 1}, SecondD20Face: new(int32(1)), // the save a damage asks has advantage
		})))
	},
}

// quietDamageRun casts Fireball at a seen creature and the hidden dragon and goes on as the players do; with a save asked, the
// master then answers its window.
func quietDamageRun(t *testing.T, save quietDamageSave, asks bool) quietSaveRead {
	t.Helper()
	q := newQuietSaveTable(t, true)
	save.setUp(t, q, asks)
	out := quietSaveRead{read: map[string]string{}}
	got := q.w.hiddenOnlyEvents(func() {
		q.cast(t, &out)
		q.readAll(t)
		q.goOn(t)
		q.readAll(t)
		i := slices.IndexFunc(q.read().GetReactionWindows(), func(rw *playv1.ReactionWindow) bool { return rw.GetKind() == save.kind })
		if (i >= 0) != asks {
			t.Fatalf("a window of kind %v is open = %v, want %v", save.kind, i >= 0, asks)
		}
		if !asks {
			return
		}
		out.window = q.read().GetReactionWindows()[i]
		if !out.window.GetHoldsNothing() {
			t.Errorf("window = %v, want one that holds nothing", out.window)
		}
		out.beforeAnswer = q.reads(t)
		save.answer(t, q, out.window.GetId())
		out.afterAnswer = q.reads(t)
	})
	for name, b := range q.text {
		if name != "screen" {
			b.WriteString(strings.Join(got[name], "\n"))
		}
		out.read[name] = normalizeRead(b.String())
	}
	seen := map[string]int{}
	out.read["screen"] = readRevision.ReplaceAllStringFunc(out.read["screen"], func(r string) string {
		if _, ok := seen[r]; !ok {
			seen[r] = len(seen) + 1
		}
		return "<revision" + strconv.Itoa(seen[r]) + ">"
	})
	return out
}

func TestRN10_TheSaveADamageAsksOfAnUnseenCreature(t *testing.T) {
	for name, save := range map[string]quietDamageSave{"concentration": quietConcentrationSave, "an effect's save": quietEffectDamageSave} {
		t.Run(name, func(t *testing.T) {
			with, without := quietDamageRun(t, save, true), quietDamageRun(t, save, false)
			for who, read := range with.read {
				if read != without.read[who] {
					t.Errorf("%s reads with the save and without it:\n--- with\n%s\n--- without\n%s", who, read, without.read[who])
				}
			}
			sameReads(t, with.beforeAnswer, with.afterAnswer, "the master's answer")
		})
	}
}
