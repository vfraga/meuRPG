package play

import (
	"context"
	"errors"
	"fmt"
	"math"
	"uuid"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
	"github.com/PuraFome/meuRPG/backend/internal/play/battleplan"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/encounter"
)

// The encounter builder (MR-043, RN-29): the master measures a set of
// SRD creatures against the party, has one drawn from a seed, swaps a creature for another of
// the same XP, and keeps an encounter on a battle point of a map. The arithmetic is
// rules/encounter; the XP table is the SRD 5.2.1's "XP Budget per Character". Everything is
// the master's secret (RN-10): a player, a pending member and an outsider get `not_found`, and
// no read that serves a player touches the saved encounter (the table battle_encounters).

const (
	maxEncounterEntries = battleplan.MaxEntries
	maxEntryCount       = battleplan.MaxEntryCount
)

// errUnknownCreature is the refusal of a creature key that is not an SRD creature: a
// failed_precondition with the typed reason, so the app can tell the master to take it out
// (a saved encounter outlives a content change).
func errUnknownCreature(key string) error {
	return blockedBuild(playv1.EncounterBuildBlockedReason_ENCOUNTER_BUILD_BLOCKED_REASON_UNKNOWN_CREATURE, fmt.Errorf("%q is not an SRD creature", key))
}

// errBuildBlocked is GenerateEncounter's failed_precondition, with its typed reason.
func errBuildBlocked(reason playv1.EncounterBuildBlockedReason, msg string) error {
	return blockedBuild(reason, errors.New(msg))
}

func blockedBuild(reason playv1.EncounterBuildBlockedReason, cause error) error {
	err := connect.NewError(connect.CodeFailedPrecondition, cause)
	if detail, detailErr := connect.NewErrorDetail(&playv1.EncounterBuildBlocked{Reason: reason}); detailErr == nil {
		err.AddDetail(detail)
	}
	return err
}

// requireBuilder is the check at the top of every handler: the master of the campaign. A
// player, a pending member and an outsider all get the same `not_found`, so the builder and the
// saved encounters are not even known to exist (RN-10).
func requireBuilder(ctx context.Context, campaignID string) (authz.Membership, error) {
	m, err := authz.RequireCampaignMember(ctx, campaignID)
	if err != nil {
		return authz.Membership{}, err
	}
	if m.Role != authz.RoleMaster {
		return authz.Membership{}, connect.NewError(connect.CodeNotFound, errors.New("campaign not found"))
	}
	return m, nil
}

// n32 is a count or an XP as an int32: every number the builder sends is small (at most 20 kinds
// of at most 40 creatures, a few thousand XP a level), so the clamp never changes one.
func n32(n int) int32 { return clamp32(n, 0, math.MaxInt32) }

func invalid(format string, a ...any) error {
	return connect.NewError(connect.CodeInvalidArgument, fmt.Errorf(format, a...))
}

// builderParty is who an encounter is measured against: the members and their levels.
type builderParty struct {
	members []*playv1.EncounterPartyMember
	levels  []int
	// fighters is how many combatants the party brings to a combat: its player characters and
	// their live creatures (a familiar, summoned animals), which join with their owners. The NPCs
	// the master adds are not combatants.
	fighters int
}

// forEvaluation is what the measure of an encounter reads of the party.
func (p builderParty) forEvaluation() battleplan.Party {
	return battleplan.Party{Members: p.members, Levels: p.levels, Fighters: p.fighters, MaxCombatants: maxCombatants}
}

