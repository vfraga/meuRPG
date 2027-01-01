package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/latejoin"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The master's "Desfazer" of a change that passed or left the turn, a turn's end among them. What the change and the next
// start wrote comes back.

// turnEnding is the turn as the change that passes it found it, with the events written before the change's own.
type turnEnding struct {
	cs    []playdb.Combatant
	lines []string
	back  turnBack
}

// beginEnding marks where the turn stands, before it passes, for the undo of the change. A change that no undo takes back,
// and one already marked, are left as they are.
func beginEnding(ctx context.Context, c *combatTx, cs []playdb.Combatant) error {
	if c.ending != nil || !c.takenBack() {
		return nil
	}
	c.ending = &turnEnding{cs: slices.Clone(cs), back: turnBack{Round: c.enc.Round, Current: conv.OrZero(c.enc.CurrentCombatantID), Snaps: map[string]turnWas{}}}
	return shootCaught(ctx, c, true)
}

// turnEnd says the kind is an end of turn's: its whole undo is turnBack.
func turnEnd(kind string) bool { return kind == eventTurnEnded || kind == eventTurnPartEnded }

// turnFirst gives the turn back before the undo of a kind that has one of its own, when its change passed it.
func turnFirst(kind string, undo func(*undoer, context.Context, actionEvent) error) func(*undoer, context.Context, actionEvent) error {
	return func(u *undoer, ctx context.Context, ev actionEvent) error {
		if ev.Turn != nil && !turnEnd(kind) && kind != eventCombatantRemoved && kind != eventLastingEnded { // those are turnBack alone
			if err := u.turnBack(ctx, ev); err != nil {
				return err
			}
		}
		return undo(u, ctx, ev)
	}
}

// turnBack is the mark that an end of turn, a removal or a master's end can be taken back, and what it goes back to.
type turnBack struct {
	Round   int32                                    `json:"round"`
	Current string                                   `json:"current"`
	Snaps   map[string]turnWas                       `json:"snaps,omitempty"`
	Readied []string                                 `json:"readied,omitempty"` // the readied actions the next start lost
	Held    []string                                 `json:"held,omitempty"`    // and who held one of them as a spell
	Offers  []playdb.WaitOpportunityOfferAgainParams `json:"offers,omitempty"`  // the opportunity offers the end passes over or skips
	States  []actionEvent                            `json:"states,omitempty"`  // the table states before the next start counted them
	Sights  []actionEvent                            `json:"sights,omitempty"`  // the familiar sights the next start ended
	Fired   []playdb.SetLastingEffectTriggersParams  `json:"fired,omitempty"`   // the effects whose damage the next start dealt

	Requests []playdb.ReopenRollModeRequestParams `json:"requests,omitempty"` // the roll mode requests the end closes
	Areas    []playdb.SetSpellZonePlaceParams     `json:"areas,omitempty"`    // where the areas that drifted stood
	Tired    []tiredWas                           `json:"tired,omitempty"`    // who the end of a Frenzy exhausted
	Rolls    []json.RawMessage                    `json:"rolls,omitempty"`    // the held rolls the end dropped, as KeepInspirationHold kept them
	Order    []latejoin.Row                       `json:"order,omitempty"`    // the places, totals and notices of the order that changed, as they were
}

// movedFrom says the marked change left the combat on another turn or round than the one enc is on.
func (t *turnBack) movedFrom(enc playdb.Encounter) bool {
	return t != nil && (t.Current != conv.OrZero(enc.CurrentCombatantID) || t.Round != enc.Round)
}

// keepQuestion keeps a held roll that an end of turn is about to drop, for its undo.
func (c *combatTx) keepQuestion(ctx context.Context, id string) error {
	if c.ending == nil {
		return nil
	}
	kept, err := c.q.KeepInspirationHold(ctx, id)
	if err != nil {
		return fmt.Errorf("keep the held roll: %w", err)
	}
	c.ending.back.Rolls = append(c.ending.back.Rolls, kept)
	return nil
}

