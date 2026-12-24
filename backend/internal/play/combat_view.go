package play

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"time"

	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/summoned"
	"github.com/PuraFome/meuRPG/backend/internal/play/vitalsdiff"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/cutting"
	"github.com/PuraFome/meuRPG/backend/internal/play/latejoin"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// Who sees what in a combat (RN-10, RN-20). The master sees everything. A
// player sees:
//
//	a combatant   when it is not hidden
//	its numbers   (initiative roll, bonus, speed, economy) only for their own
//	              character and its creatures; an NPC's initiative total never
//	hit points    an NPC's as a word (CombatantState), never as numbers; a
//	              player's character only as the word "Caído" at 0; a
//	              creature's as numbers to its owner's player and the master,
//	              as a word to everyone else (MR-037)
//	the turn      "Vez do mestre" when a hidden combatant is on turn
//
// Everything a player may not see is left out of the response, never
// blanked: a hidden combatant's ID, label and position never leave the
// server. The same rules decide what each audience gets on the live stream.

// combatViewer is who reads a combat: the caller.
type combatViewer struct {
	master bool
	userID string
	// wholeKeys keeps the key of a stat block action in the log entries (shownKey blanks it for a player). Only the
	// table screen sets it, to decide on the key before it is shown: the entries never reach the TV.
	wholeKeys bool
	// makerIsMaster is mayGoPast of heldReply's maker, on the viewer that checks a held request run again for its die.
	makerIsMaster *bool
	// unseen are the NPC combatants the viewer does not see on a map with the fog of
	// war on (combat_fog.go): for them they are like hidden combatants. Nil on a map
	// without the fog, and for the master.
	unseen map[string]bool
	// sight is what the players see of the combat's map, for the viewer's own
	// questions (seesAt); nil without the fog and for the master.
	sight *fogSight
	// hideDeath is the table's rule "testes contra a morte só para o dono e o
	// mestre" (RN-24) as it applies to this viewer: the death saves of a
	// character that is not theirs are not theirs to see. Never set for the
	// master, and false when the table leaves them visible (the default).
	hideDeath bool
	// showSaveDC is the table's rule "os jogadores veem a CD dos testes de resistência"
	// (RN-24) as it applies to this viewer: the player of the creature that rolls a saving
	// throw reads its DC too. Never set for the master (who reads every DC anyway); see saveDCFor.
	showSaveDC bool
}

// saveDCFor says whether the viewer reads the DC of a saving throw the combatant rolls: the
// master always, and the roller's own player when the table shows them the DC. A spell's
// caster's player has a rule of their own (their spell's DC is on their sheet).
func (v combatViewer) saveDCFor(roller playdb.Combatant) bool {
	return v.master || (v.showSaveDC && v.owns(roller))
}

// readsEffectDC says whether the reader may read the DC of an effect's save: the master, the caster's own player, and whom
// saveDCFor tells it to.
func (v combatViewer) readsEffectDC(caster playdb.Combatant, casterKnown bool, reactor *playdb.Combatant) bool {
	return v.master || (casterKnown && v.owns(caster)) || (reactor != nil && v.saveDCFor(*reactor))
}

// deathHiddenFrom says whether the table hides this character's death saves
// from the viewer: the successes, the failures, each roll and every
// intermediate step. Its owner and the master always see them.
func (v combatViewer) deathHiddenFrom(c playdb.Combatant) bool {
	return v.hideDeath && !v.master && !v.owns(c)
}

// shownRecs writes a roll's circumstances as the viewer reads them.
func (v combatViewer) shownRecs(recs []sourceRec, names func(string) string) []*playv1.AdvantageSource {
	return shownRecs(recs, names, v.master)
}

// extraDice writes the dice an effect adds to a roll as the viewer reads them.
func (v combatViewer) extraDice(dd []effectDie, names func(string) string) []*playv1.ExtraDie {
	return extraDiceProto(dd, v.master, names)
}

// hidesSource says which sources of a roll of cs a viewer may not read the origin of. The master reads everything. Even the player
// whose character the effect is on reads "Outra fonte" on the roll: what it is stays the master's (the card of their own character
// is another matter).
func (v combatViewer) hidesSource(states map[string][]playdb.CombatantState, cs ...playdb.Combatant) func(combat.Source) bool {
	if v.master {
		return nil
	}
	var conds []string
	unread := false
	for _, c := range cs {
		conds = append(conds, hiddenConditionsOf(states, c)...)
		unread = unread || hasUnreadEffect(states, c, v)
	}
	// The roller comes first and the target last; a creature alone is both.
	return advantage.Veiling(advantage.HideFor(conds, unread), space.VeiledFor(cs[0].SpaceOff, cs[0].MountedOnID, v.unseen), space.VeiledFor(cs[len(cs)-1].SpaceOff, cs[len(cs)-1].MountedOnID, v.unseen))
}

// hiddenFrom is deathHiddenFrom for an event that was stamped when it was written:
// whether the table hid the death saves then, whatever it says now.
func (v combatViewer) hiddenFrom(stamped bool, c playdb.Combatant) bool {
	return stamped && !v.master && !v.owns(c)
}

// mayGoPast says the viewer's call that breaks a rule is warned and may go past it, where a player's is refused (#1257). A
// held request that is run again is judged as the member who made it, whoever answered its die.
func (v combatViewer) mayGoPast() bool {
	if v.makerIsMaster != nil {
		return *v.makerIsMaster
	}
	return v.master
}

// answersForPlayer says the call is the master answering the die of a request a player made: it is judged as the
// player's, and the request passed its checks when it was made.
func (v combatViewer) answersForPlayer() bool { return v.master && !v.mayGoPast() }

// readsRulesOf says whether the viewer reads the rules the combatant broke in an action: the master, and its own player.
func (v combatViewer) readsRulesOf(breaker playdb.Combatant) bool { return v.master || v.owns(breaker) }

// readsEveryConcentrationOf says the viewer reads whatever the combatant concentrates on, and its name: the master, and its
// own player.
func (v combatViewer) readsEveryConcentrationOf(c playdb.Combatant) bool {
	return v.master || v.owns(c)
}

// seesAt says whether the viewer sees the combatant standing on the square, as it
// stood there at some moment (an opportunity offer's square, a move's old one): a
// combatant they see now, or an NPC of which they see a square it held there, on ground.
func (v combatViewer) seesAt(ground grid.Terrain, c playdb.Combatant, sq grid.Square) bool {
	if v.sees(c) {
		return true
	}
	return !c.Hidden && v.sight != nil && c.Kind == kindNPC && v.sight.seesAny(v.userID, space.SquaresAt(ground, spreadOf(nil, c, false), sq))
}

// seesAtOffer is seesAt for the square an opportunity offer was made at. An offer
// the master made by hand has no square: nobody
// stood anywhere, so the viewer sees the mover only if they see it now.
func (v combatViewer) seesAtOffer(ground grid.Terrain, c playdb.Combatant, o playdb.OpportunityOffer) bool {
	if o.LeftCol == nil || o.LeftRow == nil {
		return v.sees(c)
	}
	return v.seesAt(ground, c, grid.Square{Col: int(*o.LeftCol), Row: int(*o.LeftRow)})
}

func viewerOf(m authz.Membership) combatViewer {
	return combatViewer{master: m.Role == authz.RoleMaster, userID: m.UserID}
}

