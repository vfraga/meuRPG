package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A big creature reaches from the whole of its space: the thrown figure, the Help on an attack and the distance a hold
// is taken at all measure from its nearest square. These tests need the database (MEURPG_TEST_DATABASE_URL).

// besideTheBody puts Brisa next to the far side of a creature with 2 x 2 squares at {10, 5}: two squares from its
// first one, 5 ft from its space.
func (a *armed) besideTheBody(t *testing.T, who string) {
	t.Helper()
	a.execSQL(t, `UPDATE combatants SET size = 'large' WHERE id = $1`, a.id(t, who))
	a.put(t, "Brisa", 12, 5)
}

func TestSpaceFigure_ATargetBesideTheBodyIsNotThrownAt(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, false, "monster:bugbear", false)
	a.besideTheBody(t, who)
	key := a.keyOfLine(t, e, who, bugbearJavelin, "Azagaia")
	thrown := map[string]bool{}
	for _, l := range a.mustOptions(t, a.master, a.get(t, a.master), who).GetAttackTargets() {
		if l.GetAttackKey() != key {
			continue
		}
		for _, target := range l.GetTargets() {
			thrown[target.GetCombatantId()] = target.GetThrownFigure()
		}
	}
	if beside, listed := thrown[a.id(t, "Brisa")]; !listed || beside {
		t.Errorf("the target beside the body: listed %v, thrown %v, want listed and not thrown", listed, beside)
	}
	if !thrown[a.id(t, "Toren")] {
		t.Error("the target 10 ft away is not marked as thrown")
	}
	pending := a.hitFor(t, a.master, e, who, key, "Brisa")
	if pending.GetDiceCount() != 2 || pending.GetFigure() == figureThrown {
		t.Errorf("the javelin beside the body = %v, want its melee dice", pending)
	}
}

func TestSpaceHelp_ABigCreatureHelpsAgainstATargetBesideItsBody(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, false, "monster:bugbear", false)
	a.besideTheBody(t, who)
	c := &cx{armed: a, hob: who, e: e}
	helpAgainst := func(target string) error {
		_, err := c.help(t, a.master, who, func(r *playv1.HelpRequest) {
			r.Kind, r.AllyId, r.TargetId = playv1.HelpKind_HELP_KIND_ATTACK, c.id(t, "Goblin"), c.id(t, target)
		})
		return err
	}
	wantMasterWarned(t, "a Help 10 ft away", helpAgainst("Toren"), &playv1.MasterRuleBreak{Rule: ruleReach, MissingFt: 5, TargetId: a.id(t, "Toren")})
	if err := helpAgainst("Brisa"); err != nil {
		t.Errorf("a Help beside the body error = %v, want no warning", err)
	}
}

func TestSpaceHold_IsTakenAtTheDistanceFromTheBody(t *testing.T) {
	t.Parallel()
	a, e, who := creatureFight(t, false, "monster:rug-of-smothering", false)
	a.besideTheBody(t, who)
	a.mustAttack(t, a.master, e, who, rugSmother, "Brisa", d20(19))
	offers := a.creatureOffers(t)
	if len(offers) != 1 {
		t.Fatalf("offers = %v, want the smother's", offers)
	}
	if _, err := a.useRider(t, a.master, e, offers[0].GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY); err != nil {
		t.Fatalf("UseHitRider(apply) error = %v", err)
	}
	var taken int32
	if err := a.h.pool.QueryRow(t.Context(), `SELECT taken_ft FROM combat_holds WHERE grappled_id = $1`, a.id(t, "Brisa")).Scan(&taken); err != nil {
		t.Fatalf("read the hold: %v", err)
	}
	if taken != 0 {
		t.Errorf("taken_ft = %d, want 0: the target is within the reach of the body", taken)
	}
}
