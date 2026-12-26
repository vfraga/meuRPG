package play

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/spelloptions"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The die of a table option's bonus damage (#874): a part on every damage of a casting that could be rolled first.

// dieParts are the dice as parts of a damage of the casting.
func dieParts(dies []link.Die, castID string) []partRecord {
	var out []partRecord
	for _, d := range dies {
		out = append(out, partRecord{
			Key: combat.ExtraCastDie + d.Key, Label: d.NamePT, Kind: partAuto, Count: clamp32(d.Count, 0, 100), Sides: clamp32(d.Sides, 0, 100),
			DamageType: d.DamageType, Source: d.Key, Cast: castID, Selected: true, Available: true,
		})
	}
	return out
}

// addCastDies stores the parts of a spell's damage that has more than its own: its own, then the dice of the cast, then more.
func addCastDies(ctx context.Context, c *combatTx, pendingID, name string, dmg link.Dice, dies []link.Die, more ...partRecord) error {
	if len(dies)+len(more) == 0 {
		return nil
	}
	own := link.Attack{Name: cmp.Or(name, "Dano da magia"), DiceCount: dmg.Count, DiceSides: dmg.Sides, DamageType: dmg.DamageType}
	_, err := storeBonusParts(ctx, c, own, dmg.Bonus, pendingID, append(dieParts(dies, c.castID), more...))
	return err
}

// spellAttackParts are the spell's own damage, its first type or none (no attack spell of the SRD lists a second), and
// what the caster's spells add to the hit. A concentration spell has just ended what the caster held: read again.
func (s *Service) spellAttackParts(ctx context.Context, c *combatTx, sp link.Spell, caster, target playdb.Combatant, modes *spellModes) (link.Dice, []partRecord, error) {
	dmg := append(slices.Clip(sp.Damages), link.Dice{})[0]
	states, err := s.readStates(ctx, c.tx, c.enc.ID)
	if err != nil {
		return dmg, nil, err
	}
	h := hitFacts{attacker: caster, target: target, states: states, names: modes.names, attack: link.Attack{Spell: true, DamageType: dmg.DamageType}}
	return dmg, h.hitEffectParts(), nil
}

// cantripDies are the dice a player's options add to the hit of the cantrip the attack casts. Their casting is the one of
// the last attack with it when the action was already spent on it (the next beam), a new one otherwise.
func (f *attackFlow) cantripDies(ctx context.Context) ([]partRecord, error) {
	mods := f.sheet.Traits.SpellModifiers
	if f.attacker.Kind != kindPlayer || (f.attack.Weapon && f.attack.CastSpellKey == "") || !spelloptions.HasDie(mods) {
		return nil, nil
	}
	content, err := f.s.contentOf(ctx, f.c)
	if err != nil {
		return nil, err
	}
	det, _ := content.SpellDetails(cmp.Or(f.attack.CastSpellKey, f.attack.Key))
	dies := spelloptions.AttackDies(det, mods, f.attack)
	if len(dies) == 0 {
		return nil, nil
	}
	f.out.made.DieCast = uuid.New().String()
	if f.attacker.ActionUsed && !f.call.asReaction && !f.attack.Weapon { // a weapon has no next beam
		events, err := liveEvents(ctx, f.c)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(events, func(e liveEvent) bool {
			return e.kind == eventAttackRolled && e.ev.Actor == f.attacker.ID && e.ev.Key == f.attackKey && e.ev.DieCast != "" // not a hold's
		})
		if i >= 0 {
			f.out.made.DieCast = events[i].ev.DieCast
		}
	}
	return dieParts(dies, f.out.made.DieCast), nil
}

// castDieTaken says another damage of the die's casting has it: rolled with it, or with its roll held by a reaction window.
func castDieTaken(ctx context.Context, q *playdb.Queries, encounterID, pendingID string, die partRecord) (bool, error) {
	mark := []map[string]string{{"key": die.Key, "cast": die.Cast}}
	taken, err := q.CastDieTaken(ctx, playdb.CastDieTakenParams{
		EncounterID: encounterID, PendingID: pendingID, Mark: mustJSON(mark),
		Rolled: mustJSON([]map[string]string{{"key": die.Key}}), Held: mustJSON(map[string]any{"parts": mark}),
	})
	if err != nil {
		return false, fmt.Errorf("find who took the die: %w", err)
	}
	return taken, nil
}

// dropTakenDies leaves out of what a damage offers the dice another damage of the casting took, so no field asks for one.
// A damage already rolled lists the die when its roll had it: one with no rolls of its own shared the roll of its group.
func (s *Service) dropTakenDies(ctx context.Context, p playdb.PendingDamage, out *playv1.PendingDamage) {
	for _, die := range readParts(p.Parts) {
		if die.Cast != "" && s.dieGone(ctx, p, die) {
			out.Parts = slices.DeleteFunc(out.Parts, func(x *playv1.DamagePart) bool { return x.GetKey() == die.Key })
		}
	}
}

// dieGone says the damage has no use for the die: its own roll went without it, or, not rolled yet, another took it.
func (s *Service) dieGone(ctx context.Context, p playdb.PendingDamage, die partRecord) bool {
	if p.RollTotal != nil {
		rolls := readPartRolls(p.PartRolls)
		return len(rolls) > 0 && !slices.ContainsFunc(rolls, func(r partRoll) bool { return r.Key == die.Key })
	}
	taken, err := castDieTaken(ctx, s.queries, p.EncounterID, p.ID, die)
	if err != nil {
		s.logger.WarnContext(ctx, "play: could not say whether a die of a cast is taken", "error", err)
	}
	return taken
}
