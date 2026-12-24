// Package puzzlekinds is the kinds of puzzle over plain values: how each checks what the master wrote, starts, moves, is
// solved, and its fewest moves.
package puzzlekinds

import (
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"strings"
	"unicode/utf8"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/puzzlereason"
	"github.com/PuraFome/meuRPG/backend/internal/rules/puzzle"
)

// A Kind is everything the service needs to know about one kind of puzzle:
// how to check what the master wrote, how to start it, what a move does, when it is
// solved and what the fewest moves are. The rest of the service (storage, runs,
// idempotency, "Ao resolver", the hints, who sees what) never looks inside a kind.
// The riddle, the sequence and the cipher are three more types here and
// three more cases in Of and ByStored: what makes them different from the
// first three is only that a move can be wrong (judges), which the rest of the service
// handles for all kinds at once ("Ao errar").
type Kind interface {
	// ID is the kind as the API names it.
	ID() playv1.PuzzleKind
	// Stored is the kind as puzzles.kind keeps it.
	Stored() string
	// Generates says whether the start is drawn from a seed (lights, pillars) or is
	// the master's choice (the lock).
	Generates() bool
	// Build checks what the master wrote and returns its stored forms: the start is
	// drawn from seed when the kind generates it, and taken from in.Start otherwise.
	Build(in Input, seed int64) (Built, error)
	// Generate draws a start for the seed from a built puzzle (never for a kind that
	// does not generate).
	Generate(d Def, seed int64) (*playv1.PuzzleState, error)
	// Judges says whether a move of this kind can be wrong (an answer, a bell). The
	// lights, the lock and the pillars cannot: whatever a player does is a move toward
	// the solution or away from it, never a mistake. A trap and the attempts of "Ao
	// errar" only make sense for a kind that judges.
	Judges() bool
	// Move applies a move to the state and returns the new state, what changed (the
	// indices of the cells, wheels or pillars) and, for a kind that judges, whether the
	// Move was wrong. It is a pure function of the two: for the kinds that move
	// relatively, a replay in any order gives the same state.
	Move(d Def, state *playv1.PuzzleState, mv *playv1.PuzzleMove) (Outcome, error)
	// Solved says whether the state is the solution.
	Solved(d Def, state *playv1.PuzzleState) (bool, error)
	// Minimum is the fewest moves from the state, and one way to make them.
	Minimum(d Def, state *playv1.PuzzleState) (*playv1.PuzzleMinimum, error)
	// PlayerConfig is the config as a player may read it.
	PlayerConfig(cfg *playv1.PuzzleConfig) *playv1.PuzzleConfig
	// Symbols are the faces of the wheels or the pillars, in turning order.
	Symbols(cfg *playv1.PuzzleConfig) []*playv1.PuzzleSymbol
}

// Outcome is what a move did: the state it left, what changed in it, and, for a
// kind that judges, whether it was wrong and, for the sequence, which step it was for
// (from 1).
type Outcome struct {
	State   *playv1.PuzzleState
	Changed []int32
	Wrong   bool
	Step    int32
	// Solved is set by a kind whose answer is judged on the move itself, not left in the
	// state (the riddle and the cipher: a right answer solves it, and the State has
	// nowhere to say so). The other kinds are Solved when solved(state) says so.
	Solved bool
}

// Def is a puzzle as its kind reads it.
type Def struct {
	Config   *playv1.PuzzleConfig
	Solution *playv1.PuzzleSolution
}

// Input is what the master wrote of a puzzle, as its kind checks it.
type Input struct {
	Config   *playv1.PuzzleConfig
	Solution *playv1.PuzzleSolution
	Start    *playv1.PuzzleState
}

// RefusalError is what the master or a player wrote wrong: the reason and the request field, never its value.
// The service answers it as PuzzleService's invalid_argument.
type RefusalError struct {
	Reason     playv1.PuzzleInvalidReason
	Field, Msg string
}

func (r *RefusalError) Error() string { return r.Msg }

func invalid(reason playv1.PuzzleInvalidReason, field, msg string) error {
	return &RefusalError{Reason: reason, Field: field, Msg: msg}
}

func clamp(n, lo, hi int) int32 { return conv.Int32(min(max(n, lo), hi)) }