// encounterParty reads the party: the campaign's living player characters (their total level)
// and the NPCs the master adds, with the level he gives them (question 86). It reads before any
// transaction of the caller.
func (s *Service) encounterParty(ctx context.Context, campaignID string, extra []*playv1.PartyNpc) (builderParty, error) {
	ids, err := battleplan.CheckExtraParty(extra)
	if err != nil {
		return builderParty{}, err
	}
	found, err := s.partyNpcNames(ctx, campaignID, ids)
	if err != nil {
		return builderParty{}, err
	}
	p, err := s.playersOfParty(ctx, campaignID)
	if err != nil {
		return builderParty{}, err
	}
	if p.members, p.levels, err = battleplan.AddNpcs(p.members, p.levels, extra, found); err != nil {
		return builderParty{}, err
	}
	return p, nil
}

// partyNpcNames reads the names of the NPCs the master named by id (nil for none).
func (s *Service) partyNpcNames(ctx context.Context, campaignID string, ids []string) (map[string]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	chars, err := s.roster.CombatCharacters(ctx, nil, campaignID, ids)
	if err != nil {
		return nil, s.dbError(ctx, "read the NPCs of the party", err)
	}
	found := make(map[string]string, len(chars)) // the NPC's name by id
	for _, c := range chars {
		if !c.Player && !c.CombatOnly { // the NPC the app keeps for a creature is never a companion
			found[c.ID] = c.Name
		}
	}
	return found, nil
}

// playersOfParty is the party of the campaign's living player characters, with the
// creatures that fight beside them.
func (s *Service) playersOfParty(ctx context.Context, campaignID string) (builderParty, error) {
	players, err := s.roster.PartyLevels(ctx, nil, campaignID)
	if err != nil {
		return builderParty{}, s.dbError(ctx, "read the party", err)
	}
	p := builderParty{fighters: len(players)}
	if len(players) > 0 {
		owners := make([]string, len(players))
		for i, m := range players {
			owners[i] = m.ID
		}
		creatures, err := s.roster.CharacterCreatures(ctx, nil, campaignID, owners)
		if err != nil {
			return builderParty{}, s.dbError(ctx, "read the party's creatures", err)
		}
		p.fighters += len(creatures)
	}
	for _, m := range players {
		p.members = append(p.members, &playv1.EncounterPartyMember{CharacterId: m.ID, Name: m.Name, Level: n32(m.Level)})
		p.levels = append(p.levels, m.Level)
	}
	return p, nil
}

// EvaluateEncounter implements playv1connect.EncounterServiceHandler.
func (s *Service) EvaluateEncounter(
	ctx context.Context,
	req *connect.Request[playv1.EvaluateEncounterRequest],
) (*connect.Response[playv1.EvaluateEncounterResponse], error) {
	m, err := requireBuilder(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read the rules content", err)
	}
	entries, _, err := battleplan.Entries(content, req.Msg.GetEntries(), errUnknownCreature)
	if err != nil {
		return nil, err
	}
	p, err := s.encounterParty(ctx, m.CampaignID, req.Msg.GetExtraParty())
	if err != nil {
		return nil, err
	}
	ev, err := battleplan.Evaluation(content, p.forEvaluation(), entries, nil)
	if err != nil {
		return nil, s.dbError(ctx, "measure an encounter", err)
	}
	return connect.NewResponse(&playv1.EvaluateEncounterResponse{Evaluation: ev}), nil
}

