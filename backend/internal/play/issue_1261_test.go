package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1261: the master's stat block action past the distance its text gives is warned. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

const ruleActionRange = playv1.MasterRule_MASTER_RULE_ACTION_RANGE

// creatureOnMap puts a creature named name, on turn, at (1,5) of a map of 30 columns, and Brisa on column toCol of the same row.
func creatureOnMap(t *testing.T, key, name string, toCol int32) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newCastingParty(t)
	a.useFlatMap(t, 30)
	e := a.monsterSetup(t, false)
	a.h.roller.queue(20)
	a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = key, 1, name, new(false)
	})
	e = a.begin(t, a.get(t, a.master))
	a.stand(t, map[string][2]int32{name: {1, 5}, "Brisa": {toCol, 5}, "Toren": {3, 4}, "Pensantus": {3, 8}, "Goblin": {3, 2}})
	e = a.passTo(t, e, name)
	return a, e
}

func TestIssue1261_AGlarePastItsDistanceIsWarned(t *testing.T) {
	t.Parallel()
	a, e := creatureOnMap(t, "monster:mummy", "Guardião", 21) // 100 ft
	a.statesWarning(t, warned{
		actor: "Guardião", call: a.creatureCall(t, e, "Guardião", mummyGlare, "Brisa"),
		breaks: []*playv1.MasterRuleBreak{brk(ruleActionRange, 40, a.id(t, "Brisa"))}, kept: a.masterLines(e),
	})
}

// glareTargets are the candidates of Dreadful Glare that u reads for the combatant, by combatant ID.
func (a *armed) glareTargets(t *testing.T, u *user, e *playv1.Encounter, label string) map[string]*playv1.TargetInReach {
	t.Helper()
	out := map[string]*playv1.TargetInReach{}
	for _, c := range a.mustOptions(t, u, e, label).GetCreatureActionTargets() {
		if c.GetActionKey() != mummyGlare {
			continue
		}
		for _, tg := range c.GetTargets() {
			out[tg.GetCombatantId()] = tg
		}
	}
	return out
}

func TestIssue1261_TheMastersCandidatesMarkTheCreaturePastTheDistanceTooFar(t *testing.T) {
	t.Parallel()
	a, e := creatureOnMap(t, "monster:mummy", "Guardião", 21) // Brisa at 100 ft, Toren at 10 ft
	got := a.glareTargets(t, a.master, e, "Guardião")
	if far := got[a.id(t, "Brisa")]; !far.GetTooFar() || far.GetDistanceFt() != 100 {
		t.Errorf("the master's Brisa = %v, want too far at 100 ft", far)
	}
	if near, ok := got[a.id(t, "Toren")]; !ok || near.GetTooFar() {
		t.Errorf("the master's Toren = %v, want listed and within reach of the glare", near)
	}
}

func TestIssue1261_APlayerReadsNoCandidatesOfAStatBlockAction(t *testing.T) {
	t.Parallel()
	a, e := creatureOnMap(t, "monster:mummy", "Guardião", 21)
	if got := a.mustOptions(t, a.bia, e, "Brisa").GetCreatureActionTargets(); len(got) != 0 {
		t.Errorf("a player reads the candidates %v, want none", got)
	}
}

func TestIssue1261_AGlareAtItsDistanceGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := creatureOnMap(t, "monster:mummy", "Guardião", 13) // 60 ft
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Brisa"})
}

func TestIssue1261_WithoutAMapAGlareGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := multiattackFight(t, "monster:mummy", "Guardião")
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Brisa"})
}

func TestIssue1261_FrightfulPresenceTakesTheCreaturesInItsRadius(t *testing.T) {
	t.Parallel()
	a, e := creatureOnMap(t, "monster:adult-red-dragon", "Draco", 21)
	a.h.roller.queue(20, 20, 20, 20)
	res := a.mustUseAction(t, a.master, e, "Draco", frightful, nil)
	if hitOn(res, a.id(t, "Brisa")) == nil {
		t.Errorf("Frightful Presence = %v, want Brisa inside 120 ft", res.GetResult().GetTargets())
	}
}

func TestIssue1261_AnActionWithNoDistanceTakesAnyTargetWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := creatureOnMap(t, "monster:succubus-incubus", "Sombra", 21)
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Sombra", "monster:succubus-incubus#draining-kiss", []string{"Brisa"})
}

func TestIssue1261_ASpentActionPastTheDistanceIsOneWarning(t *testing.T) {
	t.Parallel()
	a, e := creatureOnMap(t, "monster:mummy", "Guardião", 21) // Brisa at 100 ft, Toren at 10 ft
	a.h.roller.queue(20)
	a.mustUseAction(t, a.master, e, "Guardião", mummyGlare, []string{"Toren"})
	if got := a.glareTargets(t, a.master, e, "Guardião"); len(got) == 0 {
		t.Error("the master reads no candidates with the action spent, want them")
	}
	a.statesWarning(t, warned{
		actor: "Guardião", call: a.creatureCall(t, e, "Guardião", mummyGlare, "Brisa"),
		breaks: []*playv1.MasterRuleBreak{brk(ruleActionRange, 40, a.id(t, "Brisa")), brk(ruleActionUsed, 0, "")}, kept: a.masterLines(e),
	})
}

func TestIssue1261_OneOfTwoTargetsPastTheDistanceIsNamedAlone(t *testing.T) {
	t.Parallel()
	a, e := creatureOnMap(t, "monster:stone-golem", "Guardião", 21) // Slow: 10 ft
	a.statesWarning(t, warned{
		actor: "Guardião", call: a.creatureCall(t, e, "Guardião", "monster:stone-golem#slow", "Toren", "Brisa"),
		breaks: []*playv1.MasterRuleBreak{brk(ruleActionRange, 85, a.id(t, "Brisa"))}, kept: a.masterLines(e),
	})
}
