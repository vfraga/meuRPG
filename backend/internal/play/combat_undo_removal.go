package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The master's "Desfazer" of "Remover do combate" in a running fight (#2087). The removal keeps a copy of the rows it takes
// or changes (removed_rows) and how it left who leaves; the undo writes the rows back, and the turn goes back with ev.Turn.

// removalCopy is what a removal keeps before its first write; kept is nil in setup, which has no undo.
type removalCopy struct {
	kept []byte
	home leftHome
}

// leftHome is the copy's view of what lies outside the rows: what the removal left there, and what it moved.
type leftHome struct {
	Home     json.RawMessage      `json:"home,omitempty"`     // ReadHomes, as the removal left it
	Sheets   map[string]sheetLeft `json:"sheets,omitempty"`   // the leavers' sheets, as the removal left them
	Unseated []unseat             `json:"unseated,omitempty"` // the riders that stay and sat on a leaver
	Tokens   []link.TokenPosition `json:"tokens,omitempty"`   // where the tokens it moved stood
}

// sheetLeft is what of a leaver's own sheet may change outside the fight: an NPC's character only has to be there.
type sheetLeft struct {
	hpState
	Exhaustion int32 `json:"exhaustion,omitempty"`
}

// keepRemoval marks the turn and reads, before anything is written, what the removal is about to take from a running fight.
func (s *Service) keepRemoval(ctx context.Context, c *combatTx, cs, leaving []playdb.Combatant) (out removalCopy, err error) {
	if c.enc.Status != statusActive {
		return out, nil
	}
	if err := beginEnding(ctx, c, cs); err != nil {
		return out, err
	}
	for _, who := range leaving {
		if err := s.keepLeaver(ctx, c, who); err != nil {
			return out, err
		}
	}
	out.kept, err = c.q.KeepLeavers(ctx, playdb.KeepLeaversParams{Ids: idsOf(leaving), Encounter: c.enc.ID, Characters: charactersOf(leaving)})
	if err != nil {
		return out, fmt.Errorf("keep who leaves: %w", err)
	}
	out.home.Unseated = unseatedBy(cs, leaving)
	out.home.Tokens, err = s.tokensOf(ctx, c, leaving)
	return out, err
}

// keepLeaver keeps with the turn what the removal ends of a leaver outside its rows: its held rolls, and a player's
// character's table states and familiar sight.
func (s *Service) keepLeaver(ctx context.Context, c *combatTx, who playdb.Combatant) error {
	holds, err := c.q.ListOpenInspirationHolds(ctx, playdb.ListOpenInspirationHoldsParams(holdOwnerOfCombatant(who)))
	if err != nil {
		return fmt.Errorf("list the held rolls: %w", err)
	}
	for _, h := range holds {
		if err := c.keepQuestion(ctx, h.ID); err != nil {
			return err
		}
	}
	if who.Kind != kindPlayer {
		return nil
	}
	v, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, who.CharacterID)
	if connect.CodeOf(err) == connect.CodeNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	back := &c.ending.back
	if len(v.GetActiveStates()) > 0 {
		back.States = append(back.States, actionEvent{Actor: who.ID, StatesChanged: true, StatesBefore: recsOf(v)})
	}
	if sight := v.GetFamiliarSight(); sight.GetInCombat() {
		back.Sights = append(back.Sights, actionEvent{OwnerCharacter: who.CharacterID, Creature: sight.GetCreatureId(), SightConds: sight.GetConditionsGiven()})
	}
	return nil
}

