// Package lucky is the die the halfling's Lucky (SRD 5.1) rolls again, over plain values: what the
// reroll was, the sentence of it, which die shows the 1 and the automatic reroll of a save the app rolls.
// What play does with it is in play's combat_lucky.go.
package lucky

import (
	"fmt"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

// d20Sides is the d20 the reroll is made on.
const d20Sides = 20

// Reroll is the die Lucky rolled again: its index in the faces in the order rolled, the 1 it
// showed and the new face. An attack's event keeps it, so the log still says "Sortudo: 1 → 14"
// after a reload.
//
// A d20 a reroll rule of the table's features rolled again (play/held_reroll.go) is carried the same way, since the two never
// meet in one roll: Source is then the rule's feature (the Reroll's source key), and Resource and Cost the uses it
// spent, which the undo of the attack or the cast gives back. All three are empty for Lucky's.
type Reroll struct {
	Index    int32  `json:"index"`
	From     int32  `json:"from"`
	To       int32  `json:"to"`
	Source   string `json:"source,omitempty"`
	Resource string `json:"resource,omitempty"`
	Cost     int32  `json:"cost,omitempty"`
}

// Proto is the reroll as a DiceRoll lists it: none for a nil reroll (no question, or the 1 kept).
func (r *Reroll) Proto() []*playv1.Reroll {
	if r == nil {
		return nil
	}
	source := link.LuckyTrait
	if r.Source != "" {
		source = r.Source
	}
	return []*playv1.Reroll{{Index: r.Index, From: r.From, To: r.To, SourceKey: source}}
}

// Note is the sentence a log line written as text adds for the d20 Lucky rolled again
// (" Sortudo: 1 → 14."), "" when none was: the structured lines carry it in DiceRoll.rerolled.
func Note(r *Reroll) string {
	switch {
	case r == nil:
		return ""
	case r.Source != "": // a reroll rule's: the line does not name the feature, the structured one does
		return fmt.Sprintf(" Rolou de novo: %d → %d.", r.From, r.To)
	}
	return fmt.Sprintf(" Sortudo: %d → %d.", r.From, r.To)
}

// IndexOf is the die of a lucky attacker's roll that shows a 1, the one Lucky would roll
// again: nil when none does, or when the attacker is not lucky.
func IndexOf(faces []int, lucky bool) *int32 {
	if !lucky {
		return nil
	}
	i := slices.Index(faces, 1)
	if i < 0 {
		return nil
	}
	return new(conv.Int32(min(max(i, 0), 1)))
}

// Auto rolls again, with d20, the first of the faces that shows a 1 when the roller is lucky,
// and gives the new faces and what Lucky did; the faces as they were and nil when nothing was
// rolled again. The new face stands, even another 1.
func Auto(faces []int, lucky bool, d20 func() (int, error)) ([]int, *Reroll, error) {
	at := IndexOf(faces, lucky)
	if at == nil {
		return faces, nil, nil
	}
	face, err := d20()
	if err != nil {
		return nil, nil, err
	}
	out := slices.Clone(faces)
	out[*at] = face
	return out, &Reroll{Index: *at, From: 1, To: conv.Int32(min(max(face, 1), d20Sides))}, nil
}
