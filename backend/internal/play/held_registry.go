package play

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/anypb"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/heldmsg"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// heldKindDef is what a kind of held roll does that the gate cannot know.
type heldKindDef struct {
	// ownKindOnly says only the holds of this very kind refuse it, and are forgotten when stale: the weapon attack
	// shares the table with the combatant's other rolls, which heldBlocked, called first by its path, refuses it
	// for (and does not when a reaction window replays the attack, a case the gate keeps as it was).
	ownKindOnly bool
	// rerun runs the request the hold kept again, with the answer in the context, by the very path that
	// held it, and gives the path's own response; key is the key the roll settles under.
	rerun func(ctx context.Context, s *Service, h heldRoll, key string) (proto.Message, error)
	// offerOf is the attack and the target a question names (the weapon attack only).
	offerOf func(h heldRoll) (attackKey, targetID string)
	// withFaces pins the d20 a roll was made with in the request the hold keeps (the weapon attack only: a
	// roll with advantage or disadvantage keeps both dice).
	withFaces func(req proto.Message, faces []int)
	// ownRoll says the path rolls its own d20 when nothing is asked, so the gate gives it nothing back then.
	// Today's behavior, pinned by the tests of the group check and of the trap search; they keep rollCheck
	// and the second die of a Perception search.
	ownRoll bool
	// rerollApplies is the word of the reroll rules that cover the kind (rules.RollApplies*: "attack", "check" or "save"),
	// "" for a kind no reroll rule reaches (held_reroll.go).
	rerollApplies string
}

// pinned is the request to keep with a roll: as the caller pinned it, with the dice of the roll.
func (d heldKindDef) pinned(req proto.Message, faces []int) ([]byte, error) {
	if d.withFaces != nil {
		d.withFaces(req, faces)
	}
	return proto.Marshal(req) //nolint:wrapcheck // the gate wraps it
}

// heldRegistry is the registry of the kinds of held roll. It is filled by init, not by its declaration: the
// paths it runs again read it, and Go refuses an initialization that would go round.
var heldRegistry map[heldKind]heldKindDef

func init() {
	heldRegistry = map[heldKind]heldKindDef{
		heldWeaponAttack: {
			ownKindOnly: true,
			rerun:       rerunAttack, offerOf: attackOfRequest, withFaces: pinAttackFaces, rerollApplies: rules.RollAppliesAttack,
		},
		heldSpellAttack:       {rerun: registerRerun((*Service).castSpellAgain), rerollApplies: rules.RollAppliesAttack},
		heldEffectSave:        {rerun: registerRerun((*Service).RollEffectSave), rerollApplies: rules.RollAppliesSave},
		heldConcentrationSave: {rerun: registerRerun((*Service).ResolveConcentrationSave), rerollApplies: rules.RollAppliesSave},
		heldSceneCheck:        {rerun: registerRerun((*Service).RollSceneCheck), rerollApplies: rules.RollAppliesCheck},
		heldGroupCheck:        {rerun: rerunGroupCheck, ownRoll: true, rerollApplies: rules.RollAppliesCheck},
		heldTrapSearch:        {rerun: registerRerun((*Service).SearchForTraps), ownRoll: true},
		heldHintTry:           {rerun: registerRerun((*Service).TryPuzzleHint)},
		heldDeathSave:         {rerun: registerRerun((*Service).RollDeathSave)},
		heldHide:              {rerun: registerRerun((*Service).Hide)},
		heldCounterspell:      {rerun: registerRerun((*Service).AnswerReaction)},
		heldContest:           {rerun: rerunContest},
		heldInitiative:        {rerun: registerRerun((*Service).SubmitInitiative)},
		heldMountSave:         {rerun: registerRerun((*Service).RollMountSave), rerollApplies: rules.RollAppliesSave},
		heldNpcCheck:          {rerun: rerunNpcCheck},
	}
}

// registerRerun is the rerun of a path: it reads the request the hold kept and calls the path with it.
func registerRerun[Req, Res any, PReq interface {
	*Req
	proto.Message
}, PRes interface {
	*Res
	proto.Message
}](path func(*Service, context.Context, *connect.Request[Req]) (*connect.Response[Res], error)) func(context.Context, *Service, heldRoll, string) (proto.Message, error) {
	return func(ctx context.Context, s *Service, h heldRoll, key string) (proto.Message, error) {
		orig := PReq(new(Req))
		if err := proto.Unmarshal(h.Request, orig); err != nil {
			return nil, s.dbError(ctx, "read the held roll", err)
		}
		if h.Window {
			underKey(orig, key)
		}
		out, err := path(s, ctx, connect.NewRequest((*Req)(orig)))
		if err != nil {
			return nil, err
		}
		return PRes(out.Msg), nil
	}
}

// underKey puts the request under the idempotency key given. The request that a reaction window held has its key on the event that
// held it (a retry of the request answers with that event), so the roll the window's replay held is answered, and the path run
// again, under the answer's own key: under the request's, the path finds the held event, takes the run for a retry and writes nothing.
func underKey(req proto.Message, key string) {
	m := req.ProtoReflect()
	if f := m.Descriptor().Fields().ByName("idempotency_key"); f != nil {
		m.Set(f, protoreflect.ValueOfString(key))
	}
}

// groupRequest is the request of a group check's roll: the player's own (RollGroupCheck) or the master's for a player
// (RollForPlayer).
type groupRequest interface {
	proto.Message
	GetGroupCheckId() string
}

// heldGroupRequest is the empty request, of the kind a group check's hold kept, to read it into. The hold's roller says
// which: the master rolled it when the user who rolled is not the character's player.
func (s *Service) heldGroupRequest(ctx context.Context, h heldRoll) (groupRequest, error) {
	role, err := s.holdRollerRole(ctx, h)
	if err != nil {
		return nil, err
	}
	if role == authz.RoleMaster {
		return new(playv1.RollForPlayerRequest), nil
	}
	return new(playv1.RollGroupCheckRequest), nil
}

