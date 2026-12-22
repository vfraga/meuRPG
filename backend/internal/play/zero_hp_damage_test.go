package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A damage on temporary hit points and hit points at 0 (SRD 5.1, "Temporary Hit Points", "Damage at 0
// Hit Points") and the concentration it threatens ("Duration": the damage taken is the whole blow,
// what the temporary hit points absorbed included). A test whose comment says "guard" fixes a rule
// that the others must not change.

// zeroHPHit is the goblin's hit on Toren, rolled while he stands and waiting for the master, after
// which the master sets his hit points and temporary hit points.
func zeroHPHit(t *testing.T, crit bool, hp, temp int32) (*armed, *playv1.Encounter, string) {
	t.Helper()
	a, e, id := actionsRestOnToren(crit)(t)
	actionsRestRolled(t, a, e, id, 4)
	a.correct(t, a.toren, func(r *playv1.AdjustCharacterVitalsRequest) {
		r.HitPointsCurrent, r.HitPointsTemporary = &hp, &temp
	})
	return a, e, id
}

// zeroHPApply applies the pending damage with the amount the master sets.
func zeroHPApply(t *testing.T, a *armed, e *playv1.Encounter, id string, amount int32) {
	t.Helper()
	if _, err := a.actionsRestApply(t, a.master, e, id, actionsRestAmount(amount)); err != nil {
		t.Fatalf("ApplyPendingDamage(%d) error = %v", amount, err)
	}
}

// deathTally is what a test expects of a character: hit points, temporary ones and the death saves.
type deathTally struct{ hp, temp, successes, failures int32 }

// wantTally checks the character's vitals and the counts of its combatant.
func wantTally(t *testing.T, a *armed, label string, want deathTally) {
	t.Helper()
	c := byLabel(t, a.get(t, a.master), label)
	v := a.vitals(t, a.toren)
	got := deathTally{v.GetHitPointsCurrent(), v.GetHitPointsTemporary(), c.GetDeathSuccesses(), c.GetDeathFailures()}
	if got != want {
		t.Errorf("%s (hit points, temporary, successes, failures) = %v, want %v", label, got, want)
	}
}

// appliedLine is the damage of the newest attack line of the log as u reads it.
func appliedLine(t *testing.T, a *armed, u *user, e *playv1.Encounter) *playv1.CombatLogDamage {
	t.Helper()
	for _, en := range logEntries(a.log(t, u, e)) {
		if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK && en.GetDamage() != nil {
			return en.GetDamage()
		}
	}
	t.Fatal("no damage line in the log")
	return nil
}

func TestZeroHPDamageGoesThroughTemporaryHitPoints(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		crit   bool
		amount int32
		want   deathTally
		added  int32
		took   int32 // what the log says the temporary hit points took
	}{
		{"absorbed in full", false, 3, deathTally{temp: 2}, 0, 3},
		{"absorbed to the last point", false, 5, deathTally{}, 0, 5},
		{"partly absorbed", false, 8, deathTally{failures: 1}, 1, 5},
		{"partly absorbed, critical", true, 8, deathTally{failures: 2}, 2, 5},
		{"absorbed in full, critical", true, 4, deathTally{temp: 1}, 0, 4},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e, id := zeroHPHit(t, c.crit, 0, 5)
			zeroHPApply(t, a, e, id, c.amount)
			wantTally(t, a, "Toren", c.want)
			line := appliedLine(t, a, a.master, e)
			if line.GetAmount() != c.amount || line.GetDeathFailuresAdded() != c.added {
				t.Errorf("the log line = amount %d, %d failures added; want %d and %d", line.GetAmount(), line.GetDeathFailuresAdded(), c.amount, c.added)
			}
			if got := line.GetTempHpAbsorbed(); got != c.took {
				t.Errorf("the log line says the temporary hit points took %d, want %d", got, c.took)
			}
		})
	}
}

// Guard: above 0 hit points the line says nothing of the temporary hit points.
func TestZeroHPGuardTheLineAboveZeroIsSilentAboutTemporaryHitPoints(t *testing.T) {
	t.Parallel()
	a, e, id := zeroHPHit(t, false, 9, 5)
	zeroHPApply(t, a, e, id, 8)
	wantTally(t, a, "Toren", deathTally{hp: 6})
	if line := appliedLine(t, a, a.master, e); line.GetAmount() != 8 || line.GetTempHpAbsorbed() != 0 {
		t.Errorf("the log line = %v, want 8 of damage and nothing of the temporary hit points", line)
	}
}

