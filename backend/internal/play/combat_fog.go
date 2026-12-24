package play

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Combat on a map with the fog of war on (MR-036, RN-10, RN-20). A player sees only the NPC combatants their character sees
// (with "Visão do grupo", the party); an NPC they do not see is, for them, a hidden
// combatant: not in the order, no name, no state, no square, its turn "Vez do
// mestre", and not found when they name it. Players' characters and their
// creatures are never hidden (the party knows where its people are). The master
// sees everyone. A map without the fog shows everyone.
//
// How it is built:
//
//   - The maps module says what each player sees (FogSource.CombatSight); this
//     file turns that into the set of combatants a viewer does not see
//     (combatViewer.unseen), and every place that asked "does the viewer see it?"
//     (combatViewer.sees) gets the fog's answer: the order, the turn, the
//     targets, the pending damage, the reaction prompts, the offers, the move's
//     plan, and the not_found of naming an NPC.
//   - The sight is read before a change opens its transaction (write), never inside
//     it: the maps module asks this one where the combatants stand, and a read of a
//     row the transaction already changed would wait for it. The one read inside
//     it goes through the transaction itself (unseenBy).
//   - The log keeps, with each event, who could see it when it happened
//     (actionEvent.SeenBy): a line stays visible to those who saw its NPCs then, and
//     one they did not see never appears later, whatever the view is now.
//   - The live events that carry a combatant (combatant_moved, turn_changed) go to
//     each player in the form they may see, or as the content-free
//     encounter_changed hint (publishCombatantMoved, publishTurnChanged).

// FogSource is what a combat asks of the maps module's fog of war. The maps module
// implements it (maps.Service) and cmd/api connects it with SetFog. A nil source
// is a world without the fog.
type FogSource interface {
	// CombatSight returns what the players see of the map now, or nil when the map
	// has no fog of war (or is gone). tx is nil for a read through the pool.
	CombatSight(ctx context.Context, tx pgx.Tx, campaignID, mapID string) (maplink.CombatSight, error)
	// CombatMoved tells the fog that a combatant moved on the map: what the move
	// showed is remembered and the players who see either square are told.
	CombatMoved(ctx context.Context, campaignID, mapID string, npc bool, from, to grid.Square)
}

// SpreadFogSource is a FogSource that hears a move of an NPC bigger than one square: every square it left and
// reached, at once.
type SpreadFogSource interface {
	CombatSpaceMoved(ctx context.Context, campaignID, mapID string, npc bool, watch []grid.Square)
}

// SetFog connects the maps module's fog of war. play and maps need each other, so
// cmd/api calls it once maps exists, before the server starts.
func (s *Service) SetFog(f FogSource) { s.fog = f }

// fogSight is the sight of one combat's map, read once and shared: the one a change
// reads before its transaction, and the one a request reads after the commit.
type fogSight struct {
	sight maplink.CombatSight
	// rev is the encounter's revision when the sight was read: a change checks it
	// again once it holds the session lock, and reads the sight again when another
	// change got in between (errSightStale), so what it stamps is what the table
	// looked like when it happened.
	rev int32
}

// fogMemo shares, inside one request, the sights its handler needs after the
// commit: the one read before the change (who could see the old squares) and, once
// asked for, the one read after it. The lines the change wrote are here too, for the
// log's hint.
type fogMemo struct {
	pre     *fogSight
	lines   []actionEvent
	mu      sync.Mutex
	post    *fogSight
	postErr error
	done    bool
}

type fogMemoKey struct{}

// withFogMemo gives a request's context the memo finish and the publishers share.
func withFogMemo(ctx context.Context, pre *fogSight, lines []actionEvent) context.Context {
	return context.WithValue(ctx, fogMemoKey{}, &fogMemo{pre: pre, lines: lines})
}

func fogMemoOf(ctx context.Context) *fogMemo {
	m, _ := ctx.Value(fogMemoKey{}).(*fogMemo)
	return m
}

// fogSightOf reads what the players see of the encounter's map: nil when there is
// no fog on it (nothing to filter), and an error when it cannot be told, which
// fails the request rather than showing a player what they may not see. Inside a
// request that shares a memo (after a change) it is read once. A combat that ended
// has no fog: its summary is the same for every member, and what the master hides
// stays hidden by the combatant's own flag.
func (s *Service) fogSightOf(ctx context.Context, campaignID string, enc playdb.Encounter) (*fogSight, error) {
	if s.fog == nil || enc.MapID == nil || enc.Status == statusEnded {
		return nil, nil
	}
	if memo := fogMemoOf(ctx); memo != nil {
		memo.mu.Lock()
		defer memo.mu.Unlock()
		if !memo.done {
			memo.post, memo.postErr = s.fogSightOfMap(ctx, campaignID, *enc.MapID, enc.Revision)
			memo.done = true
		}
		return memo.post, memo.postErr
	}
	return s.fogSightOfMap(ctx, campaignID, *enc.MapID, enc.Revision)
}

func (s *Service) fogSightOfMap(ctx context.Context, campaignID, mapID string, rev int32) (*fogSight, error) {
	sight, err := s.fog.CombatSight(ctx, nil, campaignID, mapID)
	if err != nil {
		return nil, fmt.Errorf("read what the players see: %w", err)
	}
	if sight == nil {
		return nil, nil
	}
	return &fogSight{sight: sight, rev: rev}, nil
}

