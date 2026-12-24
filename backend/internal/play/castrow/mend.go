package castrow

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/play/effecttext"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Mending on the caster's own creatures (SRD 5.1, "Mending"): a creature whose entry has mending dice recovers them.

// mendingSpell is the one spell that takes a creature as its target.
const mendingSpell = "spell:mending"

// fullPt is why a creature with all its hit points cannot be picked.
const fullPt = "Já está com todos os pontos de vida."

// Target is what a cast did to one target. It is stored with the cast.
type Target struct {
	// ID is the character; empty for a creature of the caster's.
	ID     string `json:"id"`
	Effect string `json:"effect,omitempty"`
	// Amount is the hit points regained (after Disciple of Life), gained as temporary
	// hit points, or added to the maximum; Before and After are the hit points around it.
	Amount int32 `json:"amount,omitempty"`
	Before int32 `json:"before,omitempty"`
	After  int32 `json:"after,omitempty"`
	// Extra is what Disciple of Life added to the healing of this target.
	Extra int32 `json:"extra,omitempty"`
	// Weapon is the weapon a spell was cast on (Magic Weapon).
	Weapon *effecttext.Enchanted `json:"weapon,omitempty"`
	// Said says the result has the line of what the spell did (effecttext.CastLineOf); a cast stored before the line existed has none.
	Said bool `json:"said,omitempty"`
	// AC is the armor class Mage Armor gave.
	AC int32 `json:"ac,omitempty"`
	// Blessed marks the caster's own regained hit points of Blessed Healer, which are
	// not a target the caster picked.
	Blessed bool `json:"blessed,omitempty"`
	// Creature is the creature of the caster's that is the target, and Name what it was called when it was picked. The
	// event of the cast keeps the ID alone (Nameless).
	Creature string `json:"creature,omitempty"`
	Name     string `json:"name,omitempty"`
}

// OfCharacters are the targets that are characters.
func OfCharacters(ts []Target) []Target {
	return slices.DeleteFunc(slices.Clone(ts), func(t Target) bool { return t.Creature != "" })
}

// CreatureOf is the creature among the targets, "" for none.
func CreatureOf(ts []Target) string {
	if i := slices.IndexFunc(ts, func(t Target) bool { return t.Creature != "" }); i >= 0 {
		return ts[i].Creature
	}
	return ""
}

// Nameless is ts with no creature's name, for the payload of an event (ids and keys only).
func Nameless(ts []Target) []Target {
	out := slices.Clone(ts)
	for i := range out {
		out[i].Name = ""
	}
	return out
}

// ReadCreature reads the creature a request names (an ID that is not one stays as sent, and is found by no one), and why
// the request is refused: more than one, another spell, or characters picked too.
func ReadCreature(spell string, ids []string, characters int) (id, why string) {
	switch {
	case len(ids) == 0:
		return "", ""
	case spell != mendingSpell:
		return "", "target_creature_ids is for Mending alone"
	case len(ids) > 1 || characters > 0:
		return "", "Mending touches one thing: one creature, and no character with it"
	}
	if canonical, ok := uid.Canonical(ids[0]); ok {
		return canonical, ""
	}
	return ids[0], ""
}

// mendDice are the mending dice of a creature's entry; ok is false when it has none.
func mendDice(cr link.Creature) (link.Dice, bool) {
	f, ok := rules.ParseDice(cr.MendingDice)
	return link.Dice{Count: f.Count, Sides: f.Sides}, ok
}

// Mendable is the creature id among the caster's living ones when Mending mends it, else nil.
func Mendable(living []link.Creature, id string) *link.Creature {
	i := slices.IndexFunc(living, func(cr link.Creature) bool { return cr.ID == id })
	if i < 0 {
		return nil
	}
	if _, ok := mendDice(living[i]); !ok {
		return nil
	}
	return &living[i]
}

// Hurt is cr when it lost hit points, else nil: a full one takes nothing.
func Hurt(cr *link.Creature) *link.Creature {
	if cr == nil || Full(*cr) {
		return nil
	}
	return cr
}

// Full says the creature has all its hit points.
func Full(cr link.Creature) bool { return cr.HitPointsCurrent >= cr.HitPointsMax }

// IsMending says the spell of the options is Mending.
func IsMending(sp *playv1.CastingSpell) bool { return sp.GetSpell().GetKey() == mendingSpell }

// Options are the targets the creatures are in the options of a caster with Mending: those it mends, a full one off.
func Options(living []link.Creature) []*playv1.CastingTarget {
	var out []*playv1.CastingTarget
	for _, cr := range living {
		if _, ok := mendDice(cr); !ok {
			continue
		}
		t := &playv1.CastingTarget{CreatureId: cr.ID, Name: cr.Name}
		if Full(cr) {
			t.DisabledReasonPt = fullPt
		}
		out = append(out, t)
	}
	return out
}

// Chosen is the creature as the casting keeps it until its time has passed.
func Chosen(cr link.Creature) Target { return Target{Creature: cr.ID, Name: cr.Name} }

// Dice are the mending dice of the creature, which has them (Mendable).
func Dice(cr link.Creature) link.Dice {
	d, _ := mendDice(cr)
	return d
}

// Mended is what a roll of total did to the creature: the hit points go up to its maximum.
func Mended(cr link.Creature, total int) Target {
	after := min(cr.HitPointsCurrent+total, cr.HitPointsMax)
	t := Chosen(cr)
	t.Effect, t.Before, t.After = link.EffectHeal, clamp32(cr.HitPointsCurrent), clamp32(after)
	t.Amount = t.After - t.Before
	return t
}

func clamp32(n int) int32 { return conv.Int32(min(max(n, 0), 1<<30)) }

// Read is ts as a viewer of a caster's cast reads it. Who may not read the caster's creature (reads false) reads a
// mended one as the cast with no creature ends: the caster, narrated.
func Read(ts []Target, casterID string, reads bool) []Target {
	if !reads && slices.ContainsFunc(ts, func(t Target) bool { return t.Creature != "" && t.Effect != "" }) {
		return []Target{{ID: casterID, Effect: link.EffectNarrated}}
	}
	return ts
}

// ViewCreature writes on out what a viewer reads of a creature target. reads is the master and the caster's player: they get
// its line and, while the spell is cast, the dice to roll (by creature). Anyone else gets no line and no dice.
func ViewCreature(out *playv1.OutsideCast, ts []Target, reads bool, dice map[string]link.Dice) {
	for _, t := range ts {
		if t.Creature == "" {
			continue
		}
		if !reads {
			out.DiceCount, out.DiceSides, out.Faces, out.RollTotal, out.Physical = 0, 0, nil, 0, false
			continue
		}
		out.Targets = append(out.Targets, &playv1.OutsideCastTarget{
			Name: t.Name, Effect: EffectProto[t.Effect], Amount: t.Amount, HitPointsBefore: t.Before, HitPointsAfter: t.After,
		})
		if d, ok := dice[t.Creature]; ok && out.GetStatus() == playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING {
			out.DiceCount, out.DiceSides = clamp32(d.Count), clamp32(d.Sides)
		}
	}
}

// DiceOf are the mending dice to roll for each creature, by creature: a full one has none to roll.
func DiceOf(living []link.Creature) map[string]link.Dice {
	dice := map[string]link.Dice{}
	for _, cr := range living {
		if d, ok := mendDice(cr); ok && !Full(cr) {
			dice[cr.ID] = d
		}
	}
	return dice
}
