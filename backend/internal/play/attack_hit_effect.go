package play

import (
	"context"
	"fmt"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/effectmods"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The effect an attack leaves on whoever it hits (RN-22). It lands once no reaction can turn the hit into a miss, and
// its group is the id of the hit's pending damage: a reaction that stops the hit, and an undo, find it by that.

// hitTerms is what the cast of a spell attack says of its hit's effect; the hit's window keeps it while it waits.
type hitTerms struct {
	SlotAbove int32 `json:"slot_above,omitempty"` // levels of the slot above the spell's own
	CasterDC  int32 `json:"caster_dc,omitempty"`
}

// hitBook is what a change knows of its hits' effects: the terms of the spell attack being rolled, those of the windows
// it closed (by pending damage) and what each hit that landed left, for the cast that reports it.
type hitBook struct {
	terms  hitTerms
	closed map[string]hitTerms
	landed map[string]actionEvent
}

// keep remembers the terms of a closed window for the release of its hit.
func (b *hitBook) keep(w playdb.ReactionWindow) {
	if w.PendingDamageID == nil {
		return
	}
	if b.closed == nil {
		b.closed = map[string]hitTerms{}
	}
	b.closed[*w.PendingDamageID] = windowTriggerOf(w).hitTerms
}

// hitEffectOf is the effect the attack of the key leaves on a creature it hits, if any. One that adds damage to the
// caster's hits is not one: the cast puts it on the caster (lasting_effects_hit.go).
func hitEffectOf(content *rules.Content, key string) (*rules.EffectDef, bool) {
	def, ok := content.CombatSpellEffect(key)
	if !ok || def.Applies != "hit" {
		return nil, false
	}
	_, onCaster := effectmods.HitModifier(def.Modifiers)
	return def, !onCaster
}

// answerHit settles a hit a reaction was used against: stopped, or going on.
func (s *Service) answerHit(ctx context.Context, c *combatTx, p playdb.PendingDamage, terms hitTerms, stopped bool) error {
	if !stopped {
		return s.hitGoesOn(ctx, c, p, terms)
	}
	if _, err := c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: p.ID, Status: pendingDiscarded, ResolvedAt: &c.now}); err != nil {
		return fmt.Errorf("stop the hit: %w", err)
	}
	return nil
}

// hitGoesOn lets a hit that waited go on: its damage is to roll and its effect lands.
func (s *Service) hitGoesOn(ctx context.Context, c *combatTx, p playdb.PendingDamage, terms hitTerms) error {
	if _, err := c.q.SetPendingDamageStatus(ctx, playdb.SetPendingDamageStatusParams{ID: p.ID, Status: pendingAwaitingRoll}); err != nil {
		return fmt.Errorf("let the hit go on: %w", err)
	}
	return s.landHitEffect(ctx, c, p, terms)
}

// landHitEffect puts on the target of a hit that stands the effect its attack leaves, with the checks of a cast's.
func (s *Service) landHitEffect(ctx context.Context, c *combatTx, p playdb.PendingDamage, terms hitTerms) error {
	if p.AttackerID == nil {
		return nil
	}
	if spell := rules.CantripSpellKey(p.AttackKey); spell != p.AttackKey { // a weapon cantrip's line: its mark (move_mark.go)
		return s.landMoveMark(ctx, c, p, spell)
	}
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	def, ok := hitEffectOf(content, p.AttackKey)
	if !ok {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	caster, casts := combatantByID(cs, *p.AttackerID)
	target, hit := combatantByID(cs, p.TargetID)
	if !casts || !hit || (def.Concentration && conv.OrZero(caster.ConcentrationSpell) != p.AttackKey) {
		return nil
	}
	report := actionEvent{CastID: p.ID, Hits: []castHit{{Target: target.ID, Outcome: outcomeHit}}}
	sp := link.Spell{Key: p.AttackKey, CasterDC: int(terms.CasterDC)}
	if _, err := s.putLastingOnTargets(ctx, c, cs, sp, int(terms.SlotAbove), caster, []playdb.Combatant{target}, "", def, &report); err != nil {
		return err
	}
	if c.hits.landed == nil {
		c.hits.landed = map[string]actionEvent{}
	}
	c.hits.landed[p.ID] = report
	return nil
}

// reportHitEffects writes on a cast what its hits that landed at once left; a hit that waits says nothing.
func reportHitEffects(c *combatTx, key string, made *actionEvent) {
	for i := range made.Hits {
		r, ok := c.hits.landed[made.Hits[i].Pending]
		if !ok {
			continue
		}
		h, got := &made.Hits[i], r.Hits[0]
		h.Lasting, h.NoEffectWhy = got.Lasting, got.NoEffectWhy
		h.Restore, h.DeathBefore, h.Claims = got.Restore, got.DeathBefore, got.Claims // its temporary hit points, for the undo
		if r.Lasting == nil {
			continue
		}
		if made.Lasting == nil {
			made.Lasting = &lastingEvent{Key: key, Change: "added"}
		}
		made.Lasting.Targets = append(made.Lasting.Targets, r.Lasting.Targets...)
		made.Lasting.Effects = append(made.Lasting.Effects, r.Lasting.Effects...)
	}
}

// endHitEffect takes away the effect of a hit a reaction turned into a miss. The rows go into the change's event, for
// the undo, and no line of their own is written.
func (s *Service) endHitEffect(ctx context.Context, c *combatTx, pendingID string) error {
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	var who []string
	for _, st := range rows {
		if conv.OrZero(st.GroupID) != pendingID {
			continue
		}
		c.endedEffects = append(c.endedEffects, st)
		if err := s.closeEffectWindows(ctx, c, st, endDuration); err != nil {
			return err
		}
		if err := c.q.DeleteLastingEffect(ctx, st.ID); err != nil {
			return fmt.Errorf("end the effect of the hit: %w", err)
		}
		who = append(who, st.CombatantID)
	}
	if len(who) == 0 {
		return nil
	}
	return s.refreshCombatants(ctx, c, who...)
}
