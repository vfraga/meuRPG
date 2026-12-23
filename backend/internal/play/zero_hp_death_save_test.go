package play

import (
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

// The death saving throw is a saving throw (SRD 5.1: exhaustion 3 gives disadvantage on saving
// throws), so it rolls with the mode the creature has, and a natural 1 or 20 is read on the die that
// counts. A test whose comment says "guard" fixes a rule that the others must not change.

const disadvantaged = playv1.RollMode_ROLL_MODE_DISADVANTAGE

// exhaustedDying is dyingToren with the given level of exhaustion.
func exhaustedDying(t *testing.T, race string, level int32) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := dyingToren(t, race)
	if _, err := a.setExhaustion(t, e, "Toren", level, 0, false); err != nil {
		t.Fatalf("SetExhaustion(%d) error = %v", level, err)
	}
	return a, e
}

func typedPair(faces ...int32) func(*playv1.RollDeathSaveRequest) {
	return func(r *playv1.RollDeathSaveRequest) { r.D20Faces = faces }
}

// wantDie checks the death save's dice, the one that counts and the dice drawn from the server.
func wantDie(t *testing.T, ds *playv1.DeathSave, faces []int32, counted int32) {
	t.Helper()
	roll := ds.GetRoll()
	if !slices.Equal(roll.GetFaces(), faces) || roll.GetCountedIndex() != counted {
		t.Errorf("the roll = faces %v, counted %d; want %v and %d", roll.GetFaces(), roll.GetCountedIndex(), faces, counted)
	}
}

func rollInApp(t *testing.T, a *armed, e *playv1.Encounter, want int, faces ...int) *playv1.RollDeathSaveResponse {
	t.Helper()
	before := a.h.roller.taken()
	a.h.roller.queue(faces...)
	res, err := a.deathSave(t, a.caio, e, "Toren", rollApp)
	if err != nil {
		t.Fatalf("RollDeathSave() error = %v", err)
	}
	if got := a.h.roller.taken() - before; got != want {
		t.Errorf("dice drawn = %d, want %d", got, want)
	}
	return res
}

func TestZeroHPADeathSaveAtExhaustionThreeCountsTheLowerDie(t *testing.T) {
	t.Parallel()
	a, e := exhaustedDying(t, "", 3)
	ds := rollInApp(t, a, e, 2, 15, 4).GetDeathSave()
	wantDie(t, ds, []int32{15, 4}, 1)
	if ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_FAILURE || ds.GetMode() != disadvantaged {
		t.Errorf("the save = %v, mode %v; want a failure with disadvantage", ds.GetOutcome(), ds.GetMode())
	}
}

// Guard: at exhaustion 2 the save rolls one d20.
func TestZeroHPGuardADeathSaveAtExhaustionTwoRollsOneDie(t *testing.T) {
	t.Parallel()
	a, e := exhaustedDying(t, "", 2)
	ds := rollInApp(t, a, e, 1, 15).GetDeathSave()
	if ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_SUCCESS {
		t.Errorf("the save = %v, want a success of the 15", ds)
	}
}

// The natural 20 and 1 are read on the die that counts.
func TestZeroHPTheNaturalDieIsTheCountedOne(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		faces   []int
		outcome playv1.DeathSaveOutcome
	}{
		"a 20 that does not count":    {[]int{20, 3}, playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_FAILURE},
		"a 1 that counts, after a 15": {[]int{15, 1}, playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_CRITICAL_FAILURE},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := exhaustedDying(t, "", 3)
			ds := rollInApp(t, a, e, 2, c.faces...).GetDeathSave()
			if ds.GetOutcome() != c.outcome {
				t.Errorf("outcome = %v, want %v", ds.GetOutcome(), c.outcome)
			}
			if got := a.vitals(t, a.toren).GetHitPointsCurrent(); got != 0 {
				t.Errorf("Toren has %d hit points, want 0", got)
			}
		})
	}
}

