package play

import (
	"context"
	"fmt"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/latejoin"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// A player's character that comes into a running fight (#1625, RN-19): by the same road as at the setup
// (addParticipants), with no initiative and no turn until it has one (livingIDs).

// beforeLateJoin reads what the entry changes, before it does: nil unless a player's character comes into a running fight.
func (s *Service) beforeLateJoin(ctx context.Context, c *combatTx, cs []playdb.Combatant, parts []planned) (*latejoin.Entry, error) {
	heroes := playerCharacterIDs(parts)
	if c.enc.Status != statusActive || len(heroes) == 0 {
		return nil, nil
	}
	late := &latejoin.Entry{}
	for _, o := range cs {
		late.Order = append(late.Order, latejoin.Place{ID: o.ID, Index: o.OrderIndex, Tie: o.TieOrdered})
	}
	for _, id := range heroes {
		now, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, id)
		if err != nil {
			return nil, err
		}
		if sight := now.GetFamiliarSight(); sight != nil {
			late.Sights = append(late.Sights, latejoin.Sight{Character: id, Creature: sight.GetCreatureId(), InCombat: sight.GetInCombat(), Given: sight.GetConditionsGiven()})
		}
	}
	return late, nil
}

// lateJoined notes who came in and writes a line of the log for each player's character. The line is an event of the
// kind of the addition itself, written before it, so the master's Desfazer takes them back together.
func (s *Service) lateJoined(ctx context.Context, c *combatTx, late *latejoin.Entry, added []playdb.Combatant) error {
	for _, a := range added {
		late.Added = append(late.Added, a.ID)
		if a.Kind != kindPlayer {
			continue
		}
		if err := insertEvent(ctx, c, eventCombatantsAdded, &c.actorUserID, nil, actionEvent{Round: c.enc.Round, Actor: a.ID, Joined: true}); err != nil {
			return err
		}
	}
	return nil
}

// entryBack takes back an entry into a running fight: what came with each character goes back to it (effects, die,
// concentration, familiar's sight), the rows go and the order is as it was. Nothing of it was in the turn, and nothing
// happened to its creatures since.
func (u *undoer) entryBack(ctx context.Context, ev actionEvent) error {
	added := slices.DeleteFunc(slices.Clone(u.cs), func(o playdb.Combatant) bool { return !slices.Contains(ev.LateJoin.Added, o.ID) })
	if len(added) == 0 {
		return nil
	}
	if err := u.s.effectsToCharacters(ctx, u.c, u.cs, added); err != nil {
		return err
	}
	if err := u.castsBack(ctx, added); err != nil {
		return err
	}
	for _, sight := range ev.LateJoin.Sights {
		after, err := u.s.vitals.SetFamiliarSight(ctx, u.c.tx, u.c.session.CampaignID, sight.Character, sight.Creature, sight.InCombat, sight.Given)
		if err != nil {
			return err
		}
		u.vitals, u.c.told = append(u.vitals, after), append(u.c.told, after) // told: the fog too
	}
	for _, who := range added {
		if err := u.c.ownerGone(ctx, who.ID); err != nil {
			return err
		}
		if err := deleteCombatant(ctx, u.c, who); err != nil {
			return err
		}
	}
	for _, slot := range ev.LateJoin.Order {
		if err := u.c.q.SetCombatantOrder(ctx, playdb.SetCombatantOrderParams{ID: slot.ID, OrderIndex: slot.Index, TieOrdered: slot.Tie}); err != nil {
			return fmt.Errorf("put back the turn order: %w", err)
		}
	}
	return nil
}

// castsBack gives the concentration the entry carried into the fight back to the casts.
func (u *undoer) castsBack(ctx context.Context, added []playdb.Combatant) error {
	carried, err := u.c.q.ListCarriedSpellCasts(ctx, &u.c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the carried casts: %w", err)
	}
	for _, r := range carried {
		if !slices.ContainsFunc(added, func(o playdb.Combatant) bool { return o.CharacterID == r.CasterID && backedByCharacter(o) }) {
			continue
		}
		if err := u.c.q.SetSpellCastConcentration(ctx, playdb.SetSpellCastConcentrationParams{ID: r.ID, Concentrating: true}); err != nil {
			return fmt.Errorf("give the concentration back: %w", err)
		}
		u.c.castsTold(r)
	}
	return nil
}

// beforeLateRoll reads what the roll changes, before it does: nil unless the fight is running.
func (s *Service) beforeLateRoll(ctx context.Context, c *combatTx, cs []playdb.Combatant, target playdb.Combatant) (*latejoin.Roll, error) {
	if c.enc.Status != statusActive {
		return nil, nil
	}
	late := &latejoin.Roll{}
	for _, o := range cs {
		late.Rows = append(late.Rows, latejoin.Row{
			Place:      latejoin.Place{ID: o.ID, Index: o.OrderIndex, Tie: o.TieOrdered},
			Initiative: o.Initiative, Face: o.InitiativeFace, CountedAs: o.InitiativeCountedAs, CountedBy: o.InitiativeCountedBy,
			Bonus: o.InitiativeBonus, Prior: o.MountPriorInit,
			DieSides: o.InspirationSides, DieFrom: o.InspirationFrom, DieExpires: o.InspirationExpiresRound,
		})
	}
	if target.Kind != kindPlayer || !backedByCharacter(target) {
		return late, nil
	}
	now, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, target.CharacterID)
	if err != nil {
		return nil, err
	}
	late.Character, late.Used = target.CharacterID, map[string]int32{}
	for _, r := range now.GetResources() {
		late.Used[r.GetKey()] = r.GetUsed()
	}
	return late, nil
}

