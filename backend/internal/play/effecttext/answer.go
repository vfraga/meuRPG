package effecttext

import (
	"errors"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Answer is how a RollEffectSave request answers the saving throw.
type Answer struct {
	InApp bool
	// Typed is the face of a physical d20, and TypedFaces the two of a roll with advantage or disadvantage.
	Typed          int
	TypedFaces     []int
	Delegate, Skip bool
}

// AnswerOf reads how an effect's saving throw is answered; its error says what is wrong with the request.
func AnswerOf(msg *playv1.RollEffectSaveRequest) (a Answer, err error) {
	bad := errors.New
	switch roll := msg.GetRoll().(type) {
	case *playv1.RollEffectSaveRequest_RollInApp:
		if !roll.RollInApp {
			return a, bad("roll_in_app must be true")
		}
		a.InApp = true
	case *playv1.RollEffectSaveRequest_D20Face:
		a.Typed = int(roll.D20Face)
		if a.Typed < 1 || a.Typed > 20 {
			return a, bad("d20_face must be 1 to 20")
		}
		if msg.SecondD20Face != nil {
			a.TypedFaces = []int{a.Typed, int(msg.GetSecondD20Face())}
		}
	case *playv1.RollEffectSaveRequest_DelegateToMaster:
		if !roll.DelegateToMaster {
			return a, bad("delegate_to_master must be true")
		}
		a.Delegate = true
	case *playv1.RollEffectSaveRequest_Skip:
		if !roll.Skip {
			return a, bad("skip must be true")
		}
		a.Skip = true
	default:
		return a, bad("set roll_in_app, d20_face, delegate_to_master or skip")
	}
	return a, nil
}