// encounterMapOf is the map and the revision of the combat with the id, for a change
// that has not opened its transaction yet; "" when the combat has none or is not the
// campaign's.
func (s *Service) encounterMapOf(ctx context.Context, campaignID, encounterID string) (mapID string, rev int32, err error) {
	var id *string
	err = s.pool.QueryRow(ctx, `
		SELECT e.map_id, e.revision FROM encounters AS e
		JOIN game_sessions AS g ON g.id = e.game_session_id
		WHERE e.id = $1 AND g.campaign_id = $2`, encounterID, campaignID).Scan(&id, &rev)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, nil
	}
	if err != nil {
		return "", 0, fmt.Errorf("read the combat's map: %w", err)
	}
	return conv.OrZero(id), rev, nil
}

// sightForWrite reads the sight a change needs, with the revision it was read at: nil
// for a change that creates a combat, one whose combat has no map, or a map with no
// fog. The revision is read first, so a change that lands meanwhile shows.
func (s *Service) sightForWrite(ctx context.Context, w combatWrite) (*fogSight, error) {
	id := cmp.Or(w.encounterID, w.sightOf)
	if s.fog == nil || id == "" {
		return nil, nil
	}
	mapID, rev, err := s.encounterMapOf(ctx, w.m.CampaignID, id)
	if err != nil || mapID == "" {
		return nil, err
	}
	f, err := s.fogSightOfMap(ctx, w.m.CampaignID, mapID, rev)
	if err != nil || f == nil {
		return f, err
	}
	// The player's known terrain is read now, outside the transaction, for the plan
	// and the cover of the change.
	if _, err := f.knownTerrain(ctx, nil, viewerOf(w.m)); err != nil {
		return nil, err
	}
	return f, nil
}

// errSightStale says another change got in between the moment the sight was read and
// the moment the transaction held the session lock: write reads the sight again.
var errSightStale = errors.New("the combat changed after the sight was read")

// maxSightTries bounds how often a change reads the sight again.
const maxSightTries = 3

// seesNPC says whether the player sees the NPC combatant. An NPC with no square
// (a combat in setup, an NPC the master has not placed) is seen by no player.
func (f *fogSight) seesNPC(userID string, cs []playdb.Combatant, c playdb.Combatant) bool {
	return placed(c) && f.seesAny(userID, spreadOf(cs, c, false).Squares())
}

// seesAny says whether the player sees one of the squares.
func (f *fogSight) seesAny(userID string, squares []grid.Square) bool {
	return slices.ContainsFunc(squares, func(sq grid.Square) bool { return f.sight.Sees(userID, sq) })
}

// spreadOf is the space the combatant is seen or lit on: as big as it, or as its mount (with all, a hidden mount too),
// on its own square, which may be one it stood on before.
func spreadOf(cs []playdb.Combatant, c playdb.Combatant, all bool) grid.Space {
	size := c.Size
	if m := ridingOn(cs, c); m != nil && c.EncounterID != "" && (all || !m.Hidden) {
		size = m.Size
	}
	s := grid.SpaceOf(grid.Square{}, sizeToGrid[sizeKey(size)])
	if placed(c) {
		s.At = squareOfCombatant(c)
	}
	return space.Apply(s, c.SpaceOff)
}

// seenSpace is spreadOf for a publisher, which has no combatants at hand: they are read for a rider alone.
func (s *Service) seenSpace(ctx context.Context, e playdb.Encounter, c playdb.Combatant) grid.Space {
	var cs []playdb.Combatant
	if c.MountedOnID != nil {
		var err error
		if cs, err = s.queries.ListCombatants(ctx, e.ID); err != nil {
			s.logger.ErrorContext(ctx, "play: cannot read a rider's mount", "error", err)
		}
	}
	return spreadOf(cs, c, false)
}

// unseenFor lists the NPC combatants the player does not see. Players' characters
// and creatures are never in it (D6).
func (f *fogSight) unseenFor(userID string, cs []playdb.Combatant) map[string]bool {
	out := map[string]bool{}
	for _, c := range cs {
		if c.Kind == kindNPC && !f.seesNPC(userID, cs, c) {
			out[c.ID] = true
		}
	}
	return out
}

// unseenByPlayer is unseenFor the player of who, nil with no fog or no player. A rider's player may not see its own mount:
// looking through a familiar the character sees nothing around itself.
func unseenByPlayer(f *fogSight, who playdb.Combatant, cs []playdb.Combatant) map[string]bool {
	if f == nil || who.UserID == nil {
		return nil
	}
	return f.unseenFor(*who.UserID, cs)
}

// unseenByRider is unseenByPlayer for a rider in a change, whose squeeze is its mount's; nil for one on foot or out of a
// change.
func (c *combatTx) unseenByRider(ctx context.Context, who playdb.Combatant) (map[string]bool, error) {
	if c == nil || c.sight == nil || who.MountedOnID == nil {
		return nil, nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return nil, err
	}
	return unseenByPlayer(c.sight, who, cs), nil
}

// viewerFor is the viewer of a read outside a change: the caller, with the
// combatants of the fog map they do not see.
func (s *Service) viewerFor(ctx context.Context, m authz.Membership, enc playdb.Encounter, cs []playdb.Combatant) (combatViewer, error) {
	v, _, err := s.viewerWith(ctx, m, enc, cs)
	return v, err
}

// viewerWith is viewerFor that also returns the sight it read (nil for the master
// and for a map without the fog), for a read that needs more of it.
func (s *Service) viewerWith(ctx context.Context, m authz.Membership, enc playdb.Encounter, cs []playdb.Combatant) (combatViewer, *fogSight, error) {
	v := viewerOf(m)
	if v.master {
		return v, nil, nil
	}
	rules, err := s.tableRules(ctx, nil, m.CampaignID)
	if err != nil {
		return v, nil, err
	}
	v.hideDeath, v.showSaveDC = rules.DeathSavesHidden, rules.ShowSaveDC
	f, err := s.fogSightOf(ctx, m.CampaignID, enc)
	if err != nil {
		return v, nil, err
	}
	if f != nil {
		v.unseen, v.sight = f.unseenFor(v.userID, cs), f
	}
	return v, f, nil
}