// CheckedText trims the text and checks its length in characters.
func CheckedText(raw string, lo, hi int, reason playv1.PuzzleInvalidReason, field string) (string, error) {
	text := strings.TrimSpace(raw)
	if n := utf8.RuneCountInString(text); n < lo || n > hi {
		return "", invalid(reason, field, fmt.Sprintf("%s must have %d to %d characters", field, lo, hi))
	}
	return text, nil
}

// Built is a puzzle's stored forms, checked.
type Built struct {
	Config   *playv1.PuzzleConfig
	Solution *playv1.PuzzleSolution
	Start    *playv1.PuzzleState
	Seed     int64
	// What every kind has the same (set by buildPuzzle, never by a kind): the hint
	// check, the split information and "Ao errar", checked.
	HintCheck *playv1.PuzzleHintCheck
	Parts     []*playv1.PuzzlePart
	OnWrong   *playv1.PuzzleOnWrong
}

// Of finds the kind of a config, nil for a config with none or one this server
// does not know.
func Of(cfg *playv1.PuzzleConfig) Kind {
	switch cfg.GetKind().(type) {
	case *playv1.PuzzleConfig_Lights:
		return lights{}
	case *playv1.PuzzleConfig_Lock:
		return lock{}
	case *playv1.PuzzleConfig_Pillars:
		return pillars{}
	case *playv1.PuzzleConfig_Riddle:
		return riddle{}
	case *playv1.PuzzleConfig_Sequence:
		return sequence{}
	case *playv1.PuzzleConfig_Cipher:
		return cipher{}
	}
	return nil
}

// allKinds is every kind, for finding one by its stored name.
var allKinds = []Kind{lights{}, lock{}, pillars{}, riddle{}, sequence{}, cipher{}}

// ByStored finds a kind by its stored name.
func ByStored(stored string) Kind {
	for _, k := range allKinds {
		if k.Stored() == stored {
			return k
		}
	}
	return nil
}

// RulesError turns an error of package rules/puzzle into the typed refusal the app
// reads. field is the request field to blame.
func RulesError(err error, field string) error {
	reason, ok := puzzlereason.Of(err)
	if !ok {
		return err
	}
	return invalid(reason, field, err.Error())
}

func wrongKind(field string) error {
	return invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_KIND, field, field+" is not of the puzzle's kind")
}

// seedOf is the generator's seed for a stored one (bit for bit).
func seedOf(seed int64) uint64 { return uint64(seed) } //nolint:gosec // the seed is only a number to start the generator

func int32s(in []int) []int32 {
	out := make([]int32, len(in))
	for i, v := range in {
		out[i] = clamp(v, 0, 1<<20)
	}
	return out
}

func ints(in []int32) []int {
	out := make([]int, len(in))
	for i, v := range in {
		out[i] = int(v)
	}
	return out
}

// --- "Apagar as luzes" ---

type lights struct{}

func (lights) ID() playv1.PuzzleKind { return playv1.PuzzleKind_PUZZLE_KIND_LIGHTS }
func (lights) Stored() string        { return "lights" }
func (lights) Generates() bool       { return true }

func lightsSize(cfg *playv1.PuzzleConfig) int { return int(cfg.GetLights().GetSize()) }

func lightsState(n int, state uint64) *playv1.PuzzleState {
	return &playv1.PuzzleState{Kind: &playv1.PuzzleState_Lights{Lights: &playv1.LightsState{Lit: puzzle.LightsToBools(n, state)}}}
}

// lightsBits reads the board of a state.
func lightsBits(n int, state *playv1.PuzzleState) (uint64, error) {
	if state.GetLights() == nil {
		return 0, wrongKind("state")
	}
	bitsOf, err := puzzle.LightsFromBools(n, state.GetLights().GetLit())
	if err != nil {
		return 0, RulesError(err, "state")
	}
	return bitsOf, nil
}