// A stable character stays stable when the temporary hit points absorb the whole blow.
func TestZeroHPAbsorbedDamageLeavesAStableCharacterStable(t *testing.T) {
	t.Parallel()
	a, e, id := zeroHPHit(t, false, 0, 5)
	a.execSQL(t, `UPDATE combatants SET death_successes = 3 WHERE id = $1`, a.id(t, "Toren"))
	zeroHPApply(t, a, e, id, 3)
	wantTally(t, a, "Toren", deathTally{temp: 2, successes: 3})
	if got := combatantState(a.get(t, a.master), "Toren"); got != playv1.CombatantState_COMBATANT_STATE_STABLE {
		t.Errorf("Toren's state = %v, want STABLE", got)
	}
}

// Guard: a damage of 0 changes nothing.
func TestZeroHPGuardDamageOfZeroChangesNothing(t *testing.T) {
	t.Parallel()
	a, e, id := zeroHPHit(t, false, 0, 5)
	zeroHPApply(t, a, e, id, 0)
	wantTally(t, a, "Toren", deathTally{temp: 5})
}

func TestZeroHPUndoGivesBackTemporaryHitPointsAndCounts(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		amount int32
		after  deathTally
	}{
		"absorbed":        {3, deathTally{temp: 2}},
		"partly absorbed": {8, deathTally{failures: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, id := zeroHPHit(t, false, 0, 5)
			a.undoes(t, name, func() {
				zeroHPApply(t, a, e, id, c.amount)
				wantTally(t, a, "Toren", c.after)
			})
			wantTally(t, a, "Toren", deathTally{temp: 5})
		})
	}
}

// ---- the concentration ----

// concentratorStruck has the Capitão hit Pensantus, who concentrates on Teia and has temp temporary
// hit points, and the master apply amount.
func concentratorStruck(t *testing.T, a *armed, temp, amount int32) *playv1.Encounter {
	t.Helper()
	e := a.castersFightNPCFirst(t)
	a.concentrate(t, "Pensantus", webSpell)
	a.setTemp(t, a.pens, temp)
	hit := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(9))
	id := hit.GetPendingDamage().GetId()
	if _, err := a.declineReaction(t, a.ana, e, id); err != nil {
		t.Fatalf("DeclineReaction() error = %v", err)
	}
	actionsRestRolled(t, a, e, id, 4)
	zeroHPApply(t, a, e, id, amount)
	return e
}

// wantPrompt checks the concentration save u reads.
func wantPrompt(t *testing.T, a *armed, u *user, taken, dc int32) {
	t.Helper()
	w := a.windowOf(t, u, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	if w == nil {
		t.Fatalf("no concentration save, want one for %d damage", taken)
	}
	if got := w.GetConcentrationSave(); got.GetDamageTaken() != taken || got.GetDc() != dc {
		t.Errorf("the save = damage %d, DC %d; want %d and %d", got.GetDamageTaken(), got.GetDc(), taken, dc)
	}
}

func TestZeroHPABlowAbsorbedInFullAsksForTheConcentration(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	concentratorStruck(t, a, 5, 4)
	wantPrompt(t, a, a.master, 4, 10)
	if got := a.vitals(t, a.pens).GetHitPointsTemporary(); got != 1 {
		t.Errorf("Pensantus has %d temporary hit points, want 1", got)
	}
}

func TestZeroHPTheConcentrationDCCountsWhatTemporaryHitPointsAbsorbed(t *testing.T) {
	t.Parallel()
	for name, on := range map[string]bool{"DCs hidden": false, "DCs shown": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newCastersAt(t, 8)
			if on {
				a.setRules(t, showSaveDC)
			}
			concentratorStruck(t, a, 10, 30)
			wantPrompt(t, a, a.master, 30, 15)
			owner := int32(0)
			if on {
				owner = 15
			}
			wantPrompt(t, a, a.ana, 30, owner)
		})
	}
}

// Guard: a damage to 0 hit points ends the concentration with no save.
func TestZeroHPGuardADamageToZeroAsksNoConcentrationSave(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	hp := a.vitals(t, a.pens).GetHitPointsCurrent()
	concentratorStruck(t, a, 3, hp+3)
	if w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE); w != nil {
		t.Errorf("a save %v waits for a character at 0 hit points", w)
	}
	if got := byLabel(t, a.get(t, a.master), "Pensantus").GetConcentrationSpell(); got != "" {
		t.Errorf("Pensantus concentrates on %q at 0 hit points", got)
	}
}