// viewer is the viewer of a change, inside its transaction: the caller, with the
// combatants of the fog map they do not see, from the sight read before the
// transaction opened. cs are the combatants as the change reads them.
func (c *combatTx) viewer(m authz.Membership, cs []playdb.Combatant) combatViewer {
	v := viewerOf(m)
	v.hideDeath, v.showSaveDC = !v.master && c.rules.DeathSavesHidden, !v.master && c.rules.ShowSaveDC
	if !v.master && c.sight != nil {
		v.unseen, v.sight = c.sight.unseenFor(v.userID, cs), c.sight
	}
	return v
}

// actorSight is the viewer whose eyes pick the targets of an act for the combatant: the master
// acting for a player's character is bound by what that character's player sees (the creatures
// the master hid, the NPCs in the dark of a fog map), as the player is; everyone else sees as
// themselves.
func (c *combatTx) actorSight(v combatViewer, cs []playdb.Combatant, actor playdb.Combatant) combatViewer {
	if actor.Kind != kindPlayer {
		return v
	}
	return c.ownSight(v, cs, actor)
}

// ownSight is what the creature's own player reads: for the master acting on a character or a creature a player plays, that
// player's viewer; everyone else sees as themselves.
func (c *combatTx) ownSight(v combatViewer, cs []playdb.Combatant, who playdb.Combatant) combatViewer {
	if !v.master || who.UserID == nil {
		return v
	}
	return c.playerViewer(*who.UserID, cs)
}

func (c *combatTx) playerViewer(userID string, cs []playdb.Combatant) combatViewer {
	return c.viewer(authz.Membership{CampaignID: c.session.CampaignID, UserID: userID, Role: authz.RolePlayer}, cs)
}

// controllerPool is the combatants whose mounts count in what who's controller is told: the master all, a player those seen (RN-10).
func (c *combatTx) controllerPool(cs []playdb.Combatant, who playdb.Combatant) []playdb.Combatant {
	if who.UserID == nil {
		return cs
	}
	return coverPool(cs, c.playerViewer(*who.UserID, cs))
}

// actorSightFor is actorSight for a read outside a change: it also returns the sight of the
// fog map it read, for a read that needs more of it.
func (s *Service) actorSightFor(ctx context.Context, m authz.Membership, enc playdb.Encounter, cs []playdb.Combatant, v combatViewer, sight *fogSight, actor playdb.Combatant) (combatViewer, *fogSight, error) {
	if !v.master || actor.Kind != kindPlayer || actor.UserID == nil {
		return v, sight, nil
	}
	return s.viewerWith(ctx, authz.Membership{CampaignID: m.CampaignID, UserID: *actor.UserID, Role: authz.RolePlayer}, enc, cs)
}

// ---- the move: what a player plans on ----

// knownTerrain is the terrain the player knows of the map (the squares they see now
// or remember), or nil for the master and for a map without the fog: they plan on
// the real terrain.
func (f *fogSight) knownTerrain(ctx context.Context, tx pgx.Tx, v combatViewer) (*grid.Terrain, error) {
	if f == nil || v.master || v.userID == "" {
		return nil, nil
	}
	known, err := f.sight.KnownTerrain(ctx, tx, v.userID)
	if err != nil {
		return nil, fmt.Errorf("read the terrain the player knows: %w", err)
	}
	return &known, nil
}

// planOn is the terrain a move is planned on: the player's known terrain on a fog
// map, plain floor in the dark (D1), else the real one, except that a player never
// plans on a door the way it is: a locked door looks closed and a secret one is a
// wall (RN-26). The real move runs on the real terrain and is cut short where it
// is blocked, and no refusal ever names a wall, a lock or a creature the player
// does not see. The master plans on everything.
func planOn(v combatViewer, actual grid.Terrain, known *grid.Terrain) grid.Terrain {
	switch {
	case v.master:
		return actual
	case known == nil || known.Grid != actual.Grid:
		return actual.ForPlayers()
	}
	return *known
}

// ---- who sees the mover: opportunity attacks ----

// ---- the log: who could see it when it happened ----

// stamp writes into an event who could see its NPCs when it happened: Fogged, and
// SeenBy, the players (user IDs, never a name) who saw every NPC in it, at the
// square it stood on, or, for a move, on either square of it. A line with no NPC
// in it is left as it is. It is read from the sight taken before the change, which
// is how the table looked when it happened; it is never worked out again from a
// view that has changed. A Secret event (a hidden combatant is in it) is seen by no
// player: their revision does not count it and their stream does not hear it.
// Without fog, a Channel Divinity action gets the mark that it was made without fog (UnderFog false).
func (c *combatTx) stamp(ctx context.Context, kind string, ev actionEvent) (actionEvent, error) {
	if c.sight == nil {
		if kind == eventActionTaken && ev.Channel != nil { // no fog: the action says so, as no entry has a record
			ch := *ev.Channel
			ch.UnderFog = new(false)
			ev.Channel = &ch
		}
		return ev, nil
	}
	cs, err := c.q.ListCombatantsWithDismissed(ctx, c.enc.ID)
	if err != nil {
		return ev, fmt.Errorf("list the combatants: %w", err)
	}
	ground, err := c.svc.groundFor(ctx, c, cs...)
	if err != nil {
		return ev, err
	}
	if kind == eventDoorOpened {
		return c.stampDoor(ctx, ev, cs)
	}
	npcSquares := npcSquaresOf(ground, kind, ev, cs)
	if ev.Trap != nil { // the firing is public; what it did to an NPC is for the players who saw it
		ev.Trap = c.stampTrap(ev.Trap, cs)
	}
	if ev.Secret {
		ev.Fogged, ev.SeenBy = true, nil
		return ev, nil
	}
	if kind == eventActionTaken && ev.Channel != nil {
		ev = c.stampChannel(ev, cs) // the line itself is stamped below, as any line is
	}
	if kind == eventSpellCast && ev.Placed {
		return c.stampPlacedCast(ev, cs), nil
	}
	if line, ok := c.stampNamed(kind, ev, cs); ok {
		return line, nil
	}
	if len(npcSquares) == 0 {
		return ev, nil
	}
	ev.Fogged = true
	ev.SeenBy = c.seenByAll(npcSquares)
	return ev, nil
}

