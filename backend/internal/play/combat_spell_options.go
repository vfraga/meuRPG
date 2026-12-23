package play

import (
	"context"
	"errors"
	"math"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/spelloptions"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The cast options a character's table features offer (the engine's spell_modifier effect). They are what the
// features add to the damage of a spell: a swap of the damage type, a fixed damage, more dice for a higher slot.
// The options without a resource that only add (bonus damage, extra dice) are always on and apply by
// themselves; the others are ticked on the cast sheet (CastSpellRequest.spell_options), and spend a use of
// their resource with the slot. Everything is worked out on link.Spell, so the damage rolls as the spell's own.

// tickedOptions reads and checks the options the caster ticked: each one the spell offers, ticked once, a swap
// with a type it offers. The resource is spent later, with the slot.
func tickedOptions(chosen []*playv1.SpellOptionChoice, mods []link.SpellModifier, sp link.Spell) ([]spelloptions.Tick, error) {
	f := spelloptions.FactsOfSpell(sp)
	var out []spelloptions.Tick
	for _, c := range chosen {
		i := slices.IndexFunc(mods, func(m link.SpellModifier) bool { return m.Key == c.GetKey() })
		if i < 0 || !f.Fits(mods[i]) || spelloptions.AlwaysOn(mods[i]) || slices.ContainsFunc(out, func(t spelloptions.Tick) bool { return t.Mod.Key == c.GetKey() }) {
			return nil, optionRefusal("the spell does not take this option, or it is ticked twice")
		}
		m := mods[i]
		if m.Change == rules.SpellChangeDamageTypeSwap {
			if !slices.Contains(f.SwapTypes(m), c.GetDamageTypeKey()) {
				return nil, optionRefusal("a damage type swap names a new damage type the spell can take")
			}
		} else if c.GetDamageTypeKey() != "" {
			return nil, optionRefusal("only a damage type swap names a damage type")
		}
		out = append(out, spelloptions.Tick{Mod: m, Pick: c.GetDamageTypeKey()})
	}
	return out, nil
}

// optionRefusal is the invalid_argument of a cast option that does not hold.
func optionRefusal(msg string) error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New(msg))
}

// applyTableSpellOptions reads the caster's options for a player's cast and gives the spell what they change.
// It returns the options ticked, whose uses the cast spends.
func (s *Service) applyTableSpellOptions(ctx context.Context, c *combatTx, campaignID string, caster playdb.Combatant, chosen []*playv1.SpellOptionChoice, sp link.Spell, slotLevel int) (link.Spell, []spelloptions.Tick, error) {
	if caster.Kind != kindPlayer {
		if len(chosen) > 0 {
			return sp, nil, optionRefusal("cast options are for a player's character")
		}
		return sp, nil, nil
	}
	sheet, err := s.sheetOf(ctx, c.tx, campaignID, caster)
	if err != nil {
		return sp, nil, err
	}
	mods := sheet.Traits.SpellModifiers
	ticks, err := tickedOptions(chosen, mods, sp)
	if err != nil {
		return sp, nil, err
	}
	return spelloptions.Apply(sp, mods, ticks, slotLevel), ticks, nil
}

// spendTableOptions spends a use of the resource of each option ticked, noting them in the event for the undo.
func (f *castFlow) spendTableOptions(ctx context.Context) error {
	for _, t := range f.ticks {
		if t.Mod.Resource == "" {
			continue
		}
		v, err := f.s.spendResource(ctx, f.c, f.caster.CharacterID, t.Mod.Resource, clamp32(spelloptions.Cost(t.Mod), 1, math.MaxInt32))
		if err != nil {
			return err
		}
		f.out.vitals = append(f.out.vitals, v)
		for range spelloptions.Cost(t.Mod) {
			f.out.made.TableUses = append(f.out.made.TableUses, t.Mod.Resource)
		}
	}
	return nil
}

// tableUsesBack gives back the uses a cast's options spent.
func (u *undoer) tableUsesBack(ctx context.Context, who playdb.Combatant, ev actionEvent) error {
	if who.Kind != kindPlayer {
		return nil
	}
	for _, key := range ev.TableUses {
		v, err := u.s.spendResource(ctx, u.c, who.CharacterID, key, -1)
		if err != nil {
			return err
		}
		u.keep(v)
	}
	return nil
}

// attachTableOptions lists, for each spell of the turn options, the cast options the caster's table features
// offer at the spell's own level. Only a player's character has them.
func (s *Service) attachTableOptions(ctx context.Context, reads *turnReads, who playdb.Combatant, opts *rulesv1.TurnOptions) error {
	if who.Kind != kindPlayer || len(opts.GetSpells()) == 0 {
		return nil
	}
	sheet, err := reads.sheetOf(ctx)
	if err != nil || len(sheet.Traits.SpellModifiers) == 0 {
		return err
	}
	content, err := s.roster.RulesContent(ctx, nil, reads.campaignID)
	if err != nil {
		return err
	}
	vitals, err := reads.vitalsOf(ctx)
	if err != nil {
		return err
	}
	for _, so := range opts.GetSpells() {
		det, ok := content.SpellDetails(so.GetSpell().GetKey())
		if !ok {
			continue
		}
		so.TableOptions = spelloptions.For(spelloptions.FactsOfDetails(det), sheet.Traits.SpellModifiers, vitals)
	}
	return nil
}