func TestZeroHPTypedDiceOfADeathSave(t *testing.T) {
	t.Parallel()
	a, e := exhaustedDying(t, "", 3)
	res, err := a.deathSave(t, a.caio, e, "Toren", typedPair(15, 4))
	if err != nil {
		t.Fatalf("RollDeathSave() error = %v", err)
	}
	ds := res.GetDeathSave()
	wantDie(t, ds, []int32{15, 4}, 1)
	if ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_FAILURE || !ds.GetRoll().GetPhysical() {
		t.Errorf("the save = %v, want a typed failure", ds)
	}
}

// One typed face in d20_faces serves a normal roll.
func TestZeroHPOneTypedFaceOfANormalDeathSave(t *testing.T) {
	t.Parallel()
	a, e := dyingToren(t, "")
	res, err := a.deathSave(t, a.caio, e, "Toren", typedPair(11))
	if err != nil {
		t.Fatalf("RollDeathSave() error = %v", err)
	}
	if got := res.GetDeathSave().GetOutcome(); got != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_SUCCESS {
		t.Errorf("outcome = %v, want a success", got)
	}
}

// wantBadFaces checks that the call is refused as invalid and nothing is rolled or written.
func wantBadFaces(t *testing.T, a *armed, e *playv1.Encounter, roll func(*playv1.RollDeathSaveRequest)) {
	t.Helper()
	before, taken := a.snapshot(t), a.h.roller.taken()
	_, err := a.deathSave(t, a.caio, e, "Toren", roll)
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("error = %v, want invalid_argument", err)
	}
	if a.snapshot(t) != before || a.h.roller.taken() != taken {
		t.Error("the refused roll changed the fight or drew a die")
	}
}

func TestZeroHPOneTypedFaceIsRefusedWithDisadvantage(t *testing.T) {
	t.Parallel()
	a, e := exhaustedDying(t, "", 3)
	wantBadFaces(t, a, e, deathFace(15))
}

// Guard: a wrong number of typed faces is refused.
func TestZeroHPGuardAWrongNumberOfTypedFacesIsRefused(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		level int32
		faces []int32
	}{"one in the list with disadvantage": {3, []int32{15}}, "two on a normal roll": {2, []int32{15, 4}}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := exhaustedDying(t, "", c.level)
			wantBadFaces(t, a, e, typedPair(c.faces...))
		})
	}
}

// A halfling's Lucky asks about the 1 that counts, and the answer keeps the other die: the 1 rolled
// again to 18 leaves the 5 to count.
func TestZeroHPLuckyAsksAboutTheCountedOne(t *testing.T) {
	t.Parallel()
	a, e := exhaustedDying(t, "race:halfling", 3)
	res := rollInApp(t, a, e, 2, 5, 1)
	if res.GetHeldRollOffer().GetLucky() == nil {
		t.Fatalf("RollDeathSave() = %v, want Lucky's question", res)
	}
	out, err := a.answerHeldRoll(t, a.caio, res.GetHeldRollOffer().GetHoldId(), luckyAnswer(18))
	if err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	if ds := out.GetDeathSave().GetDeathSave(); ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_FAILURE || ds.GetFailures() != 1 {
		t.Errorf("the save = %v, want a failure of the 5", ds)
	}
}

// The Bardic die adds to the die that counts of the pair.
func TestZeroHPABardicDieAddsToTheCountedDie(t *testing.T) {
	t.Parallel()
	a, e := exhaustedDying(t, "", 3)
	a.giveCombatantDie(t, "Toren", e)
	res := rollInApp(t, a, e, 2, 9, 4)
	if res.GetHeldRollOffer().GetDie() == nil {
		t.Fatalf("RollDeathSave() = %v, want the die's question", res)
	}
	a.h.roller.queue(3)
	out, err := a.answerHeldRoll(t, a.caio, res.GetHeldRollOffer().GetHoldId(), dieAnswer(true))
	if err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	if ds := out.GetDeathSave().GetDeathSave(); ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_FAILURE || ds.GetRoll().GetTotal() != 7 {
		t.Errorf("the save = %v, want a failure of 4 + the die 3", ds)
	}
}