// readsOrderOf says whether the viewer reads why the commanded creature takes no order: the master, and its owner's player.
func (v combatViewer) readsOrderOf(c playdb.Combatant) bool { return v.master || v.owns(c) }

// usesStatBlocks says whether the viewer uses the actions of an NPC's stat block: the master alone.
func (v combatViewer) usesStatBlocks() bool { return v.master }

// placesFreely says whether a move of the viewer's spends nothing of a commanded creature's order: the master's, when it
// is no act of the turn (a token put elsewhere).
func (v combatViewer) placesFreely(act bool) bool { return v.master && !act }

// readsInstantDeath says the viewer reads from which amount a pending damage kills: the master alone.
func (v combatViewer) readsInstantDeath() bool { return v.master }

// listsDamageOf says the viewer's open damages of the combatant's turn hold one of the attacker's: the master every one,
// a player the combatant's own and those of its creatures that left the fight.
func (v combatViewer) listsDamageOf(attacker, who playdb.Combatant) bool {
	return v.master || attacker.ID == who.ID || ownsGone(who, attacker)
}

// missesGone says c left the fight and is not on the caller's page: only its player and the master still settle what it did.
func (v combatViewer) missesGone(c playdb.Combatant) bool {
	return c.Dismissed && !v.master && !v.owns(c)
}

// mayRollFor refuses who may not roll the damage of the attacker.
func (v combatViewer) mayRollFor(attacker playdb.Combatant) error {
	if attacker.ID == "" || !v.sees(attacker) || v.missesGone(attacker) {
		return errCombatantNotFound()
	}
	return v.mayAct(attacker)
}

// readsKnownWalls says the viewer reads the walls the player knows of; the master judges, and reads none.
func (v combatViewer) readsKnownWalls() bool { return !v.master }

// readsSenses says the viewer reads who perceives whom by which sense: the master alone (RN-10, RN-20).
func (v combatViewer) readsSenses() bool { return v.master }

// picksAnyWeapon says the viewer may cast on the weapon of any creature, an NPC's too (RN-20).
func (v combatViewer) picksAnyWeapon() bool { return v.master }

// sees says whether the viewer sees the combatant.
func (v combatViewer) sees(c playdb.Combatant) bool {
	return v.master || (!c.Hidden && !v.unseen[c.ID])
}

// readsHitPointsOf says the viewer reads the hit points of the combatant as numbers: the master, and the player who plays it
// (a character or one of its creatures). Every other viewer reads its state word. The combat view applies it to creatures; the
// numbers of a character's own come from its vitals.
func (v combatViewer) readsHitPointsOf(c playdb.Combatant) bool {
	return v.master || v.owns(c)
}

// readsRoomRefused says the viewer is told the size of the space a refused move had no room for: the master alone.
func (v combatViewer) readsRoomRefused() bool { return v.master }

// answersQuietWindows says the viewer reads and answers a window that holds nothing: the master alone.
func (v combatViewer) answersQuietWindows() bool { return v.master }

// readsFailureCause says the viewer reads why a cast failed: the master alone.
func (v combatViewer) readsFailureCause() bool { return v.master }

// readsZoneLaid says the viewer reads on the line of a cast that it laid a zone: the master alone.
func (v combatViewer) readsZoneLaid() bool { return v.master }

// seesAtAction says the viewer reads a creature of an action as it was when the action was made: the master all of
// them, a player one they see that the master had not hidden then. A combatant with no ID is one that is gone.
func (v combatViewer) seesAtAction(c playdb.Combatant, hiddenAtAction bool) bool {
	return v.master || (c.ID != "" && !hiddenAtAction && v.sees(c))
}

// owns says whether the viewer's player plays the combatant: their own
// character, or one of its creatures (which carry the owner's user_id). Only a
// player's character is "mine" (Combatant.mine); controlled_by_me is this.
func (v combatViewer) owns(c playdb.Combatant) bool {
	return !v.master && c.UserID != nil && v.userID != "" && *c.UserID == v.userID
}

// noEffectReason is why a spell or a creature's action did nothing to the target, as the viewer may read it: the
// master always, the target's own player when own says so (Fey Ancestry), "" for everybody else.
func (v combatViewer) noEffectReason(why string, own bool, target playdb.Combatant) string {
	if v.master || (own && v.owns(target)) {
		return why
	}
	return ""
}

// mayJumpPastLimit says the caller is not held to the creature's jump limits.
func (v combatViewer) mayJumpPastLimit() bool { return v.master }

// mustStandUpFirst says the caller may not make the creature jump until it stands up (moving.Body.MustStandUpFirst).
func (v combatViewer) mustStandUpFirst(c playdb.Combatant) bool {
	return bodyOf(c).MustStandUpFirst(v.master)
}

// encounterData is a combat as stored: the row and its combatants in turn
// order. The filter for a viewer is view.
type encounterData struct {
	enc playdb.Encounter
	cs  []playdb.Combatant
	// states are the states the combatants are in (a rage, a dodge...) and requests the
	// roll mode requests that wait or have an answer to use.
	states   []playdb.CombatantState
	requests []playdb.RollModeRequest
	// holds are the attack rolls that wait for the answer about a Bardic Inspiration die or a Lucky 1,
	// kept in either table.
	holds []heldRoll
	// allHolds are the rolls of every kind held in the combat that wait for an answer, for the question each
	// combatant carries (Combatant.held_roll_offer).
	allHolds []heldRoll
	// setupOffers are the questions of the initiatives that wait (at the setup, or of one that came into a running
	// fight), by the character that rolls: their hold names no combatant.
	setupOffers map[string]heldOffer
	riders      []playdb.HitRider
	// zones are the areas spells keep on the map.
	zones []*zone
	// readied are the readied actions that wait (ready_turn.go).
	readied []playdb.ReadiedAction
	// openWindows are the open reaction windows, read before the rows that say what became of them (readied above).
	openWindows []playdb.ReactionWindow
	// marks are what the initiatives rolled in the running fight left about the first turns.
	marks map[string]latejoin.Mark
}

// loadEncounter reads a combat's combatants, in turn order.
func loadEncounter(ctx context.Context, q *playdb.Queries, enc playdb.Encounter, rerolls bool) (*encounterData, error) {
	// The open windows come first: a read through the pool is no snapshot, and a pass that commits between the two reads must
	// show as "window still open, readied action already ignored" (the window is gone at the next read), never as "window gone,
	// readied action still waiting", which the readier's sheet reads as the master undoing the trigger. A read closes no window.
	open, err := q.ListOpenReactionWindows(ctx, enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the reaction windows: %w", err)
	}
	cs, err := q.ListCombatants(ctx, enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the combatants: %w", err)
	}
	states, err := q.ListCombatantStates(ctx, enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the states: %w", err)
	}
	requests, err := q.ListRollModeRequests(ctx, enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the roll mode requests: %w", err)
	}
	holds, err := openAttackHolds(ctx, q, enc.ID, rerolls)
	if err != nil {
		return nil, err
	}
	allHolds, err := openHoldsOfCombat(ctx, q, enc.ID, rerolls)
	if err != nil {
		return nil, err
	}
	riders, err := q.ListHitRiders(ctx, enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the riders: %w", err)
	}
	setupOffers, err := openInitiatives(ctx, q, enc, cs)
	if err != nil {
		return nil, err
	}
	zones, err := readZonesOf(ctx, q, enc.ID)
	if err != nil {
		return nil, err
	}
	readied, err := q.ListWaitingReadiedActions(ctx, enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the readied actions: %w", err)
	}
	marks, err := firstTurnMarks(ctx, q, enc, cs)
	if err != nil {
		return nil, err
	}
	cs = withSilenceDeaf(boardOf(enc), cs, zones)
	return &encounterData{marks: marks, enc: enc, cs: cs, states: states, requests: requests, holds: holds, allHolds: allHolds, setupOffers: setupOffers, riders: riders, zones: zones, readied: readied, openWindows: open}, nil
}