// stampChannel is stamp for the entries of a Channel Divinity action: each NPC a save or a heal names keeps who saw it
// (fogSeen, a mask over the event's CoverUsers), nobody for one the master had hidden or that stands on no square. The
// event keeps its own copy of the channel event.
func (c *combatTx) stampChannel(ev actionEvent, cs []playdb.Combatant) actionEvent {
	ch := *ev.Channel
	ch.Heals, ch.Turns = slices.Clone(ch.Heals), slices.Clone(ch.Turns)
	mark := func(id string, hidden bool, s *fogSeen) {
		j := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == id })
		if j < 0 || cs[j].Kind != kindNPC {
			return
		}
		c.markNPC(&ev, s, cs, cs[j], hidden, nil)
	}
	for i := range ch.Heals {
		mark(ch.Heals[i].Target, ch.Heals[i].HiddenAtAction, &ch.Heals[i].fogSeen)
	}
	for i := range ch.Turns {
		mark(ch.Turns[i].Target, ch.Turns[i].HiddenAtAction, &ch.Turns[i].fogSeen)
	}
	ev.Channel = &ch
	return ev
}

// stampLine is stamp for the event being written: the line of an event is stamped with who could see it, except one that takes
// back an earlier action, which keeps the audience of the line it takes back (an undo, and the take-out of a group part, which
// takes the damage back as an undo does), so the two follow one rule.
func (c *combatTx) stampLine(ctx context.Context, kind string, ev actionEvent) (actionEvent, error) {
	if kind == eventActionUndone || (kind == eventDamagePartRemoved && ev.AwaitsSum != "") {
		return ev, nil
	}
	return c.stamp(ctx, kind, ev)
}

// npcSquaresOf lists, for each NPC in the event, the squares where it could have
// been seen.
func npcSquaresOf(ground grid.Terrain, kind string, ev actionEvent, cs []playdb.Combatant) [][]grid.Square {
	var npcSquares [][]grid.Square
	for _, id := range ev.combatantIDs() {
		i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == id })
		if i < 0 || cs[i].Kind != kindNPC {
			continue
		}
		npcSquares = append(npcSquares, npcSightSquares(ground, kind, ev, cs, cs[i]))
	}
	return npcSquares
}

// npcSightSquares is where an NPC of an event could have been seen: its space
// where it stands and, for a move, where it left; an opportunity attack is judged
// on the square the mover left.
func npcSightSquares(ground grid.Terrain, kind string, ev actionEvent, cs []playdb.Combatant, npc playdb.Combatant) []grid.Square {
	var squares []grid.Square
	if placed(npc) {
		squares = append(squares, squareOfCombatant(npc))
	}
	if (kind == eventCombatantMoved || kind == eventCombatantMounted || kind == eventCombatantDismounted) && npc.ID == ev.Actor && ev.From != nil && ev.From.Placed {
		squares = append(squares, grid.Square{Col: int(ev.From.Col), Row: int(ev.From.Row)})
	}
	if kind == eventAttackRolled && ev.OfferID != "" && npc.ID == ev.Target {
		// An opportunity attack is made at the mover on the square it left: the line
		// is judged there, whatever the mover's square is now.
		squares = []grid.Square{{Col: int(ev.Col), Row: int(ev.Row)}}
	}
	return space.SquaresAt(ground, spreadOf(cs, npc, false), squares...)
}

// stampTrap fogs, in a copy of the firing, each NPC it caught with the players
// who saw it.
func (c *combatTx) stampTrap(trap *trapFireEvent, cs []playdb.Combatant) *trapFireEvent {
	t := *trap
	t.Caught = slices.Clone(t.Caught)
	for i, cc := range t.Caught {
		j := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == cc.Target })
		if j < 0 || cs[j].Kind != kindNPC {
			continue
		}
		t.Caught[i].Fogged, t.Caught[i].SeenBy = true, nil
		for _, u := range c.sight.sight.Users() {
			if c.sight.seesNPC(u, cs, cs[j]) {
				t.Caught[i].SeenBy = append(t.Caught[i].SeenBy, u)
			}
		}
	}
	return &t
}

// seenByAll lists the players who saw every NPC, each on one of its squares.
func (c *combatTx) seenByAll(npcSquares [][]grid.Square) []string {
	var seenBy []string
	for _, u := range c.sight.sight.Users() {
		all := true
		for _, squares := range npcSquares {
			if !c.sight.seesAny(u, squares) {
				all = false
				break
			}
		}
		if all {
			seenBy = append(seenBy, u)
		}
	}
	return seenBy
}