// keepOffer keeps an offer that an end of turn is about to pass over or skip, for its undo.
func (c *combatTx) keepOffer(o playdb.OpportunityOffer) {
	if c.ending != nil {
		c.ending.back.Offers = append(c.ending.back.Offers, playdb.WaitOpportunityOfferAgainParams{ID: o.ID, AnsweredAt: o.AnsweredAt})
	}
}

// questionsBack writes the dropped held rolls again and tells who reads them.
func (u *undoer) questionsBack(ctx context.Context, rolls []json.RawMessage) error {
	for _, kept := range rolls {
		h, err := u.c.q.RestoreInspirationHold(ctx, playdb.RestoreInspirationHoldParams{Kept: kept, At: u.c.now})
		if errors.Is(err, pgx.ErrNoRows) {
			continue // it is there already
		}
		if err != nil {
			return fmt.Errorf("write the held roll again: %w", err)
		}
		env := combatGate(u.c)
		if err := env.heldRowChanged(ctx, heldRoll{CampaignID: h.CampaignID, CharacterID: h.CharacterID, UserID: h.UserID, CombatantID: deref(h.CombatantID), EncounterID: deref(h.EncounterID)}); err != nil {
			return err
		}
	}
	return nil
}

// turnWas is what the undo of a turn's end writes back on one combatant.
type turnWas struct {
	turnSnap
	Conditions []string `json:"conditions"`
	Own        []string `json:"own_conditions"`
}

func turnWasOf(c playdb.Combatant) turnWas {
	return turnWas{turnSnap: *turnSnapOf(c), Conditions: nonNil(c.Conditions), Own: nonNil(c.OwnConditions)}
}

// unlessSame leaves out the conditions the change left alone: what an answer does to them from then on stays.
func (w turnWas) unlessSame(is playdb.Combatant) turnWas {
	if slices.Equal(w.Conditions, is.Conditions) && slices.Equal(w.Own, is.OwnConditions) {
		w.Conditions, w.Own = nil, nil
	}
	return w
}

// keepLine keeps the line that an end of turn wrote, for its undo.
func (c *combatTx) keepLine(kind, id string) {
	if c != nil && c.ending != nil && kind != eventDamageDiscarded { // a dropped damage's line has its own undo
		c.ending.lines = append(c.ending.lines, id)
	}
}

// keepTurn puts in the change's event what the areas did (keepCaught) and, when the change passed the turn, the
// mark of the turn.
func (c *combatTx) keepTurn(ctx context.Context, payload any) (any, error) {
	payload, err := keepCaught(ctx, c, payload)
	if err != nil {
		return nil, err
	}
	ev, ok := payload.(actionEvent)
	if !ok || c.ending == nil || c.ranHeld && c.kind == eventCombatantRemoved { // what went on would stay: no mark
		return payload, nil
	}
	now, err := c.q.ListCombatantsWithDismissed(ctx, c.enc.ID) // a creature that left its turn goes back to it
	if err != nil {
		return nil, fmt.Errorf("list the combatants: %w", err)
	}
	ev.Turn = &c.ending.back
	for _, id := range c.ending.lines { // all of them go back with it
		if !slices.Contains(c.endedLines, id) {
			c.endedLines = append(c.endedLines, id)
		}
	}
	for _, was := range c.ending.cs {
		is, here := combatantByID(now, was.ID)
		if !here {
			continue
		}
		if w := turnWasOf(was); !reflect.DeepEqual(w, turnWasOf(is)) {
			ev.Turn.Snaps[was.ID] = w.unlessSame(is)
		}
		ev.Turn.Order = append(ev.Turn.Order, orderWas(was, is)...)
	}
	return ev, nil
}

// orderWas is the combatant's row of the order as it was, when the change moved it: a waiting total came into force or
// the notice of a correction ended with the start of its turn. The inspiration die is not the order's.
func orderWas(was, is playdb.Combatant) []latejoin.Row {
	was.InspirationSides, was.InspirationFrom, was.InspirationExpiresRound = is.InspirationSides, is.InspirationFrom, is.InspirationExpiresRound
	before := initiativeRows([]playdb.Combatant{was})
	if reflect.DeepEqual(before, initiativeRows([]playdb.Combatant{is})) {
		return nil
	}
	return before
}

