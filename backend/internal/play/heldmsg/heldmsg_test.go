package heldmsg

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

func TestPinFacesKeepsAPairOrATypedList(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		sent  []int32
		faces []int32
		want  []int32
	}{
		{"a pair", nil, []int32{14, 3}, []int32{14, 3}},
		{"one die typed as a list", []int32{14}, []int32{14}, []int32{14}},
		{"one die", nil, []int32{14}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := &playv1.RollAttackRequest{D20Faces: tc.sent}
			PinFaces(req, tc.faces)
			if got := req.GetD20Faces(); !slices.Equal(got, tc.want) {
				t.Errorf("PinFaces() kept %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSameApartFromPinsIgnoresOnlyThePins(t *testing.T) {
	t.Parallel()
	sent := &playv1.RollAttackRequest{AttackKey: "a"}
	pinned := &playv1.RollAttackRequest{AttackKey: "a", ModeReason: "r", D20Faces: []int32{2, 3}}
	if !SameApartFromPins(sent, pinned) {
		t.Error("SameApartFromPins() = false for the pinned request of the same attack")
	}
	if SameApartFromPins(sent, &playv1.RollAttackRequest{AttackKey: "b"}) {
		t.Error("SameApartFromPins() = true for another attack")
	}
}

func TestOnOfferLeavesOutTheAttackOfTheSameKey(t *testing.T) {
	t.Parallel()
	req := &playv1.RollAttackRequest{OpportunityOfferId: "AB", IdempotencyKey: "k"}
	cases := []struct {
		name, offer, key string
		want             bool
	}{
		{"another call", "ab", "other", true},
		{"a call with no key", "ab", "", true},
		{"the same key", "ab", "k", false},
		{"another offer", "cd", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := OnOffer(req, tc.offer, tc.key); got != tc.want {
				t.Errorf("OnOffer(%q, %q) = %v, want %v", tc.offer, tc.key, got, tc.want)
			}
		})
	}
}

func TestAnyAttackReadsTheKeptRequestsUntilOneMatches(t *testing.T) {
	t.Parallel()
	kept := func(key string) []byte {
		b, err := proto.Marshal(&playv1.RollAttackRequest{AttackKey: key})
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		return b
	}
	is := func(key string) func(*playv1.RollAttackRequest) bool {
		return func(r *playv1.RollAttackRequest) bool { return r.GetAttackKey() == key }
	}
	cases := []struct {
		name    string
		kept    [][]byte
		key     string
		want    bool
		wantErr bool
	}{
		{"the second one", [][]byte{kept("a"), kept("b")}, "b", true, false},
		{"none", [][]byte{kept("a")}, "b", false, false},
		{"nothing kept", nil, "a", false, false},
		{"unreadable", [][]byte{{0xff}}, "a", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := AnyAttack(tc.kept, is(tc.key))
			if got != tc.want || (err != nil) != tc.wantErr {
				t.Errorf("AnyAttack() = %v, %v; want %v, error %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestOutsideAnswersPutTheResponseInItsArm(t *testing.T) {
	t.Parallel()
	out := &playv1.RollGroupCheckResponse{}
	if got := OutsideDie(out).GetGroupCheck(); got != out {
		t.Errorf("OutsideDie() group check = %v, want the response", got)
	}
	if got := OutsideLucky(out).GetGroupCheck(); got != out {
		t.Errorf("OutsideLucky() group check = %v, want the response", got)
	}
	if OutsideDie("other").GetResult() != nil || OutsideLucky("other").GetResult() != nil {
		t.Error("a response of another type has an arm, want none")
	}
}

func TestAnsweredPutsTheResponseAndTheNextQuestionInItsArm(t *testing.T) {
	next := &playv1.HeldRollOffer{}
	death := Answered(&playv1.RollDeathSaveResponse{HeldRollOffer: next})
	if death.GetDeathSave() == nil || death.GetNext() != next {
		t.Errorf("a death save's answer = %v, want its arm and the next question", death)
	}
	group := Answered(&playv1.RollForPlayerResponse{HeldRollOffer: next})
	if group.GetGroupCheck() == nil || group.GetNext() != next {
		t.Errorf("the master's roll for a player = %v, want the group check's arm and the next question", group)
	}
}