// GenerateEncounter implements playv1connect.EncounterServiceHandler.
func (s *Service) GenerateEncounter(
	ctx context.Context,
	req *connect.Request[playv1.GenerateEncounterRequest],
) (*connect.Response[playv1.GenerateEncounterResponse], error) {
	m, err := requireBuilder(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	band, err := battleplan.BandFromProto(req.Msg.GetBand())
	if err != nil {
		return nil, err
	}
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read the rules content", err)
	}
	p, err := s.encounterParty(ctx, m.CampaignID, req.Msg.GetExtraParty())
	if err != nil {
		return nil, err
	}
	seed := req.Msg.GetSeed()
	if seed == 0 {
		if seed, err = s.drawSeed(ctx); err != nil {
			return nil, err
		}
	}
	// The party's own combatants take room in the combat of 40: the encounter never fills it.
	room := min(encounter.DefaultMaxTotal, maxCombatants-p.fighters)
	if room < 1 {
		return nil, errBuildBlocked(playv1.EncounterBuildBlockedReason_ENCOUNTER_BUILD_BLOCKED_REASON_NOTHING_FITS, "the party fills the combat: no room for a creature")
	}
	ev, err := content.GenerateEncounter(p.levels, band, req.Msg.GetCreatureType(), seed, room)
	if err != nil {
		return nil, s.generateFailure(ctx, err)
	}
	entries := make([]encounter.Entry, len(ev.Lines))
	for i, l := range ev.Lines {
		entries[i] = encounter.Entry{Key: l.Creature.Key, Count: l.Count}
	}
	out, err := battleplan.Evaluation(content, p.forEvaluation(), entries, nil)
	if err != nil {
		return nil, s.dbError(ctx, "measure an encounter", err)
	}
	return connect.NewResponse(&playv1.GenerateEncounterResponse{Evaluation: out, Seed: seed}), nil
}

// drawSeed is "Gerar outro": the server draws a seed, from 1 to 10000, with two d100.
func (s *Service) drawSeed(ctx context.Context) (uint32, error) {
	hi, err1 := s.roller.Roll(100)
	lo, err2 := s.roller.Roll(100)
	if err := errors.Join(err1, err2); err != nil {
		return 0, s.dbError(ctx, "draw a seed", err)
	}
	return uint32(n32(max(hi-1, 0)*100 + max(lo, 1))), nil //nolint:gosec // 1 to 10000, never negative
}

// generateFailure is the refusal of a generator that failed.
func (s *Service) generateFailure(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, rules.ErrEncounterNoParty):
		return errBuildBlocked(playv1.EncounterBuildBlockedReason_ENCOUNTER_BUILD_BLOCKED_REASON_NO_PARTY, "the party is empty: no living player character and no NPC added")
	case errors.Is(err, rules.ErrEncounterNothingFits):
		return errBuildBlocked(playv1.EncounterBuildBlockedReason_ENCOUNTER_BUILD_BLOCKED_REASON_NOTHING_FITS, "no creature fits that difficulty")
	case errors.Is(err, rules.ErrEncounterType):
		return invalid("creature_type is not an SRD creature type")
	default:
		return s.dbError(ctx, "generate an encounter", err)
	}
}

// ListEncounterSwaps implements playv1connect.EncounterServiceHandler.
func (s *Service) ListEncounterSwaps(
	ctx context.Context,
	req *connect.Request[playv1.ListEncounterSwapsRequest],
) (*connect.Response[playv1.ListEncounterSwapsResponse], error) {
	m, err := requireBuilder(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read the rules content", err)
	}
	swaps, err := content.EncounterSwaps(req.Msg.GetCreatureKey(), req.Msg.GetCreatureType())
	switch {
	case errors.Is(err, rules.ErrEncounterCreature):
		return nil, invalid("creature_key is not an SRD creature")
	case errors.Is(err, rules.ErrEncounterType):
		return nil, invalid("creature_type is not an SRD creature type")
	case err != nil:
		return nil, s.dbError(ctx, "list the swaps", err)
	}
	out := &playv1.ListEncounterSwapsResponse{}
	for _, e := range swaps {
		out.Creatures = append(out.Creatures, battleplan.SummaryOf(e))
	}
	return connect.NewResponse(out), nil
}

// --- the encounter kept on a battle point ---

// battlePointID checks that the point is a battle point of the campaign: not_found for any
// other (and for an ID that is not a UUID). It returns the point's map.
func (s *Service) battlePointID(ctx context.Context, campaignID, raw string) (pointID, mapID string, err error) {
	id, perr := uuid.Parse(raw)
	if perr != nil {
		return "", "", connect.NewError(connect.CodeNotFound, errors.New("point not found"))
	}
	point, err := s.maps.BattlePoint(ctx, nil, campaignID, id.String())
	if err != nil {
		return "", "", s.dbError(ctx, "find the battle point", err)
	}
	return id.String(), point.MapID, nil
}

