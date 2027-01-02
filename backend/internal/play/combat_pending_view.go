package play

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/critdice"
	"github.com/PuraFome/meuRPG/backend/internal/play/damagesteps"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/statblock"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The pending damage as the viewer reads it, and the event a write answers with.

var damageTypePT = damagesteps.TypePT // the damage types in Portuguese, for the log

// pendingVisible says whether the viewer may get a pending damage: a player
// never learns anything about a target they cannot see (RN-10, RN-20), for
// instance an NPC the master hid after the hit.
func pendingVisible(p playdb.PendingDamage, cs []playdb.Combatant, v combatViewer) bool {
	i := slices.IndexFunc(cs, func(c playdb.Combatant) bool { return c.ID == p.TargetID })
	return !emptyHit(p) && i >= 0 && v.sees(cs[i]) // a hit with no damage is nobody's to read
}

// pendingProto builds the PendingDamage that the master and the attacker's
// player get. cs are the combat's combatants, for the target's defeat.
func pendingProto(p playdb.PendingDamage, cs []playdb.Combatant) *playv1.PendingDamage {
	out := &playv1.PendingDamage{
		Id: p.ID, AttackerId: conv.OrZero(p.AttackerID), TargetId: p.TargetID, AttackKey: p.AttackKey,
		Status: pendingStatusToProto[p.Status], Critical: p.Critical,
		CriticalRule: apiwords.CriticalRule(p.Critical, p.CriticalMaxRule), CriticalMax: p.CriticalMax,
		DiceCount: p.DiceCount, DiceSides: p.DiceSides, Bonus: p.DiceBonus,
		ExtraDiceCount: p.ExtraDice, ExtraDiceNamePt: critdice.ExtraDiceName(p.ExtraDice, p.SavageDice),
		DamageTypeKey: p.DamageType, DamageTypePt: damageTypePT[p.DamageType],
		CastId: conv.OrZero(p.CastID), Healing: p.Healing, Half: p.Half, AppliedAmount: p.AppliedAmount,
		TrapPointId:          conv.OrZero(p.TrapPointID), // a trap's damage has no attacker (MR-035)
		AwaitedDamageTypeKey: p.AwaitedDamageTypeKey,
	}
	if p.Amount != nil {
		out.Amount = *p.Amount
		total := *p.Amount
		if p.RollTotal != nil { // a half damage's roll is the whole one
			total = *p.RollTotal
		}
		out.Roll = diceRoll(p.DiceCount+p.ExtraDice, p.DiceSides, p.Faces, p.DiceBonus+p.CriticalMax, total, p.Physical)
		out.Roll.CountedDice = floors.DiceProto(floors.ReadDice(p.CountedDice))
	}
	if p.Status == pendingApplied {
		out.TargetDefeated = slices.ContainsFunc(cs, func(c playdb.Combatant) bool { return c.ID == p.TargetID && holdsHP(c) && c.Defeated })
	}
	return out
}

var pendingStatusToProto = map[string]playv1.PendingDamageStatus{
	pendingAwaitingReaction: playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_REACTION,
	pendingAwaitingRoll:     playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL,
	pendingAwaitingGroupSum: playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_GROUP_SUM,
	pendingRolled:           playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED,
	pendingApplied:          playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED,
	pendingDiscarded:        playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED,
}

var outcomeToProto = map[string]playv1.AttackOutcome{
	outcomeHit:  playv1.AttackOutcome_ATTACK_OUTCOME_HIT,
	outcomeCrit: playv1.AttackOutcome_ATTACK_OUTCOME_CRITICAL_HIT,
	outcomeMiss: playv1.AttackOutcome_ATTACK_OUTCOME_MISS,
}

// resultEvent is the event a write made: the one the closure made, or, for a
// retry the closure never ran for, the one stored the first time.
func resultEvent(res combatResult, made actionEvent) (actionEvent, error) {
	if !res.repeated {
		if res.stamped != nil {
			return *res.stamped, nil // with who could see it (combat_fog_stamp.go)
		}
		return made, nil
	}
	return readEvent(res.payload)
}

// markInstantDeaths tells the master, on each rolled damage of a player's character, from which amount
// it kills the character outright. Nobody else gets the mark.
func (s *Service) markInstantDeaths(ctx context.Context, campaignID string, cs []playdb.Combatant, v combatViewer, out ...*playv1.PendingDamage) error {
	marks := map[string][]**playv1.InstantDeath{}
	for _, p := range out {
		i := slices.IndexFunc(cs, func(c playdb.Combatant) bool { return c.ID == p.GetTargetId() })
		if v.readsInstantDeath() && p.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED && !p.GetHealing() && i >= 0 && cs[i].Kind == kindPlayer {
			marks[cs[i].CharacterID] = append(marks[cs[i].CharacterID], &p.InstantDeath)
		}
	}
	return s.readInstantDeaths(ctx, campaignID, marks)
}

