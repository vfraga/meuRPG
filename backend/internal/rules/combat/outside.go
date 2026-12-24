package combat

import (
	"cmp"
	"slices"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// What a character can cast outside a fight (SRD 5.1, "Spellcasting"): no turn
// and no action economy, so the only limits are the spell being on the sheet, a
// slot being free and, for a ritual, the class being one that casts rituals.

// ReasonNotCastable says the spell can be cast neither with a slot nor as a
// ritual: it is not prepared and no ritual feature reaches it. The sheet never
// lists such a spell, so it is not shown; the code is for a request that names one.
const ReasonNotCastable = "NOT_CASTABLE"

// OutsideSpell is a spell the character may cast outside a combat, with every
// way to cast it.
type OutsideSpell struct {
	Spell rules.SpellEntry
	// Standing is what the sheet says about the spell.
	Standing rules.SpellStanding
	// Slots are the slot levels it can be cast with: at least the spell's level and
	// with a free slot. Empty for a cantrip.
	Slots []SlotChoice
	// CanCast says the spell can be cast the normal way: a cantrip, or a prepared
	// spell with a free slot.
	CanCast bool
	// CanRitual says it can be cast as a ritual (no slot, 10 minutes more).
	CanRitual bool
	// Minutes is how long the normal cast takes (0 for an action, a bonus action
	// or a reaction), and RitualMinutes how long the ritual takes.
	Minutes, RitualMinutes int
	// Grants are the granted_spell effects that give the spell: each is a way to cast it with
	// no slot (or with one, when the grant allows it).
	Grants []OutsideGrant
	// Reason is set when no way works: ReasonNoSlot (with MinLevel), ReasonNoUses (a
	// grant that has none left) or ReasonNotCastable.
	Reason *Reason
}

// OutsideGrant is a SpellGrant outside a fight. RitualOnly says the grant casts the
// spell only as a ritual. SlotPays says a feature's summon has no use left and a free slot may pay it (#874).
type OutsideGrant struct {
	SpellGrant
	RitualOnly, SlotPays bool
}

// Ready says the grant works now: it is at will, or a use is left.
func (g OutsideGrant) Ready() bool { return g.castable() }

// Enabled says some way of casting the spell works now.
func (o OutsideSpell) Enabled() bool {
	return o.CanCast || o.CanRitual || slices.ContainsFunc(o.Grants, func(g OutsideGrant) bool { return g.Ready() || g.SlotPays })
}

// OutsideSpells lists the spells of the sheet the character can cast outside a
// fight: the prepared ones and the ones only a ritual reaches (a wizard's
// spellbook). A spell with neither a free slot nor a ritual stays in the list with
// its reason, so the screen can say why. Cantrips first, then by the spell's
// level and Portuguese name.
func OutsideSpells(d rules.Derived, u Usage) []OutsideSpell {
	var out []OutsideSpell
	for _, cs := range d.Spells {
		st := d.SpellStanding(cs.Spell.Key, cs.Spell.Ritual)
		if !cs.Prepared && !st.CanRitual {
			continue // on the book but not castable now
		}
		sp := cs.Spell
		o := OutsideSpell{
			Spell: sp, Standing: st, CanRitual: st.CanRitual,
			Minutes: rules.CastMinutes(sp.CastingTime, false), RitualMinutes: rules.CastMinutes(sp.CastingTime, true),
		}
		if cs.Prepared {
			o.Slots = slotChoices(d, u, sp.Level)
			o.CanCast = sp.Level == 0 || len(o.Slots) > 0
		}
		switch {
		case o.Enabled():
		case cs.Prepared:
			o.Reason = &Reason{Code: ReasonNoSlot, MinLevel: sp.Level}
		default:
			o.Reason = &Reason{Code: ReasonNotCastable}
		}
		out = append(out, o)
	}
	out = addGrantedOutside(d, u, out)
	slices.SortStableFunc(out, func(a, b OutsideSpell) int {
		if c := cmp.Compare(a.Spell.Level, b.Spell.Level); c != 0 {
			return c
		}
		return strings.Compare(sortName(a.Spell), sortName(b.Spell))
	})
	return out
}

// slotChoices are the free slots a spell of the level can be cast with: the
// slots of the level and above, and the pact slot when it reaches the level.
func slotChoices(d rules.Derived, u Usage, level int) []SlotChoice {
	if level < 1 {
		return nil
	}
	var out []SlotChoice
	for l := level; l <= rules.MaxSlotLevel; l++ {
		if free := SlotsFree(d, u, l); free > 0 {
			out = append(out, SlotChoice{Level: l, Free: free, Total: d.SpellSlots[l-1]})
		}
	}
	if p := d.PactMagic; p != nil && p.SlotLevel >= level {
		if free := PactSlotsFree(d, u); free > 0 {
			out = append(out, SlotChoice{Level: p.SlotLevel, Pact: true, Free: free, Total: p.Slots})
		}
	}
	return out
}

// addGrantedOutside adds the grants to the list: onto the spell they give when the sheet has
// it already, as a spell of their own when the character has it from the grant alone. A grant
// whose casting ability is not picked yet is left out.
func addGrantedOutside(d rules.Derived, u Usage, out []OutsideSpell) []OutsideSpell {
	for _, g := range d.GrantedSpells {
		if g.AbilityPending {
			continue
		}
		grant := OutsideGrant{SpellGrant: GrantOf(d, u, g), RitualOnly: g.RitualOnly}
		grant.SlotPays = g.SlotMinLevel > 0 && !grant.Ready() && len(slotChoices(d, u, max(g.SlotMinLevel, g.Spell.Level))) > 0
		i := slices.IndexFunc(out, func(o OutsideSpell) bool { return o.Spell.Key == g.Spell.Key })
		if i < 0 {
			sp := g.Spell
			out = append(out, OutsideSpell{
				Spell: sp, Standing: d.SpellStanding(sp.Key, sp.Ritual),
				Minutes: rules.CastMinutes(sp.CastingTime, false), RitualMinutes: rules.CastMinutes(sp.CastingTime, true),
			})
			i = len(out) - 1
		}
		out[i].Grants = append(out[i].Grants, grant)
		if out[i].Enabled() {
			out[i].Reason = nil
		} else if out[i].Reason == nil || out[i].Reason.Code == ReasonNotCastable {
			out[i].Reason = &Reason{Code: ReasonNoUses, Recharge: grant.Recharge}
		}
	}
	return out
}