// openInitiatives are the questions of the initiatives that wait for an answer, by character: at the setup, and in a
// running fight for a character that came in and has none.
func openInitiatives(ctx context.Context, q *playdb.Queries, enc playdb.Encounter, cs []playdb.Combatant) (map[string]heldOffer, error) {
	if enc.Status == statusEnded {
		return nil, nil
	}
	var out map[string]heldOffer
	for _, c := range cs {
		if c.Kind != kindPlayer || !backedByCharacter(c) || enc.Status == statusActive && c.Initiative != nil {
			continue
		}
		asked, found, err := openInitiativeOf(ctx, q, inCombat{enc: enc, cs: cs, who: c})
		if err != nil {
			return nil, err
		}
		if found {
			if out == nil {
				out = map[string]heldOffer{}
			}
			out[c.CharacterID] = asked
		}
	}
	return out, nil
}

// openInitiativeOf is the question of the initiative of a character that waits, if any and if there is still something to
// ask: Lucky's 1, or a die the character still holds (on its combatant, or out of the combat).
func openInitiativeOf(ctx context.Context, q *playdb.Queries, in inCombat) (heldOffer, bool, error) {
	characterID := in.who.CharacterID
	holds, err := newHeldStores(q).openOf(ctx, heldRoller{CharacterID: characterID})
	if err != nil {
		return heldOffer{}, false, err
	}
	for _, h := range holds {
		if h.Kind != heldInitiative {
			continue
		}
		row, err := q.GetCharacterInspiration(ctx, playdb.GetCharacterInspirationParams{CharacterID: h.CharacterID, CampaignID: h.CampaignID})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return heldOffer{}, false, fmt.Errorf("find the die of the character: %w", err)
		}
		st := rollerState{Die: heldDie{Sides: row.Sides, Source: row.SourceCharacterID}, Holds: err == nil}
		if die, holds := dieIn(in); holds {
			st = rollerState{Die: die, Holds: true}
		}
		if asked := askedBy(h, st); asked.Asks == askLucky || st.Holds {
			return asked, true, nil
		}
	}
	return heldOffer{}, false, nil
}

// openAttackHolds are the weapon attacks of a combat that wait for an answer, in the shape of the gate.
func openAttackHolds(ctx context.Context, q *playdb.Queries, encounterID string, rerolls bool) ([]heldRoll, error) {
	rows, err := q.ListOpenAttackHolds(ctx, &encounterID)
	if err != nil {
		return nil, fmt.Errorf("list the held attacks: %w", err)
	}
	out := make([]heldRoll, 0, len(rows))
	for _, row := range rows {
		out = append(out, heldOfInspirationHold(row))
	}
	return withoutDeadRerolls(out, rerolls), nil
}

// openHoldsOfCombat are the rolls of every kind held in the combat that wait for an answer, in the shape of the gate.
func openHoldsOfCombat(ctx context.Context, q *playdb.Queries, encounterID string, rerolls bool) ([]heldRoll, error) {
	rows, err := q.ListOpenInspirationHoldsOfEncounter(ctx, &encounterID)
	if err != nil {
		return nil, fmt.Errorf("list the held rolls of the combat: %w", err)
	}
	out := make([]heldRoll, 0, len(rows))
	for _, row := range rows {
		out = append(out, heldOfInspirationHold(row))
	}
	return withoutDeadRerolls(out, rerolls), nil
}

// turnView is the turn as one viewer sees it (RN-20, joint turns): who acts,
// whether it is the master's part, and the members of the group on turn the
// viewer is told about.
type turnView struct {
	currentID  string
	masterTurn bool
	groupIDs   []string
	// flags says whether the viewer gets each member's turn_part_ended.
	flags bool
}

// turnFor works out the turn for the viewer.
//
//   - The master sees the whole group, and its first member who acts is the
//     current one.
//   - A player sees a group that holds a player's character with the members
//     they see (never a hidden one), and the first of them who acts is the
//     current one. When every member who acts is hidden, it is the master's
//     turn ("Vez do mestre", or "Falta o mestre").
//   - A group of NPCs alone is the master's: the player gets the members they
//     see so the app can say "Vez dos Goblins", but no member is made the
//     current one when there are two or more, and no flags.
//   - The turn of a creature the player does not see lasts, for that player,
//     until the saving throws that hold it are answered (saveMakers). A save
//     that holds nothing, as the one a player's damage asks of a creature they
//     do not see, may still be open when the turn passes.
func (d *encounterData) turnFor(v combatViewer) turnView {
	if d.enc.Status != statusActive {
		return turnView{}
	}
	// A commanded creature is in the turn with its owner and is no member of the group.
	members := slices.DeleteFunc(turnMembers(d.cs), func(c playdb.Combatant) bool { return c.ActsOnOwnerBonus })
	if !v.master {
		return playerTurn(v, members, d.saveMakers())
	}
	first, someone := firstActing(members)
	if !someone {
		return turnView{}
	}
	return turnView{currentID: first.ID, groupIDs: idsOf(members), flags: true}
}

// saveMakers are who makes each saving throw of an effect or of a concentration that holds the combat.
func (d *encounterData) saveMakers() []playdb.Combatant {
	var out []playdb.Combatant
	for _, w := range holding(d.openWindows) {
		if kind := reaction.Kind(w.Kind); kind != reaction.EffectSave && kind != reaction.Concentration {
			continue
		}
		if i := slices.IndexFunc(d.cs, func(c playdb.Combatant) bool { return c.ID == conv.OrZero(w.ReactorID) }); i >= 0 {
			out = append(out, d.cs[i])
		}
	}
	return out
}

// playerTurn is the turn a player is told, from the members of the group on turn and who makes the
// saving throws that wait. With nobody acting, the turn goes on only while there are such throws and
// the player sees none of who makes them: it is then the master's.
func playerTurn(v combatViewer, members, saving []playdb.Combatant) turnView {
	var seen []playdb.Combatant
	for _, c := range members {
		if v.sees(c) {
			seen = append(seen, c)
		}
	}
	hasPlayer := slices.ContainsFunc(members, inParty) // a player's character or its creature: a player plays it
	first, visibleActs := firstActing(seen)
	if !visibleActs {
		if _, acts := firstActing(members); !acts && (len(saving) == 0 || slices.ContainsFunc(saving, v.sees)) {
			return turnView{}
		}
		return turnView{masterTurn: true, groupIDs: idsOf(seen), flags: hasPlayer} // only hidden members act
	}
	if !hasPlayer && len(seen) > 1 {
		return turnView{groupIDs: idsOf(seen)} // NPCs alone: named by the group, none picked
	}
	return turnView{currentID: first.ID, groupIDs: idsOf(seen), flags: hasPlayer}
}