// stampPlacedCast is stamp for an area spell the server placed. Its line is the caster's
// player's always, with the targets they cannot see left out of it (RN-10): each NPC target
// keeps who saw it when it was hit (Fogged, SeenMask), and any other player has the line only
// if they saw at least one of the NPCs it hit, listing the ones they saw. A cast that hit no
// NPC is every player's, as any line with no NPC in it.
func (c *combatTx) stampPlacedCast(ev actionEvent, cs []playdb.Combatant) actionEvent {
	anySeen := false
	var seenSome []string
	for i := range ev.Hits {
		h := &ev.Hits[i]
		j := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == h.Target })
		if h.HiddenAtCast || j < 0 || cs[j].Kind != kindNPC || !placed(cs[j]) {
			continue
		}
		anySeen, h.fogSeen = true, fogSeen{Fogged: true}
		seenSome = c.markSeen(&ev, &h.fogSeen, cs, cs[j], seenSome)
	}
	if !anySeen {
		return ev
	}
	ev.Fogged, ev.SeenBy = true, seenSome
	if i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == ev.Actor }); i >= 0 && cs[i].UserID != nil && !slices.Contains(ev.SeenBy, *cs[i].UserID) {
		ev.SeenBy = append(ev.SeenBy, *cs[i].UserID) // the caster's player always has the line of their own spell
	}
	return ev
}

// markSeen records, for an NPC a line names (a hit of a spell, a target of an effect, a save or a heal of Channel
// Divinity), each player who sees it: as a bit of the target's mask (of the event's CoverUsers) and in the list of the
// players who saw some target. It returns that list.
func (c *combatTx) markSeen(ev *actionEvent, s *fogSeen, cs []playdb.Combatant, npc playdb.Combatant, seenSome []string) []string {
	for _, u := range c.sight.sight.Users() {
		if !c.sight.seesNPC(u, cs, npc) {
			continue
		}
		k := slices.Index(ev.CoverUsers, u)
		if k < 0 && len(ev.CoverUsers) < maxCoverUsers {
			ev.CoverUsers = append(ev.CoverUsers, u)
			k = len(ev.CoverUsers) - 1
		}
		if k >= 0 {
			s.SeenMask |= 1 << k
		}
		if !slices.Contains(seenSome, u) {
			seenSome = append(seenSome, u)
		}
	}
	return seenSome
}

// markNPC is the record of an NPC a save, a heal or an effect target names, made on a fog map: it is fogged, and each player
// who sees it is marked (markSeen) unless the master had it hidden or it stands on no square, and then no one saw it. It returns
// the list of players who saw some target, with this NPC's.
func (c *combatTx) markNPC(ev *actionEvent, s *fogSeen, cs []playdb.Combatant, npc playdb.Combatant, hidden bool, seenSome []string) []string {
	*s = fogSeen{Fogged: true}
	if placed(npc) && !hidden {
		return c.markSeen(ev, s, cs, npc, seenSome)
	}
	return seenSome
}

// stampNamed is stamp for a line that names a list of creatures, each player reading the ones they saw: the line of an effect
// and a Feather Fall's. It says false for any other.
func (c *combatTx) stampNamed(kind string, ev actionEvent, cs []playdb.Combatant) (actionEvent, bool) {
	switch {
	case lastingLineNamesTargets(kind, ev):
		return c.stampEffectLine(kind, ev, cs), true
	case ev.Reaction != nil && len(ev.Reaction.Saved2) > 0:
		return c.stampFeatherFall(kind, ev, cs), true
	}
	return ev, false
}

// lastingLineNamesTargets says the event is the line of an effect (added, changed or ended), which names
// the creatures it is on in Lasting.Targets.
func lastingLineNamesTargets(kind string, ev actionEvent) bool {
	return (kind == eventLastingAdded || kind == eventLastingChanged || kind == eventLastingEnded) && ev.Lasting != nil && len(ev.Lasting.Targets) > 0
}

// stampEffectLine is stamp for the line of an effect (RN-10). Each NPC target keeps
// who saw it (Lasting.Seen, a mask over the event's CoverUsers); an NPC the master hides is seen by no one.
// The line is the players' who may read at least one target: a character among them is every player's,
// an NPC only those who saw it. A line whose actor is an NPC a player did not see is not theirs.
// A line with no NPC target is stamped as any line is, by its actor.
func (c *combatTx) stampEffectLine(kind string, ev actionEvent, cs []playdb.Combatant) actionEvent {
	l := *ev.Lasting
	ev, l.Seen = c.stampTargets(kind, ev, l.Targets, cs)
	ev.Lasting = &l
	return ev
}

// stampFeatherFall is stamp for the line of a Feather Fall, by the creatures it saved as stampEffectLine is by the targets
// (Reaction.SavedSeen). The caster's player always has the line of their own spell.
func (c *combatTx) stampFeatherFall(kind string, ev actionEvent, cs []playdb.Combatant) actionEvent {
	re := *ev.Reaction
	ev, re.SavedSeen = c.stampTargets(kind, ev, re.Saved2, cs)
	ev.Reaction = &re
	if i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == ev.Actor }); ev.Fogged && i >= 0 && cs[i].UserID != nil && !slices.Contains(ev.SeenBy, *cs[i].UserID) {
		ev.SeenBy = append(ev.SeenBy, *cs[i].UserID)
	}
	return ev
}

// stampTargets stamps a line that names the targets, and returns the record of each NPC among them.
func (c *combatTx) stampTargets(kind string, ev actionEvent, targets []string, cs []playdb.Combatant) (actionEvent, []effectSeen) {
	seen, seenSome, anyChar := c.markTargets(&ev, targets, cs)
	actorSquares := npcSquaresOf(c.readGround(), kind, actionEvent{Actor: ev.Actor}, cs)
	if len(seen) == 0 && len(actorSquares) == 0 {
		return ev, nil
	}
	ev.Fogged = true
	byActor := c.seenByAll(actorSquares)
	if len(seen) == 0 {
		ev.SeenBy = byActor
		return ev, nil
	}
	audience := seenSome
	if anyChar {
		audience = c.sight.sight.Users()
	}
	ev.SeenBy = slices.DeleteFunc(slices.Clone(audience), func(u string) bool {
		return len(actorSquares) > 0 && !slices.Contains(byActor, u)
	})
	return ev, seen
}

