package play

import (
	"context"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// How far a spell cast outside a combat reaches (SRD 5.1, "Spell Range": Touch is within
// reach, 5 ft; a ranged spell its distance). On the session's current map the server measures the squares between the
// tokens (5 ft a square): a player's target farther than the reach is refused and the master's is warned (SPELL_RANGE).
// Without a map, a grid or a token the master judges the distance, and a player's mark of a target as beyond reach refuses
// a spell with no attack roll and no area (reach.MarkHolds; as in a combat without a map).

// tokenSquares are the squares where the characters' tokens stand on the session's current
// map; empty without a map, a grid or tokens.
func (s *Service) tokenSquares(ctx context.Context, tx pgx.Tx, session playdb.GameSession) (map[string]grid.Square, error) {
	out := map[string]grid.Square{}
	if session.CurrentMapID == nil {
		return out, nil
	}
	g, err := s.maps.MapGrid(ctx, tx, session.CampaignID, *session.CurrentMapID)
	if err != nil || !g.OK() {
		return out, nil //nolint:nilerr // a map that is gone, or has no grid, has no distances
	}
	tokens, err := s.maps.MapTokens(ctx, tx, *session.CurrentMapID)
	if err != nil {
		return nil, fmt.Errorf("read the tokens: %w", err)
	}
	for _, t := range tokens {
		if t.CharacterID == "" {
			continue
		}
		col, row := squareOf(g, t.XBP, t.YBP)
		out[t.CharacterID] = grid.Square{Col: int(col), Row: int(row)}
	}
	return out, nil
}

// hintLimit is how far a spell is listed as reaching and whether it is limited at all.
// The spell's own target data (the reach of a Self spell, the creatures a spell stretches past its range) wins over the
// proto's range, so a hint never shuts out a pick the cast would accept (link.Spell.ListedSlackFt). Touch and a
// caster-only spell are exact in the proto and cost no read.
func (s *Service) hintLimit(ctx context.Context, campaignID string, spell *playv1.CastingSpell, casterID string) (int32, bool, error) {
	limit, limited := reach.Limit(spell.GetRangeKind(), spell.GetRangeFt(), spell.GetCasterOnly())
	if kind := spell.GetRangeKind(); spell.GetCasterOnly() || (kind != rules.RangeSelf && kind != rules.RangeRanged) {
		return limit, limited, nil
	}
	sp, err := s.roster.CombatSpell(ctx, nil, campaignID, casterID, spell.GetSpell().GetKey(), int(spell.GetSpell().GetLevel()), "")
	if err != nil {
		return 0, false, err
	}
	if ft, ok := reachOf(sp); ok {
		return ft + clamp32(sp.ListedSlackFt(), 0, math.MaxInt32), true, nil
	}
	return limit, limited, nil
}

// wearsMageArmor says a target is an armored player character, which Mage Armor does not work on.
func (s *Service) wearsMageArmor(ctx context.Context, campaignID string, spell *playv1.CastingSpell, t *playv1.CastingTarget) (bool, error) {
	if spell.GetEffect() != playv1.CastingEffectKind_CASTING_EFFECT_KIND_ARMOR_CLASS || t.GetNpc() {
		return false, nil
	}
	mage, err := s.roster.MageArmorAC(ctx, nil, campaignID, t.GetCharacterId())
	return mage.Applies && mage.Wears, err
}

// reachOfTargets says, for each target, whether the spell reaches it. The master reads the armor first: the cast refuses it alone.
func (s *Service) reachOfTargets(ctx context.Context, m authz.Membership, spell *playv1.CastingSpell, casterID string, targets []*playv1.CastingTarget, behind map[string]bool) ([]*playv1.CastingReach, error) {
	limit, limited, err := s.hintLimit(ctx, m.CampaignID, spell, casterID)
	if err != nil {
		return nil, err
	}
	var out []*playv1.CastingReach
	for _, t := range targets {
		why := ""
		if t.GetCharacterId() != casterID {
			why = reach.WhyNot(spell, t, limit, limited, behind[t.GetCharacterId()])
		}
		if why == "" || viewerOf(m).mayGoPast() {
			wears, err := s.wearsMageArmor(ctx, m.CampaignID, spell, t)
			if err != nil {
				return nil, err
			}
			if wears {
				why = reach.WearsArmor
			}
		}
		out = append(out, &playv1.CastingReach{CharacterId: t.GetCharacterId(), InRange: why == "", ReasonPt: why})
	}
	return out, nil
}

// checkOnMap checks the targets on the map: one beyond the spell's reach, or behind total cover, is refused for a player and
// noted for the master. The squares are read once.
func (s *Service) checkOnMap(ctx context.Context, c *combatTx, m authz.Membership, plan castPlan) error {
	v := viewerOf(m)
	pos, err := s.tokenSquares(ctx, c.tx, c.session)
	if err != nil {
		return err
	}
	if err := checkReach(&c.warn, v.mayGoPast(), plan, pos); err != nil {
		return err
	}
	return s.checkCover(ctx, c, v, plan, pos)
}

// checkReach refuses a target beyond the spell's reach on the map; the master's is noted in warn. The master with no
// distance known is not warned: the mark is the player's.
func checkReach(warn *rulewarn.Collector, master bool, plan castPlan, pos map[string]grid.Square) error {
	sp := plan.osp.Spell
	limit, limited := reachOf(sp)
	if !limited {
		return nil
	}
	limit += clamp32(sp.RangeExtraFt, 0, math.MaxInt32)
	for i, t := range plan.g.targets {
		if t.ID == plan.g.caster.ID || !sp.HoldsToRange(i) {
			continue
		}
		dist, ok := reach.Between(pos, plan.g.caster.ID, t.ID)
		if ok && reach.Beyond(dist, limit, reach.NoSlack) {
			far := rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_SPELL_RANGE, Breaker: plan.g.caster.ID, Target: t.ID, MissingFt: dist - limit}
			if err := warn.Take(master, far, errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_TARGET_OUT_OF_REACH, "a target is beyond the spell's reach",
				func(b *playv1.CastingBlocked) { b.MissingFt = dist - limit })); err != nil {
				return err
			}
		}
		if !ok && !master && reach.MarkHolds(sp, i, plan.beyond.At(i), false) { // no distance known: the player's mark holds (#1475)
			return errCasting(playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_TARGET_OUT_OF_REACH, "a target is marked beyond the spell's reach")
		}
	}
	return nil
}
