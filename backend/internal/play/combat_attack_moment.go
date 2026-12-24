package play

// Whether it is the moment of an attack, by who attacks: the attack (checkTiming) and the request for a better mode on
// it (resolveAskedAttack) ask the same, so that one is accepted whenever the other would be (#874, #963).

import (
	"context"
	"fmt"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/command"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// errTargetDefeated is the refusal of an attack on a combatant that is out of the fight.
func errTargetDefeated() error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_DEFEATED, "the target is defeated")
}

// attackMoment is what the moment of an attack found: the order to a commanded creature, and who gives up an attack to
// the chain's familiar. Nothing is written: the attack spends it, the request does not.
type attackMoment struct {
	order   order
	warlock *playdb.Combatant
}

// momentOfAttack is the moment of an attack that is not a reaction of the attacker's own; forfeit says it is the one
// the chain's familiar makes with its warlock's attack.
func (s *Service) momentOfAttack(ctx context.Context, c *combatTx, v combatViewer, cs []playdb.Combatant, attacker playdb.Combatant, forfeit bool) (out attackMoment, err error) {
	switch {
	case forfeit:
		out.warlock, err = s.warlockToGiveUp(ctx, c, cs, attacker)
	case attacker.ActsOnOwnerBonus:
		if err = s.mustBeOnTurn(ctx, c, attacker); err == nil {
			out.order, err = s.checkOrder(ctx, c, v, cs, attacker, true)
		}
	default:
		err = s.mustActNow(ctx, c, attacker)
	}
	return out, err
}

// warlockToGiveUp checks the familiar's attack against familiarAttack and against what holds its warlock's own attack:
// a question for the master or a reaction window, and for a player an offer that waits (mustNotWait).
func (s *Service) warlockToGiveUp(ctx context.Context, c *combatTx, cs []playdb.Combatant, familiar playdb.Combatant) (*playdb.Combatant, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	code, warlock, err := s.familiarAttack(ctx, c.tx, c.session.CampaignID, c.enc, cs, familiar)
	if err != nil {
		return nil, err
	}
	if reason, message, refused := command.Refusal(code); refused {
		return nil, errEncounter(reason, message)
	}
	if code != rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED {
		return nil, gateError(code)
	}
	if err := s.mustNotHold(ctx, c); err != nil {
		return nil, err
	}
	return warlock, s.mustNotWait(ctx, c, *warlock)
}

// mustAskNow is momentOfAttack for a request, which spends nothing. A commanded creature and the chain's familiar are
// also refused what their attack refuses after the moment and before it is picked.
func (s *Service) mustAskNow(ctx context.Context, c *combatTx, v combatViewer, cs []playdb.Combatant, attacker, target playdb.Combatant) error {
	forfeit := isChainFamiliar(attacker)
	if _, err := s.momentOfAttack(ctx, c, v, cs, attacker, forfeit); err != nil {
		return err
	}
	if !forfeit && !attacker.ActsOnOwnerBonus {
		return nil
	}
	if target.Defeated {
		return errTargetDefeated()
	}
	if forfeit {
		return nil
	}
	return mayAttack(attacker)
}

// mustHaveAttackLeft refuses the request of a commanded creature once its action is spent, as its attack is: its order
// stays given after the action. The familiar's is familiarAttack's to say.
func mustHaveAttackLeft(attacker playdb.Combatant, sheet link.Sheet, attack link.Attack) error {
	if !attacker.ActsOnOwnerBonus {
		return nil
	}
	_, err := attackEconomy(attacker, sheet, attack, false)
	return err
}

// closeFamiliarRequests closes what the chain's familiar of warlock asked: it attacks in the warlock's part of a turn,
// and a request lives for that part.
func closeFamiliarRequests(ctx context.Context, c *combatTx, warlock playdb.Combatant) error {
	if warlock.Kind != kindPlayer {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return fmt.Errorf("find the familiar: %w", err)
	}
	for _, x := range cs {
		if isChainFamiliar(x) && x.CharacterID == warlock.CharacterID {
			if err := closeRequestsOf(ctx, c, x.ID); err != nil {
				return err
			}
		}
	}
	return nil
}