// firstActing is the member whose part is running. A living member is the
// current one; a defeated one only when it is the last that has not ended its
// part.
func firstActing(cs []playdb.Combatant) (playdb.Combatant, bool) {
	found, ok := playdb.Combatant{}, false
	for _, c := range cs {
		if c.TurnState != turnActing {
			continue
		}
		if !c.Defeated {
			return c, true
		}
		if !ok {
			found, ok = c, true
		}
	}
	return found, ok
}

// idsOf are the IDs of the combatants, in order (nil for none).
func idsOf(cs []playdb.Combatant) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.ID)
	}
	return out
}

// npcOnlyGroups are the groups of two or more NPCs, adjacent in the order with
// the same total, that a player may see: without hidden or defeated members,
// as lists of IDs. Only for the player's copy, to name a group by its plural.
func (d *encounterData) npcOnlyGroups(v combatViewer) []*playv1.NpcGroup {
	if v.master || d.enc.Status != statusActive {
		return nil
	}
	// The runs come from the whole order, so a hidden or defeated combatant in
	// between never makes two groups one; only then each run is filtered for
	// the viewer, and kept when it has two or more visible NPCs and no player.
	var out []*playv1.NpcGroup
	for _, g := range groupRuns(d.cs) {
		if slices.ContainsFunc(g, func(c playdb.Combatant) bool { return c.Kind != kindNPC }) {
			continue
		}
		var ids []string
		for _, c := range g {
			if !c.Defeated && v.sees(c) {
				ids = append(ids, c.ID)
			}
		}
		if len(ids) >= 2 {
			out = append(out, &playv1.NpcGroup{CombatantIds: ids})
		}
	}
	return out
}

// view builds the Encounter the viewer sees. vitals are the player
// characters' vitals by character ID; a player only learns from them that a
// character is down, and the master gets the hit points.
func (d *encounterData) view(v combatViewer, vitals map[string]*playv1.CharacterVitals, armorClass map[string]int32, npcs map[string]masterNPC, names func(key string) string) *playv1.Encounter {
	return d.viewOn(v, vitals, armorClass, npcs, names, nil)
}

// viewOn is view with the surface each combatant stands on, for the movement counter (#819); a combatant it does not name stands on the floor.
func (d *encounterData) viewOn(v combatViewer, vitals map[string]*playv1.CharacterVitals, armorClass map[string]int32, npcs map[string]masterNPC, names func(key string) string, standing map[string]grid.Surface) *playv1.Encounter {
	out := d.encounterHeader(v)
	turn := d.turnFor(v)
	out.CurrentCombatantId, out.MasterTurn, out.TurnGroupIds = turn.currentID, turn.masterTurn, turn.groupIDs
	out.NpcOnlyGroups = d.npcOnlyGroups(v)
	out.HitRiders = d.hitRidersView(v, vitals)
	out.Zones = d.zonesView(v, names)
	d.sunlightView(v, out)
	rd := combatantReader{
		d: d, v: v, turn: turn, vitals: vitals, armorClass: armorClass, npcs: npcs, names: names, standing: standing,
		ties:        unresolvedTies(d.cs),
		byCombatant: statesOf(d.states),
		// Players in the same joint turn read each other's economy: they act
		// together and say what each still has. A player outside the group does not.
		sun:    sunlightFrom(d.enc, d.zones, d.cs),
		shared: !v.master && slices.ContainsFunc(d.cs, func(c playdb.Combatant) bool { return v.owns(c) && inTurn(d.enc, c) }),
	}
	for _, c := range d.cs {
		if v.sees(c) {
			out.Combatants = append(out.Combatants, rd.read(c))
			if c.RageEndPending {
				out.RagePendingCombatantId = c.ID
			}
		}
	}
	return out
}

// encounterHeader is the Encounter without the turn and the combatants.
func (d *encounterData) encounterHeader(v combatViewer) *playv1.Encounter {
	e := d.enc
	out := &playv1.Encounter{
		Id:          e.ID,
		Name:        e.Name,
		Status:      statusToProto[e.Status],
		Round:       e.Round,
		MapId:       conv.OrZero(e.MapID),
		GridColumns: e.GridColumns,
		GridRows:    e.GridRows,
		Mode:        modeProto(e.Mode),
		Revision:    e.Revision,
		StartedAt:   timestampOrNil(e.StartedAt),
		EndedAt:     timestampOrNil(e.EndedAt),
	}
	if v.master {
		out.MapPointId = conv.OrZero(e.MapPointID)
	}
	return out
}

// combatantReader is what view works each combatant out of: the viewer, the turn
// and the tables the combatant's copy reads.
type combatantReader struct {
	d           *encounterData
	v           combatViewer
	turn        turnView
	vitals      map[string]*playv1.CharacterVitals
	armorClass  map[string]int32
	npcs        map[string]masterNPC
	names       func(key string) string
	ties        map[string]bool
	byCombatant map[string][]playdb.CombatantState
	shared      bool
	// standing is the surface each combatant stands on, as the viewer may know it (see standingSurfaces).
	standing map[string]grid.Surface
	// sun is the combat's sunlight, as the rolls read it: the master's copy says who stands in it.
	sun sunlight
}

// read builds the copy of a combatant the viewer sees.
func (r combatantReader) read(c playdb.Combatant) *playv1.Combatant {
	d, v, e := r.d, r.v, r.d.enc
	c = v.asRidden(d.cs, c) // a mounted rider is in the air when the mount the viewer sees is
	var vit *playv1.CharacterVitals
	if c.Kind == kindPlayer { // a creature's character_id is its owner's: never the owner's vitals
		vit = r.vitals[c.CharacterID]
	}
	p := combatantToProto(c, d.states, v, r.ties[c.ID], vit, r.armorClass[sheetKey(c)], r.npcs[sheetKey(c)].portrait, actsNow(e, c), r.names, r.standing[c.ID])
	mountFor(p, c, d.cs, v)
	if v.master {
		r.masterView(p, c)
	}
	if v.master || v.owns(c) { // the limits of a creature: the master's and the player's who controls it (RN-29)
		p.LimitedActions = limitedActionsView(r.npcs[sheetKey(c)].limited, c, r.npcs[sheetKey(c)].persistent && c.Kind == kindNPC)
	}
	if r.partner(c) || v.drives(d.cs, c) { // a joint turn's partner, or the player who moves a controlled mount for its rider
		shareEconomy(p, c, r.standing[c.ID])
	}
	p.InspirationDie = inspirationDieView(d.cs, c, e.Round, v)
	p.InspirationOffer = inspirationOfferView(d, c, v)
	p.LuckyOffer = luckyOfferView(d, c, v)
	p.HeldRollOffer = heldOfferOfCombatant(d, c, v)
	p.TurnPartEnded = r.turn.flags && e.Status == statusActive && c.TurnState == turnEnded
	p.States = statesFor(r.byCombatant[c.ID], d.cs, v)
	p.ConditionSources = conditionSourcesFor(c, d.cs, v, r.names)
	if v.master || v.owns(c) { // the two things that decide whether a rage ends, and the readied action (RN-10)
		p.AttackedHostileSinceLastTurn, p.TookDamageSinceLastTurn = c.AttackedHostile, c.TookDamage
		p.Readied = readiedView(d.readied, c, r.names)
		p.FirstTurn = d.firstTurn(c.ID)
	}
	heldSpellView(p, p.GetReadied(), c)
	return p
}

