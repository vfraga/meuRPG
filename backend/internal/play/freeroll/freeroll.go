// Package freeroll is the roll of the free dice roller (MR-052): dice the app rolls on request,
// outside every game rule. It has no database: what may be asked, how it is rolled, how it reads
// in the log and the payload its event stores. play/free_roll_rpc.go is the service around it, and
// decides who may read a roll.
package freeroll

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"

	"google.golang.org/protobuf/types/known/timestamppb"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/dice"
)

// What a free roll may ask: the board's dice and its steppers.
const (
	maxCount    = 20
	maxModifier = 20
	d20         = 20
	// pair is how many d20 advantage and disadvantage roll.
	pair = 2
)

// dieSides are the dice of the board's chips: d4 to d100.
var dieSides = []int32{4, 6, 8, 10, 12, 20, 100}

// How a single d20 was rolled, as the event stores it. The empty string is a normal roll.
const (
	advantage    = "advantage"
	disadvantage = "disadvantage"
)

// Die is one die of a roll as the event stores it.
type Die struct {
	Face int32 `json:"face"`
	// Discarded is the d20 that did not count under advantage or disadvantage.
	Discarded bool `json:"discarded"`
}

// Event is the payload of a free_roll_rolled event: numbers only, the roller is the event's
// actor. Secret is always written, so that a reader that filters on it (the list's SQL does) never
// meets an event without it.
type Event struct {
	Sides    int32  `json:"sides"`
	Count    int32  `json:"count"`
	Modifier int32  `json:"modifier"`
	Mode     string `json:"mode"`
	Dice     []Die  `json:"dice"`
	Total    int32  `json:"total"`
	// Secret is the master's "Só eu": the roll is the master's alone (RN-10).
	Secret   bool `json:"secret"`
	ByMaster bool `json:"by_master"`
}

// Ask is a request that passed the checks of Parse.
type Ask struct {
	sides, count, modifier int32
	mode                   string
}

// ParseError is why a roll may not be asked for.
type ParseError string

func (e ParseError) Error() string { return string(e) }

// Parse checks what a roll asks for: one of the board's dice, 1 to 20 of them, a modifier
// from -20 to +20, and advantage or disadvantage only on a single d20.
func Parse(sides, count, modifier int32, mode playv1.FreeRollMode) (Ask, error) {
	switch {
	case !slices.Contains(dieSides, sides):
		return Ask{}, ParseError("sides must be 4, 6, 8, 10, 12, 20 or 100")
	case count < 1 || count > maxCount:
		return Ask{}, ParseError("count must be 1 to 20")
	case modifier < -maxModifier || modifier > maxModifier:
		return Ask{}, ParseError("modifier must be -20 to +20")
	}
	ask := Ask{sides: sides, count: count, modifier: modifier}
	switch mode {
	case playv1.FreeRollMode_FREE_ROLL_MODE_UNSPECIFIED:
		return ask, nil
	case playv1.FreeRollMode_FREE_ROLL_MODE_ADVANTAGE:
		ask.mode = advantage
	case playv1.FreeRollMode_FREE_ROLL_MODE_DISADVANTAGE:
		ask.mode = disadvantage
	default:
		return Ask{}, ParseError("mode is not one of the known ones")
	}
	if sides != d20 || count != 1 {
		return Ask{}, ParseError("advantage and disadvantage are for a single d20 only")
	}
	return ask, nil
}

