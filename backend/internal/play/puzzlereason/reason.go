// Package puzzlereason says which reason of the API an error of rules/puzzle is, over plain values.
package puzzlereason

import (
	"errors"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/puzzle"
)

// Of is the reason the app reads for err, and false when err is not one of rules/puzzle's refusals.
func Of(err error) (playv1.PuzzleInvalidReason, bool) {
	switch {
	case errors.Is(err, puzzle.ErrSize):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_SIZE, true
	case errors.Is(err, puzzle.ErrSymbols):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_SYMBOLS, true
	case errors.Is(err, puzzle.ErrLinks):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_LINKS, true
	case errors.Is(err, puzzle.ErrSolved):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_START_SOLVED, true
	case errors.Is(err, puzzle.ErrUnsolvable):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_UNSOLVABLE, true
	case errors.Is(err, puzzle.ErrMove):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_MOVE, true
	case errors.Is(err, puzzle.ErrAnswers):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_ANSWERS, true
	case errors.Is(err, puzzle.ErrCipher):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_CIPHER, true
	case errors.Is(err, puzzle.ErrSequence):
		return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_SYMBOLS, true
	}
	return playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_UNSPECIFIED, false
}