// partner says c is a joint turn's partner of the viewer, whose economy they read.
func (r combatantReader) partner(c playdb.Combatant) bool {
	return r.shared && inParty(c) && !c.ActsOnOwnerBonus && !r.v.owns(c) && inTurn(r.d.enc, c)
}

// masterView adds what only the master reads of a creature of a monster (RN-20): its creature, rating, Legendary actions and Parry ask.
func (r combatantReader) masterView(p *playv1.Combatant, c playdb.Combatant) {
	npc := r.npcs[sheetKey(c)]
	p.BestiaryCreatureKey, p.ChallengeRating = npc.monsterKey, npc.challengeRating
	p.Legendary = legendaryView(npc.legendary, npc.legendaryDetail, c, r.d.enc)
	if c.Kind == kindNPC && npc.parry {
		p.ParryAsk = new(parryAsks(c))
	}
	p.InSunlight, p.SunlightTrait = r.sun.lit(c), npc.sunTrait // the master's alone (RN-20, RN-29)
}

// combatantToProto builds the Combatant the viewer sees. The caller checked
// that the viewer sees it. armorClass is its sheet's, and portrait the URL of
// its sheet's portrait, for the master's copy only (0 and "" when unknown).
// onTurn says it acts now: it is in the group on turn and its part has not
// ended, in a running combat.
func combatantToProto(c playdb.Combatant, states []playdb.CombatantState, v combatViewer, tieUnresolved bool, vitals *playv1.CharacterVitals, armorClass int32, portrait string, onTurn bool, names func(key string) string, standing grid.Surface) *playv1.Combatant {
	controls := v.owns(c)          // the caller's player plays it: their character or its creature
	detail := v.master || controls // the numbers of the turn: the master's and the player's
	out := publicCombatant(c, states, v, controls)
	for _, key := range c.Conditions {
		out.ConditionNamesPt = append(out.ConditionNamesPt, names(key))
	}
	if out.ConcentrationSpell != "" {
		out.ConcentrationSpellNamePt = names(out.ConcentrationSpell)
	}
	if placed(c) {
		out.Col, out.Row = *c.GridCol, *c.GridRow
	}
	identityFor(out, c, v, detail, names)
	initiativeView(out, c, v.master || inParty(c), detail)
	if detail {
		shareEconomy(out, c, standing)
		if c.ReactionUsed { // which reaction and when: the owner's and the master's; a joint-turn partner reads reaction_used
			out.ReactionKind, out.ReactionRound = reactionKindOf(c.ReactionKind), conv.OrZero(c.ReactionRound)
		}
		out.ArmorClassBonus, out.ArmorClassMin = c.AcBonus+c.EffectAcBonus, c.EffectAcMin
		out.ObjectInteractionUsed = c.ObjectInteractionUsed
		out.DeathSaveDue = onTurn && deathSaveDue(c, vitals)
	}
	characterFormsFor(out, c, vitals, detail)
	if v.readsHitPointsOf(c) && isCreature(c) {
		// A creature's hit points are numbers to its owner's player and the master;
		// everyone else gets the state word.
		out.HitPointsCurrent, out.HitPointsMax, out.HitPointsTemporary = c.HpCurrent, c.HpMax, c.HpTemp
		out.HitPointsMaxBonus = c.HpMaxBonus
	}
	if v.master {
		masterFields(out, c, states, tieUnresolved, vitals, armorClass, portrait)
	}
	out.State = stateWordFor(out.State, c, v, vitals)
	return out
}

// publicCombatant is the Combatant with what every viewer who sees it reads.
func publicCombatant(c playdb.Combatant, states []playdb.CombatantState, v combatViewer, controls bool) *playv1.Combatant {
	out := &playv1.Combatant{
		Id:               c.ID,
		Label:            c.Label,
		Kind:             kindToProto[c.Kind],
		Mine:             controls && c.Kind == kindPlayer, // only their own character is "mine"; the web finds its combatant with it
		ControlledByMe:   controls,
		Placed:           placed(c),
		State:            stateOf(c),
		Defeated:         c.Defeated,
		DeathSuccesses:   c.DeathSuccesses,
		DeathFailures:    c.DeathFailures,
		Conditions:       c.Conditions,
		Concentrating:    v.readsConcentration(c),
		Side:             sideProto(c.Side),
		ActsOnOwnerBonus: c.ActsOnOwnerBonus,
		Size:             sizeProto(c.Size),
		SpaceSquares:     spaceSquares(c.Size),
		CoverMark:        apiwords.CoverDegree(markKeyOf(c)),
	}
	if v.readsConcentrationName(c, states) {
		out.ConcentrationSpell = conv.OrZero(c.ConcentrationSpell)
	}
	if v.deathHiddenFrom(c) {
		// The table keeps the death saves to the owner and the master (RN-24): the
		// counts are not sent. The state word below says "Caído", or the result
		// ("Estável", "Morto").
		out.DeathSuccesses, out.DeathFailures = 0, 0
	}
	return out
}

// identityFor says whose a creature is, or which character an entry stands for.
func identityFor(out *playv1.Combatant, c playdb.Combatant, v combatViewer, detail bool, names func(key string) string) {
	switch {
	case isCreature(c):
		// A creature stands for no character of its own: its owner is public (the
		// party knows whose it is), the rest is its owner's and the master's.
		out.OwnerCharacterId = c.CharacterID
		out.MonsterKey, out.MonsterNamePt = conv.OrZero(c.MonsterKey), names(conv.OrZero(c.MonsterKey))
		if detail {
			out.CreatureId, out.CreatureAttack, out.SummonGroupId = conv.OrZero(c.CreatureID), summoned.AttackProto[conv.OrZero(c.SummonAttack)], conv.OrZero(c.SummonGroupID)
		}
	case c.Kind == kindPlayer || v.master:
		out.CharacterId = c.CharacterID // an NPC's character is the master's secret
	}
}

// characterFormsFor tells of the shape a player's character took (Wild Shape) and of the
// creature it sees through (familiar).
func characterFormsFor(out *playv1.Combatant, c playdb.Combatant, vitals *playv1.CharacterVitals, detail bool) {
	if w := vitals.GetWildShape(); w != nil && c.Kind == kindPlayer {
		// The party sees the wolf; the beast's hit points are numbers for the master
		// and its own player, like the character's (RN-20).
		out.WildShapeBeastKey, out.WildShapeBeastNamePt = w.GetBeastKey(), w.GetBeastNamePt()
		if detail {
			out.WildShapeHitPointsCurrent, out.WildShapeHitPointsMax = new(w.GetHitPointsCurrent()), new(w.GetHitPointsMax())
		}
	}
	if fs := vitals.GetFamiliarSight(); fs != nil && c.Kind == kindPlayer && detail {
		out.FamiliarSightCreatureId = fs.GetCreatureId()
	}
}

