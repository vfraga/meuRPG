package heldmsg_test

import (
	"bytes"
	"slices"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/heldmsg"
)

func TestARowOfAKeptRollIsTheRequestAndItsDice(t *testing.T) {
	dice := []heldmsg.KeptDie{{EffectID: "e", CharacterID: "c", Key: "spell:guidance", Faces: 4, Sign: 1, Face: 3}}
	for _, kind := range []string{"scene_check", "group_check", "trap_search", "hint_try"} {
		for _, kept := range [][]heldmsg.KeptDie{dice, nil} {
			body, got := heldmsg.Split(kind, heldmsg.Join(kind, []byte("request"), kept))
			if string(body) != "request" || got == nil || !slices.Equal(got, kept) {
				t.Errorf("%s: Split(Join(%v)) = %q, %v", kind, kept, body, got)
			}
		}
	}
}

// A request ends as the caller sent it when its row has a record of its own, even one that reads as a record.
func TestBytesACallerSentAreNotReadAsARecord(t *testing.T) {
	forged := heldmsg.Join("scene_check", []byte("request"), []heldmsg.KeptDie{{Face: 4}})
	body, dice := heldmsg.Split("scene_check", heldmsg.Join("scene_check", forged, nil))
	if !bytes.Equal(body, forged) || len(dice) != 0 {
		t.Errorf("Split() = %q, %v; want the bytes sent and no dice", body, dice)
	}
}

func TestARowWithNoRecordIsTheRequestAlone(t *testing.T) {
	mark := "\x00meurpg.kept-dice\x00"
	// wrapped is a record as Join writes it, one field after the request, over any bytes and any length.
	wrapped := func(record, length string) string {
		field := protowire.AppendTag([]byte("r"), 19000, protowire.BytesType)
		return string(protowire.AppendString(field, record+length+mark))
	}
	for name, row := range map[string]string{
		"an old row":           "request",
		"an empty row":         "",
		"a mark alone":         mark,
		"a length too short":   "r[]02" + mark,
		"a length too long":    wrapped("[]", "0000000999"),
		"a negative length":    wrapped("[]", "-000000001"),
		"a length not decimal": wrapped("[]", "00000000x2"),
		"a record not of dice": wrapped("{", "0000000001"),
		"a record not wrapped": "r[]0000000002" + mark,
	} {
		body, dice := heldmsg.Split("scene_check", []byte(row))
		if string(body) != row || dice != nil {
			t.Errorf("%s: Split() = %q, %v; want the row unchanged", name, body, dice)
		}
	}
}

func TestOtherKindsKeepNoRecord(t *testing.T) {
	row := heldmsg.Join("weapon_attack", []byte("request"), []heldmsg.KeptDie{{Face: 4}})
	if body, dice := heldmsg.Split("weapon_attack", row); string(row) != "request" || string(body) != "request" || dice != nil {
		t.Errorf("row %q, Split() = %q, %v; want the request alone", row, body, dice)
	}
}

func TestMatchedGivesEachDieTheFaceKeptForItsGiver(t *testing.T) {
	die := func(effect string, sides, sign int) heldmsg.KeptDie {
		return heldmsg.KeptDie{EffectID: effect, Faces: sides, Sign: sign}
	}
	face := func(d heldmsg.KeptDie, f int32) heldmsg.KeptDie { d.Face = f; return d }
	maneuver := heldmsg.KeptDie{ManeuverResource: "dice", Key: "look", Faces: 8, Sign: 1}
	kept := []heldmsg.KeptDie{face(die("guidance", 4, 1), 2), face(die("two", 6, 1), 5), face(die("two", 6, 1), 6), face(maneuver, 7)}
	for _, c := range []struct {
		name  string
		now   []heldmsg.KeptDie
		faces []int32
	}{
		{"the same dice", []heldmsg.KeptDie{die("guidance", 4, 1), die("two", 6, 1), die("two", 6, 1), maneuver}, []int32{2, 5, 6, 7}},
		{"the first ended", []heldmsg.KeptDie{maneuver}, []int32{7}},
		{"another effect in its place", []heldmsg.KeptDie{die("recast", 4, 1), maneuver}, []int32{7}},
		{"the sign changed", []heldmsg.KeptDie{die("guidance", 4, -1)}, nil},
		{"one more die of a giver", []heldmsg.KeptDie{die("guidance", 4, 1), die("guidance", 4, 1)}, []int32{2}},
	} {
		got, faces := heldmsg.Matched(c.now, func(d heldmsg.KeptDie) heldmsg.KeptDie { return d }, kept)
		if !slices.Equal(faces, c.faces) || len(got) != len(faces) {
			t.Errorf("%s: Matched() = %v, %v; want faces %v", c.name, got, faces, c.faces)
		}
	}
}

// The revision before this one reads the whole row as the request (docs/operations/runbook.md, rolling back): the record is a
// field of a reserved number, which it reads past.
func TestARowOfAKeptRollReadsAsItsRequest(t *testing.T) {
	dice := []heldmsg.KeptDie{{EffectID: "e", CharacterID: "c", Key: "spell:guidance", Faces: 4, Sign: 1, Face: 3}}
	for kind, req := range map[string]proto.Message{
		"scene_check": &playv1.RollSceneCheckRequest{CampaignId: "c", ActionId: "a", IdempotencyKey: "k", Roll: &playv1.RollSceneCheckRequest_D20Face{D20Face: 7}},
		"group_check": &playv1.RollGroupCheckRequest{CampaignId: "c", GroupCheckId: "g", IdempotencyKey: "k", ExtraDieFaces: []int32{3}},
		"trap_search": &playv1.SearchForTrapsRequest{CampaignId: "c", IdempotencyKey: "k"},
		"hint_try":    &playv1.TryPuzzleHintRequest{CampaignId: "c", IdempotencyKey: "k"},
	} {
		sent, err := proto.Marshal(req)
		if err != nil {
			t.Fatalf("%s: Marshal() error = %v", kind, err)
		}
		row := heldmsg.Join(kind, sent, dice)
		got := req.ProtoReflect().New().Interface()
		if err := proto.Unmarshal(row, got); err != nil {
			t.Errorf("%s: Unmarshal() of the row error = %v", kind, err)
			continue
		}
		got.ProtoReflect().SetUnknown(nil)
		if !proto.Equal(got, req) {
			t.Errorf("%s: the row reads as %v, want %v", kind, got, req)
		}
		if body, kept := heldmsg.Split(kind, row); !bytes.Equal(body, sent) || !slices.Equal(kept, dice) {
			t.Errorf("%s: Split() = %x, %v; want the bytes sent and the dice", kind, body, kept)
		}
	}
}

// A caller may send a field of the record's number: it stays in the request, and the dice are the server's.
func TestAReservedFieldACallerSentStaysInTheRequest(t *testing.T) {
	forged := []byte(`[{"Face":4}]0000000012` + "\x00meurpg.kept-dice\x00")
	sent := protowire.AppendBytes(protowire.AppendTag([]byte("request"), 19000, protowire.BytesType), forged)
	dice := []heldmsg.KeptDie{{Face: 2}}
	body, kept := heldmsg.Split("scene_check", heldmsg.Join("scene_check", sent, dice))
	if !bytes.Equal(body, sent) || !slices.Equal(kept, dice) {
		t.Errorf("Split() = %q, %v; want the bytes sent and the server's dice", body, kept)
	}
}