// storeRemoval writes the copy, with how the removal left who leaves, and returns its id for the event.
func (s *Service) storeRemoval(ctx context.Context, c *combatTx, r removalCopy, leaving []playdb.Combatant) (id string, err error) {
	if r.kept == nil {
		return "", nil
	}
	if r.home.Home, err = c.q.ReadHomes(ctx, charactersOf(leaving)); err != nil {
		return "", fmt.Errorf("read what the characters hold: %w", err)
	}
	if r.home.Sheets, _, err = s.sheetsOf(ctx, c, leaving); err != nil {
		return "", err
	}
	id, err = c.q.InsertRemovedRows(ctx, playdb.InsertRemovedRowsParams{EncounterID: c.enc.ID, Kept: r.kept, Home: mustJSON(r.home)})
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

// sheetsOf reads the leavers' sheets as they stand, by combatant, and the characters' maximum hit points. A sheet that is
// gone is left out.
func (s *Service) sheetsOf(ctx context.Context, c *combatTx, leaving []playdb.Combatant) (map[string]sheetLeft, map[string]int32, error) {
	out, maxes := map[string]sheetLeft{}, map[string]int32{}
	for _, who := range leaving {
		sheet, maximum, there, err := s.leaverSheet(ctx, c, who)
		if err != nil {
			return nil, nil, err
		}
		if !there {
			continue
		}
		out[who.ID] = sheet
		if who.Kind == kindPlayer {
			maxes[who.ID] = maximum
		}
	}
	return out, maxes, nil
}

// leaverSheet reads one leaver's sheet; there is false when it has none, or no longer. The maximum is a player's character's.
func (s *Service) leaverSheet(ctx context.Context, c *combatTx, who playdb.Combatant) (sheet sheetLeft, maximum int32, there bool, err error) {
	switch {
	case who.Kind == kindPlayer:
		v, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, who.CharacterID)
		if connect.CodeOf(err) == connect.CodeNotFound {
			return sheet, 0, false, nil
		}
		if err != nil {
			return sheet, 0, false, err
		}
		return sheetLeft{hpState: hpStateOf(v), Exhaustion: v.GetExhaustionLevel()}, v.GetHitPointsMax(), true, nil
	case isCreature(who):
		list, err := s.roster.CharacterCreatures(ctx, c.tx, c.session.CampaignID, []string{who.CharacterID})
		if err != nil {
			return sheet, 0, false, err
		}
		i := slices.IndexFunc(list, func(cr link.Creature) bool { return cr.ID == conv.OrZero(who.CreatureID) })
		if i < 0 {
			return sheet, 0, false, nil
		}
		return sheetLeft{hpState: hpState{HP: conv.Int32(list[i].HitPointsCurrent)}}, 0, true, nil
	case who.CharacterID != "":
		chars, err := s.roster.CombatCharacters(ctx, c.tx, c.session.CampaignID, []string{who.CharacterID})
		return sheet, 0, len(chars) > 0, err
	}
	return sheet, 0, false, nil
}

// tokensOf is where the tokens stand that the removal moves to their squares: a player's character's and its creatures'.
func (s *Service) tokensOf(ctx context.Context, c *combatTx, leaving []playdb.Combatant) ([]link.TokenPosition, error) {
	if c.enc.MapID == nil || leaving[0].Kind != kindPlayer {
		return nil, nil
	}
	all, err := s.maps.MapTokens(ctx, c.tx, *c.enc.MapID)
	if err != nil {
		return nil, fmt.Errorf("read the tokens: %w", err)
	}
	return slices.DeleteFunc(all, func(t link.TokenPosition) bool {
		return !slices.ContainsFunc(leaving, func(o playdb.Combatant) bool {
			if isCreature(o) {
				return t.CreatureID == conv.OrZero(o.CreatureID)
			}
			return t.CharacterID == o.CharacterID
		})
	}), nil
}

// unseatedBy are the riders that stay and sit on a leaver: the deletion of its row takes them off.
func unseatedBy(cs, leaving []playdb.Combatant) []unseat {
	var out []unseat
	for _, o := range cs {
		if o.MountedOnID == nil {
			continue
		}
		_, mountLeaves := combatantByID(leaving, *o.MountedOnID)
		if _, leaves := combatantByID(leaving, o.ID); mountLeaves && !leaves {
			out = append(out, unseat{Rider: o.ID, Mount: *o.MountedOnID, Air: new(o.Airborne)})
		}
	}
	return out
}

// keptID is a row of the copy, by its id alone.
type keptID struct {
	ID string `json:"id"`
}

// rowsBack writes back the rows a removal took, before the rest of its undo reads the fight, and refuses when what the
// removal left outside the fight has changed since. It returns the event without the ended effects the copy wrote back.
func (s *Service) rowsBack(ctx context.Context, c *combatTx, run *undoRun, ev actionEvent) (actionEvent, error) {
	if ev.Removed == "" {
		return ev, nil
	}
	row, err := c.q.TakeRemovedRows(ctx, playdb.TakeRemovedRowsParams{ID: ev.Removed, EncounterID: c.enc.ID})
	if err != nil {
		return ev, fmt.Errorf("take the copy of who left: %w", err)
	}
	var home leftHome
	var kept struct {
		States []keptID `json:"combatant_states"`
		Zones  []keptID `json:"spell_zones"`
	}
	if err := errors.Join(json.Unmarshal(row.Kept, &kept), json.Unmarshal(row.Home, &home)); err != nil {
		return ev, fmt.Errorf("read the copy of who left: %w", err)
	}
	gone := make([]playdb.Combatant, len(ev.Gone))
	for i, l := range ev.Gone {
		gone[i] = l.combatant()
	}
	if err := s.stillAsLeft(ctx, c, gone, home); err != nil {
		return ev, err
	}
	if err := s.writeRowsBack(ctx, c, row.Kept, gone, home); err != nil {
		return ev, err
	}
	run.back = gone
	run.turnMoved = ev.Turn != nil && (ev.Turn.Current != conv.OrZero(c.enc.CurrentCombatantID) || ev.Turn.Round != c.enc.Round)
	c.zonesMoved = c.zonesMoved || len(kept.Zones) > 0 || len(home.Tokens) > 0
	var bearers []string
	ev.Restore = slices.DeleteFunc(slices.Clone(ev.Restore), func(st playdb.CombatantState) bool {
		written := slices.Contains(kept.States, keptID{ID: st.ID})
		if written {
			bearers = append(bearers, st.CombatantID)
		}
		return written
	})
	slices.Sort(bearers)
	return ev, s.refreshCombatants(ctx, c, slices.Compact(bearers)...)
}