func (k lights) Build(in Input, seed int64) (Built, error) {
	if in.Config.GetLights() == nil {
		return Built{}, wrongKind("config")
	}
	n := lightsSize(in.Config)
	start, err := puzzle.LightsStart(n, seedOf(seed))
	if err != nil {
		return Built{}, RulesError(err, "config.lights.size")
	}
	return Built{
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Lights{Lights: &playv1.LightsConfig{Size: in.Config.GetLights().GetSize()}}},
		Solution: &playv1.PuzzleSolution{},
		Start:    lightsState(n, start),
		Seed:     seed,
	}, nil
}

func (lights) Generate(d Def, seed int64) (*playv1.PuzzleState, error) {
	n := lightsSize(d.Config)
	start, err := puzzle.LightsStart(n, seedOf(seed))
	if err != nil {
		return nil, RulesError(err, "config.lights.size")
	}
	return lightsState(n, start), nil
}

func (lights) Judges() bool { return false }

func (lights) Move(d Def, state *playv1.PuzzleState, mv *playv1.PuzzleMove) (Outcome, error) {
	if mv.GetLights() == nil {
		return Outcome{}, wrongKind("move")
	}
	n := lightsSize(d.Config)
	cur, err := lightsBits(n, state)
	if err != nil {
		return Outcome{}, err
	}
	next, changed, err := puzzle.LightsPress(n, cur, int(mv.GetLights().GetRow()), int(mv.GetLights().GetCol()))
	if err != nil {
		return Outcome{}, RulesError(err, "move.lights")
	}
	var cells []int32
	for i := range n * n {
		if changed>>i&1 == 1 {
			cells = append(cells, clamp(i, 0, 1<<20))
		}
	}
	return Outcome{State: lightsState(n, next), Changed: cells}, nil
}

func (lights) Solved(d Def, state *playv1.PuzzleState) (bool, error) {
	cur, err := lightsBits(lightsSize(d.Config), state)
	return puzzle.LightsSolved(cur), err
}

func (lights) Minimum(d Def, state *playv1.PuzzleState) (*playv1.PuzzleMinimum, error) {
	n := lightsSize(d.Config)
	cur, err := lightsBits(n, state)
	if err != nil {
		return nil, err
	}
	sol, ok, err := puzzle.LightsMinimum(n, cur)
	if err != nil {
		return nil, RulesError(err, "config.lights.size")
	}
	out := &playv1.PuzzleMinimum{Solvable: ok}
	if !ok {
		return out, nil
	}
	out.Moves = clamp(sol.Presses, 0, 64)
	for i := range n * n {
		if sol.Cells>>i&1 == 1 {
			out.Path = append(out.Path, &playv1.PuzzleMove{Kind: &playv1.PuzzleMove_Lights{Lights: &playv1.LightsMove{Row: clamp(i/n, 0, 7), Col: clamp(i%n, 0, 7)}}})
		}
	}
	if bits.OnesCount64(sol.Cells) != sol.Presses {
		return nil, fmt.Errorf("play: a minimum of %d presses names %d cells", sol.Presses, bits.OnesCount64(sol.Cells))
	}
	return out, nil
}

func (lights) PlayerConfig(cfg *playv1.PuzzleConfig) *playv1.PuzzleConfig { return cfg }
func (lights) Symbols(*playv1.PuzzleConfig) []*playv1.PuzzleSymbol        { return nil }

// --- the combination lock ---

type lock struct{}

func (lock) ID() playv1.PuzzleKind { return playv1.PuzzleKind_PUZZLE_KIND_LOCK }
func (lock) Stored() string        { return "lock" }
func (lock) Generates() bool       { return false }

func lockState(wheels []int) *playv1.PuzzleState {
	return &playv1.PuzzleState{Kind: &playv1.PuzzleState_Lock{Lock: &playv1.LockState{Wheels: int32s(wheels)}}}
}

