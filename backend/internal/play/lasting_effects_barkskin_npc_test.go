package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// An NPC as the bearer: a basic Goblin (armor class 12) and a Noble (15, with Parry +2).

const (
	nobleKey = "monster:noble"
	noble    = "Nobre"
)

// Toren has +6: a d20 of 9 totals 15, of 10 totals 16.
func TestBarkskinOnAnNPC(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	e := a.castersFight(t, 1)
	a.put(t, "Goblin", 6, 6) // beside Brisa and Toren
	e = a.passTo(t, e, "Brisa")
	seen := a.withoutLabels(t, a.ana, "Goblin")
	e = a.barkskin(t, e, "Goblin")
	wantBarkCard(t, a.mustBark(t, "Goblin"))
	a.wantFloorOn(t, a.master, "the master", "Goblin", barkFloor)
	a.wantOnlyTheLabel(t, a.ana, "Pensantus's player", "Goblin", seen)
	a.wantOnlyTheLabel(t, a.bia, "the caster's player", "Goblin", nil)
	e = a.passTo(t, e, "Toren")
	miss := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(9))
	if got := miss.GetRoll().GetOutcome(); got != playv1.AttackOutcome_ATTACK_OUTCOME_MISS {
		t.Errorf("a total of 15 on the Goblin: outcome = %v, want a miss", got)
	}
	landed := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", d20(10))
	if got := landed.GetRoll().GetOutcome(); got != playv1.AttackOutcome_ATTACK_OUTCOME_HIT {
		t.Errorf("a total of 16 on the Goblin: outcome = %v, want a hit", got)
	}
}

// nobleFight is Toren's turn beside a Noble with Barkskin.
func nobleFight(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := monsterFightOn(t, newBarkers(t), nobleKey, noble)
	a.put(t, "Brisa", 7, 6) // beside the Noble
	e = a.barkskin(t, e, noble)
	a.mustBark(t, noble)
	e = a.passTo(t, e, "Toren")
	return a, e
}

// Parry over the floor gives the larger of 16 and 15 + 2 = 17, never 18.
func TestParryOverBarkskin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name           string
		face           int32
		hits, parrying bool
	}{
		{"15 misses the floor and spends nothing", 9, false, false},
		{"16 is parried", 10, false, true},
		{"17 lands past the Parry", 11, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := nobleFight(t)
			res := a.mustAttack(t, a.caio, e, "Toren", battleaxe, noble, d20(tc.face))
			if hits := res.GetRoll().GetOutcome() == playv1.AttackOutcome_ATTACK_OUTCOME_HIT; hits != tc.hits {
				t.Errorf("outcome = %v, want a hit: %v", res.GetRoll().GetOutcome(), tc.hits)
			}
			if got := a.reactionUsedBy(t, noble); got != tc.parrying {
				t.Errorf("the Noble's reaction spent = %v, want %v", got, tc.parrying)
			}
		})
	}
}

func TestTheParryPromptOverBarkskinTellsTheArmorClassTruly(t *testing.T) {
	t.Parallel()
	a, e := nobleFight(t)
	a.setParryAsk(t, e, noble, true)
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, noble, d20(10))
	w := a.windowOf(t, a.master, parryKind)
	if w == nil {
		t.Fatal("a total of 16 offers no Parry")
	}
	if got := w.GetTrigger().GetTargetArmorClass(); got != barkFloor {
		t.Errorf("the hit was compared with %d, want %d", got, barkFloor)
	}
	if got := w.GetParry().GetArmorClassWithParry(); got != 17 {
		t.Errorf("armor_class_with_parry = %d, want 17", got)
	}
}
