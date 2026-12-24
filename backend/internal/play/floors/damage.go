package floors

import (
	"encoding/json"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The table's roll_minimum on the damage dice (#757): a die of damage that shows less than the minimum counts as the
// minimum, and a die smaller than the minimum (a d4 under 6) counts as its own highest face. The app applies it to every
// die it rolled, whether the part the die belongs to counts toward the total or not (a player reads the dice of a
// conditional part as counted, whatever the target is, so skipping one would tell what the target is), and after the
// rerolls: the reroll runs on the face that came up, the floor on the die that stays. The faces stay as they came up.
// A typed sum has no faces, so nothing is floored.

// Die is a die of damage that counted as another number than it showed.
type Die struct {
	Index int32 `json:"i"`
	Face  int32 `json:"face"`
	To    int32 `json:"to"`
	// SourceKey is the table feature whose minimum raised the die.
	SourceKey string `json:"source_key,omitempty"`
}

// ForDamage is the floor of the dice of a damage of the type: the highest of the damage minimums that cover it.
// A minimum limited to a damage type covers only dice of that type, one without covers all of them. A tie keeps the
// earlier entry, so the source is the same every time.
func ForDamage(minimums []link.RollMinimum, damageType string) Floor {
	var best Floor
	for _, m := range minimums {
		if m.Value > best.Value && slices.Contains(m.Applies, rules.RollDamage) && (m.DamageType == "" || m.DamageType == damageType) {
			best = Floor{Value: m.Value, Source: m.Source}
		}
	}
	return best
}

// countedDamageDie is the number a die of the given sides that showed face counts as. The minimum never goes past the
// die's own highest face.
func countedDamageDie(face, sides int, f Floor) int {
	return max(face, min(f.Value, sides))
}

// CountDamageDice counts the dice by the floor: the sum of what they count as, and the dice the floor changed.
func CountDamageDice(faces []int32, sides int32, f Floor) (sum int32, changed []Die) {
	for i, face := range faces {
		n := clamp32(countedDamageDie(int(face), int(sides), f), 0, 100)
		sum += n
		if n != face {
			changed = append(changed, Die{Index: clamp32(i, 0, 200), Face: face, To: n, SourceKey: f.Source})
		}
	}
	return sum, changed
}

// DiceProto is the dice a floor changed, as the API tells them.
func DiceProto(dice []Die) []*playv1.CountedDie {
	var out []*playv1.CountedDie
	for _, d := range dice {
		out = append(out, &playv1.CountedDie{Index: d.Index, Face: d.Face, CountedAs: d.To, SourceKey: d.SourceKey})
	}
	return out
}

// ReadDice reads the dice a floor changed, kept in a column.
func ReadDice(raw []byte) []Die {
	var out []Die
	if len(raw) == 0 || json.Unmarshal(raw, &out) != nil {
		return nil
	}
	return out
}

// Column is the column's JSON for the dice: the empty list for none.
func Column(dice []Die) []byte {
	if len(dice) == 0 {
		return []byte("[]")
	}
	b, err := json.Marshal(dice)
	if err != nil {
		return []byte("[]")
	}
	return b
}
