// Package rollnote is the circumstances behind a roll as the roll keeps them, and what each reader reads of them (RN-10):
// plain values, with no store and no transport.
package rollnote

import (
	"fmt"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/damagesteps"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The kinds of the notes that are not named by the source of a circumstance.
const (
	Help        = "help"
	Favor       = "favor"
	FavorLost   = "favor_lost"
	EffectBonus = "effect_bonus"
	Poisoned    = "poisoned"
	Cutting     = "cutting_words"
)

// The Portuguese sentences of the notes (names_pt.json has the conditions' names).
const (
	LabelPoisoned = "Envenenado"
	LabelFavor    = advantage.LabelFavor
	LabelCutting  = "Palavras de Interrupção"
)

// Note is one circumstance behind a roll's mode, or one number an effect added to it, as a roll keeps it.
type Note struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Adv   bool   `json:"adv,omitempty"`
	// Value is for an effect_bonus: the flat bonus a lasting effect added (Label is the effect's name).
	Value int `json:"value,omitempty"`
	// Die is for an effect_bonus that is a die: what DieText writes of it, in the place of Value.
	Die string `json:"die,omitempty"`
	// Hidden says the roller may not read the source behind the note: the master hides it (RN-10). It is stored with the note,
	// so every read of the roll follows the rule: only the master reads what the source is (Proto). The Inspiração's judgement
	// leaves these sources out as well (notesSources).
	Hidden bool `json:"hidden,omitempty"`
	// Shown says the source was judged readable by the roller when the note was stored. A note with neither flag has no
	// judgement stored, and its source reads as hidden unless the note is the roller's own act (HiddenFromOwner).
	Shown bool `json:"shown,omitempty"`
}

// Judged is the note with the hiding rule's answer for its source stored.
func (n Note) Judged(hidden bool) Note {
	n.Hidden, n.Shown = hidden, !hidden
	return n
}

// HiddenFromOwner says the source behind the note is not the roller's to read: the master hid it, or no judgement was stored
// and the source is one the master can hide (a condition, an effect, a creature).
func (n Note) HiddenFromOwner() bool {
	if n.Hidden || n.Shown {
		return n.Hidden
	}
	switch n.Kind {
	case Favor, FavorLost, Cutting:
		return false
	}
	return true
}

// GivesMode says the note is a circumstance of the roll's mode: a bonus and the note of an Inspiração that was not spent are not.
func (n Note) GivesMode() bool { return n.Kind != EffectBonus && n.Kind != FavorLost }

// Proto is the note as the reader gets it. A roll is read by the master and by its roller's own player alone, so any
// reader but the master is the owner: the source of a hidden note reads "Outra fonte" to them (a bonus keeps its value, a
// circumstance keeps its advantage or disadvantage), and a player's own effect of the owner's audience keeps its name.
func (n Note) Proto(master bool) *playv1.RollNote {
	kind, label := n.Kind, n.Label
	if n.HiddenFromOwner() && !master {
		kind, label = n.maskedKind(), damagesteps.OtherSource
	}
	switch {
	case n.Die != "":
		label += " " + n.Die
	case n.Kind == EffectBonus:
		label = fmt.Sprintf("%s %+d", label, n.Value)
	}
	return &playv1.RollNote{Kind: kind, LabelPt: label, Advantage: n.Adv}
}

// maskedKind is the kind a hidden note shows: a bonus keeps its own (it says only that something added to the roll), a
// circumstance says no more than its label does.
func (n Note) maskedKind() string {
	if n.Kind == EffectBonus {
		return n.Kind
	}
	return "other"
}

// Bonus is the note of a flat bonus an effect added to a roll, under the effect's name.
func Bonus(label string, value int, hidden bool) Note {
	return Note{Kind: EffectBonus, Label: label, Value: value}.Judged(hidden)
}

// DieText writes a die an effect added to a roll, with its face: "+1d4: 3", "-1d4: 2".
func DieText(sign, faces, face int) string {
	op := "+"
	if sign < 0 {
		op = "-"
	}
	return fmt.Sprintf("%s1d%d: %d", op, faces, face)
}

// Protos are the notes as the reader gets them.
func Protos(notes []Note, master bool) []*playv1.RollNote {
	var out []*playv1.RollNote
	for _, n := range notes {
		out = append(out, n.Proto(master))
	}
	return out
}

// CheckSources are the notes of the circumstances SaveMode lists for an ability check.
var CheckSources = map[string]Note{
	combat.SourcePoisonedCheck:   {Kind: Poisoned, Label: LabelPoisoned},
	combat.SourceFrightenedCheck: {Kind: "frightened", Label: "Amedrontado"},
	combat.SourceRageStrength:    {Kind: "rage", Label: "Fúria", Adv: true},
	combat.SourceStealthArmor:    {Kind: "armor_stealth", Label: "Armadura que atrapalha a furtividade"},
	combat.SourceArmorUntrained:  {Kind: "armor_untrained", Label: advantage.LabelArmorUntrained},
	combat.SourceExhaustionCheck: {Kind: "exhaustion", Label: "Exaustão"},
	combat.SourceEffectCheck:     {Kind: "effect", Label: "Efeito ativo", Adv: true},
	// The sun is the master's (RN-20, RN-29): the note a player could read says neither what it is nor that it is the sun.
	combat.SourceSunlightPerception: {Kind: "other", Label: damagesteps.OtherSource},
	combat.SourceSunlightSave:       {Kind: "other", Label: damagesteps.OtherSource},
}

// OfSources writes the circumstances behind a check's mode as the notes a roll keeps: each with its source and whether the
// roller may read it (hide: an effect the master hides, or the sun), so that the reader decides what it says (Note.Proto).
func OfSources(sources []combat.Source, hide func(combat.Source) bool) []Note {
	var out []Note
	for _, src := range sources {
		label := advantage.TextContext{Self: true, Names: func(k string) string { return k }}.Sentence(src)
		out = append(out, Note{Kind: src.Kind, Label: label, Adv: src.Effect == combat.ModeAdvantage}.Judged(hide != nil && hide(src)))
	}
	return out
}