// markTargets makes the record of each NPC target (and writes into ev.CoverUsers the users its masks count). It returns
// the records, the players who saw some NPC target, and whether the targets hold a character.
func (c *combatTx) markTargets(ev *actionEvent, targets []string, cs []playdb.Combatant) (seen []effectSeen, seenSome []string, anyChar bool) {
	for _, id := range targets {
		j := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == id })
		if j < 0 {
			continue
		}
		if cs[j].Kind != kindNPC {
			anyChar = true
			continue
		}
		h := effectSeen{Target: id}
		seenSome = c.markNPC(ev, &h.fogSeen, cs, cs[j], cs[j].Hidden, seenSome)
		seen = append(seen, h)
	}
	return seen, seenSome, anyChar
}

// stampDoor writes into a door_opened event who may have the line, on a fog map,
// whoever opened the door (a player's character or an NPC): the players whose
// character saw or remembered the door's square when it happened, from the sight
// taken before the change (the door was still a wall to the light then, which the
// terrain the player knows has as a door), and the mover's own player. Nobody else
// gets the line: it would tell where a door is and that someone walked through it
// (RN-10). Never worked out again later.
func (c *combatTx) stampDoor(ctx context.Context, ev actionEvent, cs []playdb.Combatant) (actionEvent, error) {
	door := grid.Square{Col: int(ev.Col), Row: int(ev.Row)}
	ev.Fogged, ev.SeenBy = true, nil
	mover := doorMoverOf(c.readGround(), ev, cs)
	for _, u := range c.sight.sight.Users() {
		if u == mover.own {
			ev.SeenBy = append(ev.SeenBy, u)
			continue
		}
		if mover.npc && !c.sight.seesAny(u, mover.squares) {
			continue
		}
		known, err := c.sight.knownTerrain(ctx, c.tx, combatViewer{userID: u})
		if err != nil {
			return ev, err
		}
		if known != nil && known.Doors.At(door) != grid.DoorNone {
			ev.SeenBy = append(ev.SeenBy, u)
		}
	}
	return ev, nil
}

// doorMover is who opened a door: the player behind it (own, empty for none) and,
// for an NPC, the squares a player must have seen it on.
type doorMover struct {
	own     string
	npc     bool
	squares []grid.Square
}

// doorMoverOf finds who opened the door. An NPC that did is named in the line, so
// a player who only knows the door must also have seen the NPC, on the square it
// came from or the one it stands on, like any other line with an NPC in it.
func doorMoverOf(ground grid.Terrain, ev actionEvent, cs []playdb.Combatant) doorMover {
	var m doorMover
	i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == ev.Actor })
	if i < 0 {
		return m
	}
	if cs[i].UserID != nil {
		m.own = *cs[i].UserID
	}
	if cs[i].Kind != kindNPC {
		return m
	}
	m.npc = true
	if placed(cs[i]) {
		m.squares = append(m.squares, squareOfCombatant(cs[i]))
	}
	if ev.From != nil && ev.From.Placed {
		m.squares = append(m.squares, grid.Square{Col: int(ev.From.Col), Row: int(ev.From.Row)})
	}
	m.squares = space.SquaresAt(ground, spreadOf(cs, cs[i], false), m.squares...)
	return m
}

// combatantIDs lists the combatants an event is about: who did it, who it was done
// to, the creature a Help is aimed at, every target of a spell or of a damage that settled several, and every creature a Feather Fall saved.
func (ev actionEvent) combatantIDs() []string {
	var ids []string
	add := func(id string) {
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	add(ev.Actor)
	add(ev.Target)
	add(ev.Aimed)
	for _, h := range ev.Hits {
		if !h.HiddenAtCast { // the players' line never lists it: who sees it is no question of the line
			add(h.Target)
		}
	}
	for _, h := range ev.Settled {
		add(h.Target)
	}
	if re := ev.Reaction; re != nil {
		for _, id := range re.Saved2 {
			if !slices.Contains(re.SavedHidden, id) {
				add(id)
			}
		}
	}
	return ids
}

// seenByViewer says whether the viewer may have the event's line as far as the fog
// goes: an event written before the fog was on, or with no NPC in it, is not
// stamped and follows the old rules; a stamped one only goes to those who saw it.
func (ev actionEvent) seenByViewer(v combatViewer) bool {
	return v.master || !ev.Fogged || slices.Contains(ev.SeenBy, v.userID)
}

// ---- publishing ----

// The messages of the combat's live events, built in one place so that the master's,
// the players' and the fog's copies say the same thing.

func encounterChangedMessage(e playdb.Encounter) *playv1.WatchGameSessionResponse {
	return &playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_EncounterChanged_{
		EncounterChanged: &playv1.WatchGameSessionResponse_EncounterChanged{EncounterId: e.ID, Revision: e.Revision, Mode: modeProto(e.Mode)},
	}}
}

// turnChangedMessage carries the combat's revision for the master, whose screen holds
// the same number. A player's read counts what they can see (a different scale), so
// their copy says 0, "no number to compare".
func turnChangedMessage(e playdb.Encounter, turn turnView, revision int32) *playv1.WatchGameSessionResponse {
	return &playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_TurnChanged_{
		TurnChanged: &playv1.WatchGameSessionResponse_TurnChanged{
			EncounterId: e.ID, Round: e.Round, CurrentCombatantId: turn.currentID, MasterTurn: turn.masterTurn, Revision: revision,
		},
	}}
}

