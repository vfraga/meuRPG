package play

import (
	"time"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/puzzlekinds"
	"github.com/PuraFome/meuRPG/backend/internal/rules/puzzle"
)

// The kinds of puzzle are in play/puzzlekinds; here is what the sequence reads of a run.

// ofKind is the puzzle as its kind reads it.
func (d puzzleDef) ofKind() puzzlekinds.Def {
	return puzzlekinds.Def{Config: d.config, Solution: d.solution}
}

// ofKind is what the master wrote, as the kind checks it.
func (in puzzleInput) ofKind() puzzlekinds.Input {
	return puzzlekinds.Input{Config: in.config, Solution: in.solution, Start: in.start}
}

// sequenceGate: a sequence is struck only after the master has played it, and not while it
// plays: what the players repeat is what they watched.
func sequenceGate(d puzzleDef, run playdb.PuzzleRun, now time.Time) error {
	if run.Plays == 0 {
		return puzzleBlocked(playv1.PuzzleBlockedReason_PUZZLE_BLOCKED_REASON_SEQUENCE_NOT_PLAYED, "the master has not played the sequence yet")
	}
	if playing, _ := sequencePlaying(d, run, now); playing {
		return puzzleBlocked(playv1.PuzzleBlockedReason_PUZZLE_BLOCKED_REASON_SEQUENCE_PLAYING, "the sequence is being played")
	}
	return nil
}

// sequencePlaying says whether a play is running at now, and how many steps it has
// revealed (the first at once) and how long until the next change.
func sequencePlaying(d puzzleDef, run playdb.PuzzleRun, now time.Time) (bool, sequenceReveal) {
	n := len(d.solution.GetSequence().GetSteps())
	if run.PlayStartedAt == nil || n == 0 {
		return false, sequenceReveal{}
	}
	shown, playing, next := puzzle.SequencePlayback(n, now.Sub(*run.PlayStartedAt))
	return playing, sequenceReveal{shown: shown, next: next}
}

// sequenceReveal is how far a play has gone.
type sequenceReveal struct {
	shown int
	next  time.Duration
}