// rerunGroupCheck runs a group check's roll again: the player's own roll or the master's for a player (heldGroupRequest).
func rerunGroupCheck(ctx context.Context, s *Service, h heldRoll, key string) (proto.Message, error) {
	kind, err := s.heldGroupRequest(ctx, h)
	if err != nil {
		return nil, err
	}
	if _, ok := kind.(*playv1.RollForPlayerRequest); ok {
		return registerRerun((*Service).RollForPlayer)(ctx, s, h, key)
	}
	return registerRerun((*Service).RollGroupCheck)(ctx, s, h, key)
}

// rerunContest runs a contest's roll again: the initiator's (StartContest) or the defender's (RespondContest), which the
// request the hold kept says (it is kept as an Any, since both are the one kind of held roll).
func rerunContest(ctx context.Context, s *Service, h heldRoll, key string) (proto.Message, error) {
	var kept anypb.Any
	if err := proto.Unmarshal(h.Request, &kept); err != nil {
		return nil, s.dbError(ctx, "read the held roll", err)
	}
	req, err := kept.UnmarshalNew()
	if err != nil {
		return nil, s.dbError(ctx, "read the held roll", err)
	}
	if h.Window {
		underKey(req, key)
	}
	switch r := req.(type) {
	case *playv1.StartContestRequest:
		out, err := s.StartContest(ctx, connect.NewRequest(r))
		if err != nil {
			return nil, err
		}
		return out.Msg, nil
	case *playv1.RespondContestRequest:
		out, err := s.RespondContest(ctx, connect.NewRequest(r))
		if err != nil {
			return nil, err
		}
		return out.Msg, nil
	}
	return nil, s.dbError(ctx, "read the held roll", fmt.Errorf("a held contest of request %T", req))
}

// rerunAttack runs the weapon attack again. The attack that a reaction window held first has its event
// under the request's key: the question's answer settles under the answer's own.
func rerunAttack(ctx context.Context, s *Service, h heldRoll, key string) (proto.Message, error) {
	var orig playv1.RollAttackRequest
	if err := proto.Unmarshal(h.Request, &orig); err != nil {
		return nil, s.dbError(ctx, "read the held roll", err)
	}
	if h.Window {
		orig.IdempotencyKey = key
	}
	out, err := s.rollAttackAgain(ctx, connect.NewRequest(&orig))
	if err != nil {
		return nil, err
	}
	return out.Msg, nil
}

// retryOfHeld says the request is the retry of one that was held for a die and answered: its event was written under the
// request's key from the request the hold kept, which differs from the one sent only in what the gate pinned (the mode and
// its reason, both d20 of a pair) and in the confirmations it left out. The retry is the same request when the kept one gives
// the stored hash.
func retryOfHeld(msg interface {
	proto.Message
	GetCampaignId() string
	GetIdempotencyKey() string
},
) func(ctx context.Context, q *playdb.Queries, stored *string) bool {
	return func(ctx context.Context, q *playdb.Queries, stored *string) bool {
		row, err := q.GetInspirationHoldByKey(ctx, playdb.GetInspirationHoldByKeyParams{CampaignID: msg.GetCampaignId(), IdempotencyKey: msg.GetIdempotencyKey()})
		if err != nil {
			return false
		}
		pinned := msg.ProtoReflect().New().Interface()
		if row.WindowHold || unmarshalKept(row.Request, pinned) != nil {
			return false
		}
		return !hashDiffers(stored, idem.Hash(pinned)) && heldmsg.SameApartFromPins(msg, pinned)
	}
}

// unmarshalKept reads the request a hold kept into req, which a hold that two paths share keeps with its type (keptAs).
func unmarshalKept(body []byte, req proto.Message) error {
	var kept anypb.Any
	if proto.Unmarshal(body, &kept) == nil && kept.MessageName() == req.ProtoReflect().Descriptor().FullName() {
		if err := kept.UnmarshalTo(req); err != nil {
			return fmt.Errorf("read the kept request with its type: %w", err)
		}
		return nil
	}
	if err := proto.Unmarshal(body, req); err != nil {
		return fmt.Errorf("read the kept request: %w", err)
	}
	return nil
}

// attackOfRequest is the attack and the target of the request a weapon attack's hold kept.
func attackOfRequest(h heldRoll) (attackKey, targetID string) {
	var orig playv1.RollAttackRequest
	_ = proto.Unmarshal(h.Request, &orig) // a request this module wrote
	return orig.GetAttackKey(), orig.GetTargetId()
}

// pinAttackFaces keeps the dice of a held weapon attack in its request (heldmsg.PinFaces).
func pinAttackFaces(req proto.Message, faces []int) { heldmsg.PinFaces(req, faces32(faces)) }

// rerunNpcCheck is the rerun of an NPC's check, and it runs nothing: the master's d20 is rolled once and kept, and the check settles by
// the bards' answers (AnswerHeldRoll's cutting_words arm, answerNpcCheck), by the master's skip, or when a combat opens or the session
// ends, none of which goes through a rerun (the gate's classes never admit the kind, held_store.go). It refuses, with an internal error
// and no write, a path that reaches it by mistake: closing the check here with the dice taken off so far would settle it under a key of
// the gate's, which the check's own paths (skipNpcCheck, settleNpcCheck) own.
func rerunNpcCheck(ctx context.Context, s *Service, h heldRoll, key string) (proto.Message, error) {
	return nil, s.dbError(ctx, "settle the held check", fmt.Errorf("the held check %s is settled by its bards' answers or by the master's skip, key %s", h.ID, key))
}