// stateWordFor is the state word of a combatant, from the one it has so far.
//
// A player's character at 0 hit points is down ("Caído"): everyone who
// sees it gets the word, never the numbers (those are the master's).
// With three death save successes it is "Estável"; with three failures it is
// "Morrendo" for the master, and still "Caído" for the players, who never
// hear it died before the master confirms (RN-03). A confirmed death is
// "Morto".
func stateWordFor(state playv1.CombatantState, c playdb.Combatant, v combatViewer, vitals *playv1.CharacterVitals) playv1.CombatantState {
	switch {
	case c.Kind == kindPlayer && c.Defeated:
		return playv1.CombatantState_COMBATANT_STATE_DEAD
	case c.Kind == kindPlayer && vitalsdiff.IsDown(vitals):
		switch {
		case c.DeathSuccesses >= combat.DeathSaveGoal:
			return playv1.CombatantState_COMBATANT_STATE_STABLE
		case c.DeathFailures >= combat.DeathSaveGoal && v.master:
			return playv1.CombatantState_COMBATANT_STATE_DYING
		}
		return playv1.CombatantState_COMBATANT_STATE_DOWN
	}
	return state
}

// initiativeView sets the combatant's place in the order. A commanded creature has no number of its own: its owner
// and the master read what an order to it goes by.
func initiativeView(out *playv1.Combatant, c playdb.Combatant, rollShown, detail bool) {
	if c.ActsOnOwnerBonus {
		if detail {
			out.Commanded, out.CommandRangeFt, out.StaysPt = c.Commanded, conv.OrZero(c.CommandRangeFt), c.StaysPt
		}
		return
	}
	// A player's roll is public among the players, and so is a creature's: it
	// is on the party's side. An NPC's never reaches a player (RN-20).
	if c.Initiative != nil && rollShown {
		out.Initiative = c.Initiative
	}
	if detail {
		out.InitiativeBonus = new(c.InitiativeBonus)
		out.InitiativeFace = c.InitiativeFace
		shareInitiativeMinimum(out, c)
	}
}

// shareEconomy gives a player's combatant's turn economy to another player who
// is in the same joint turn (the rest of the detail stays the owner's).
//
// The speed and what is left of it are those of the surface the combatant stands on (#819, SRD 5.1 "Using Different Speeds"), which is
// the floor unless the view says otherwise: see standingSurfaces. A creature that may walk or fly reads the most of the two, for
// both numbers.
func shareEconomy(out *playv1.Combatant, c playdb.Combatant, standing grid.Surface) {
	// The movement is kept in tenths of a foot; the `_ft` fields are those rounded
	// down, for the web that is already shipped (RN-21).
	out.SpeedFt = c.SpeedFt
	out.SpeedFlyFt = c.SpeedFlyFt
	out.SpeedSwimFt, out.SpeedClimbFt, out.SpeedBurrowFt = c.SpeedSwimFt, c.SpeedClimbFt, c.SpeedBurrowFt
	out.SpeedDft = clamp32(mostSpeedDFt(c, standing), 0, math.MaxInt32)
	out.SpeedsNow = speedsNow(c)
	out.MovementUsedFt = c.MovementUsedDft / 10
	out.MovementUsedDft = c.MovementUsedDft
	left := mostLeftDFt(c, standing)
	out.MovementLeftFt = clamp32(left/10, 0, 1200) // twice the largest speed
	out.MovementLeftDft = clamp32(left, 0, math.MaxInt32)
	out.Dashed, out.ActionUsed, out.BonusActionUsed, out.ReactionUsed = c.Dashed, c.ActionUsed, c.BonusActionUsed, c.ReactionUsed
	out.Disengaged = c.Disengaged
	out.StandUpCostDft = clamp32(standUpCostDFt(c, standing), 0, math.MaxInt32)
	out.MountMoveUsed = c.MountMoveUsed
	out.Airborne, out.Crawling = bodyOf(c).Airborne, bodyOf(c).Crawls()
}

// markKeyOf is the cover the master marked, as an event keeps it ("" for none).
func markKeyOf(c playdb.Combatant) string { return coverKeys[coverToGrid[c.CoverMark]] }

// deathSaveDue says whether a player's character, on turn, owes a death save:
// it is down, still making them (not stable, not dying) and has not rolled this
// turn.
func deathSaveDue(c playdb.Combatant, vitals *playv1.CharacterVitals) bool {
	return c.Kind == kindPlayer && !c.Defeated && vitalsdiff.IsDown(vitals) &&
		c.DeathSuccesses < combat.DeathSaveGoal && c.DeathFailures < combat.DeathSaveGoal && !c.DeathSaveRolled
}

// The database's statuses and kinds, and the API's.
var (
	statusToProto = map[string]playv1.EncounterStatus{
		statusSetup:  playv1.EncounterStatus_ENCOUNTER_STATUS_SETUP,
		statusActive: playv1.EncounterStatus_ENCOUNTER_STATUS_ACTIVE,
		statusEnded:  playv1.EncounterStatus_ENCOUNTER_STATUS_ENDED,
	}
	kindToProto = map[string]playv1.CombatantKind{
		kindPlayer:   playv1.CombatantKind_COMBATANT_KIND_PLAYER,
		kindNPC:      playv1.CombatantKind_COMBATANT_KIND_NPC,
		kindCreature: playv1.CombatantKind_COMBATANT_KIND_CREATURE,
	}
)

