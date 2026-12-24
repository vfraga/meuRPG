package advantage

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// AgreeingList is the list a player reads: the list a player reads always gives the mode they read; it holds what they
// know to be true, then the fewest "Outra fonte" lines, and leaves out a line only when no line added can make the two
// agree. expected are the circumstances as the reader would expect them from what they know; known are the same with
// what they do not know counted, and give the mode. It returns the lines of expected to show and the side of the one
// "Outra fonte" line after them, ModeNormal for none.
func AgreeingList(expected, known []combat.Source) ([]combat.Source, combat.RollMode) {
	want := combat.Resolve(known)
	if other, ok := agreeingLine(expected, want); ok {
		return expected, other
	}
	// No line can make them agree: what is not true and pulls to the other side goes.
	var lines []combat.Source
	for _, s := range expected {
		if s.Effect == want || slices.Contains(known, s) {
			lines = append(lines, s)
		}
	}
	other, _ := agreeingLine(lines, want)
	return lines, other
}

// agreeingLine is the side of the line that, added to the lines, gives the mode: ModeNormal for no line.
func agreeingLine(lines []combat.Source, want combat.RollMode) (combat.RollMode, bool) {
	for _, add := range []combat.RollMode{combat.ModeNormal, combat.ModeAdvantage, combat.ModeDisadvantage} {
		if combat.Resolve(append(slices.Clone(lines), combat.Source{Effect: add})) == want {
			return add, true
		}
	}
	return combat.ModeNormal, false
}

// Reading is what the list of an attack roll is written from, with ReaderList's arguments, kept so that a circumstance
// that joins the roll later writes the list again.
type Reading struct {
	Expected, Known []combat.Source
	Master          bool
	Ctx             TextContext
	Hide            func(combat.Source) bool
}

// List is ReaderList of the reading.
func (r Reading) List() []*playv1.AdvantageSource {
	return ReaderList(r.Expected, r.Known, r.Master, r.Ctx, r.Hide)
}

// With is the reading with one more circumstance, which the reader expects and which holds.
func (r Reading) With(src combat.Source) Reading {
	r.Expected = append(slices.Clone(r.Expected), src)
	r.Known = append(slices.Clone(r.Known), src)
	return r
}

// AlsoHide is hide with the sources of one more kind, which the reader may not read either.
func AlsoHide(hide func(combat.Source) bool, kind string) func(combat.Source) bool {
	return func(src combat.Source) bool { return src.Kind == kind || (hide != nil && hide(src)) }
}

// ReaderList writes the circumstances of an attack roll for a reader. expected are what the reader's facts give with
// nobody's senses known, known what they give with the senses. The master reads what holds, then a note for each
// circumstance a sense takes away; a player reads AgreeingList, where what hide says they may not read is expected only
// when it holds: otherwise it is nothing they know to be true.
func ReaderList(expected, known []combat.Source, master bool, ctx TextContext, hide func(combat.Source) bool) []*playv1.AdvantageSource {
	lines, other := known, combat.ModeNormal
	if !master {
		if hide != nil {
			expected = slices.DeleteFunc(slices.Clone(expected), func(s combat.Source) bool { return hide(s) && !slices.Contains(known, s) })
		}
		lines, other = AgreeingList(expected, known)
	}
	var out []*playv1.AdvantageSource
	for _, src := range lines {
		out = append(out, SourceProto(src, ctx, hide))
	}
	if other != combat.ModeNormal {
		out = append(out, SourceProto(combat.Source{Effect: other}, ctx, func(combat.Source) bool { return true }))
	}
	if master {
		out = append(out, senseNotes(expected, known, ctx.Names)...)
	}
	return out
}

// senseNotes are the master's lines for what a sense takes away. They change no mode, so their effect is normal.
func senseNotes(expected, known []combat.Source, names func(string) string) []*playv1.AdvantageSource {
	var out []*playv1.AdvantageSource
	for _, src := range expected {
		if slices.Contains(known, src) {
			continue
		}
		var text string
		switch src.Kind {
		case combat.SourceInvisibleAttacker:
			text = "O alvo percebe o atacante invisível"
		case combat.SourceInvisibleTarget:
			text = "O atacante percebe o alvo invisível"
		case combat.SourceTargetEffect:
			text = names(src.Condition) + ": sem desvantagem, o atacante não depende da visão"
		default:
			continue
		}
		out = append(out, &playv1.AdvantageSource{Kind: playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_PERCEIVES_INVISIBLE, Effect: playv1.RollMode_ROLL_MODE_NORMAL, TextPt: text})
	}
	return out
}
