package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The master's "Desfazer" of "Remover do combate" in a running fight (#2087), as docs/architecture/play/undo.md says.

// keepRemoval marks the turn and reads, before anything is written, what a running fight loses; setup has no undo.
func (s *Service) keepRemoval(ctx context.Context, c *combatTx, cs, leaving []playdb.Combatant) ([]byte, error) {
	if c.enc.Status != statusActive {
		return nil, nil
	}
	if err := beginEnding(ctx, c, cs); err != nil {
		return nil, err
	}
	rolls, err := c.q.ListInspirationHoldsOfLeavers(ctx, playdb.ListInspirationHoldsOfLeaversParams{Encounter: c.enc.ID, Ids: idsOf(leaving), Characters: charactersOf(leaving)})
	if err != nil {
		return nil, fmt.Errorf("list the held rolls: %w", err)
	}
	for _, roll := range rolls {
		if err := c.keepQuestion(ctx, roll); err != nil {
			return nil, err
		}
	}
	kept, err := c.q.KeepLeavers(ctx, playdb.KeepLeaversParams{Ids: idsOf(leaving), Encounter: c.enc.ID, Characters: charactersOf(leaving)})
	if err != nil {
		return nil, fmt.Errorf("keep who leaves: %w", err)
	}
	return kept, nil
}

// storeRemoval writes the copy, with how the removal left who leaves, and returns its id for the event.
func (s *Service) storeRemoval(ctx context.Context, c *combatTx, kept []byte, leaving []playdb.Combatant) (string, error) {
	if kept == nil {
		return "", nil
	}
	home, err := s.leftAs(ctx, c, leaving)
	if err != nil {
		return "", err
	}
	id, err := c.q.InsertRemovedRows(ctx, playdb.InsertRemovedRowsParams{EncounterID: c.enc.ID, Kept: kept, Home: mustJSON(home), UserID: leaving[0].UserID})
	if err != nil {
		return "", fmt.Errorf("keep the copy of who left: %w", err)
	}
	return id, nil
}

// charactersOf are the characters behind the leavers: whose things outside the fight the copy holds.
func charactersOf(leaving []playdb.Combatant) []string {
	out := []string{}
	for _, o := range leaving {
		if backedByCharacter(o) && !slices.Contains(out, o.CharacterID) {
			out = append(out, o.CharacterID)
		}
	}
	return out
}

// leftAs reads, by combatant, what may change outside the fight: a leaver's own sheet and, under the first, what the characters hold.
func (s *Service) leftAs(ctx context.Context, c *combatTx, leaving []playdb.Combatant) (map[string][]any, error) {
	homes, err := c.q.ReadHomes(ctx, charactersOf(leaving))
	if err != nil {
		return nil, fmt.Errorf("read what the characters hold: %w", err)
	}
	out := map[string][]any{leaving[0].ID: {json.RawMessage(homes)}}
	for _, who := range leaving {
		sheet, err := s.leaverSheet(ctx, c, who)
		if err != nil {
			return nil, err
		}
		out[who.ID] = append(out[who.ID], sheet...)
	}
	return out, nil
}

// leaverSheet is what of a leaver's own sheet may change outside the fight: nothing when there is none, or no longer.
func (s *Service) leaverSheet(ctx context.Context, c *combatTx, who playdb.Combatant) ([]any, error) {
	switch {
	case who.Kind == kindPlayer:
		v, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, who.CharacterID)
		if connect.CodeOf(err) == connect.CodeNotFound {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return []any{hpStateOf(v), v.GetExhaustionLevel()}, nil
	case isCreature(who):
		list, err := s.roster.CharacterCreatures(ctx, c.tx, c.session.CampaignID, []string{who.CharacterID})
		i := slices.IndexFunc(list, func(cr link.Creature) bool { return cr.ID == conv.OrZero(who.CreatureID) })
		if i < 0 {
			return nil, err
		}
		return []any{list[i].HitPointsCurrent}, err
	case who.CharacterID != "":
		chars, err := s.roster.CombatCharacters(ctx, c.tx, c.session.CampaignID, []string{who.CharacterID})
		return []any{len(chars) > 0}, err
	}
	return nil, nil
}