// Roll rolls what was asked with the server's dice. Under advantage or disadvantage two d20 are
// rolled, in order, and the higher (or the lower) counts: on a tie the first does, so the second
// reads "descartado".
func Roll(r dice.Roller, ask Ask) (Event, error) {
	asked := int(ask.count)
	if ask.mode != "" {
		asked = pair
	}
	res, err := dice.Roll(r, dice.Expr{Count: asked, Sides: int(ask.sides)})
	if err != nil {
		return Event{}, fmt.Errorf("roll the free dice: %w", err)
	}
	ev := Event{Sides: ask.sides, Count: ask.count, Modifier: ask.modifier, Mode: ask.mode}
	for _, f := range res.Faces {
		ev.Dice = append(ev.Dice, Die{Face: conv.Int32(f)})
	}
	if ask.mode != "" {
		discard := 1
		if first, second := ev.Dice[0].Face, ev.Dice[1].Face; (ask.mode == advantage && second > first) || (ask.mode == disadvantage && second < first) {
			discard = 0
		}
		ev.Dice[discard].Discarded = true
	}
	ev.Total = ask.modifier
	for _, d := range ev.Dice {
		if !d.Discarded {
			ev.Total += d.Face
		}
	}
	return ev, nil
}

// Formula is the roll as the app writes it: "2d6 + 3", "1d20 - 2", "1d20 + 5 com vantagem".
func (ev Event) Formula() string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(int(ev.Count)) + "d" + strconv.Itoa(int(ev.Sides)))
	switch {
	case ev.Modifier > 0:
		b.WriteString(" + " + strconv.Itoa(int(ev.Modifier)))
	case ev.Modifier < 0:
		b.WriteString(" - " + strconv.Itoa(int(-ev.Modifier)))
	}
	switch ev.Mode {
	case advantage:
		b.WriteString(" com vantagem")
	case disadvantage:
		b.WriteString(" com desvantagem")
	}
	return b.String()
}

// LogText is the line of the session log: "Rolagem livre · Brisa: 2d6 + 3 = 11 (4, 4)". A die
// that did not count says so: "(14, 9 descartado)".
func (ev Event) LogText(name string) string {
	faces := make([]string, 0, len(ev.Dice))
	for _, d := range ev.Dice {
		face := strconv.Itoa(int(d.Face))
		if d.Discarded {
			face += " descartado"
		}
		faces = append(faces, face)
	}
	return fmt.Sprintf("Rolagem livre · %s: %s = %d (%s)", name, ev.Formula(), ev.Total, strings.Join(faces, ", "))
}

// RollerName is the name a roll shows when its roller's account has none any more.
func RollerName(name string, byMaster bool) string {
	switch {
	case name != "":
		return name
	case byMaster:
		return "Mestre"
	}
	return "Jogador"
}

// ToProto shapes a roll for a reader that may read it.
func ToProto(id, name string, at time.Time, ev Event) *playv1.FreeRoll {
	mode := playv1.FreeRollMode_FREE_ROLL_MODE_UNSPECIFIED
	switch ev.Mode {
	case advantage:
		mode = playv1.FreeRollMode_FREE_ROLL_MODE_ADVANTAGE
	case disadvantage:
		mode = playv1.FreeRollMode_FREE_ROLL_MODE_DISADVANTAGE
	}
	out := &playv1.FreeRoll{
		Id: id, RollerName: name, ByMaster: ev.ByMaster, Secret: ev.Secret,
		Sides: ev.Sides, Count: ev.Count, Modifier: ev.Modifier, Mode: mode, Total: ev.Total,
		Formula: ev.Formula(), LogText: ev.LogText(name), CreatedAt: timestamppb.New(at),
	}
	for _, d := range ev.Dice {
		out.Dice = append(out.Dice, &playv1.FreeRollDie{Face: d.Face, Discarded: d.Discarded})
	}
	return out
}

// Decode reads the payload of a stored free roll.
func Decode(payload []byte, into *Event) error {
	if err := json.Unmarshal(payload, into); err != nil {
		return fmt.Errorf("read a free roll event: %w", err)
	}
	return nil
}

// Key turns a member's key (1 to 64 characters) into the UUID the session_events column
// keeps: a hash of the member and the key, so two members may use the same text and one member's
// key is unique in the session.
func Key(userID, key string) string {
	sum := sha256.Sum256([]byte(userID + ":" + key))
	var id uuid.UUID
	copy(id[:], sum[:])
	id[6] = id[6]&0x0f | 0x50 // version 5 (a name-based hash)
	id[8] = id[8]&0x3f | 0x80 // variant of RFC 9562
	return id.String()
}
