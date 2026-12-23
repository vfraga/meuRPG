// Package deathsave holds what the play module knows about a death saving throw that needs no store,
// no transport and no Service (RN-03): the outcomes as an event keeps them and as the API spells them,
// and what a d20 does to the save. The counts are package combat's.
package deathsave

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The faces that decide by themselves (SRD 5.1, "Death Saving Throws").
const (
	naturalOne    = 1
	naturalTwenty = 20
)

// The death save outcomes as an event keeps them.
const (
	Success  = "success"
	Failure  = "failure"
	Critical = "critical_failure"
	Revived  = "revived"
)

// ToProto is each outcome as the API spells it.
var ToProto = map[string]playv1.DeathSaveOutcome{
	Success:  playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_SUCCESS,
	Failure:  playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_FAILURE,
	Critical: playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_CRITICAL_FAILURE,
	Revived:  playv1.DeathSaveOutcome_DEATH_SAVE_OUTCOME_REVIVED,
}

// OutcomeOf names what a d20 does to a death save.
func OutcomeOf(face, bonus int) string {
	switch {
	case face == naturalTwenty:
		return Revived
	case face == naturalOne:
		return Critical
	case face+bonus >= combat.DeathSaveDC:
		return Success
	}
	return Failure
}

// Settle is what a d20 does to the counts and how the event names it. For a creature that cannot regain hit points
// (regainsNothing) a natural 20 brings nobody back: it is one success.
func Settle(face, bonus, successes, failures int, noHealing bool) (combat.DeathSaveResult, string) {
	if noHealing && face == naturalTwenty {
		face--
	}
	return combat.DeathSaveWith(face, bonus, successes, failures), OutcomeOf(face, bonus)
}

// Failed says the outcome of a death save is a failure the hook answers (a natural 1 included).
func Failed(outcome string) bool {
	return outcome == Failure || outcome == Critical
}

// RolledMode is what a death save says about how it rolled, from the d20s drawn and the circumstances read when it is
// written: one die is a normal roll with no sources; two dice take the circumstances while they roll two dice, and
// otherwise the pair's own mode (combat.ModeOfPair) with no source.
func RolledMode(faces []int, counted int, now []combat.Source) (combat.RollMode, []combat.Source) {
	if len(faces) < combat.ModeAdvantage.Dice() {
		return combat.ModeNormal, nil
	}
	if mode := combat.Resolve(now); mode.Dice() == len(faces) {
		return mode, now
	}
	return combat.ModeOfPair(faces, counted), nil
}