// rowsBack writes back the rows a removal took, before the rest of its undo reads the fight, and refuses when what the
// removal left outside the fight has changed since. It returns the event without the ended effects the copy wrote back.
func (s *Service) rowsBack(ctx context.Context, c *combatTx, run *undoRun, ev actionEvent) (actionEvent, error) {
	if ev.Removed == "" {
		return ev, nil
	}
	row, err := c.q.TakeRemovedRows(ctx, playdb.TakeRemovedRowsParams{ID: ev.Removed, EncounterID: c.enc.ID})
	if errors.Is(err, pgx.ErrNoRows) { // it went with the account of the player of who left, null for an NPC
		return ev, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOTHING_TO_UNDO, "there is no action to undo")
	}
	if err != nil {
		return ev, fmt.Errorf("take the copy of who left: %w", err)
	}
	var kept map[string][]struct { // the copy's rows by table: their ids, and who an effect is on
		ID        string
		Combatant string `json:"combatant_id"`
	}
	if err := json.Unmarshal(row.Kept, &kept); err != nil {
		return ev, fmt.Errorf("read the copy of who left: %w", err)
	}
	gone := withLeft(nil, eventCombatantRemoved, mustJSON(ev))
	if err := s.stillAsLeft(ctx, c, gone, row.Home); err != nil {
		return ev, err
	}
	if err := c.q.ClearForLeavers(ctx, playdb.ClearForLeaversParams{Kept: row.Kept, Characters: charactersOf(gone)}); err != nil {
		return ev, fmt.Errorf("clear what the removal left: %w", err)
	}
	if err := c.q.RestoreLeavers(ctx, playdb.RestoreLeaversParams{Kept: row.Kept, At: c.now}); err != nil {
		return ev, fmt.Errorf("write back who left: %w", err)
	}
	if err := c.q.PutBackKept(ctx, playdb.PutBackKeptParams{Kept: row.Kept, At: c.now}); err != nil {
		return ev, fmt.Errorf("put back what stayed: %w", err)
	}
	run.back = gone
	run.turnMoved = ev.Turn.movedFrom(c.enc)
	c.zonesMoved = true          // who is back sees again, and its areas are there: the fog is read again
	var bearers, states []string // the effects the copy wrote back, and who they are on
	for _, st := range kept["combatant_states"] {
		bearers, states = append(bearers, st.Combatant), append(states, st.ID)
	}
	ev.Restore = slices.DeleteFunc(slices.Clone(ev.Restore), func(st playdb.CombatantState) bool { return slices.Contains(states, st.ID) })
	// Before the turn goes back and writes conditions: else the last refresh takes an effect's condition for one set by hand.
	return ev, s.refreshCombatants(ctx, c, bearers...)
}

// stillAsLeft refuses the undo when leftAs no longer reads what the removal kept: it names who changed, and no number.
func (s *Service) stillAsLeft(ctx context.Context, c *combatTx, gone []playdb.Combatant, home []byte) error {
	now, err := s.leftAs(ctx, c, gone)
	if err != nil {
		return err
	}
	var was, is map[string]any
	if err := errors.Join(json.Unmarshal(home, &was), json.Unmarshal(mustJSON(now), &is)); err != nil {
		return fmt.Errorf("compare how who left was: %w", err)
	}
	changed := slices.DeleteFunc(idsOf(gone), func(id string) bool { return reflect.DeepEqual(was[id], is[id]) })
	if len(changed) == 0 {
		return nil
	}
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_UNDO_TARGET_CHANGED,
		"something changed who left after the removal: nothing was undone",
		func(b *playv1.EncounterBlocked) { b.CombatantIds = changed })
}

// tellRemoval tells what a removal, or its undo (full), changed; players says they read of it. gone is empty in setup.
func (s *Service) tellRemoval(ctx context.Context, campaignID string, d *encounterData, gone []playdb.Combatant, turnPassed, players, full bool) {
	s.publishEncounterChanged(ctx, campaignID, d.enc)
	if turnPassed {
		s.publishTurnChanged(ctx, campaignID, d)
	}
	if len(gone) == 0 {
		return
	}
	s.publishCreaturesOfCombat(campaignID, gone)
	s.publishLogChange(ctx, campaignID, d.enc.ID, players, full)
	if gone[0].Kind == kindPlayer { // the map is read again when a character left or is back
		s.tellCombatMap(campaignID, d.enc.MapID)
	}
	if full && len(charactersOf(gone)) > 0 {
		s.sayOf(ctx)(campaignID, castsChangedEvent(!players))
	}
}
