package play

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/conditions"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// toldEnd runs a master's end and adds to c.released who reads the difference it made, worked out as its undo does.
func (s *Service) toldEnd(ctx context.Context, c *combatTx, end func() (any, error)) (any, error) {
	readers, err := s.undoReaders(ctx, c, eventLastingEnded, actionEvent{}) // before the first write
	if err != nil {
		return nil, err
	}
	ev, err := end()
	if err != nil {
		return nil, err
	}
	read, err := readers()
	c.released.add(read)
	return ev, err
}

// endedPublisher tells the table of a master's end: the combat, the log and the turn. A secret one is told to who reads
// the difference it made, to everybody when the turn passed (RN-10), and of the log when a line of it is not secret.
func (s *Service) endedPublisher(campaignID string, res combatResult) func(ctx context.Context, d *encounterData) {
	return func(ctx context.Context, d *encounterData) {
		secret := res.event != nil && res.event.Secret
		lines := secret && slices.ContainsFunc(res.lines, func(l actionEvent) bool { return !l.Secret })
		if secret && !res.released.all { // a turn that passed is everyone's (releaseHeldTurn)
			s.publishReaders(ctx, campaignID, d, res.released)
			s.publishLogChanged(ctx, campaignID, d.enc.ID, lines)
			return
		}
		s.publishEncounterChanged(ctx, campaignID, d.enc)
		s.publishLogChanged(ctx, campaignID, d.enc.ID, lines)
		s.publishTurnChanged(ctx, campaignID, d)
	}
}

// EndLastingEffect implements playv1connect.LastingEffectServiceHandler.
func (s *Service) EndLastingEffect(
	ctx context.Context,
	req *connect.Request[playv1.EndLastingEffectRequest],
) (*connect.Response[playv1.EndLastingEffectResponse], error) {
	m, err := authz.RequireCampaignRole(ctx, req.Msg.GetCampaignId(), authz.RoleMaster)
	if err != nil {
		return nil, err
	}
	key, err := parseKey(req.Msg.GetIdempotencyKey())
	if err != nil {
		return nil, err
	}
	scope := req.Msg.GetScope()
	if scope != playv1.EffectEndScope_EFFECT_END_SCOPE_THIS && scope != playv1.EffectEndScope_EFFECT_END_SCOPE_CONCENTRATION_GROUP {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("scope must be THIS or CONCENTRATION_GROUP"))
	}
	if req.Msg.GetEncounterId() == "" {
		return s.endCharacterEffect(ctx, m, req.Msg, key)
	}
	encID, err := parseCombatID(req.Msg.GetEncounterId(), "encounter")
	if err != nil {
		return nil, err
	}
	var ended int32
	res, err := s.write(ctx, combatWrite{m: m, key: key, hash: idem.Hash(req.Msg), kind: eventLastingEnded, encounterID: encID}, func(c *combatTx) (any, error) {
		ended = 0
		return s.toldEnd(ctx, c, func() (any, error) { return s.endEffectTx(ctx, c, req.Msg.GetEffectId(), scope, &ended) })
	})
	if err != nil {
		return nil, s.dbError(ctx, "end an effect", err)
	}
	out, err := s.finish(ctx, m, res, s.endedPublisher(m.CampaignID, res))
	if err != nil {
		return nil, err
	}
	// The call makes no effect of its own: created_effect_ids stays empty.
	return connect.NewResponse(&playv1.EndLastingEffectResponse{Encounter: out, Ended: ended}), nil
}

// endEffectTx is the change EndLastingEffect makes inside the combat's transaction: a loose
// condition goes by its id; any other effect ends with its casting, or with the whole
// concentration it belongs to.
func (s *Service) endEffectTx(ctx context.Context, c *combatTx, rawID string, scope playv1.EffectEndScope, ended *int32) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	cs, err := endingCombatants(ctx, c, true)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(rawID, looseConditionPrefix) {
		return s.endLooseCondition(ctx, c, cs, rawID, ended)
	}
	effID, err := parseCombatID(rawID, "effect")
	if err != nil {
		return nil, errEffectNotFound()
	}
	all, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the effects: %w", err)
	}
	rows, err := groupRowsOf(all, effID)
	if err != nil {
		return nil, err
	}
	first := rows[0]
	targets := combatantIDsOf(rows)
	reason := endByMaster
	if scope == playv1.EffectEndScope_EFFECT_END_SCOPE_CONCENTRATION_GROUP && first.Concentration && first.SourceID != nil {
		// The whole concentration: the caster stops concentrating and everything it held ends.
		rows = slices.DeleteFunc(all, func(st playdb.CombatantState) bool {
			return !st.Concentration || conv.OrZero(st.SourceID) != *first.SourceID
		})
		if err := s.stopCasterOf(ctx, c, cs, *first.SourceID); err != nil {
			return nil, err
		}
		reason = endConcentration
	}
	before := len(rows)
	if err := s.endEffectRows(ctx, c, cs, rows, reason); err != nil {
		return nil, err
	}
	*ended = clamp32(before, 0, 100)
	c.characterID = &cs[0].CharacterID
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	unused, err := endedUnused(ctx, c, rows)
	if err != nil {
		return nil, err
	}
	return actionEvent{
		Round: c.enc.Round, Secret: s.effectHiddenFrom(first, targetsOf(cs, targets)), Actor: conv.OrZero(first.SourceID), Target: first.CombatantID,
		Lasting: &lastingEvent{Key: conv.OrZero(first.SourceKey), Change: "ended", Targets: targets, Reason: reason, Effects: []string{first.ID}, Unused: unused, MarkCaster: markCaster(rows...)},
	}, nil
}

