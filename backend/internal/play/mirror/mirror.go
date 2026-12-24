// Package mirror is the rule of Mirror Image's duplicates (SRD 5.1): which d20 sends an attack roll to one, the armor class
// of a duplicate, what one attack does to them, and what each viewer reads of it.
package mirror

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The d20 that sends an attack to a duplicate with three, two and one left, and the armor class a duplicate starts from.
const (
	neededOfThree = 6
	neededOfTwo   = 8
	neededOfOne   = 11
	baseAC        = 10
)

// Needed is the lowest d20 that sends an attack to a duplicate with that many left (SRD 5.1, Mirror Image): 6, 8 or 11 with
// three, two or one. It is 0 with none.
func Needed(left int) int {
	if left <= 0 {
		return 0
	}
	needed := [...]int{neededOfOne, neededOfTwo, neededOfThree}
	return needed[min(left, len(needed))-1]
}

// ArmorClass is a duplicate's: 10 plus the Dexterity modifier of its bearer, and no other bonus.
func ArmorClass(dexMod int) int { return baseAC + dexMod }

// Hits says an attack hits a duplicate: natural is the d20 that counted, total the roll with its bonuses. A natural 20 hits
// and a natural 1 misses.
func Hits(natural, total, armorClass int) bool {
	return natural == 20 || (natural != 1 && total >= armorClass)
}

// Count is how many duplicates the modifiers of an effect hold, 0 for an effect with none.
func Count(mods []rules.EffectModifier) int {
	i := slices.IndexFunc(mods, func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierDuplicates })
	if i < 0 {
		return 0
	}
	return max(mods[i].Value, 0)
}

// Modifiers is the modifiers as the row keeps them with n duplicates.
func Modifiers(mods []rules.EffectModifier, n int) []byte {
	out := slices.Clone(mods)
	for i := range out {
		if out[i].Kind == rules.ModifierDuplicates {
			out[i].Value = n
		}
	}
	body, _ := json.Marshal(out) // a slice of plain values
	return body
}

// Label is what the other players read on the bearer: fallback for an effect with no duplicates, else how many are left.
func Label(fallback string, mods []rules.EffectModifier) string {
	switch n := Count(mods); n {
	case 0:
		return fallback
	case 1:
		return "1 reflexo"
	default:
		return fmt.Sprintf("%d reflexos", n)
	}
}

// Roll is what one attack roll met: the duplicates' d20 and what came of it, kept in the attack's event. It holds ids and
// numbers alone.
type Roll struct {
	// Face is the duplicates' d20 and Needed the lowest that sends the attack to one; Physical says it was typed.
	Face     int  `json:"face"`
	Needed   int  `json:"needed"`
	Physical bool `json:"physical,omitempty"`
	// Struck says the attack went to a duplicate, Destroyed that it hit it; Left is how many remain.
	Struck    bool `json:"struck,omitempty"`
	Destroyed bool `json:"destroyed,omitempty"`
	Left      int  `json:"left"`
	// ArmorClass is the duplicate's; nobody reads it.
	ArmorClass int `json:"armor_class"`
	// Readers are the user IDs of the players who could read the effect when the duplicates' d20 was rolled. Whoever reads
	// this attack later is judged by this list; the master needs no place in it.
	Readers []string `json:"readers,omitempty"`
	// Everyone says a viewer with no account would read the effect then: every member reads the roll, and Readers is empty.
	Everyone bool `json:"everyone,omitempty"`
	// Effect is the row of the effect and Before its modifiers before the attack, for the undo.
	Effect string `json:"effect_id"`
	Before []byte `json:"before,omitempty"`
}

// Settle says what the attack did: natural is its d20, total the roll with its bonuses, and stroke that Stroke of Luck
// turned a miss into a hit.
func (r *Roll) Settle(natural, total int, stroke bool) {
	r.Struck = r.Face >= r.Needed
	r.Destroyed = r.Struck && (stroke || Hits(natural, total, r.ArmorClass))
	if r.Destroyed {
		r.Left--
	}
}

// Restores says the undo puts Before back on the row. The row whose last duplicate fell is put back whole with the ended
// effects, with the modifiers it had.
func (r *Roll) Restores() bool { return r != nil && r.Destroyed && r.Left > 0 }

// Reads says the viewer reads the roll: the master, everybody when Everyone, else the players in Readers.
func (r *Roll) Reads(master bool, user string) bool {
	return master || r.Everyone || (user != "" && slices.Contains(r.Readers, user))
}

// Readers is the users among candidates that reads accepts, each once, in the order first met.
func Readers(reads func(user string) bool, candidates []string) []string {
	var out []string
	for _, u := range candidates {
		if u != "" && !slices.Contains(out, u) && reads(u) {
			out = append(out, u)
		}
	}
	return out
}

// View is the roll as a viewer reads it, nil for one who does not read it (Reads). full is the master and the attacker's
// player, who also read the face, the number needed and where the die came from.
func (r *Roll) View(master bool, user string, full bool) *playv1.DuplicateRoll {
	if r == nil || !r.Reads(master, user) {
		return nil
	}
	out := &playv1.DuplicateRoll{Struck: r.Struck, Destroyed: r.Destroyed, Left: int32(min(max(r.Left, 0), 20))}
	if full {
		out.Face, out.Needed, out.Physical = int32(min(max(r.Face, 0), 20)), int32(min(max(r.Needed, 0), 20)), r.Physical
	}
	return out
}

// CheckTyped refuses a typed duplicates' d20 outside 1 to 20 (0 is none), or beside the app's roll.
func CheckTyped(inApp bool, faces ...int32) error {
	for _, f := range faces {
		switch {
		case f < 0 || f > 20:
			return errors.New("duplicate_d20_face must be 1 to 20")
		case f != 0 && inApp:
			return errors.New("set roll_in_app or duplicate_d20_face, not both")
		}
	}
	return nil
}

// Pin is what the server keeps with a held request of one attack roll: the face of its duplicates' d20 and who reads it.
func Pin(r *Roll) *playv1.DuplicatePin {
	readers := &playv1.DuplicateReaders{UserIds: r.Readers, Everyone: r.Everyone}
	return &playv1.DuplicatePin{D20Faces: []int32{conv.Int32(r.Face)}, Readers: []*playv1.DuplicateReaders{readers}}
}

// Pinned is the face the server kept for the k-th attack roll of a held request, 0 for none.
func Pinned(pin *playv1.DuplicatePin, k int) int {
	if k < 0 || k >= len(pin.GetD20Faces()) {
		return 0
	}
	return int(pin.GetD20Faces()[k])
}

// PinnedReaders is who reads that face, nil (nobody) for a roll the pin does not hold.
func PinnedReaders(pin *playv1.DuplicatePin, k int) *playv1.DuplicateReaders {
	if k < 0 || k >= len(pin.GetReaders()) {
		return nil
	}
	return pin.GetReaders()[k]
}