// lateInitiative ends an initiative rolled in a running fight: it gives the turn when nobody had it, and keeps in the
// event who came and, when no turn started, what the undo needs. late is nil at the setup.
func lateInitiative(ctx context.Context, c *combatTx, late *latejoin.Roll, ev map[string]any, started *bool) (map[string]any, error) {
	if late == nil {
		return ev, nil
	}
	var err error
	if *started, err = startWaitingTurn(ctx, c); err != nil {
		return nil, err
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	for _, row := range late.Rows {
		mine, turn, o := latejoin.InTurns(groupRuns(cs), row.ID, inTurnsRow)
		if row.Initiative == nil && o.Initiative != nil && (!*started || o.TurnState == turnIdle) {
			late.Came = append(late.Came, latejoin.Came{ID: row.ID, Ahead: turn >= 0 && mine > turn})
		}
	}
	late.Store(ev, c.enc.Round, *started)
	return ev, nil
}

// inTurnsRow is a combatant as latejoin.InTurns reads it: its id and whether it is on turn.
func inTurnsRow(o playdb.Combatant) (string, bool) { return o.ID, o.TurnState != turnIdle }

// firstTurnMarks reads, for a running fight, what its rolls left about the first turns.
func firstTurnMarks(ctx context.Context, q *playdb.Queries, enc playdb.Encounter, cs []playdb.Combatant) (map[string]latejoin.Mark, error) {
	if enc.Status != statusActive || !slices.ContainsFunc(cs, func(o playdb.Combatant) bool {
		return o.Kind == kindPlayer && latejoin.CameLate(o.CreatedAt, enc.StartedAt)
	}) {
		return nil, nil
	}
	rows, err := q.ListLateRolls(ctx, &enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the initiatives rolled in the fight: %w", err)
	}
	return latejoin.Marks(rows)
}

// firstTurn is Combatant.first_turn.
func (d *encounterData) firstTurn(id string) playv1.FirstTurn {
	mark, ok := d.marks[id]
	mine, turn, c := latejoin.InTurns(groupRuns(d.cs), id, inTurnsRow)
	if !ok || c.Initiative == nil || c.ActsOnOwnerBonus { // a commanded creature has none of its own (#874)
		return playv1.FirstTurn_FIRST_TURN_UNSPECIFIED
	}
	return playv1.FirstTurn(mark.First(d.enc.Round, mine, turn, inTurn(d.enc, c)))
}

// startWaitingTurn gives the turn, after a roll in a running fight, when nobody who can act holds it: only the ones
// without initiative were left (a defeated combatant still on turn holds nothing). It says whether a turn started: that
// is not undone.
func startWaitingTurn(ctx context.Context, c *combatTx) (bool, error) {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return false, err
	}
	held, current := turnMembers(cs), ""
	if slices.ContainsFunc(held, func(o playdb.Combatant) bool { return !o.Defeated }) {
		return false, nil
	}
	if len(held) > 0 {
		current = held[0].ID
	}
	next, newRound, ok := nextTurnGroup(cs, current, "")
	if !ok {
		return false, nil
	}
	round := c.enc.Round
	if newRound {
		round++
	}
	return true, startTurn(ctx, c, next, round)
}

// rollBack takes back an initiative rolled in a running fight: the columns as they were, the die the roll used and
// the uses it spent or gave back.
func (u *undoer) rollBack(ctx context.Context, ev actionEvent) error {
	for _, row := range ev.LateRoll.Rows {
		if err := u.rollSlotBack(ctx, row); err != nil {
			return err
		}
	}
	if ev.LateRoll.Character == "" {
		return nil
	}
	now, err := u.s.vitals.GetVitalsTx(ctx, u.c.tx, u.c.session.CampaignID, ev.LateRoll.Character)
	if err != nil {
		return err
	}
	for _, r := range now.GetResources() {
		if n := ev.LateRoll.GiveBack(r.GetKey(), r.GetUsed()); n != 0 {
			after, err := u.s.spendResource(ctx, u.c, ev.LateRoll.Character, r.GetKey(), n)
			if err != nil {
				return err
			}
			u.vitals = append(u.vitals, after)
		}
	}
	return nil
}

func (u *undoer) rollSlotBack(ctx context.Context, row latejoin.Row) error {
	q := u.c.q
	if err := q.SetCombatantInitiative(ctx, playdb.SetCombatantInitiativeParams{
		ID: row.ID, Initiative: row.Initiative, InitiativeFace: row.Face, InitiativeCountedAs: row.CountedAs, InitiativeCountedBy: row.CountedBy,
	}); err != nil {
		return fmt.Errorf("put back the initiative: %w", err)
	}
	if err := q.SetCombatantJoin(ctx, playdb.SetCombatantJoinParams{
		ID: row.ID, Initiative: row.Initiative, InitiativeFace: row.Face, InitiativeBonus: row.Bonus, TieOrdered: row.Tie, MountPriorInit: row.Prior,
	}); err != nil {
		return fmt.Errorf("put back the initiative: %w", err)
	}
	if err := q.SetCombatantOrder(ctx, playdb.SetCombatantOrderParams{ID: row.ID, OrderIndex: row.Index, TieOrdered: row.Tie}); err != nil {
		return fmt.Errorf("put back the turn order: %w", err)
	}
	if err := q.SetCombatantInspirationDie(ctx, playdb.SetCombatantInspirationDieParams{
		ID: row.ID, Sides: row.DieSides, FromID: row.DieFrom, ExpiresRound: row.DieExpires,
	}); err != nil {
		return fmt.Errorf("put back the die: %w", err)
	}
	return nil
}
