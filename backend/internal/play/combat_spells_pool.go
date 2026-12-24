package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// What a pool spell (Sleep, Color Spray) asks of the creatures it may touch, what it leaves on the ones it
// reached, and the end of an effect on a creature that takes damage (SRD 5.1, RN-20, RN-22). The rules are
// rules/combat's (PoolSkip). Which damage ends an effect is the effect's own (rules.EffectDef.EndsOnDamage).

// poolSkip is why the spell does not touch a creature, for the master, and whether its player reads it too.
type poolSkip struct {
	why   string
	owner bool
}

// poolCreatures are the creatures of the pool, in the order of the targets, and why each is passed over. The
// unconscious and those at 0 are passed over with no reason.
func (s *Service) poolCreatures(ctx context.Context, c *combatTx, k *hpCast) ([]combat.HPCreature, []poolSkip, error) {
	targs := make([]playdb.Combatant, len(k.targets))
	for i, t := range k.targets {
		targs[i] = t.c
	}
	sheets, err := c.sheetImmunities(ctx, targs)
	if err != nil {
		return nil, nil, err
	}
	states, err := s.readStates(ctx, c.tx, c.enc.ID)
	if err != nil {
		return nil, nil, err
	}
	creatures, skips := make([]combat.HPCreature, len(k.targets)), make([]poolSkip, len(k.targets))
	for i, t := range k.targets {
		traits, mods := sheets[t.c.ID], effectModsOf(states, t.c.ID)
		immune := func(condition string) bool {
			return combat.ImmuneTo(mods, condition) || sheetImmuneTo(traits, condition)
		}
		why, owner := combat.PoolSkip(k.key, combat.PoolFacts{
			CreatureType: traits.CreatureType, CharmImmune: immune("condition:charmed"), FeyAncestry: traits.FeyAncestry,
			CannotSee: slices.Contains(t.c.Conditions, "condition:blinded") || immune("condition:blinded"),
		})
		out := slices.Contains(t.c.Conditions, unconscious) || t.hp <= 0
		creatures[i] = combat.HPCreature{HP: t.hp, Unconscious: out, Skip: why != ""}
		if !out {
			skips[i] = poolSkip{why: why, owner: owner}
		}
	}
	return creatures, skips, nil
}

// putPoolEffects puts the effect of a pool spell on the creatures the pool reached. A druid in a beast form
// that falls asleep is itself again (SRD).
func (f *castFlow) putPoolEffects(ctx context.Context) error {
	content, err := f.s.contentOf(ctx, f.c)
	if err != nil {
		return err
	}
	def, ok := content.CombatSpellEffect(f.sp.Key)
	if !ok {
		return nil
	}
	if _, err := f.s.putLastingOnTargets(ctx, f.c, f.cs, f.sp, f.slotLevel, f.caster, f.targs, f.abilityKey, def, &f.out.made); err != nil {
		return err
	}
	for i, t := range f.targs {
		if f.out.made.Hits[i].Lasting != lastingApplied {
			continue
		}
		if err := f.s.endFormIfAsleep(ctx, f.c, t, def.Conditions); err != nil {
			return err
		}
	}
	return nil
}

// endDamage is why an effect that ends when its creature takes damage ended.
const endDamage = "damage"

// endEffectsOnDamage ends the target's effects that end when it takes damage (Sleep) or takes it from the
// caster's side (Charm Person), and no other creature's. A damage of 0 ends nothing; one that temporary hit
// points absorbed does. It leaves on target the conditions the combatant has now, so that what is written over
// them next does not bring one back. dealer is the combatant that dealt the damage, "" when nobody.
func (s *Service) endEffectsOnDamage(ctx context.Context, c *combatTx, target *playdb.Combatant, amount int32, dealer string) error {
	if amount <= 0 {
		return nil
	}
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	ending := slices.DeleteFunc(rows, func(st playdb.CombatantState) bool {
		def, ok := s.effectDef(content, conv.OrZero(st.SourceKey))
		return st.CombatantID != target.ID || !ok || !harmEnds(def.EndsOnDamage, cs, conv.OrZero(st.SourceID), dealer)
	})
	if len(ending) > 0 {
		if err := s.endEffectRows(ctx, c, cs, ending, endDamage); err != nil {
			return err
		}
		if cs, err = listCombatants(ctx, c); err != nil {
			return err
		}
	}
	if now, ok := combatantByID(cs, target.ID); ok {
		target.Conditions, target.EffectConditions = now.Conditions, now.EffectConditions
	}
	return nil
}

// harmEnds says damage dealt by dealer ends an effect that source cast, by the effect's rule. Both sides are read
// as they are now; a caster that left the fight has none, so only any damage ends its effect.
func harmEnds(rule string, cs []playdb.Combatant, source, dealer string) bool {
	if rule != rules.EndsOnCasterSideDamage {
		return rule == rules.EndsOnAnyDamage
	}
	from, hurt := combatantByID(cs, dealer)
	caster, here := combatantByID(cs, source)
	return hurt && here && !oppositeSide(from, caster)
}

// dealerOf is who dealt a pending damage: its attacker, or, for what a zone or an effect rolled, the caster its
// line names; "" for a trap's and a fall's.
func (s *Service) dealerOf(ctx context.Context, c *combatTx, p playdb.PendingDamage) (string, error) {
	if p.AttackerID != nil || p.EffectSourceKey == nil {
		return conv.OrZero(p.AttackerID), nil
	}
	caster, err := c.q.GetPendingDamageCaster(ctx, playdb.GetPendingDamageCasterParams{EncounterID: &c.enc.ID, PendingID: p.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("find who dealt the damage: %w", err)
	}
	return caster, nil
}

// wakeCharacter is endEffectsOnDamage for a character's damage settled beside the combat's write.
func (s *Service) wakeCharacter(ctx context.Context, c *combatTx, characterID string, amount int32) error {
	if amount <= 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	for _, who := range cs {
		if who.CharacterID == characterID {
			if err := s.endEffectsOnDamage(ctx, c, &who, amount, ""); err != nil {
				return err
			}
		}
	}
	return nil
}
