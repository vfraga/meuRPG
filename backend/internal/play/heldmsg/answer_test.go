package heldmsg

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The master's roll for a player answers in the group check's arm with every field it has.
func TestAnsweredCarriesEveryFieldOfTheMastersRollForAPlayer(t *testing.T) {
	t.Parallel()
	out := &playv1.RollForPlayerResponse{}
	from := out.ProtoReflect()
	fields := from.Descriptor().Fields()
	for i := range fields.Len() {
		from.Set(fields.Get(i), protoreflect.ValueOfMessage(from.NewField(fields.Get(i)).Message()))
	}
	out.GetHeldRollOffer().HoldId = "hold-1"
	res := Answered(out)
	wire, err := proto.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	want := &playv1.RollGroupCheckResponse{}
	if err := proto.Unmarshal(wire, want); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(res.GetGroupCheck(), want) || res.GetNext().GetHoldId() != "hold-1" {
		t.Errorf("Answered() = %v, want the group check %v", res, want)
	}
}