func combatantMovedMessage(e playdb.Encounter, c playdb.Combatant) *playv1.WatchGameSessionResponse {
	return &playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_CombatantMoved_{
		CombatantMoved: &playv1.WatchGameSessionResponse_CombatantMoved{
			EncounterId: e.ID, CombatantId: c.ID, Col: *c.GridCol, Row: *c.GridRow,
		},
	}}
}

// publishTurnChangedToPlayers tells the players who is on turn. Without the fog it is
// one event for all of them; with it, each player gets the turn as they see it (an
// NPC they do not see is "Vez do mestre"). When what they see cannot be read they
// are told nothing here, and read the combat again on the encounter_changed that
// every change of the turn also publishes.
func (s *Service) publishTurnChangedToPlayers(ctx context.Context, campaignID string, d *encounterData) {
	f, err := s.fogSightOf(ctx, campaignID, d.enc)
	switch {
	case err != nil:
		s.logger.ErrorContext(ctx, "play: cannot work out what the players see in a combat", "error", err)
	case f == nil:
		s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{Players: true}, Message: turnChangedMessage(d.enc, d.turnFor(combatViewer{}), 0)})
	default:
		for _, u := range f.sight.Users() {
			turn := d.turnFor(combatViewer{userID: u, unseen: f.unseenFor(u, d.cs)})
			s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{UserID: u}, Message: turnChangedMessage(d.enc, turn, 0)})
		}
	}
}

// publishMovedToPlayers tells the players that a combatant moved. A player's
// character or creature, and any combatant on a map without the fog, go to every
// player; an NPC of a fog map goes only to the players who see its new
// square. A player who saw the square it left (in the sight read before the change)
// and not the new one gets the content-free encounter_changed, to read the combat
// again and find it gone; the others hear nothing. from is where it stood.
func (s *Service) publishMovedToPlayers(ctx context.Context, campaignID string, e playdb.Encounter, c playdb.Combatant, from *grid.Square) {
	all := live.Event{Audience: live.Audience{Players: true}, Message: combatantMovedMessage(e, c)}
	if c.Kind != kindNPC {
		s.sayOf(ctx)(campaignID, all)
		return
	}
	f, err := s.fogSightOf(ctx, campaignID, e)
	switch {
	case err != nil:
		s.logger.ErrorContext(ctx, "play: cannot work out what the players see in a combat", "error", err)
		s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{Players: true}, Message: encounterChangedMessage(playdb.Encounter{ID: e.ID, Mode: e.Mode})})
	case f == nil:
		s.sayOf(ctx)(campaignID, all)
	default:
		var pre *fogSight
		if memo := fogMemoOf(ctx); memo != nil {
			pre = memo.pre
		}
		sp := s.seenSpace(ctx, e, c)
		ground := s.groundNow(ctx, campaignID, e, sp)
		for _, u := range f.sight.Users() {
			switch {
			case f.seesAny(u, space.SquaresAt(ground, sp, sp.At)):
				s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{UserID: u}, Message: combatantMovedMessage(e, c)})
			case pre != nil && from != nil && pre.seesAny(u, space.SquaresAt(ground, sp, *from)):
				s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{UserID: u}, Message: encounterChangedMessage(playdb.Encounter{ID: e.ID, Mode: e.Mode})})
			}
		}
	}
}

// positionChanged is the hook after a combat move that landed (and after the undo
// of one): the fog remembers what it showed and tells the players who see the
// squares. from and to are the squares the combatant left and reached; a combatant
// that had none stands where it was put. A hidden combatant's move is nobody's
// news: telling the players who see its squares would tell them it is there (RN-10).
func (s *Service) positionChanged(ctx context.Context, campaignID string, e playdb.Encounter, c playdb.Combatant, from *grid.Square) {
	if s.fog == nil || e.MapID == nil || !placed(c) || c.Hidden {
		return
	}
	to := squareOfCombatant(c)
	if from == nil {
		from = &to
	}
	if wide, ok := s.fog.(SpreadFogSource); ok && c.Kind == kindNPC { // a player's move is told whole
		if sp := s.seenSpace(ctx, e, c); sp.Side > 1 {
			wide.CombatSpaceMoved(ctx, campaignID, *e.MapID, c.Kind == kindNPC, space.SquaresAt(s.groundNow(ctx, campaignID, e, sp), sp, *from, to))
			return
		}
	}
	s.fog.CombatMoved(ctx, campaignID, *e.MapID, c.Kind == kindNPC, *from, to)
}

// squareOfState is the square a move event's From says the combatant stood on, nil
// when it had none.
func squareOfState(st *moveState) *grid.Square {
	if st == nil || !st.Placed {
		return nil
	}
	return &grid.Square{Col: int(st.Col), Row: int(st.Row)}
}

// groundNow is the terrain a moved creature of more than a square is told of by after the change (RN-10), else zero.
func (s *Service) groundNow(ctx context.Context, campaignID string, e playdb.Encounter, sp grid.Space) grid.Terrain {
	if sp.Side <= 1 {
		return grid.Terrain{}
	}
	t, err := s.terrainOf(ctx, nil, campaignID, e)
	if err != nil {
		s.logger.ErrorContext(ctx, "play: cannot read the terrain a creature stands on", "error", err)
	}
	return t
}