func timestampOrNil(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

// viewFor builds the combat for a caller. It reads the player characters'
// vitals: the master's copy carries their hit points, and every copy says
// which of them are down.
func (s *Service) viewFor(ctx context.Context, m authz.Membership, d *encounterData) (*playv1.Encounter, error) {
	m = heldViewer(ctx, m) // a held roll's answer renders for who answered
	v, err := s.viewerFor(ctx, m, d.enc, d.cs)
	if err != nil {
		return nil, s.dbError(ctx, "work out what the player sees", err)
	}
	byCharacter, err := s.vitalsByCharacter(ctx, m, d)
	if err != nil {
		return nil, err
	}
	names := s.namesFor(ctx, m.CampaignID) // the content is read once for the whole view
	out, err := s.viewWithSurfaces(ctx, m, d, v, byCharacter, names)
	if err != nil {
		return nil, err
	}
	s.cuttingWordsView(ctx, m, d, v, byCharacter, out)
	if err := s.commandBlocks(ctx, m.CampaignID, d, v, out); err != nil {
		return nil, s.dbError(ctx, "work out the orders to the creatures", err)
	}
	if err := s.deathSaveModes(ctx, m.CampaignID, d, v, names, out); err != nil {
		return nil, s.dbError(ctx, "work out how a death save rolls", err)
	}
	if err := s.decorateCreatureRiders(ctx, m, out); err != nil {
		return nil, s.dbError(ctx, "read the creature riders", err)
	}
	if v.sight != nil { // a fog map: the revision is what this player could see happen
		if out.Revision, err = s.visibleRevision(ctx, d.enc.ID, v.userID); err != nil {
			return nil, s.dbError(ctx, "count what the player could see", err)
		}
	}
	prompts, err := s.reactionPrompts(ctx, m, d, v, names)
	if err != nil {
		return nil, err
	}
	out.ReactionPrompts = prompts
	if out.OpportunityOffers, err = s.opportunityOffers(ctx, m, d, v); err != nil {
		return nil, err
	}
	out.Deaths = s.deathsOf(ctx, m, d, v)
	out.RollModeRequests = s.rollModeRequestsFor(ctx, m, d, v)
	if out.ReactionWindows, out.ReactionWait, err = s.reactionView(ctx, m, d, v, names); err != nil {
		return nil, err
	}
	if out.MountSave, err = s.mountSaveView(ctx, m, d, v); err != nil {
		return nil, err
	}
	// The turn waits for the master's answer: everyone is told it waits, only the
	// master why.
	if out.PendingHiddenReveals, out.TurnHeld, err = s.hiddenRevealsView(ctx, d, v); err != nil {
		return nil, err
	}
	// The effects that last: the cards, the labels and the conditions the viewer may read (RN-22).
	if err := s.decorateEffects(ctx, m, d, v, names, out); err != nil {
		return nil, err
	}
	return out, nil
}

// vitalsByCharacter reads the vitals of the player characters in the combat, by character; nil when there is none.
func (s *Service) vitalsByCharacter(ctx context.Context, m authz.Membership, d *encounterData) (map[string]*playv1.CharacterVitals, error) {
	if !slices.ContainsFunc(d.cs, func(c playdb.Combatant) bool { return c.Kind == kindPlayer }) {
		return nil, nil
	}
	all, err := s.vitals.ListVitals(ctx, m.CampaignID)
	if err != nil {
		return nil, s.dbError(ctx, "list vitals", err)
	}
	out := make(map[string]*playv1.CharacterVitals, len(all))
	for _, vit := range all {
		out[vit.GetCharacterId()] = vit
	}
	return out, nil
}

// viewWithSurfaces is the view of the combat for the viewer, with the surface each combatant stands on for the counter (#819).
func (s *Service) viewWithSurfaces(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, byCharacter map[string]*playv1.CharacterVitals, names func(key string) string) (*playv1.Encounter, error) {
	standing, err := s.standingSurfaces(ctx, d, v)
	if err != nil {
		return nil, s.dbError(ctx, "read the surfaces combatants stand on", err)
	}
	return d.viewOn(v, byCharacter, s.armorClasses(ctx, m, d), s.npcDetails(ctx, m, d), names, standing), nil
}

// armorClasses reads the armor class of each character in the combat, for
// the master's copy only (RN-20): a player never gets one. Copies of an NPC
// share a character, so each sheet is read once. A sheet that can't be read
// (the character left the campaign) simply has no armor class on screen.
func (s *Service) armorClasses(ctx context.Context, m authz.Membership, d *encounterData) map[string]int32 {
	if m.Role != authz.RoleMaster {
		return nil
	}
	out := make(map[string]int32, len(d.cs))
	for _, c := range d.cs {
		if _, done := out[sheetKey(c)]; done {
			continue
		}
		sheet, err := s.bareSheetOf(ctx, nil, m.CampaignID, c)
		if err != nil {
			continue
		}
		out[sheetKey(c)] = clamp32(sheet.ArmorClass, 0, math.MaxInt32)
	}
	return out
}

// masterNPC is what the master's copy shows of an NPC besides its numbers: its
// portrait and, for a monster of the bestiary, the creature and its ND. The player who controls a
// creature of a stat block gets its limited actions alone.
type masterNPC struct {
	portrait, monsterKey, challengeRating string
	// legendary is what its stat block says about legendary actions and Legendary
	// Resistance; the zero value for an NPC without them.
	legendary rules.LegendaryProfile
	// legendaryDetail is the numbers of each attack option, by option key (LegendaryOption.attack_detail_pt).
	legendaryDetail map[string]string
	// limited are the actions of its stat block that Recharge, have uses a day or wait for a rest.
	limited []rules.ActionPlan
	// persistent says the NPC is a character the table keeps (not combat_only): what it spent of its uses a day and of
	// its rest actions outlasts the combat.
	persistent bool
	// parry says its stat block has a Parry that adds to the armor class (the master reads its mode).
	parry bool
	// sunTrait is the sunlight trait its stat block has (the master's copy of the combatant marks it).
	sunTrait playv1.SunlightTrait
}

// npcDetails reads the portrait URL of each NPC in the combat and, for a monster, its
// creature and ND, for the master's card only (MR-031, RN-29): a player sees a
// portrait only on the stage, and only the name and the image there, and never the
// creature. A sheet that can't be read gives none: the app draws the initials.
func (s *Service) npcDetails(ctx context.Context, m authz.Membership, d *encounterData) map[string]masterNPC {
	if m.Role != authz.RoleMaster {
		return s.creatureLimits(ctx, m.CampaignID, d, combatViewer{userID: m.UserID})
	}
	var ids []string
	for _, c := range d.cs {
		if c.Kind == kindNPC && !slices.Contains(ids, c.CharacterID) {
			ids = append(ids, c.CharacterID)
		}
	}
	var chars []link.Character
	if len(ids) > 0 {
		var err error
		if chars, err = s.roster.CombatCharacters(ctx, nil, m.CampaignID, ids); err != nil {
			return nil
		}
	}
	out := make(map[string]masterNPC, len(chars))
	for _, c := range chars {
		n := masterNPC{monsterKey: c.MonsterKey, challengeRating: c.ChallengeRating, persistent: !c.CombatOnly}
		if c.PortraitImageID != "" {
			n.portrait = imagesPath + c.PortraitImageID
		}
		out[c.ID] = n
	}
	s.addStatBlockProfiles(ctx, m.CampaignID, out)
	maps.Copy(out, s.creatureLimits(ctx, m.CampaignID, d, combatViewer{master: true}))
	return out
}

// GetEncounter implements playv1connect.CombatServiceHandler.
func (s *Service) GetEncounter(
	ctx context.Context,
	req *connect.Request[playv1.GetEncounterRequest],
) (*connect.Response[playv1.GetEncounterResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	// The session, the latest encounter and its combatants are one snapshot
	// (one snapshot): apart, a write between them gave a view of two states. What
	// the view adds on top (vitals, sheets, the fog) is read after.
	var d *encounterData
	err = db.ReadTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		session, err := openSessionWith(ctx, q, m.CampaignID)
		if err != nil {
			return err
		}
		enc, err := q.GetLatestEncounter(ctx, session.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			d = nil // no encounter yet
			return nil
		}
		if err != nil {
			return fmt.Errorf("find the encounter: %w", err)
		}
		d, err = loadEncounter(ctx, q, enc, s.d20Rerolls)
		return err
	})
	if err != nil {
		return nil, s.dbError(ctx, "read the encounter", err)
	}
	if d == nil {
		return connect.NewResponse(&playv1.GetEncounterResponse{}), nil
	}
	out, err := s.viewFor(ctx, m, d)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.GetEncounterResponse{Encounter: out}), nil
}

// The live events of a combat (play.proto, WatchGameSessionResponse). They
// go out after the commit. encounter_changed is a hint without content, so
// everyone gets it; turn_changed and combatant_moved carry names of squares
// and turns, so each audience gets only what it may see.

// publishEncounterChanged tells everyone to read the combat again.
//
// On a map with the fog of war the revision is the master's alone: it goes up for
// everything that happens, so a player who got it could count the moves in the dark.
// The players' hint says 0, "read it again" (and so does the failure to tell).
func (s *Service) publishEncounterChanged(ctx context.Context, campaignID string, e playdb.Encounter) {
	s.tellEncounterChanged(ctx, s.sayOf(ctx), campaignID, e)
}