// readInstantDeaths writes in the marks of each character where a damage kills it outright, from one read
// of its vitals. A character that is no longer active gets no mark.
func (s *Service) readInstantDeaths(ctx context.Context, campaignID string, marks map[string][]**playv1.InstantDeath) error {
	for characterID, into := range marks {
		v, err := s.vitals.GetVitals(ctx, campaignID, characterID)
		if err != nil && connect.CodeOf(err) != connect.CodeNotFound {
			return s.dbError(ctx, "read where a damage kills", err)
		}
		for _, mark := range into {
			*mark = damagesteps.InstantDeath(v)
		}
	}
	return nil
}

// pendingFor reads the pending damage an event is about, for the answer, with its action named;
// nil when there is none (a miss) or an undo took it away meanwhile.
func (s *Service) pendingFor(ctx context.Context, res combatResult, id string, v combatViewer) (*playv1.PendingDamage, error) {
	out, err := s.readPending(ctx, res, id, v) // no row on an error, so there is nothing to name
	return out, cmp.Or(err, s.nameActions(ctx, res.session.CampaignID, v, out))
}

// readPending is pendingFor without the action's name, for an answer that names several together.
func (s *Service) readPending(ctx context.Context, res combatResult, id string, v combatViewer) (*playv1.PendingDamage, error) {
	if id == "" {
		return nil, nil
	}
	p, err := s.queries.GetPendingDamage(ctx, playdb.GetPendingDamageParams{EncounterID: res.encounterID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, s.dbError(ctx, "read the pending damage", err)
	}
	cs, err := s.queries.ListCombatants(ctx, res.encounterID)
	if err != nil {
		return nil, s.dbError(ctx, "list the combatants", err)
	}
	if !pendingVisible(p, cs, v) {
		return nil, nil
	}
	if cs, err = withAttackers(ctx, s.queries, res.encounterID, cs, p); err != nil {
		return nil, s.dbError(ctx, "find who made the pending damage", err)
	}
	out := s.pendingView(ctx, res.session.CampaignID, p, cs, v)
	if p.TrapPointID != nil && v.master && s.traps != nil { // a fired trap is public; its name is the master's card's
		if names, err := s.traps.TrapNames(ctx, res.session.CampaignID, []string{*p.TrapPointID}); err == nil {
			out.TrapName = names[*p.TrapPointID]
		}
	}
	return out, s.markInstantDeaths(ctx, res.session.CampaignID, cs, v, out)
}

// readsSpellNames says the viewer reads the name of an SRD spell on a pending damage: the master alone.
func (v combatViewer) readsSpellNames() bool { return v.master }

// nameActions names the stat block actions of the pending damages the viewer reads (statblock.NameActions).
func (s *Service) nameActions(ctx context.Context, campaignID string, v combatViewer, rows ...*playv1.PendingDamage) error {
	if err := statblock.NameActions(rows, v.readsSpellNames(), func() (*rules.Content, error) { return s.roster.RulesContent(ctx, nil, campaignID) }); err != nil {
		return s.dbError(ctx, "read the content for the action names", err)
	}
	return nil
}

// decorate adds to a pending damage what its event knows and the row does not:
// the concentration DC (for the master and the target's own player) and the
// death save failures a damage at 0 caused.
func decorate(p *playv1.PendingDamage, ev actionEvent, v combatViewer, owner func(targetID string) (playdb.Combatant, bool)) {
	if p == nil {
		return
	}
	var dc int32
	if p.GetId() == ev.Pending {
		dc = ev.ConcentrationDC
		p.DeathFailuresAdded = ev.FailuresAdded
		if t, ok := owner(p.GetTargetId()); ok && v.hiddenFrom(ev.DeathHidden, t) { // RN-24: the owner's and the master's
			p.DeathFailuresAdded = 0
		}
	}
	for _, h := range ev.Settled {
		if h.Pending == p.GetId() {
			dc = h.ConcentrationDC
		}
	}
	if t, ok := owner(p.GetTargetId()); ok && dc > 0 && v.saveDCFor(t) {
		p.ConcentrationDc = &dc
	}
}

// membersOf returns a lookup of the combat's combatants, for decorate.
func (s *Service) membersOf(ctx context.Context, res combatResult) func(string) (playdb.Combatant, bool) {
	cs, _ := s.queries.ListCombatants(ctx, res.encounterID)
	return func(id string) (playdb.Combatant, bool) { return combatantByID(cs, id) }
}
