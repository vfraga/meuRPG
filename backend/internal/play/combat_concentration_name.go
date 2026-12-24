package play

import (
	"context"
	"fmt"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// Who reads that a combatant concentrates, and on what (RN-22, RN-10), and the master's choice of the
// second (SetConcentrationNameSeen).

// concentrationTold says the combatant concentrates on a spell that everyone who sees it is told of: the concentration that
// holds a readied spell is the master's and the owner's (RN-10).
func concentrationTold(c playdb.Combatant) bool {
	return c.ConcentrationSpell != nil && *c.ConcentrationSpell != concentrationReadied
}

// readsConcentration says the viewer reads that the combatant, which they see, concentrates.
func (v combatViewer) readsConcentration(c playdb.Combatant) bool {
	return concentrationTold(c) || (c.ConcentrationSpell != nil && v.readsEveryConcentrationOf(c))
}

// readsConcentrationName says the viewer reads the name of what the combatant concentrates on: the
// master and the owner always, anyone else when the players do (nameSeenByPlayers). states are all the
// rows of the combat, as they are stored.
func (v combatViewer) readsConcentrationName(c playdb.Combatant, states []playdb.CombatantState) bool {
	switch {
	case v.readsEveryConcentrationOf(c):
		return true
	case !v.readsConcentration(c):
		return false
	}
	return nameSeenByPlayers(c, states)
}

// nameSeenByPlayers says the players who do not own the combatant read the name of what it concentrates on:
// as the master chose, else when it is on the party's side and its concentration holds no effect the master hid.
func nameSeenByPlayers(c playdb.Combatant, states []playdb.CombatantState) bool {
	if c.ConcentrationNameSeen != nil {
		return *c.ConcentrationNameSeen
	}
	return c.Side == sidePartyKey && !holdsHiddenEffect(states, c)
}

// holdsHiddenEffect says the caster's concentration holds an effect the master hid from the players. An effect
// only its bearer's player reads is not a hidden one.
func holdsHiddenEffect(states []playdb.CombatantState, caster playdb.Combatant) bool {
	return slices.ContainsFunc(states, func(st playdb.CombatantState) bool {
		return isEffect(st) && st.Concentration && !st.PlayerVisible && effectOfCaster(st, caster)
	})
}

// effectOfCaster says the effect is of the caster's concentration: by its caster, or, for an effect that keeps no
// caster, by the spell the caster concentrates on.
func effectOfCaster(st playdb.CombatantState, caster playdb.Combatant) bool {
	if st.SourceID != nil {
		return *st.SourceID == caster.ID
	}
	return caster.ConcentrationSpell != nil && conv.OrZero(st.SourceKey) == *caster.ConcentrationSpell
}

// SetConcentrationNameSeen implements playv1connect.CombatServiceHandler.
func (s *Service) SetConcentrationNameSeen(
	ctx context.Context,
	req *connect.Request[playv1.SetConcentrationNameSeenRequest],
) (*connect.Response[playv1.SetConcentrationNameSeenResponse], error) {
	call, err := readMasterTargetCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId(), req.Msg.GetCombatantId())
	if err != nil {
		return nil, err
	}
	seen := req.Msg.GetSeen()
	m := call.m
	res, err := s.write(ctx, combatWrite{m: m, key: call.key, hash: idem.Hash(req.Msg), kind: eventConcentrationNameSet, encounterID: call.encID}, func(c *combatTx) (any, error) {
		return s.concentrationNameIn(ctx, c, call, seen)
	})
	if err != nil {
		return nil, s.dbError(ctx, "choose who reads a concentration's name", err)
	}
	out, err := s.finish(ctx, m, res, func(ctx context.Context, d *encounterData) {
		s.publishConcentrationName(ctx, m.CampaignID, d, call.combID)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.SetConcentrationNameSeenResponse{Encounter: out}), nil
}

// concentrationNameIn is the change of SetConcentrationNameSeen.
func (s *Service) concentrationNameIn(ctx context.Context, c *combatTx, call masterTargetCall, seen bool) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	target, err := s.masterTargetOf(ctx, c, call)
	if err != nil {
		return nil, err
	}
	if err := c.q.SetCombatantConcentrationNameSeen(ctx, playdb.SetCombatantConcentrationNameSeenParams{ID: target.ID, ConcentrationNameSeen: &seen}); err != nil {
		return nil, fmt.Errorf("set who reads the concentration's name: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	c.characterID = &target.CharacterID
	return actionEvent{Round: c.enc.Round, Secret: true, Actor: target.ID, NameSeen: &seen}, nil
}

// publishConcentrationName tells of the choice: when the combatant concentrates on a spell its viewers
// are told of, as any change of it is told (publishEncounterChangedFor); otherwise to the master alone.
func (s *Service) publishConcentrationName(ctx context.Context, campaignID string, d *encounterData, combatantID string) {
	i := slices.IndexFunc(d.cs, func(c playdb.Combatant) bool { return c.ID == combatantID })
	if i < 0 || !concentrationTold(d.cs[i]) {
		s.publishEncounterChangedToMaster(ctx, campaignID, d.enc)
		return
	}
	s.publishEncounterChangedFor(ctx, campaignID, d, combatantID)
}