// stillAsLeft refuses the undo when what the characters hold outside the fight, or a leaver's sheet, is not as the removal
// left it. It names the leaver and says no number.
func (s *Service) stillAsLeft(ctx context.Context, c *combatTx, gone []playdb.Combatant, home leftHome) error {
	now, err := c.q.ReadHomes(ctx, charactersOf(gone))
	if err != nil {
		return fmt.Errorf("read what the characters hold: %w", err)
	}
	var was, is any
	if err := errors.Join(json.Unmarshal(home.Home, &was), json.Unmarshal(now, &is)); err != nil {
		return fmt.Errorf("compare what the characters hold: %w", err)
	}
	if !reflect.DeepEqual(was, is) {
		return changedSinceLeft(gone[0].ID)
	}
	sheets, maxes, err := s.sheetsOf(ctx, c, gone)
	if err != nil {
		return err
	}
	for _, who := range gone {
		left, had := home.Sheets[who.ID]
		cur, has := sheets[who.ID]
		if m, ok := maxes[who.ID]; ok { // a maximum that dropped since cut the hit points: nobody wrote them (checkHolds)
			left.HP = min(left.HP, m)
		}
		if had != has || !left.same(cur.hpState) || left.Exhaustion != cur.Exhaustion {
			return changedSinceLeft(who.ID)
		}
	}
	return nil
}

func changedSinceLeft(id string) error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_UNDO_TARGET_CHANGED,
		"something changed who left after the removal: nothing was undone",
		func(b *playv1.EncounterBlocked) { b.CombatantIds = []string{id} })
}

// writeRowsBack puts the rows, the riders and the tokens back where the removal found them.
func (s *Service) writeRowsBack(ctx context.Context, c *combatTx, kept []byte, gone []playdb.Combatant, home leftHome) error {
	if err := c.q.ClearForLeavers(ctx, playdb.ClearForLeaversParams{Kept: kept, Characters: charactersOf(gone)}); err != nil {
		return fmt.Errorf("clear what the removal left: %w", err)
	}
	if err := c.q.RestoreLeavers(ctx, kept); err != nil {
		return fmt.Errorf("write back who left: %w", err)
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	if err := seatRiders(ctx, c.q, cs, home.Unseated); err != nil {
		return err
	}
	if c.enc.MapID == nil || len(home.Tokens) == 0 {
		return nil
	}
	if err := s.maps.SetTokenPositions(ctx, c.tx, *c.enc.MapID, home.Tokens, c.now); err != nil {
		return fmt.Errorf("put the tokens back: %w", err)
	}
	return nil
}

// leaversBack is the removal's own step, once the turn went back: the characters who came back have their vitals told.
func (u *undoer) leaversBack(ctx context.Context, ev actionEvent) error {
	for _, l := range ev.Gone {
		if l.Kind != kindPlayer {
			continue
		}
		v, err := u.s.vitals.GetVitalsTx(ctx, u.c.tx, u.c.session.CampaignID, l.CharacterID)
		if err != nil {
			return err
		}
		u.keep(v)
	}
	return nil
}

// publishRemovalUndone tells what the removal told, now that who left is back: a hidden one's undo is the master's alone.
func (s *Service) publishRemovalUndone(ctx context.Context, campaignID string, d *encounterData, ev actionEvent, run *undoRun) {
	if ev.Secret {
		s.publishEncounterChangedToMaster(ctx, campaignID, d.enc)
	} else {
		s.publishEncounterChanged(ctx, campaignID, d.enc)
	}
	if run.turnMoved {
		s.publishTurnChanged(ctx, campaignID, d)
	}
	s.publishLogChange(ctx, campaignID, d.enc.ID, !ev.Secret, true)
	s.publishCreaturesOfCombat(campaignID, run.back)
	if len(charactersOf(run.back)) > 0 {
		s.sayOf(ctx)(campaignID, castsChangedEvent(ev.Secret))
	}
	if len(run.back) > 0 && run.back[0].Kind == kindPlayer { // its token went back: the map is read again
		s.tellCombatMap(campaignID, d.enc.MapID)
	}
}