func (lock) Build(in Input, _ int64) (Built, error) {
	cfg := in.Config.GetLock()
	if cfg == nil {
		return Built{}, wrongKind("config")
	}
	if in.Solution.GetLock() == nil {
		return Built{}, invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_KIND, "solution", "a lock needs its solution")
	}
	if in.Start.GetLock() == nil {
		return Built{}, invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_KIND, "start", "a lock needs its start")
	}
	solution, start := ints(in.Solution.GetLock().GetWheels()), ints(in.Start.GetLock().GetWheels())
	if err := puzzle.ValidateLock(int(cfg.GetWheels()), apiwords.LockAlphabet(in.Config), solution, start); err != nil {
		field := "config.lock"
		switch {
		case errors.Is(err, puzzle.ErrSolved):
			field = "start"
		case errors.Is(err, puzzle.ErrSymbols):
			field = "solution"
		}
		return Built{}, RulesError(err, field)
	}
	return Built{
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Lock{Lock: &playv1.LockConfig{Wheels: cfg.GetWheels(), Alphabet: cfg.GetAlphabet()}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Lock{Lock: &playv1.LockSolution{Wheels: in.Solution.GetLock().GetWheels()}}},
		Start:    lockState(start),
	}, nil
}

func (lock) Generate(Def, int64) (*playv1.PuzzleState, error) {
	return nil, errors.New("play: a lock has no generated start")
}

func (lock) Judges() bool { return false }

func (lock) Move(d Def, state *playv1.PuzzleState, mv *playv1.PuzzleMove) (Outcome, error) {
	if mv.GetLock() == nil {
		return Outcome{}, wrongKind("move")
	}
	if state.GetLock() == nil {
		return Outcome{}, wrongKind("state")
	}
	next, err := puzzle.LockTurn(apiwords.LockAlphabet(d.Config), ints(state.GetLock().GetWheels()), int(mv.GetLock().GetWheel()), int(mv.GetLock().GetDelta()))
	if err != nil {
		return Outcome{}, RulesError(err, "move.lock")
	}
	return Outcome{State: lockState(next), Changed: []int32{mv.GetLock().GetWheel()}}, nil
}

func (lock) Solved(d Def, state *playv1.PuzzleState) (bool, error) {
	if state.GetLock() == nil || d.Solution.GetLock() == nil {
		return false, wrongKind("state")
	}
	return puzzle.LockSolved(ints(state.GetLock().GetWheels()), ints(d.Solution.GetLock().GetWheels())), nil
}

func (lock) Minimum(d Def, state *playv1.PuzzleState) (*playv1.PuzzleMinimum, error) {
	if state.GetLock() == nil || d.Solution.GetLock() == nil {
		return nil, wrongKind("state")
	}
	moves, path := puzzle.LockMinimum(apiwords.LockAlphabet(d.Config), ints(state.GetLock().GetWheels()), ints(d.Solution.GetLock().GetWheels()))
	out := &playv1.PuzzleMinimum{Solvable: true, Moves: clamp(moves, 0, 1<<20)}
	for _, st := range path {
		out.Path = append(out.Path, &playv1.PuzzleMove{Kind: &playv1.PuzzleMove_Lock{Lock: &playv1.LockMove{Wheel: clamp(st.Wheel, 0, 6), Delta: clamp(st.Delta, -1, 1)}}})
	}
	return out, nil
}

func (lock) PlayerConfig(cfg *playv1.PuzzleConfig) *playv1.PuzzleConfig { return cfg }
func (lock) Symbols(cfg *playv1.PuzzleConfig) []*playv1.PuzzleSymbol {
	return apiwords.PuzzleSymbols(apiwords.LockAlphabet(cfg).Symbols())
}

// --- the turning symbols ---

type pillars struct{}

func (pillars) ID() playv1.PuzzleKind { return playv1.PuzzleKind_PUZZLE_KIND_PILLARS }
func (pillars) Stored() string        { return "pillars" }
func (pillars) Generates() bool       { return true }

// pillarsRules is the rules package's view of a config.
func pillarsRules(cfg *playv1.PuzzleConfig) puzzle.Pillars {
	c := cfg.GetPillars()
	p := puzzle.Pillars{Count: int(c.GetPillars()), Glyphs: int(c.GetSymbols())}
	for _, l := range c.GetLinks() {
		p.Links = append(p.Links, ints(l.GetAlsoTurns()))
	}
	return p
}

func pillarsState(state []int) *playv1.PuzzleState {
	return &playv1.PuzzleState{Kind: &playv1.PuzzleState_Pillars{Pillars: &playv1.PillarsState{Pillars: int32s(state)}}}
}

