// Package heldmsg is the messages of a held action (RN-31) over their own values: what the request it keeps says, what the gate pins
// in it and the response of its answer.
package heldmsg

import (
	"fmt"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// SameApartFromPins says the request sent is the one the hold kept but for what the gate pins in a held one, and for the
// confirmed rules it leaves out: every one the kept request has must be among those sent.
func SameApartFromPins(sent, kept proto.Message) bool {
	unpin := func(m proto.Message) proto.Message {
		c := proto.Clone(m)
		if r, ok := c.(*playv1.RollAttackRequest); ok {
			r.RollMode, r.ModeReason, r.D20Faces, r.PowerAttackPin = 0, "", nil, nil
		}
		for _, name := range []protoreflect.Name{"confirmed_rules", "duplicate_pin"} {
			if f := c.ProtoReflect().Descriptor().Fields().ByName(name); f != nil {
				c.ProtoReflect().Clear(f)
			}
		}
		return c
	}
	rules := func(m proto.Message) []playv1.MasterRule {
		c, _ := m.(interface{ GetConfirmedRules() []playv1.MasterRule })
		if c == nil {
			return nil
		}
		return c.GetConfirmedRules()
	}
	named := rules(sent)
	return proto.Equal(unpin(sent), unpin(kept)) && !slices.ContainsFunc(rules(kept), func(r playv1.MasterRule) bool { return !slices.Contains(named, r) })
}

// PinFaces keeps both d20 of a weapon attack rolled with advantage or disadvantage in the request, so that the answer settles this
// roll and not another. A request of another kind is left as it is.
func PinFaces(req proto.Message, faces []int32) {
	r, ok := req.(*playv1.RollAttackRequest)
	if !ok {
		return
	}
	sent := len(r.D20Faces) > 0 // a die typed as a list of one is kept as such: the answer asks for the roll again
	r.D20Faces = nil
	if len(faces) > 1 || sent {
		r.D20Faces = faces
	}
}

// OnOffer says the attack answers the opportunity offer and is not the request of ownKey (that attack itself: a retry of it, or its
// replay). An ownKey of "" counts every attack on the offer.
func OnOffer(req *playv1.RollAttackRequest, offerID, ownKey string) bool {
	return strings.EqualFold(req.GetOpportunityOfferId(), offerID) && (ownKey == "" || req.GetIdempotencyKey() != ownKey)
}

// OutsideDie is the response of the path that was run again for the die of a roll out of a combat, in the arm of the oneof it
// belongs to.
func OutsideDie(out any) *playv1.AnswerOutsideInspirationResponse {
	res := &playv1.AnswerOutsideInspirationResponse{}
	switch o := out.(type) {
	case *playv1.RollSceneCheckResponse:
		res.Result = &playv1.AnswerOutsideInspirationResponse_SceneCheck{SceneCheck: o}
	case *playv1.RollGroupCheckResponse:
		res.Result = &playv1.AnswerOutsideInspirationResponse_GroupCheck{GroupCheck: o}
	case *playv1.SearchForTrapsResponse:
		res.Result = &playv1.AnswerOutsideInspirationResponse_TrapSearch{TrapSearch: o}
	case *playv1.TryPuzzleHintResponse:
		res.Result = &playv1.AnswerOutsideInspirationResponse_HintTry{HintTry: o}
	case *playv1.CastSpellResponse:
		res.Result = &playv1.AnswerOutsideInspirationResponse_SpellCast{SpellCast: o}
	case *playv1.RollEffectSaveResponse:
		res.Result = &playv1.AnswerOutsideInspirationResponse_EffectSave{EffectSave: o}
	case *playv1.ResolveConcentrationSaveResponse:
		res.Result = &playv1.AnswerOutsideInspirationResponse_ConcentrationSave{ConcentrationSave: o}
	}
	return res
}

// OutsideLucky is the response of the path that was run again, in the arm of the oneof it belongs to.
func OutsideLucky(out any) *playv1.AnswerOutsideLuckyResponse {
	res := &playv1.AnswerOutsideLuckyResponse{}
	switch o := out.(type) {
	case *playv1.RollSceneCheckResponse:
		res.Result = &playv1.AnswerOutsideLuckyResponse_SceneCheck{SceneCheck: o}
	case *playv1.RollGroupCheckResponse:
		res.Result = &playv1.AnswerOutsideLuckyResponse_GroupCheck{GroupCheck: o}
	case *playv1.SearchForTrapsResponse:
		res.Result = &playv1.AnswerOutsideLuckyResponse_TrapSearch{TrapSearch: o}
	case *playv1.TryPuzzleHintResponse:
		res.Result = &playv1.AnswerOutsideLuckyResponse_HintTry{HintTry: o}
	case *playv1.CastSpellResponse:
		res.Result = &playv1.AnswerOutsideLuckyResponse_SpellCast{SpellCast: o}
	case *playv1.RollEffectSaveResponse:
		res.Result = &playv1.AnswerOutsideLuckyResponse_EffectSave{EffectSave: o}
	case *playv1.ResolveConcentrationSaveResponse:
		res.Result = &playv1.AnswerOutsideLuckyResponse_ConcentrationSave{ConcentrationSave: o}
	}
	return res
}

// AnyAttack says one of the kept requests of weapon attacks matches.
func AnyAttack(kept [][]byte, match func(*playv1.RollAttackRequest) bool) (bool, error) {
	for _, request := range kept {
		var req playv1.RollAttackRequest
		if err := proto.Unmarshal(request, &req); err != nil {
			return false, fmt.Errorf("read a held attack: %w", err)
		}
		if match(&req) {
			return true, nil
		}
	}
	return false, nil
}