// visibleRevision is the revision a player of a fog map reads: how many events of the
// combat they could see (an event with no NPC in it, one written before the fog, or
// one stamped with them in seen_by). It never goes down, and it does not go up for
// what happens out of their sight, so it cannot be used to count moves in the dark.
func (s *Service) visibleRevision(ctx context.Context, encounterID, userID string) (int32, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM session_events
		WHERE encounter_id = $1 AND (payload->'fogged' IS NULL OR payload->'seen_by' @> to_jsonb($2::TEXT))`,
		encounterID, userID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count the events a player could see: %w", err)
	}
	return clamp32(int(n), 0, 1<<30), nil
}

// ---- cover: what a player is told ----

// coverPair is the cover of a target against an attacker, twice: the real one, which
// sets the armor class and the saving throw (and goes only to the master as numbers),
// and the one the player is told, worked out on the terrain they know and the
// creatures they see. On a map without the fog they are the same.
type coverPair struct {
	real, shown coverView
	// restricted says the map gave the real cover and only seenBy (user IDs) would be
	// told the same: the event keeps both so a line is read for each player as they
	// could know it (castHit.CoverRestricted, actionEvent.CoverRestricted).
	restricted bool
	seenBy     []string
}

// hiddenOut is the combatants as the cover counts them for the real roll: all for the
// master, and for a player's attack the ones the master did not hide (a hidden body
// would leak as "cover do mapa").
func hiddenOut(cs []playdb.Combatant, v combatViewer) []playdb.Combatant {
	if v.master {
		return cs
	}
	return slices.DeleteFunc(slices.Clone(cs), func(o playdb.Combatant) bool { return o.Hidden })
}

// coverOf works out the cover for a change inside its transaction. known is the
// terrain the caller's player knows (nil for the master and without the fog).
func (c *combatTx) coverOf(ctx context.Context, v combatViewer, terrain grid.Terrain, known *grid.Terrain, attacker, target playdb.Combatant, cs []playdb.Combatant) (coverPair, error) {
	cp := coverPair{real: coverAgainst(terrain, attacker, target, hiddenOut(cs, v))}
	cp.shown = cp.real
	if c.sight == nil {
		return cp, nil
	}
	if !v.master {
		cp.shown = coverAgainst(planOn(v, terrain, known), attacker, target, coverPool(cs, v))
	}
	if cp.real.degree == grid.CoverNone || cp.real.source != playv1.CoverSource_COVER_SOURCE_MAP {
		return cp, nil
	}
	cp.restricted = true
	for _, u := range c.sight.sight.Users() {
		kt, err := c.sight.knownTerrain(ctx, c.tx, combatViewer{userID: u})
		if err != nil {
			return cp, err
		}
		unseen := c.sight.unseenFor(u, cs)
		pool := slices.DeleteFunc(slices.Clone(cs), func(o playdb.Combatant) bool { return o.Hidden || unseen[o.ID] })
		if got := coverAgainst(planOn(combatViewer{userID: u}, terrain, kt), attacker, target, pool); got.degree == cp.real.degree && got.source == cp.real.source {
			cp.seenBy = append(cp.seenBy, u)
		}
	}
	return cp, nil
}

// coverFor is the cover an event tells the viewer: the master and a map without the
// fog get the real one; a player gets a restricted cover only if they are in
// seenBy, and none otherwise.
func coverFor(v combatViewer, key, source string, restricted bool, seenBy []string) (string, string) {
	if v.master || !restricted || slices.Contains(seenBy, v.userID) {
		return key, source
	}
	return "", ""
}

func (ev actionEvent) coverFor(v combatViewer) (string, string) {
	return coverFor(v, ev.Cover, ev.CoverSource, ev.CoverRestricted, ev.CoverSeenBy)
}

// coverFor is the cover the cast told the viewer for this target; users is the cast's
// CoverUsers.
func (h castHit) coverFor(v combatViewer, users []string) (string, string) {
	seenBy := h.CoverSeenBy
	for i, u := range users {
		if h.CoverSeenMask&(1<<i) != 0 {
			seenBy = append(slices.Clone(seenBy), u)
		}
	}
	return coverFor(v, h.Cover, h.CoverSource, h.CoverRestricted, seenBy)
}

// packCoverSeen replaces, in a cast's hits, the list of users who may read the cover of
// each target by a bit of the event's own list of users: the same few ids would
// otherwise be written again for every target, and ten targets of a table of players
// pass what one event can hold. A hit stays with its list when the table is too big for
// the bits.
func packCoverSeen(ev *actionEvent) {
	for i := range ev.Hits {
		h := &ev.Hits[i]
		var mask uint64
		for _, u := range h.CoverSeenBy {
			j := slices.Index(ev.CoverUsers, u)
			if j < 0 {
				if len(ev.CoverUsers) >= maxCoverUsers {
					mask = 0
					break
				}
				ev.CoverUsers = append(ev.CoverUsers, u)
				j = len(ev.CoverUsers) - 1
			}
			mask |= 1 << j
		}
		if mask != 0 || len(h.CoverSeenBy) == 0 {
			h.CoverSeenMask, h.CoverSeenBy = mask, nil
		}
	}
}

// maxCoverUsers is how many players a cast's hits can name with the bits of a mask.
const maxCoverUsers = 64

// viewerAfter is the viewer to build a change's answer with.
// A replay (the same idempotency key) never ran the change's closure, so its viewer knows nothing of the fog.
// This one is read again from the combat as it stands.
// It is for the member the answer is rendered for: the one who answered a held roll, else the caller (heldViewer).
func (s *Service) viewerAfter(ctx context.Context, m authz.Membership, res combatResult, v combatViewer) (combatViewer, error) {
	if !res.repeated || res.encounterID == "" {
		return v, nil
	}
	viewedBy := heldViewer(ctx, m)
	if viewedBy == m && v.master {
		return v, nil
	}
	enc, err := s.queries.GetEncounterInSession(ctx, playdb.GetEncounterInSessionParams{GameSessionID: res.session.ID, ID: res.encounterID})
	if err != nil {
		return v, fmt.Errorf("find the encounter: %w", err)
	}
	cs, err := s.queries.ListCombatants(ctx, enc.ID)
	if err != nil {
		return v, fmt.Errorf("list the combatants: %w", err)
	}
	return s.viewerFor(ctx, viewedBy, enc, cs)
}