// Guard: the death save has no ability, so what gives disadvantage on Dexterity saves alone does not
// reach it.
func TestZeroHPGuardARestrainedCharactersDeathSaveRollsOneDie(t *testing.T) {
	t.Parallel()
	a, e := dyingToren(t, "")
	a.setConditions(t, e, "Toren", "condition:restrained")
	ds := rollInApp(t, a, e, 1, 15).GetDeathSave()
	if ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_SUCCESS {
		t.Errorf("the save = %v, want a success of the 15", ds)
	}
}

// ---- who reads the mode ----

// wantExhaustionMode checks the mode and sources a viewer reads: with them, disadvantage and the
// exhaustion; without them, nothing.
func wantExhaustionMode(t *testing.T, who string, mode playv1.RollMode, sources []*playv1.AdvantageSource, reads bool) {
	t.Helper()
	if !reads {
		if mode != playv1.RollMode_ROLL_MODE_UNSPECIFIED || len(sources) != 0 {
			t.Errorf("%s reads mode %v and sources %v, want none", who, mode, sources)
		}
		return
	}
	has := slices.ContainsFunc(sources, func(s *playv1.AdvantageSource) bool {
		return s.GetKind() == playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_EXHAUSTION_SAVE
	})
	if mode != disadvantaged || !has {
		t.Errorf("%s reads mode %v and sources %v, want disadvantage from the exhaustion", who, mode, sources)
	}
}

func deathSaveLine(t *testing.T, a *armed, u *user, e *playv1.Encounter) *playv1.CombatLogDeathSave {
	t.Helper()
	for _, en := range logEntries(a.log(t, u, e)) {
		if en.GetDeathSave() != nil {
			return en.GetDeathSave()
		}
	}
	return nil
}

// saveReaders are the three who read a death save, and whether each reads its mode.
func saveReaders(a *armed) map[string]struct {
	u     *user
	reads bool
} {
	return map[string]struct {
		u     *user
		reads bool
	}{"the master": {a.master, true}, "Toren's player": {a.caio, true}, "another player": {a.ana, false}}
}

func TestZeroHPWhoReadsTheModeOfADeathSave(t *testing.T) {
	t.Parallel()
	for name, hidden := range map[string]bool{"death saves hidden": true, "death saves shown": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := exhaustedDying(t, "", 3)
			if hidden {
				a.setRules(t, func(r *campaignsv1.TableRules) {
					r.DeathSaves = campaignsv1.DeathSaveVisibility_DEATH_SAVE_VISIBILITY_OWNER_AND_MASTER
				})
			}
			for who, v := range saveReaders(a) {
				c := byLabel(t, a.get(t, v.u), "Toren")
				wantExhaustionMode(t, who+" before the roll", c.GetDeathSaveMode(), c.GetDeathSaveSources(), v.reads)
			}
			ds := rollInApp(t, a, e, 2, 15, 4).GetDeathSave()
			wantExhaustionMode(t, "Toren's player in the answer", ds.GetMode(), ds.GetSources(), true)
			for who, v := range saveReaders(a) {
				line := deathSaveLine(t, a, v.u, e)
				wantExhaustionMode(t, who+" in the log", line.GetMode(), line.GetSources(), v.reads)
			}
		})
	}
}

// ---- the dice drawn say how a held save rolled ----

