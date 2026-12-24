package play

// The master's warning (#1257) in a change of a combat; the rules of it are in play/rulewarn.

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
)

// confirming is a request that may name rules to go past.
type confirming interface {
	GetCampaignId() string
	GetConfirmedRules() []playv1.MasterRule
}

// refuseConfirmed refuses a player's request with confirmed_rules, before anything else in it is read.
func refuseConfirmed(ctx context.Context, req confirming) error {
	if len(req.GetConfirmedRules()) == 0 {
		return nil
	}
	m, err := heldMember(ctx, req.GetCampaignId())
	if err != nil {
		return err
	}
	if !viewerOf(m).mayGoPast() {
		return connect.NewError(connect.CodePermissionDenied, errors.New("only the master goes past a rule"))
	}
	return nil
}

// settleRules asks for the rules the change broke, after its checks and before anything is rolled, spent, written or held.
// A replay of a held action and the answer to a held roll never ask: they keep what was confirmed before. breaker is the
// combatant that acts.
func (c *combatTx) settleRules(ctx context.Context, breaker string, confirmed []playv1.MasterRule) error {
	if _, answering := heldReplyOf(ctx); answering || c.replay != nil {
		c.warn.Inherit(breaker, confirmed...)
		return nil
	}
	c.warn.Confirm(confirmed...)
	warning := c.warn.Warning()
	if warning == nil {
		return nil
	}
	refusal := connect.NewError(connect.CodeFailedPrecondition, errors.New("the call breaks rules that the master has not confirmed"))
	detail, err := connect.NewErrorDetail(&playv1.MasterRuleWarning{Rules: warning.GetRules(), Breaks: warning.GetBreaks()})
	if err != nil {
		return err
	}
	refusal.AddDetail(detail)
	return refusal
}

// takeEconomy asks a refusal of the turn's economy of the viewer's call (rulewarn.TakeEconomy): a player gets it back, the
// master's is noted for settleRules.
func (c *combatTx) takeEconomy(v combatViewer, breaker string, refusal error) error {
	var reason playv1.EncounterBlockedReason
	var ce *connect.Error
	if errors.As(refusal, &ce) {
		for _, d := range ce.Details() {
			msg, err := d.Value()
			if blocked, ok := msg.(*playv1.EncounterBlocked); ok && err == nil {
				reason = blocked.GetReason()
			}
		}
	}
	return c.warn.TakeEconomy(v.mayGoPast(), v.answersForPlayer(), breaker, reason, refusal)
}

// takeSpent asks of a reaction already spent (#1260): a player is refused with the message, and the master's side
// (master) is noted for settleRules.
func (c *combatTx) takeSpent(master bool, reactor playdb.Combatant, message string) error {
	if !reactor.ReactionUsed {
		return nil
	}
	return c.warn.TakeReaction(master, reactor.ID, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED, message))
}

// takeReach is the reach of a grapple, a shove or a Help on a map between the spaces who and target hold (cs: coverPool):
// missing says the feet past the limit, 0 within it. A player is refused and the master is warned (REACH, #1252). Without a
// map the master judges every reach, and a creature with no square is refused to a player and is no break of the master's.
func (c *combatTx) takeReach(master bool, cs []playdb.Combatant, who, target playdb.Combatant, message string, missing func(dist int32) (int32, error)) error {
	if isTheatre(c.enc) {
		return nil
	}
	dist, ok := distanceFt(cs, who, target)
	switch {
	case !ok && !master:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "the combatants must be on the map")
	case !ok:
		return nil
	}
	past, err := missing(dist)
	if err != nil || past == 0 {
		return err
	}
	far := rulewarn.Break{Rule: playv1.MasterRule_MASTER_RULE_REACH, Breaker: who.ID, Target: target.ID, MissingFt: past}
	return c.warn.Take(master, far, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH, message,
		func(b *playv1.EncounterBlocked) { b.MissingFt = past }))
}

// offerRules are the rules the offer was confirmed for when the master made it by hand, read from its event: the attack
// that answers it keeps them and is not asked for them again (#1260).
func offerRules(ctx context.Context, c *combatTx, offerID string) ([]playv1.MasterRule, error) {
	payload, err := c.q.GetOfferRulesEvent(ctx, playdb.GetOfferRulesEventParams{EncounterID: &c.enc.ID, OfferID: offerID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the rules of an offer: %w", err)
	}
	ev, err := readEvent(payload)
	if err != nil {
		return nil, err
	}
	return ev.RulesPassed, nil
}

// masterMakes is mayGoPast of who makes the change; a held request run again for its die is its maker's.
func (c *combatTx) masterMakes(ctx context.Context) bool {
	v := c.by
	if a, ok := heldReplyOf(ctx); ok && a.maker != nil {
		v = viewerOf(*a.maker)
	}
	return v.mayGoPast()
}

// keepRules puts the rules the change went past on the event of the action itself, never on a side line of the change.
func (c *combatTx) keepRules(payload any) any {
	ev, ok := payload.(actionEvent)
	if !ok || len(c.warn.Past()) == 0 {
		return payload
	}
	ev.RulesPassed, ev.RuleBreaker = c.warn.Past(), c.warn.Breaker()
	ev.RulesCoverRestricted, ev.RulesCoverSeenBy = c.warn.CoverWithheld()
	return ev
}

// rulesRead is the rules the event keeps as the viewer reads them: none but for the master and the breaker's player.
func (ev actionEvent) rulesRead(v combatViewer, byID map[string]playdb.Combatant) []playv1.MasterRule {
	if !v.readsRulesOf(byID[ev.RuleBreaker]) {
		return nil
	}
	return rulesFor(v, ev.RulesPassed, ev.RulesCoverRestricted, ev.RulesCoverSeenBy)
}

// rulesFor is the rules passed as the viewer, who reads them, takes them: TOTAL_COVER only for who knows the cover
// (coverFor, RN-10), restricted and seenBy saying who that is.
func rulesFor(v combatViewer, rules []playv1.MasterRule, restricted bool, seenBy []string) []playv1.MasterRule {
	if key, _ := coverFor(v, "total", "", restricted, seenBy); key != "" {
		return rules
	}
	return rulewarn.WithoutCover(rules)
}