// SaveBattleEncounter implements playv1connect.EncounterServiceHandler.
func (s *Service) SaveBattleEncounter(
	ctx context.Context,
	req *connect.Request[playv1.SaveBattleEncounterRequest],
) (*connect.Response[playv1.SaveBattleEncounterResponse], error) {
	m, err := requireBuilder(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	pointID, mapID, err := s.battlePointID(ctx, m.CampaignID, req.Msg.GetMapPointId())
	if err != nil {
		return nil, err
	}
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read the rules content", err)
	}
	be, entries, base, err := battleplan.Normal(content, req.Msg.GetEncounter(), errUnknownCreature)
	if err != nil {
		return nil, err
	}
	p, err := s.encounterParty(ctx, m.CampaignID, req.Msg.GetExtraParty())
	if err != nil {
		return nil, err
	}
	ev, err := battleplan.Evaluation(content, p.forEvaluation(), entries, base)
	if err != nil {
		return nil, s.dbError(ctx, "measure an encounter", err)
	}
	row, err := s.keepBattleEncounter(ctx, m.CampaignID, pointID, mapID, be)
	if err != nil {
		return nil, s.dbError(ctx, "save an encounter", err)
	}
	return connect.NewResponse(&playv1.SaveBattleEncounterResponse{Encounter: be, Evaluation: ev, UpdatedAt: timestamppb.New(row.UpdatedAt)}), nil
}

// keepBattleEncounter writes the encounter of a battle point, unless the point
// already keeps the same one (then not even the time changes). A point that went
// away meanwhile is not found.
func (s *Service) keepBattleEncounter(ctx context.Context, campaignID, pointID, mapID string, be *playv1.BattleEncounter) (playdb.BattleEncounter, error) {
	body := toJSON(be)
	var row playdb.BattleEncounter
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		old, err := q.GetBattleEncounter(ctx, playdb.GetBattleEncounterParams{CampaignID: campaignID, MapPointID: pointID})
		if err == nil {
			if prev, perr := battleplan.Read(old.Encounter); perr == nil && proto.Equal(prev, be) {
				row = old
				return nil
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read the saved encounter: %w", err)
		}
		row, err = q.UpsertBattleEncounter(ctx, playdb.UpsertBattleEncounterParams{
			MapPointID: pointID, CampaignID: campaignID, MapID: mapID, Encounter: body, CreatedAt: s.now(),
		})
		if err != nil {
			return fmt.Errorf("save the encounter: %w", err)
		}
		return nil
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23503" {
		err = connect.NewError(connect.CodeNotFound, errors.New("point not found")) // the point went away meanwhile
	}
	return row, err
}