// heldDeathSaveAcross rolls a death save at one level of exhaustion with a Bardic die held, changes the level while the
// question waits, and answers with the die (a 3).
func heldDeathSaveAcross(t *testing.T, from, to int32, dice ...int) *playv1.DeathSave {
	t.Helper()
	a, e := exhaustedDying(t, "", from)
	a.giveCombatantDie(t, "Toren", e)
	res := rollInApp(t, a, e, len(dice), dice...)
	if res.GetHeldRollOffer().GetDie() == nil {
		t.Fatalf("RollDeathSave() = %v, want the die's question", res)
	}
	if _, err := a.setExhaustion(t, e, "Toren", to, from, false); err != nil {
		t.Fatalf("SetExhaustion(%d) error = %v", to, err)
	}
	a.h.roller.queue(3)
	out, err := a.answerHeldRoll(t, a.caio, res.GetHeldRollOffer().GetHoldId(), dieAnswer(true))
	if err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
	return out.GetDeathSave().GetDeathSave()
}

func TestZeroHPAHeldDeathSaveOfOneDieStaysANormalRoll(t *testing.T) {
	t.Parallel()
	ds := heldDeathSaveAcross(t, 2, 3, 15)
	wantDie(t, ds, []int32{15}, 0)
	if ds.GetMode() != playv1.RollMode_ROLL_MODE_NORMAL || len(ds.GetSources()) != 0 || ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_SUCCESS {
		t.Errorf("the save = %v, want a normal success of the 15 with no source", ds)
	}
}

func TestZeroHPAHeldDeathSaveOfTwoDiceKeepsCountingTheLower(t *testing.T) {
	t.Parallel()
	ds := heldDeathSaveAcross(t, 3, 2, 9, 4)
	wantDie(t, ds, []int32{9, 4}, 1)
	if ds.GetMode() != disadvantaged || ds.GetRoll().GetTotal() != 7 || ds.GetOutcome() != playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_FAILURE {
		t.Errorf("the save = %v, want a failure of 4 + the die 3 with disadvantage", ds)
	}
}

// ---- the sun ----

// sunWeakRoster gives one character the Sunlight Weakness trait.
type sunWeakRoster struct {
	CombatRoster
	characterID string
}

func (r sunWeakRoster) CombatSheet(ctx context.Context, tx pgx.Tx, campaignID, characterID string) (link.Sheet, error) {
	sheet, err := r.CombatRoster.CombatSheet(ctx, tx, campaignID, characterID)
	sheet.Traits.SunlightWeakness = sheet.Traits.SunlightWeakness || characterID == r.characterID
	return sheet, err
}

func TestZeroHPADeathSaveInTheSunWithSunlightWeaknessRollsWithDisadvantage(t *testing.T) {
	t.Parallel()
	a, e := dyingToren(t, "")
	a.h.svc.roster = sunWeakRoster{CombatRoster: a.h.svc.roster, characterID: a.toren.GetId()}
	a.mustSunlight(t, e, onSun)
	for who, want := range map[string]struct {
		u    *user
		text string
	}{"the master": {a.master, "Luz do sol (Fraqueza à Luz do Sol)"}, "Toren's player": {a.caio, "Outra fonte: desvantagem"}} {
		c := byLabel(t, a.get(t, want.u), "Toren")
		if got := c.GetDeathSaveSources(); c.GetDeathSaveMode() != disadvantaged || len(got) != 1 || got[0].GetTextPt() != want.text {
			t.Errorf("%s reads mode %v and sources %v, want disadvantage from %q", who, c.GetDeathSaveMode(), got, want.text)
		}
	}
	ds := rollInApp(t, a, e, 2, 15, 4).GetDeathSave()
	wantDie(t, ds, []int32{15, 4}, 1)
	if got := ds.GetSources(); ds.GetMode() != disadvantaged || len(got) != 1 || got[0].GetTextPt() != "Outra fonte: desvantagem" {
		t.Errorf("the player reads %v, want disadvantage from another source", ds)
	}
	if line := deathSaveLine(t, a, a.master, e); len(line.GetSources()) != 1 || line.GetSources()[0].GetTextPt() != "Luz do sol (Fraqueza à Luz do Sol)" {
		t.Errorf("the master reads %v, want the sun by its name", line)
	}
}