func (pillars) Build(in Input, seed int64) (Built, error) {
	cfg := in.Config.GetPillars()
	if cfg == nil {
		return Built{}, wrongKind("config")
	}
	if in.Solution.GetPillars() == nil {
		return Built{}, invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_KIND, "solution", "the pillars need their mural")
	}
	p := pillarsRules(in.Config)
	if err := p.Validate(); err != nil {
		field := "config.pillars"
		if errors.Is(err, puzzle.ErrLinks) {
			field = "config.pillars.links"
		}
		return Built{}, RulesError(err, field)
	}
	target := ints(in.Solution.GetPillars().GetPillars())
	if err := p.CheckState(target); err != nil {
		return Built{}, RulesError(err, "solution")
	}
	start, err := p.Start(target, seedOf(seed))
	if err != nil {
		return Built{}, RulesError(err, "config.pillars")
	}
	if _, _, ok, err := p.Minimum(start, target); err != nil || !ok {
		return Built{}, RulesError(errors.Join(puzzle.ErrUnsolvable, err), "solution")
	}
	links := make([]*playv1.PillarLinks, len(cfg.GetLinks()))
	for i, l := range cfg.GetLinks() {
		links[i] = &playv1.PillarLinks{AlsoTurns: slices.Clone(l.GetAlsoTurns())}
	}
	return Built{
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Pillars{Pillars: &playv1.PillarsConfig{Pillars: cfg.GetPillars(), Symbols: cfg.GetSymbols(), Links: links}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Pillars{Pillars: &playv1.PillarsSolution{Pillars: slices.Clone(in.Solution.GetPillars().GetPillars())}}},
		Start:    pillarsState(start),
		Seed:     seed,
	}, nil
}

func (pillars) Generate(d Def, seed int64) (*playv1.PuzzleState, error) {
	start, err := pillarsRules(d.Config).Start(ints(d.Solution.GetPillars().GetPillars()), seedOf(seed))
	if err != nil {
		return nil, RulesError(err, "config.pillars")
	}
	return pillarsState(start), nil
}

func (pillars) Judges() bool { return false }

func (pillars) Move(d Def, state *playv1.PuzzleState, mv *playv1.PuzzleMove) (Outcome, error) {
	if mv.GetPillars() == nil {
		return Outcome{}, wrongKind("move")
	}
	if state.GetPillars() == nil {
		return Outcome{}, wrongKind("state")
	}
	next, changed, err := pillarsRules(d.Config).Turn(ints(state.GetPillars().GetPillars()), int(mv.GetPillars().GetPillar()), int(mv.GetPillars().GetDelta()))
	if err != nil {
		return Outcome{}, RulesError(err, "move.pillars")
	}
	return Outcome{State: pillarsState(next), Changed: int32s(changed)}, nil
}

func (pillars) Solved(d Def, state *playv1.PuzzleState) (bool, error) {
	if state.GetPillars() == nil || d.Solution.GetPillars() == nil {
		return false, wrongKind("state")
	}
	return puzzle.PillarsSolved(ints(state.GetPillars().GetPillars()), ints(d.Solution.GetPillars().GetPillars())), nil
}

func (pillars) Minimum(d Def, state *playv1.PuzzleState) (*playv1.PuzzleMinimum, error) {
	if state.GetPillars() == nil || d.Solution.GetPillars() == nil {
		return nil, wrongKind("state")
	}
	moves, path, ok, err := pillarsRules(d.Config).Minimum(ints(state.GetPillars().GetPillars()), ints(d.Solution.GetPillars().GetPillars()))
	if err != nil {
		return nil, RulesError(err, "config.pillars")
	}
	out := &playv1.PuzzleMinimum{Solvable: ok}
	if !ok {
		return out, nil
	}
	out.Moves = clamp(moves, 0, 1<<20)
	for _, st := range path {
		out.Path = append(out.Path, &playv1.PuzzleMove{Kind: &playv1.PuzzleMove_Pillars{Pillars: &playv1.PillarsMove{Pillar: clamp(st.Pillar, 0, 6), Delta: clamp(st.Delta, -1, 1)}}})
	}
	return out, nil
}