// GetBattleEncounter implements playv1connect.EncounterServiceHandler.
func (s *Service) GetBattleEncounter(
	ctx context.Context,
	req *connect.Request[playv1.GetBattleEncounterRequest],
) (*connect.Response[playv1.GetBattleEncounterResponse], error) {
	m, err := requireBuilder(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	pointID, _, err := s.battlePointID(ctx, m.CampaignID, req.Msg.GetMapPointId())
	if err != nil {
		return nil, err
	}
	row, err := s.queries.GetBattleEncounter(ctx, playdb.GetBattleEncounterParams{CampaignID: m.CampaignID, MapPointID: pointID})
	if errors.Is(err, pgx.ErrNoRows) {
		return connect.NewResponse(&playv1.GetBattleEncounterResponse{}), nil
	}
	if err != nil {
		return nil, s.dbError(ctx, "read the saved encounter", err)
	}
	be, err := battleplan.Read(row.Encounter)
	if err != nil {
		return nil, s.dbError(ctx, "read the saved encounter", err)
	}
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "read the rules content", err)
	}
	p, err := s.encounterParty(ctx, m.CampaignID, req.Msg.GetExtraParty())
	if err != nil {
		return nil, err
	}
	entries, base := battleplan.Saved(be)
	// A creature that is no longer in the SRD (the content changed since the save) is left out of the
	// measure and reported, so the master can still read and fix the encounter.
	var unknown []string
	known, knownBase := entries[:0:0], base[:0:0]
	for i, e := range entries {
		if content.HasCreature(e.Key) {
			known, knownBase = append(known, e), append(knownBase, base[i])
		} else {
			unknown = append(unknown, e.Key)
		}
	}
	ev, err := battleplan.Evaluation(content, p.forEvaluation(), known, knownBase)
	if err != nil {
		return nil, s.dbError(ctx, "measure an encounter", err)
	}
	if len(unknown) > 0 {
		ev.Warnings = append(ev.Warnings, playv1.EncounterWarning_ENCOUNTER_WARNING_UNKNOWN_CREATURE)
	}
	return connect.NewResponse(&playv1.GetBattleEncounterResponse{Encounter: be, Evaluation: ev, UpdatedAt: timestamppb.New(row.UpdatedAt), UnknownCreatureKeys: unknown}), nil
}

// ClearBattleEncounter implements playv1connect.EncounterServiceHandler.
func (s *Service) ClearBattleEncounter(
	ctx context.Context,
	req *connect.Request[playv1.ClearBattleEncounterRequest],
) (*connect.Response[playv1.ClearBattleEncounterResponse], error) {
	m, err := requireBuilder(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	// The point must be a battle point of the campaign, unless it still keeps an encounter: a point
	// that stopped being a battle point must not hold one the master cannot clear.
	id, perr := uuid.Parse(req.Msg.GetMapPointId())
	if perr != nil {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("point not found"))
	}
	var cleared int64
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		cleared, err = s.queries.WithTx(tx).DeleteBattleEncounter(ctx, playdb.DeleteBattleEncounterParams{CampaignID: m.CampaignID, MapPointID: id.String()})
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "clear a saved encounter", err)
	}
	if cleared == 0 {
		if _, _, err := s.battlePointID(ctx, m.CampaignID, id.String()); err != nil {
			return nil, err
		}
	}
	return connect.NewResponse(&playv1.ClearBattleEncounterResponse{}), nil
}

// ListBattleEncounters implements playv1connect.EncounterServiceHandler.
func (s *Service) ListBattleEncounters(
	ctx context.Context,
	req *connect.Request[playv1.ListBattleEncountersRequest],
) (*connect.Response[playv1.ListBattleEncountersResponse], error) {
	m, err := requireBuilder(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	mapID, perr := uuid.Parse(req.Msg.GetMapId())
	if perr != nil {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("map not found"))
	}
	if _, err := s.maps.MapGrid(ctx, nil, m.CampaignID, mapID.String()); err != nil { // not_found for another campaign's map
		return nil, s.dbError(ctx, "find the map", err)
	}
	rows, err := s.queries.ListBattleEncounters(ctx, playdb.ListBattleEncountersParams{CampaignID: m.CampaignID, MapID: mapID.String()})
	if err != nil {
		return nil, s.dbError(ctx, "list the saved encounters", err)
	}
	out := &playv1.ListBattleEncountersResponse{}
	for _, r := range rows {
		be, err := battleplan.Read(r.Encounter)
		if err != nil {
			return nil, s.dbError(ctx, "read a saved encounter", err)
		}
		n := 0
		for _, g := range be.GetMonsters() {
			n += int(g.GetCount())
		}
		out.Encounters = append(out.Encounters, &playv1.BattleEncounterSummary{MapPointId: r.MapPointID, CreatureCount: n32(n), UpdatedAt: timestamppb.New(r.UpdatedAt)})
	}
	return connect.NewResponse(out), nil
}
