package heldmsg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"

	"google.golang.org/protobuf/encoding/protowire"
)

// KeptDie is one die that an effect or a maneuver added to a roll that waits: who gave it and the face it showed.
type KeptDie struct {
	EffectID         string
	CharacterID      string
	ManeuverResource string
	Key              string
	Faces            int
	Sign             int
	Face             int32
}

// giver is who gave the die, without the face it showed.
func (d KeptDie) giver() KeptDie {
	d.Face = 0
	return d
}

// keptMark ends the record of the kept dice, after its length.
const keptMark = "\x00meurpg.kept-dice\x00"

// keepsDice says a held roll of the kind keeps the dice that effects added to it.
func keepsDice(kind string) bool {
	switch kind {
	case "scene_check", "group_check", "trap_search", "hint_try":
		return true
	}
	return false
}

// recordField is the number of the field that holds the record after the request. It is in the range protobuf reserves for its
// implementations (19000 to 19999), which no message can declare.
const recordField protowire.Number = 19000

// sizeDigits is the width of the record's length, written in decimal before the mark.
const sizeDigits = 10

// recordOf is the record of the kept dice as it follows the request: one length-delimited protobuf field, so that a reader of
// the whole row reads the request and skips it. Its bytes are the dice as JSON, their length and a mark, read from the end.
func recordOf(dice []byte) []byte {
	value := append(fmt.Appendf(bytes.Clone(dice), "%0*d", sizeDigits, len(dice)), keptMark...)
	return protowire.AppendBytes(protowire.AppendTag(nil, recordField, protowire.BytesType), value)
}

// Join is what the row of a held roll holds: the request as it was sent and, for a kind that keeps dice, one record after it
// (recordOf), written when there are no dice too, so that bytes a caller sent are never read as a record. The record is not a
// field the request declares: the request is what the caller sends and what its idempotency hash reads, so a kept die in it
// would be one a caller could send.
func Join(kind string, body []byte, dice []KeptDie) []byte {
	if !keepsDice(kind) {
		return body
	}
	record, _ := json.Marshal(append([]KeptDie{}, dice...)) // "[]" with no die; strings and integers only
	return append(bytes.Clone(body), recordOf(record)...)
}

// Split is the request and the kept dice of the row of a held roll. A row with no record is the request alone, unchanged,
// and its dice are nil; a record of no die gives an empty list.
func Split(kind string, row []byte) ([]byte, []KeptDie) {
	rest, found := bytes.CutSuffix(row, []byte(keptMark))
	if !keepsDice(kind) || !found || len(rest) < sizeDigits {
		return row, nil
	}
	end := len(rest) - sizeDigits
	size, err := strconv.Atoi(string(rest[end:]))
	if err != nil || size < 0 || size > end {
		return row, nil
	}
	record := rest[end-size : end]
	body, found := bytes.CutSuffix(row, recordOf(record))
	var dice []KeptDie
	if !found || json.Unmarshal(record, &dice) != nil {
		return row, nil
	}
	return body, dice
}

// Counted is what the answer to a held roll counts of the dice that effects add to it: the dice, their typed faces and
// whether the app rolls them. A row with a record gives the faces kept with the question (Matched). A row with none rolls as a
// first call, except that with typed dice and no face in the request it counts no die of an effect: the answer carries no
// face, so it could not be taken otherwise.
func Counted[D any](dice []D, of func(D) KeptDie, kept []KeptDie, typed []int32, inApp bool) ([]D, []int32, bool) {
	switch {
	case kept != nil:
		dice, typed = Matched(dice, of, kept)
		return dice, typed, false
	case !inApp && len(typed) == 0:
		return nil, nil, false
	}
	return dice, typed, inApp
}

// Matched is the dice an answer counts and their faces: each die takes the face kept for the same giver (the effect or the
// maneuver, with its key, sides and sign), the dice of one giver in order. A die with no kept face is left out (an effect
// that began while the question waited), and so is a kept face with no die (one that ended).
func Matched[D any](dice []D, of func(D) KeptDie, kept []KeptDie) ([]D, []int32) {
	var out []D
	var faces []int32
	used := make([]bool, len(kept))
	for _, d := range dice {
		want := of(d).giver()
		for i, k := range kept {
			if !used[i] && k.giver() == want {
				used[i] = true
				out, faces = append(out, d), append(faces, k.Face)
				break
			}
		}
	}
	return out, faces
}