// PlayerConfig keeps the links: the players read how the pillars turn together
// ("Girar um pilar gira também o da esquerda e o da direita", artboard E10-06), as
// they read the mural; the challenge is the moves, not guessing the rules.
func (pillars) PlayerConfig(cfg *playv1.PuzzleConfig) *playv1.PuzzleConfig { return cfg }

func (pillars) Symbols(cfg *playv1.PuzzleConfig) []*playv1.PuzzleSymbol {
	return apiwords.PuzzleSymbols(puzzle.Glyphs(int(cfg.GetPillars().GetSymbols())))
}

// --- the riddle ---

type riddle struct{}

func (riddle) ID() playv1.PuzzleKind { return playv1.PuzzleKind_PUZZLE_KIND_RIDDLE }
func (riddle) Stored() string        { return "riddle" }
func (riddle) Generates() bool       { return false }
func (riddle) Judges() bool          { return true }

// maxRiddleText is the longest riddle, in characters.
const maxRiddleText = 500

func riddleState() *playv1.PuzzleState {
	return &playv1.PuzzleState{Kind: &playv1.PuzzleState_Riddle{Riddle: &playv1.RiddleState{}}}
}

func (riddle) Build(in Input, _ int64) (Built, error) {
	cfg := in.Config.GetRiddle()
	if cfg == nil {
		return Built{}, wrongKind("config")
	}
	if in.Solution.GetRiddle() == nil {
		return Built{}, invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_KIND, "solution", "a riddle needs its answers")
	}
	text, err := CheckedText(cfg.GetText(), 1, maxRiddleText, playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_TEXT, "config.riddle.text")
	if err != nil {
		return Built{}, err
	}
	answers := in.Solution.GetRiddle().GetAnswers()
	if err := puzzle.ValidateAnswers(answers); err != nil {
		return Built{}, RulesError(err, "solution.riddle.answers")
	}
	trimmed := make([]string, len(answers))
	for i, a := range answers {
		trimmed[i] = strings.TrimSpace(a)
	}
	return Built{
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Riddle{Riddle: &playv1.RiddleConfig{Text: text}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Riddle{Riddle: &playv1.RiddleSolution{Answers: trimmed}}},
		Start:    riddleState(),
	}, nil
}

func (riddle) Generate(Def, int64) (*playv1.PuzzleState, error) {
	return nil, errors.New("play: a riddle has no generated start")
}

// typedText checks what a player typed: 1 to MaxTyped characters. It names the move's
// field, never the text.
func typedText(raw, field string) error {
	if n := utf8.RuneCountInString(strings.TrimSpace(raw)); n < 1 || n > puzzle.MaxTyped {
		return invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_MOVE, field, fmt.Sprintf("%s must have 1 to %d characters", field, puzzle.MaxTyped))
	}
	return nil
}

func (riddle) Move(d Def, state *playv1.PuzzleState, mv *playv1.PuzzleMove) (Outcome, error) {
	if mv.GetRiddle() == nil {
		return Outcome{}, wrongKind("move")
	}
	if state.GetRiddle() == nil || d.Solution.GetRiddle() == nil {
		return Outcome{}, wrongKind("state")
	}
	if err := typedText(mv.GetRiddle().GetAnswer(), "move.riddle.answer"); err != nil {
		return Outcome{}, err
	}
	right := puzzle.Matches(d.Solution.GetRiddle().GetAnswers(), mv.GetRiddle().GetAnswer())
	return Outcome{State: state, Wrong: !right, Solved: right}, nil
}

// Solved is always false: the riddle's state is empty, and a right answer says so in
// the move's outcome.
func (riddle) Solved(_ Def, _ *playv1.PuzzleState) (bool, error) { return false, nil }

func (riddle) Minimum(_ Def, _ *playv1.PuzzleState) (*playv1.PuzzleMinimum, error) {
	return &playv1.PuzzleMinimum{Solvable: true, Moves: 1}, nil
}

func (riddle) PlayerConfig(cfg *playv1.PuzzleConfig) *playv1.PuzzleConfig { return cfg }
func (riddle) Symbols(*playv1.PuzzleConfig) []*playv1.PuzzleSymbol        { return nil }

// --- the sequence ---

type sequence struct{}

