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
)

// The effects the bearer's own attack or cast ends (rules.EffectDef.EndsOn: Invisibility, SRD 5.1). The bearer's
// row alone goes; the caster stops concentrating when the casting holds nobody any more.

// endOnAction ends the effects on who that act ends. A who with no combatant ID is a character out of a combat.
func (s *Service) endOnAction(ctx context.Context, c *combatTx, who playdb.Combatant, act string) error {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	ends := func(key string) bool {
		def, ok := s.effectDef(content, key)
		return ok && slices.Contains(def.EndsOn, act)
	}
	if who.ID == "" {
		return s.endOnActionOutside(ctx, c, who.CharacterID, ends)
	}
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	rows = slices.DeleteFunc(rows, func(st playdb.CombatantState) bool {
		return st.CombatantID != who.ID || !ends(conv.OrZero(st.SourceKey))
	})
	if len(rows) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	if err := s.endEffectRows(ctx, c, cs, rows, endUsed); err != nil {
		return err
	}
	for _, st := range rows {
		if err := s.releaseEmptyConcentration(ctx, c, cs, st); err != nil {
			return err
		}
	}
	return nil
}

// endOnSpellCast ends what casting a spell ends on who, on a road where the cast may be a feature's summon
// (featureSummon): that one spends a use of its own, is no spell and ends nothing. The reactions and Revivify in a
// combat are always spells and call endOnAction.
func (s *Service) endOnSpellCast(ctx context.Context, c *combatTx, who playdb.Combatant, featureSummon bool) error {
	if featureSummon {
		return nil
	}
	return s.endOnAction(ctx, c, who, rules.EndsOnCast)
}

// releaseEmptyConcentration has the caster of an ended row stop concentrating on it when its casting holds nobody
// any more. The casting's other targets keep it (loseConcentration would end them too).
func (s *Service) releaseEmptyConcentration(ctx context.Context, c *combatTx, cs []playdb.Combatant, st playdb.CombatantState) error {
	i := slices.IndexFunc(cs, func(o playdb.Combatant) bool {
		return o.ID == conv.OrZero(st.SourceID) && holdsConcentration(o, conv.OrZero(st.SourceKey))
	})
	if !st.Concentration || i < 0 {
		return nil
	}
	held, err := castingHoldsAnyone(ctx, c, conv.OrZero(st.GroupID))
	if err != nil || held {
		return err
	}
	if err := c.q.SetCombatantConcentration(ctx, playdb.SetCombatantConcentrationParams{ID: cs[i].ID}); err != nil {
		return fmt.Errorf("end the concentration: %w", err)
	}
	return nil
}

// castingHoldsAnyone says whether a casting still has a target, in a combat or out of one.
func castingHoldsAnyone(ctx context.Context, c *combatTx, group string) (bool, error) {
	inFight, err := c.q.ListCombatEffectsOfGroup(ctx, &group)
	if err != nil {
		return false, fmt.Errorf("list the effects of a cast in the combats: %w", err)
	}
	outside, err := c.q.ListCharacterEffectsOfCampaign(ctx, c.session.CampaignID)
	if err != nil {
		return false, fmt.Errorf("list the characters' effects: %w", err)
	}
	return len(inFight) > 0 || slices.ContainsFunc(outside, func(r playdb.CharacterEffect) bool { return r.GroupID == group }), nil
}

// endOnActionOutside is endOnAction for a character out of a combat: its rows go, and the cast that held one
// with nobody left, under concentration, ends.
func (s *Service) endOnActionOutside(ctx context.Context, c *combatTx, characterID string, ends func(string) bool) error {
	rows, err := c.q.ListCharacterEffects(ctx, []string{characterID})
	if err != nil {
		return fmt.Errorf("list the character's effects: %w", err)
	}
	for _, r := range rows {
		if !ends(r.SourceKey) {
			continue
		}
		if err := c.q.DeleteCharacterEffect(ctx, r.ID); err != nil {
			return fmt.Errorf("end the effect: %w", err)
		}
		c.news().effectsTold(r)
		if !r.Concentration {
			continue
		}
		if err := s.closeEmptyCast(ctx, c, r.GroupID); err != nil {
			return err
		}
	}
	return nil
}

// closeEmptyCast ends the concentration cast of the group when it holds nobody any more.
func (s *Service) closeEmptyCast(ctx context.Context, c *combatTx, group string) error {
	held, err := castingHoldsAnyone(ctx, c, group)
	if err != nil || held {
		return err
	}
	cast, err := c.q.GetSpellCast(ctx, playdb.GetSpellCastParams{ID: group, CampaignID: c.session.CampaignID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the cast: %w", err)
	}
	if cast.Status != castActive || !cast.Concentrating {
		return nil
	}
	_, _, _, err = s.closeCast(ctx, c, cast, castEnded, endConcentration)
	return err
}

// concentrationBack puts back, at the master's undo, the concentration endOnAction released: the casters of the
// restored rows that an action of the bearer ends concentrate on them again.
func (s *Service) concentrationBack(ctx context.Context, c *combatTx, rows []playdb.CombatantState) error {
	if len(rows) == 0 {
		return nil
	}
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	for _, st := range rows {
		def, ok := s.effectDef(content, conv.OrZero(st.SourceKey))
		i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == conv.OrZero(st.SourceID) && o.ConcentrationSpell == nil })
		if !ok || len(def.EndsOn) == 0 || !st.Concentration || i < 0 {
			continue
		}
		if err := c.q.SetCombatantConcentration(ctx, playdb.SetCombatantConcentrationParams{ID: cs[i].ID, ConcentrationSpell: st.SourceKey}); err != nil {
			return fmt.Errorf("put back the concentration: %w", err)
		}
	}
	return nil
}

// refreshedConditions gives the combatants the conditions the effects leave on them now. A cast that ended an
// effect holds copies read before it, and a condition list written back from such a copy would turn the ended
// condition into one marked by hand. Nothing else of the copies changes: the cast goes on as it was read.
func (f *castFlow) refreshedConditions(ctx context.Context, who []playdb.Combatant) error {
	if len(f.c.endedEffects) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, f.c)
	if err != nil {
		return err
	}
	for i, w := range who {
		if now, ok := combatantByID(cs, w.ID); ok {
			who[i].Conditions, who[i].EffectConditions = now.Conditions, now.EffectConditions
		}
	}
	return nil
}

// endOnCast ends what casting a spell ends on the caster. The release of a readied spell casts nothing: it was
// cast at Ready.
func (f *castFlow) endOnCast(ctx context.Context) error {
	if f.readied != nil {
		return nil
	}
	return f.s.endOnSpellCast(ctx, f.c, f.caster, f.sp.FeatureSummon)
}
