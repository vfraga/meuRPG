// Package floors is the lowest number a die counts as, over plain values: Reliable Talent and the table's
// roll_minimum on a d20 (#757), what a roll keeps of it and how the API tells it, and the minimum on the damage dice.
// Where play applies them is in play's reliable.go and damage_floor.go.
package floors

import (
	"fmt"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// ReliableTalentSource is the content key of the feature, as DiceRoll.treated_as_source
// names it.
const ReliableTalentSource = "feature:reliable-talent"

// CountedFace is the d20 a check counts: the face, or the floor of the check for a face below it.
func CountedFace(face int, f Floor) int {
	return max(face, f.Value)
}

// CountedAs is the number to tell when Reliable Talent changed the d20 that counts, 0 when it counted as it came up.
func CountedAs(face, counted int) int32 {
	if counted == face {
		return 0
	}
	return clamp32(counted, 0, 20)
}

// CheckRoll is a d20 check's roll as the API tells it: the face that came up, the modifier and the total.
// It says the number the d20 counted as and the floor's feature only when the floor changed it: a 14 is never marked.
func CheckRoll(face, modifier int32, physical bool, f Floor) *playv1.DiceRoll {
	counted := CountedFace(int(face), f)
	out := diceRoll(1, 20, []int32{face}, modifier, clamp32(counted+int(modifier), -1<<31, 1<<31-1), physical)
	if counted != int(face) {
		out.TreatedAs, out.TreatedAsSource = new(clamp32(counted, 0, 20)), f.Source
	}
	return out
}

// TreatedRoll is CheckRoll for a roll stored with its total only (a scene's roll, a puzzle's hint try).
// The floor changed the d20 exactly when the total differs from face plus modifier, and source is the feature that did it.
func TreatedRoll(face, modifier, total int32, physical bool, source string) *playv1.DiceRoll {
	out := diceRoll(1, 20, []int32{face}, modifier, total, physical)
	if counted := total - modifier; counted != face {
		out.TreatedAs, out.TreatedAsSource = new(clamp32(int(counted), 0, 20)), LegacySource(source)
	}
	return out
}

// LegacySource is the feature a stored roll names as the one that changed its d20. A roll stored before the table
// minimum (counted_by empty) whose total differs from face plus modifier could only be Reliable Talent's.
func LegacySource(source string) string {
	if source == "" {
		return ReliableTalentSource
	}
	return source
}

// Floor is the lowest number the d20 of a roll counts as, and the content key of the feature that gives it.
// The zero value is no floor.
type Floor struct {
	Value  int
	Source string
}

// For is the floor of a d20 of the kind (rules.RollApplies*) for a character with the traits.
// It is the highest of the table's minimums of that kind that are not limited to a damage type.
// Reliable Talent's floor competes when reliable says the check gets it, and a tie keeps Reliable Talent.
// Only a skill check with proficiency passes reliable true.
func For(traits link.Traits, kind string, reliable bool) Floor {
	var best Floor
	if reliable {
		best = Floor{Value: rules.ReliableTalentFloor, Source: ReliableTalentSource}
	}
	for _, m := range traits.RollMinimums {
		if m.DamageType == "" && m.Value > best.Value && slices.Contains(m.Applies, kind) {
			best = Floor{Value: m.Value, Source: m.Source}
		}
	}
	return best
}

// Roll is what a stored roll keeps of a floor: the number the die counted as and the feature that did it.
// Both are zero when the die counted as it came up.
type Roll struct {
	CountedAs int32  `json:"counted_as,omitempty"`
	CountedBy string `json:"counted_by,omitempty"`
}

// CountedAsPtr is the number the d20 counted as, nil when it counted as it came up.
func (c Roll) CountedAsPtr() *int32 {
	if c.CountedAs == 0 {
		return nil
	}
	return &c.CountedAs
}

// Value is the number the d20 that showed face counted as.
func (c Roll) Value(face int32) int32 {
	if c.CountedAs != 0 {
		return c.CountedAs
	}
	return face
}

// CountedNote is what a line adds after a total when a minimum raised the d20 that showed face.
// It is empty when the d20 counted as it came up.
func (c Roll) CountedNote(face int32) string {
	if c.CountedAs == 0 {
		return ""
	}
	return fmt.Sprintf(" (d20 %d, conta como %d)", face, c.CountedAs)
}

// FaceText is the d20 a line shows inside its parentheses: the face, and the number it counted as when a minimum raised it.
func (c Roll) FaceText(face int32) string {
	if c.CountedAs == 0 {
		return fmt.Sprintf("%d", face)
	}
	return fmt.Sprintf("%d, conta como %d", face, c.CountedAs)
}

// Mark tells the API that the die counted as another number than it came up; the faces stay as they came up.
func (c Roll) Mark(out *playv1.DiceRoll) *playv1.DiceRoll {
	if c.CountedAs != 0 {
		out.TreatedAs, out.TreatedAsSource = new(c.CountedAs), LegacySource(c.CountedBy)
	}
	return out
}

// MarkTreated marks the die that counted of a roll when its total uses another number than the face that came up.
// The floor named by source changed it.
func MarkTreated(out *playv1.DiceRoll, modifier, total int32, source string) *playv1.DiceRoll {
	faces := out.GetFaces()
	i := int(out.GetCountedIndex())
	if i < 0 || i >= len(faces) {
		return out
	}
	if counted := total - modifier; counted != faces[i] {
		out.TreatedAs, out.TreatedAsSource = new(clamp32(int(counted), 0, 20)), LegacySource(source)
	}
	return out
}

// clamp32 converts n to an int32 inside [lo, hi].
func clamp32(n, lo, hi int) int32 {
	return conv.Int32(min(max(n, lo), hi))
}

// diceRoll builds the API's DiceRoll.
func diceRoll(count, sides int32, faces []int32, modifier, total int32, physical bool) *playv1.DiceRoll {
	return &playv1.DiceRoll{DiceCount: count, DiceSides: sides, Faces: faces, Modifier: modifier, Total: total, Physical: physical}
}