func (sequence) ID() playv1.PuzzleKind { return playv1.PuzzleKind_PUZZLE_KIND_SEQUENCE }
func (sequence) Stored() string        { return "sequence" }
func (sequence) Generates() bool       { return false }
func (sequence) Judges() bool          { return true }

func sequenceState(progress int) *playv1.PuzzleState {
	return &playv1.PuzzleState{Kind: &playv1.PuzzleState_Sequence{Sequence: &playv1.SequenceState{Progress: clamp(progress, 0, puzzle.MaxSteps)}}}
}

func (sequence) Build(in Input, _ int64) (Built, error) {
	cfg := in.Config.GetSequence()
	if cfg == nil {
		return Built{}, wrongKind("config")
	}
	if in.Solution.GetSequence() == nil {
		return Built{}, invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_KIND, "solution", "a sequence needs its steps")
	}
	steps := ints(in.Solution.GetSequence().GetSteps())
	if err := puzzle.ValidateSequence(int(cfg.GetBells()), steps); err != nil {
		field := "config.sequence.bells"
		switch {
		case errors.Is(err, puzzle.ErrSymbols), errors.Is(err, puzzle.ErrSequence):
			field = "solution.sequence.steps"
		case len(steps) < puzzle.MinSteps || len(steps) > puzzle.MaxSteps:
			field = "solution.sequence.steps"
		}
		return Built{}, RulesError(err, field)
	}
	return Built{
		// The number of steps is the solution's: whatever the request said is ignored.
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Sequence{Sequence: &playv1.SequenceConfig{Bells: cfg.GetBells(), Steps: clamp(len(steps), 0, puzzle.MaxSteps)}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Sequence{Sequence: &playv1.SequenceSolution{Steps: slices.Clone(in.Solution.GetSequence().GetSteps())}}},
		Start:    sequenceState(0),
	}, nil
}

func (sequence) Generate(Def, int64) (*playv1.PuzzleState, error) {
	return nil, errors.New("play: a sequence has no generated start")
}

func (sequence) Move(d Def, state *playv1.PuzzleState, mv *playv1.PuzzleMove) (Outcome, error) {
	if mv.GetSequence() == nil {
		return Outcome{}, wrongKind("move")
	}
	if state.GetSequence() == nil || d.Solution.GetSequence() == nil {
		return Outcome{}, wrongKind("state")
	}
	steps := ints(d.Solution.GetSequence().GetSteps())
	bell := int(mv.GetSequence().GetBell())
	if bell < 0 || bell >= int(d.Config.GetSequence().GetBells()) {
		return Outcome{}, invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_MOVE, "move.sequence.bell", "move.sequence.bell is not one of the bells")
	}
	next, wrong, _, step, err := puzzle.SequenceStrike(steps, int(state.GetSequence().GetProgress()), bell)
	if err != nil {
		return Outcome{}, RulesError(err, "move.sequence")
	}
	return Outcome{State: sequenceState(next), Wrong: wrong, Step: clamp(step, 0, puzzle.MaxSteps)}, nil
}

func (sequence) Solved(d Def, state *playv1.PuzzleState) (bool, error) {
	if state.GetSequence() == nil || d.Solution.GetSequence() == nil {
		return false, wrongKind("state")
	}
	return int(state.GetSequence().GetProgress()) >= len(d.Solution.GetSequence().GetSteps()), nil
}

func (sequence) Minimum(d Def, state *playv1.PuzzleState) (*playv1.PuzzleMinimum, error) {
	if state.GetSequence() == nil || d.Solution.GetSequence() == nil {
		return nil, wrongKind("state")
	}
	steps := d.Solution.GetSequence().GetSteps()
	done := min(max(int(state.GetSequence().GetProgress()), 0), len(steps))
	out := &playv1.PuzzleMinimum{Solvable: true, Moves: clamp(len(steps)-done, 0, puzzle.MaxSteps)}
	for _, b := range steps[done:] {
		out.Path = append(out.Path, &playv1.PuzzleMove{Kind: &playv1.PuzzleMove_Sequence{Sequence: &playv1.SequenceMove{Bell: b}}})
	}
	return out, nil
}