// A cast with two damage types is one source: one save, from the sum of the full damages.
func TestZeroHPACastOfTwoDamageTypesAsksFromTheFullDamage(t *testing.T) {
	t.Parallel()
	a, e := flameStrikeFixture(t)
	a.put(t, "Toren", 12, 5)
	a.concentrate(t, "Toren", webSpell)
	a.setTemp(t, a.toren, 10)
	fire, radiant := flameStrikeOn(t, a, e, "Toren")
	a.h.roller.queue(5, 5, 5, 5) // 20 fire
	a.mustDamage(t, a.master, e, fire, inAppDamage)
	a.h.roller.queue(2, 2, 2, 2) // 8 radiant
	a.mustDamage(t, a.master, e, radiant, inAppDamage)
	for _, id := range []string{fire, radiant} {
		if _, err := a.settle(t, a.master, e, id, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
	}
	wantPrompt(t, a, a.master, 28, 14)
}

// An NPC's concentration reads the full damage too.
func TestZeroHPAnNPCConcentrationDCCountsItsTemporaryHitPoints(t *testing.T) {
	t.Parallel()
	a, e := flameStrikeFixture(t)
	a.concentrate(t, "Capitão Goblin", webSpell)
	a.execSQL(t, `UPDATE combatants SET hp_temp = 30 WHERE id = $1`, a.id(t, "Capitão Goblin"))
	fire, radiant := flameStrikeOn(t, a, e, "Capitão Goblin")
	a.h.roller.queue(5, 5, 5, 5) // 20 fire
	a.mustDamage(t, a.master, e, fire, inAppDamage)
	a.h.roller.queue(2, 2, 2, 2) // 8 radiant
	last := a.mustDamage(t, a.master, e, radiant, inAppDamage)
	if got := last.GetPendingDamage().GetConcentrationDc(); got != 14 {
		t.Errorf("the radiant damage reminds a DC %d, want 14 (half of 20 + 8)", got)
	}
}

// A weapon hit on an NPC reads what its temporary hit points absorbed too.
func TestZeroHPAWeaponHitOnAnNPCCountsItsTemporaryHitPointsForConcentration(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.concentrate(t, "Capitão Goblin", webSpell)
	a.execSQL(t, `UPDATE combatants SET hp_temp = 30 WHERE id = $1`, a.id(t, "Capitão Goblin"))
	a.put(t, "Toren", 5, 4) // next to the Capitão
	e = a.passTo(t, e, "Toren")
	hit := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Capitão Goblin", d20(19))
	id := hit.GetPendingDamage().GetId()
	// A blow big enough for a DC above the floor of 10: the flat part of the damage raised to 18.
	a.execSQL(t, `UPDATE pending_damages SET dice_bonus = 18 WHERE id = $1`, id)
	res := a.mustDamage(t, a.master, e, id, typedDamage(8))
	if got := res.GetPendingDamage(); got.GetAmount() != 26 || got.GetConcentrationDc() != 13 {
		t.Errorf("the hit = amount %d, DC %d; want 26 and 13", got.GetAmount(), got.GetConcentrationDc())
	}
}

// ---- Hellish Rebuke ----

// rebukeAfterTemp has the goblin hit the tiefling, who has temp temporary hit points, for 5 damage
// and says whether Hellish Rebuke was offered.
func rebukeAfterTemp(t *testing.T, temp int32) bool {
	t.Helper()
	a, e := reactorFight(t, tieflingFighter)
	a.setTemp(t, a.pens, temp)
	hit := a.mustAttack(t, a.master, e, "Goblin", sword, "Reator", d20(15))
	a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(3))
	if _, err := a.master.combat.ApplyPendingDamage(t.Context(), connect.NewRequest(&playv1.ApplyPendingDamageRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), PendingDamageId: hit.GetPendingDamage().GetId(), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	return a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_HELLISH_REBUKE) != nil
}

// Guard: Hellish Rebuke answers only a blow that got through the temporary hit points.
func TestZeroHPGuardHellishRebukeNeedsDamageThatGotThrough(t *testing.T) {
	t.Parallel()
	if rebukeAfterTemp(t, 20) {
		t.Error("Hellish Rebuke was offered for a blow absorbed in full")
	}
	if !rebukeAfterTemp(t, 2) {
		t.Error("Hellish Rebuke was not offered for a blow that got through")
	}
}
