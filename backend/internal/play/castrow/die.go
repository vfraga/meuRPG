package castrow

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Over the Bardic Inspiration die given outside a combat, from plain values.

// PartyName is the name of a character of the party, "" when it is not in it.
func PartyName(party []link.Character, id string) string {
	if i := slices.IndexFunc(party, func(c link.Character) bool { return c.ID == id }); i >= 0 {
		return party[i].Name
	}
	return ""
}

// BardicTargets are the characters a bard may give a die to, with why not for the ones that hold one (holds).
func BardicTargets(party []link.Character, me link.Character, holds func(characterID string) bool) []*playv1.BardicInspirationTarget {
	var targets []*playv1.BardicInspirationTarget
	for _, c := range party {
		if !c.Player || c.Reserved || c.ID == me.ID {
			continue
		}
		t := &playv1.BardicInspirationTarget{CharacterId: c.ID, Name: c.Name}
		if holds(c.ID) {
			t.DisabledReasonPt = rules.BardicInspirationRefusal(rules.BardicInspirationTarget{CanHear: true, HasDie: true})
		}
		targets = append(targets, t)
	}
	return targets
}

// ResourceOf is a resource of the character's vitals, nil when it has none.
func ResourceOf(v *playv1.CharacterVitals, key string) *playv1.ResourceUsage {
	i := slices.IndexFunc(v.GetResources(), func(r *playv1.ResourceUsage) bool { return r.GetKey() == key })
	if i < 0 {
		return nil
	}
	return v.GetResources()[i]
}