func (sequence) PlayerConfig(cfg *playv1.PuzzleConfig) *playv1.PuzzleConfig { return cfg }
func (sequence) Symbols(cfg *playv1.PuzzleConfig) []*playv1.PuzzleSymbol {
	return apiwords.PuzzleSymbols(puzzle.Bells(int(cfg.GetSequence().GetBells())))
}

// --- the cipher ---

type cipher struct{}

func (cipher) ID() playv1.PuzzleKind { return playv1.PuzzleKind_PUZZLE_KIND_CIPHER }
func (cipher) Stored() string        { return "cipher" }
func (cipher) Generates() bool       { return false }
func (cipher) Judges() bool          { return true }

func cipherState() *playv1.PuzzleState {
	return &playv1.PuzzleState{Kind: &playv1.PuzzleState_Cipher{Cipher: &playv1.CipherState{}}}
}

// CipherKey is the rules package's view of a solution's key.
func CipherKey(sol *playv1.CipherSolution) puzzle.CipherKey {
	return puzzle.CipherKey{Shift: int(sol.GetShift()), Keyword: sol.GetKeyword()}
}

func (cipher) Build(in Input, _ int64) (Built, error) {
	cfg := in.Config.GetCipher()
	if cfg == nil {
		return Built{}, wrongKind("config")
	}
	sol := in.Solution.GetCipher()
	if sol == nil {
		return Built{}, invalid(playv1.PuzzleInvalidReason_PUZZLE_INVALID_REASON_KIND, "solution", "a cipher needs its message and key")
	}
	message := strings.TrimSpace(sol.GetMessage())
	ciphertext, err := puzzle.Encipher(message, CipherKey(sol))
	if err != nil {
		return Built{}, RulesError(err, "solution.cipher")
	}
	stored := &playv1.CipherSolution{Message: message}
	if sol.GetKeyword() != "" {
		stored.Method = &playv1.CipherSolution_Keyword{Keyword: strings.TrimSpace(sol.GetKeyword())}
	} else {
		stored.Method = &playv1.CipherSolution_Shift{Shift: sol.GetShift()}
	}
	return Built{
		Config:   &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Cipher{Cipher: &playv1.CipherConfig{Ciphertext: ciphertext, KeyClueId: cfg.GetKeyClueId()}}},
		Solution: &playv1.PuzzleSolution{Kind: &playv1.PuzzleSolution_Cipher{Cipher: stored}},
		Start:    cipherState(),
	}, nil
}

func (cipher) Generate(Def, int64) (*playv1.PuzzleState, error) {
	return nil, errors.New("play: a cipher has no generated start")
}

func (cipher) Move(d Def, state *playv1.PuzzleState, mv *playv1.PuzzleMove) (Outcome, error) {
	if mv.GetCipher() == nil {
		return Outcome{}, wrongKind("move")
	}
	if state.GetCipher() == nil || d.Solution.GetCipher() == nil {
		return Outcome{}, wrongKind("state")
	}
	if err := typedText(mv.GetCipher().GetText(), "move.cipher.text"); err != nil {
		return Outcome{}, err
	}
	right := puzzle.Matches([]string{d.Solution.GetCipher().GetMessage()}, mv.GetCipher().GetText())
	return Outcome{State: state, Wrong: !right, Solved: right}, nil
}

// Solved is always false: see Riddle.Solved.
func (cipher) Solved(_ Def, _ *playv1.PuzzleState) (bool, error) { return false, nil }

func (cipher) Minimum(_ Def, _ *playv1.PuzzleState) (*playv1.PuzzleMinimum, error) {
	return &playv1.PuzzleMinimum{Solvable: true, Moves: 1}, nil
}

// PlayerConfig is the ciphered message and nothing else: which clue holds the key stays
// with the master (a player reads PuzzleRun.has_key_clue, and key_clue_id once found).
func (cipher) PlayerConfig(cfg *playv1.PuzzleConfig) *playv1.PuzzleConfig {
	return &playv1.PuzzleConfig{Kind: &playv1.PuzzleConfig_Cipher{Cipher: &playv1.CipherConfig{Ciphertext: cfg.GetCipher().GetCiphertext()}}}
}
func (cipher) Symbols(*playv1.PuzzleConfig) []*playv1.PuzzleSymbol { return nil }
