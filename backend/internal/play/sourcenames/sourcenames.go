// Package sourcenames finds, in an answer of the play service, the messages that name a feature next to its content key.
//
// A roll that a feature changed names the feature in Portuguese next to its content key (Reroll.source_name,
// RerollQuestion.source_name and every treated_as_source_name), so the screen can say "Dado Sortudo da Mesa" for a table
// feature, not only for the SRD ones it knows. The name is added to the answer of an RPC, after every rule of who reads
// what has run (RN-10, RN-20): it follows the key, so only where the key is. An entry retired or switched off has no name (RN-23).
package sourcenames

import (
	"sync"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// Pair is a key field of a message type and the field that carries its name.
type Pair struct{ Key, Name protoreflect.Name }

// Fields is every message type that names a feature next to its content key. A test fails when a message of the
// protos has such a pair that is missing here, so a new field cannot go unnamed by accident.
var Fields = map[protoreflect.FullName][]Pair{
	"meurpg.play.v1.Reroll":                   {{Key: "source_key", Name: "source_name"}},
	"meurpg.play.v1.CountedDie":               {{Key: "source_key", Name: "source_name"}},
	"meurpg.play.v1.RerollQuestion":           {{Key: "source_key", Name: "source_name"}},
	"meurpg.play.v1.DiceRoll":                 {{Key: "treated_as_source", Name: "treated_as_source_name"}},
	"meurpg.play.v1.CheckRoll":                {{Key: "treated_as_source", Name: "treated_as_source_name"}},
	"meurpg.play.v1.EffectSaveResult":         {{Key: "treated_as_source", Name: "treated_as_source_name"}},
	"meurpg.play.v1.CombatLogHitRider":        {{Key: "treated_as_source", Name: "treated_as_source_name"}},
	"meurpg.play.v1.CombatLogEffect":          {{Key: "treated_as_source", Name: "treated_as_source_name"}},
	"meurpg.play.v1.ChannelDivinityTurn":      {{Key: "treated_as_source", Name: "treated_as_source_name"}},
	"meurpg.play.v1.LegendaryResistanceOffer": {{Key: "treated_as_source", Name: "treated_as_source_name"}},
	"meurpg.play.v1.Combatant":                {{Key: "initiative_treated_as_source", Name: "initiative_treated_as_source_name"}},
}

// canName says whether a response of this type can hold a message that names a source: the type itself or any message
// reachable through its fields. It is worked out once per type, so the walk skips the answers that cannot.
var canName sync.Map // protoreflect.FullName -> bool

// CanName says whether a response of this type can hold a message that names a source.
func CanName(md protoreflect.MessageDescriptor) bool {
	if v, ok := canName.Load(md.FullName()); ok {
		if can, isBool := v.(bool); isBool {
			return can
		}
	}
	ok := reaches(md, map[protoreflect.FullName]bool{})
	canName.Store(md.FullName(), ok)
	return ok
}

func reaches(md protoreflect.MessageDescriptor, seen map[protoreflect.FullName]bool) bool {
	if _, ok := Fields[md.FullName()]; ok {
		return true
	}
	if seen[md.FullName()] {
		return false
	}
	seen[md.FullName()] = true
	fields := md.Fields()
	for i := range fields.Len() {
		fd := fields.Get(i)
		if fd.IsMap() {
			fd = fd.MapValue()
		}
		if m := fd.Message(); m != nil && reaches(m, seen) {
			return true
		}
	}
	return false
}

// Found is a message of a response that carries a key to name.
type Found struct {
	Msg   protoreflect.Message
	Pairs []Pair
}

// Collect appends to out every message of m that carries a key to name.
func Collect(m protoreflect.Message, out *[]Found) {
	if !CanName(m.Descriptor()) {
		return
	}
	if ps := Fields[m.Descriptor().FullName()]; len(ps) > 0 {
		*out = append(*out, Found{Msg: m, Pairs: ps})
	}
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case fd.IsMap():
			if fd.MapValue().Message() != nil {
				v.Map().Range(func(_ protoreflect.MapKey, mv protoreflect.Value) bool {
					Collect(mv.Message(), out)
					return true
				})
			}
		case fd.Message() == nil:
		case fd.IsList():
			for i := range v.List().Len() {
				Collect(v.List().Get(i).Message(), out)
			}
		default:
			Collect(v.Message(), out)
		}
		return true
	})
}