// combatantIDsOf lists the combatants the rows are on, in the rows' order. The line of a master's end names the
// targets of the casting it names, whatever else the scope ends.
func combatantIDsOf(rows []playdb.CombatantState) []string {
	ids := make([]string, 0, len(rows))
	for _, st := range rows {
		ids = append(ids, st.CombatantID)
	}
	return ids
}

// endingCombatants reads the combatants before the first write of a master's end. In a running fight it also marks the
// turn (beginEnding) when kept says what ends can come back: without the mark the end is no step of "Desfazer".
func endingCombatants(ctx context.Context, c *combatTx, kept bool) ([]playdb.Combatant, error) {
	cs, err := listCombatants(ctx, c)
	if err != nil || !kept || c.enc.Status != statusActive {
		return cs, err
	}
	return cs, beginEnding(ctx, c, cs)
}

// stopCasterOf makes the caster stop concentrating, with the line of the combat log, when it holds
// a spell.
func (s *Service) stopCasterOf(ctx context.Context, c *combatTx, cs []playdb.Combatant, casterID string) error {
	i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == casterID && o.ConcentrationSpell != nil })
	if i < 0 {
		return nil
	}
	if err := c.q.SetCombatantConcentration(ctx, playdb.SetCombatantConcentrationParams{ID: cs[i].ID}); err != nil {
		return fmt.Errorf("end the concentration: %w", err)
	}
	c.endedConcentrations = append(c.endedConcentrations, endedConcentration{Combatant: casterID, Spell: *cs[i].ConcentrationSpell})
	if err := s.endZonesOf(ctx, c, cs[i], zoneEndConcentration); err != nil { // the areas it keeps on the map go with it
		return err
	}
	stop := actionEvent{Round: c.enc.Round, Secret: cs[i].Hidden, Actor: cs[i].ID, ConcBefore: *cs[i].ConcentrationSpell, ConcEnded: *cs[i].ConcentrationSpell}
	return insertEvent(ctx, c, eventConditionsSet, &c.actorUserID, nil, stop)
}

// looseConditionParts are the two parts of a loose condition's id: the combatant and the condition.
const looseConditionParts = 2

// endLooseCondition takes a condition the master marked by hand off a combatant: the id names it.
func (s *Service) endLooseCondition(ctx context.Context, c *combatTx, cs []playdb.Combatant, id string, ended *int32) (any, error) {
	parts := strings.SplitN(strings.TrimPrefix(id, looseConditionPrefix), ":", 2)
	if len(parts) != looseConditionParts {
		return nil, errEffectNotFound()
	}
	who, err := findCombatant(cs, parts[0], combatViewer{master: true})
	if err != nil {
		return nil, errEffectNotFound()
	}
	cond := parts[1]
	if !slices.Contains(manualConditions(who), cond) {
		return nil, errEffectNotFound()
	}
	before, next := who.Conditions, conditions.Drop(who.Conditions, who.EffectConditions, []string{cond}) // an effect's stays
	if err := writeConditions(ctx, c, &who, next, nil, []string{cond}); err != nil {
		return nil, err
	}
	*ended = 1
	c.characterID = &who.CharacterID
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	return actionEvent{Round: c.enc.Round, Secret: true, Actor: who.ID, CondSet: true, Conditions: next, CondBefore: before}, nil
}

// RemoveEffectTarget implements playv1connect.LastingEffectServiceHandler.
func (s *Service) RemoveEffectTarget(
	ctx context.Context,
	req *connect.Request[playv1.RemoveEffectTargetRequest],
) (*connect.Response[playv1.RemoveEffectTargetResponse], error) {
	call, err := readEffectCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId(), req.Msg.GetEffectId())
	if err != nil {
		return nil, err
	}
	m := call.m
	combID, err := parseCombatID(req.Msg.GetCombatantId(), "combatant")
	if err != nil {
		return nil, errEffectNotFound()
	}
	res, err := s.write(ctx, combatWrite{m: m, key: call.key, hash: idem.Hash(req.Msg), kind: eventLastingEnded, encounterID: call.encID}, func(c *combatTx) (any, error) {
		return s.toldEnd(ctx, c, func() (any, error) { return s.removeTargetTx(ctx, c, call.effID, combID) })
	})
	if err != nil {
		return nil, s.dbError(ctx, "take a target off an effect", err)
	}
	out, err := s.finish(ctx, m, res, s.endedPublisher(m.CampaignID, res))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.RemoveEffectTargetResponse{Encounter: out}), nil
}

// removeTargetTx is the change RemoveEffectTarget makes inside the combat's transaction: the row of
// the combatant ends and one line tells it.
func (s *Service) removeTargetTx(ctx context.Context, c *combatTx, effID, combID string) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	rows, err := loadEffectGroup(ctx, c, effID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(rows, func(st playdb.CombatantState) bool { return st.CombatantID == combID })
	if i < 0 {
		return nil, errEffectNotFound()
	}
	cs, err := endingCombatants(ctx, c, true)
	if err != nil {
		return nil, err
	}
	row := rows[i]
	if err := s.endEffectRows(ctx, c, cs, []playdb.CombatantState{row}, endByMaster); err != nil {
		return nil, err
	}
	c.characterID = &cs[0].CharacterID
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	unused, err := endedUnused(ctx, c, []playdb.CombatantState{row})
	if err != nil {
		return nil, err
	}
	return actionEvent{
		Round: c.enc.Round, Secret: s.effectHiddenFrom(row, targetsOf(cs, []string{combID})), Actor: conv.OrZero(row.SourceID), Target: combID,
		Lasting: &lastingEvent{Key: conv.OrZero(row.SourceKey), Change: "ended", Reason: endByMaster, Targets: []string{combID}, Effects: []string{row.ID}, Unused: unused, MarkCaster: markCaster(row)},
	}, nil
}
