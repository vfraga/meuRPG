package play

// The master's warning (#1257) in a change of a combat; the rules of it are in play/rulewarn.

import (
	"context"
	"errors"

	"connectrpc.com/connect"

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

// rulesFor is the rules passed as the viewer, who reads them, takes them: TOTAL_COVER only for who knows the cover
// (coverFor, RN-10), restricted and seenBy saying who that is.
func rulesFor(v combatViewer, rules []playv1.MasterRule, restricted bool, seenBy []string) []playv1.MasterRule {
	if key, _ := coverFor(v, "total", "", restricted, seenBy); key != "" {
		return rules
	}
	return rulewarn.WithoutCover(rules)
}