// turnBack puts back the turns of the combatants, their conditions, the round and who is on turn.
func (u *undoer) turnBack(ctx context.Context, ev actionEvent) error {
	t := ev.Turn
	if t == nil {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOTHING_TO_UNDO, "this end of turn cannot be undone")
	}
	for id, was := range t.Snaps { // a dismissed creature's too: it comes back after this
		if err := u.c.q.RestoreCombatantTurn(ctx, was.restore(id)); err != nil {
			return fmt.Errorf("put back the turn: %w", err)
		}
		if err := u.c.q.SetCombatantConditions(ctx, playdb.SetCombatantConditionsParams{ID: id, Conditions: was.Conditions, OwnConditions: was.Own}); err != nil {
			return fmt.Errorf("put back the conditions: %w", err)
		}
	}
	for _, id := range t.Readied {
		if err := u.c.q.ReopenReadiedAction(ctx, id); err != nil {
			return fmt.Errorf("make the readied action ready again: %w", err)
		}
	}
	for _, id := range t.Held {
		spell := concentrationReadied
		if err := u.c.q.SetCombatantConcentration(ctx, playdb.SetCombatantConcentrationParams{ID: id, ConcentrationSpell: &spell}); err != nil {
			return fmt.Errorf("hold the readied spell again: %w", err)
		}
	}
	if err := u.totalsBack(ctx, t); err != nil {
		return err
	}
	if err := u.turnElsewhereBack(ctx, t); err != nil {
		return err
	}
	// The areas' marks of a part of a shared turn are renamed back with it.
	return setCurrent(ctx, u.c, t.Current, t.Round, u.c.enc.CurrentCombatantID)
}

// totalsBack puts back what the change moved in the order: places, totals, corrections that waited and notices.
func (u *undoer) totalsBack(ctx context.Context, t *turnBack) error {
	for _, row := range t.Order {
		if err := u.totalBack(ctx, row); err != nil {
			return err
		}
	}
	return nil
}

// turnElsewhereBack puts back what the end of a turn wrote outside the combatants: offers, requests, areas, table states, familiar sights
// and held rolls.
func (u *undoer) turnElsewhereBack(ctx context.Context, t *turnBack) error {
	for i := range t.Offers {
		t.Offers[i].AnsweredAt = &u.c.now // a wait that begins again, begins now (RN-31)
	}
	if err := writeBack(ctx, "make the offer wait again", t.Offers, u.c.q.WaitOpportunityOfferAgain); err != nil {
		return err
	}
	if err := writeBack(ctx, "open the roll mode request again", t.Requests, u.c.q.ReopenRollModeRequest); err != nil {
		return err
	}
	u.c.zonesMoved = u.c.zonesMoved || len(t.Areas) > 0
	if err := writeBack(ctx, "put the area back", t.Areas, u.c.q.SetSpellZonePlace); err != nil { // one drift for each area
		return err
	}
	for _, was := range slices.Backward(t.States) { // the first of a combatant is what it had
		who, _ := u.find(was.Actor) // one that is gone is no player's: it has no states to put back
		if err := u.statesBack(ctx, who, was); err != nil {
			return err
		}
	}
	if err := writeBack(ctx, "take the count of the effect's damage back", t.Fired, u.c.q.SetLastingEffectTriggers); err != nil {
		return err
	}
	for _, was := range t.Sights {
		after, err := u.s.vitals.SetFamiliarSight(ctx, u.c.tx, u.c.session.CampaignID, was.OwnerCharacter, was.Creature, true, was.SightConds)
		if err != nil {
			return fmt.Errorf("look through the familiar again: %w", err)
		}
		u.keep(after)
		u.c.told = append(u.c.told, after) // the fog's view changes back
	}
	return u.questionsBack(ctx, t.Rolls) // after the offers: a roll's drop had restarted their wait
}

// writeBack runs write on each thing an end of turn kept as it stood.
func writeBack[T any](ctx context.Context, what string, kept []T, write func(context.Context, T) error) error {
	for _, was := range kept {
		if err := write(ctx, was); err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}
	}
	return nil
}