// tellEncounterChanged is publishEncounterChanged through say: an after-commit step of Service.tx tells it with the session's number.
func (s *Service) tellEncounterChanged(ctx context.Context, say sayFn, campaignID string, e playdb.Encounter) {
	msg := encounterChangedMessage(e)
	if blind := s.playersHintOf(ctx, campaignID, e); blind != nil {
		say(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: msg})
		say(campaignID, live.Event{Audience: live.Audience{Players: true}, Message: blind})
		return
	}
	say(campaignID, live.Event{Audience: live.Audience{Everyone: true}, Message: msg})
}

// playersHintOf is the hint the players read when the master's is the real one: the blind copy (revision 0) when a fog
// applies (or its read failed), since a player who read the real revision could count the moves in the dark; nil when
// nothing is fogged and everyone reads the same.
func (s *Service) playersHintOf(ctx context.Context, campaignID string, e playdb.Encounter) *playv1.WatchGameSessionResponse {
	if f, err := s.fogSightOf(ctx, campaignID, e); err == nil && f == nil {
		return nil
	}
	return encounterChangedMessage(playdb.Encounter{ID: e.ID, Mode: e.Mode})
}

// publishEncounterChangedFor is publishEncounterChanged for a change made only to the
// combatants ids: when all of them are hidden the players' view did not change, so the hint
// goes to the master alone and the players cannot count the master's edits of what they
// do not see.
func (s *Service) publishEncounterChangedFor(ctx context.Context, campaignID string, d *encounterData, ids ...string) {
	if allHidden(d.cs, ids) {
		s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: encounterChangedMessage(d.enc)})
		return
	}
	s.publishEncounterChanged(ctx, campaignID, d.enc)
}

// publishEncounterChangedToMaster is publishEncounterChanged for a change the players cannot see at all:
// the hint goes to the master alone, so the players cannot count it.
func (s *Service) publishEncounterChangedToMaster(ctx context.Context, campaignID string, enc playdb.Encounter) {
	s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: encounterChangedMessage(enc)})
}

// allHidden says whether every id is a combatant of cs that is hidden now.
func allHidden(cs []playdb.Combatant, ids []string) bool {
	if len(ids) == 0 {
		return false
	}
	return !slices.ContainsFunc(ids, func(id string) bool {
		i := slices.IndexFunc(cs, func(c playdb.Combatant) bool { return c.ID == id })
		return i < 0 || !cs[i].Hidden
	})
}

// changedFor is the usual publish for a change made only to the combatants ids.
func (s *Service) changedFor(campaignID string, ids ...string) func(ctx context.Context, d *encounterData) {
	return func(ctx context.Context, d *encounterData) { s.publishEncounterChangedFor(ctx, campaignID, d, ids...) }
}

// publishTurnChanged tells who is on turn: the master the real combatant,
// the players what they may see (a hidden one's turn is "the master's"; on a
// map with the fog of war, so is the turn of an NPC the player does not see).
func (s *Service) publishTurnChanged(ctx context.Context, campaignID string, d *encounterData) {
	s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: turnChangedMessage(d.enc, d.turnFor(combatViewer{master: true}), d.enc.Revision)})
	s.publishTurnChangedToPlayers(ctx, campaignID, d)
}

// publishCombatantMoved tells the master always, and the players only when the
// combatant is not hidden from them (on a map with the fog of war: when they see
// its square, see publishMovedToPlayers).
func (s *Service) publishCombatantMoved(ctx context.Context, campaignID string, e playdb.Encounter, c playdb.Combatant, from *grid.Square) {
	if !placed(c) {
		return
	}
	s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: combatantMovedMessage(e, c)})
	if !c.Hidden {
		s.publishMovedToPlayers(ctx, campaignID, e, c, from)
	}
}

// shareInitiativeMinimum puts on the combatant what a minimum made the initiative d20 count as; it goes where the
// face goes.
func shareInitiativeMinimum(out *playv1.Combatant, c playdb.Combatant) {
	if c.InitiativeCountedAs != nil {
		out.InitiativeTreatedAs, out.InitiativeTreatedAsSource = c.InitiativeCountedAs, c.InitiativeCountedBy
	}
}

// cuttingWordsView sets Combatant.cutting_words on a player's bard, dead or alive, for its owner and the master (readsHitPointsOf).
func (s *Service) cuttingWordsView(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, vitals map[string]*playv1.CharacterVitals, out *playv1.Encounter) {
	for _, c := range d.cs {
		if c.Kind != kindPlayer || !v.readsHitPointsOf(c) {
			continue
		}
		st, err := s.roster.ReactionStatsWithDead(ctx, m.CampaignID, c.CharacterID)
		i := slices.IndexFunc(out.Combatants, func(p *playv1.Combatant) bool { return p.GetId() == c.ID })
		if err != nil || !st.CuttingWords || i < 0 {
			continue
		}
		out.Combatants[i].CuttingWords = &playv1.CombatantCuttingWords{
			Ask: cutting.AskEnum(st.CuttingAsk), Allies: st.CuttingAllies, UsesLeft: kit{who: c, vit: vitals[c.CharacterID]}.resourceLeft(resBardic),
		}
	}
}

// duplicatesRead is what the viewer reads of an attack's duplicates; attacked says the viewer's own creature made the attack.
func (v combatViewer) duplicatesRead(r *mirror.Roll, attacked bool) *playv1.DuplicateRoll {
	return r.View(v.master, v.userID, v.master || attacked)
}

// readsDuplicates says the viewer reads this duplicates' roll (mirror.Roll.Reads).
func (v combatViewer) readsDuplicates(r *mirror.Roll) bool { return v.duplicatesRead(r, false) != nil }

// readsKeptOff says whether the viewer reads that a condition was kept off the target ("Não teve efeito."): whoever would
// read the condition had it been given, and nothing of a target they do not see (RN-10, RN-39).
func (v combatViewer) readsKeptOff(condition string, target playdb.Combatant) bool {
	return v.readsHitPointsOf(target) || (v.sees(target) && len(withoutOwnerOnly([]string{condition})) > 0)
}

// masterFields are what only the master reads of a combatant.
func masterFields(out *playv1.Combatant, c playdb.Combatant, states []playdb.CombatantState, tieUnresolved bool, vitals *playv1.CharacterVitals, armorClass int32, portrait string) {
	out.Hidden = c.Hidden
	out.TieUnresolved = tieUnresolved
	if concentrationTold(c) { // whether the players read the name now
		out.ConcentrationNameSeen = new(nameSeenByPlayers(c, states))
	}
	if armorClass > 0 {
		out.ArmorClass = new(armorClass)
	}
	out.HitPointsCurrent, out.HitPointsMax, out.HitPointsTemporary = c.HpCurrent, c.HpMax, c.HpTemp
	out.HitPointsMaxBonus = c.HpMaxBonus
	out.XpValue = c.XpValue // an NPC's, the master's alone (RN-20); 0 for a player's character
	out.PortraitUrl = portrait
	if vitals != nil {
		out.HitPointsCurrent = new(vitals.GetHitPointsCurrent())
		out.HitPointsMax = new(vitals.GetHitPointsMax())
		out.HitPointsTemporary = new(vitals.GetHitPointsTemporary())
		out.HitPointsMaxBonus = vitals.GetHitPointsMaxBonus()
	}
}
