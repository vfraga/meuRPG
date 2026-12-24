package play

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/idem"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/moving"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/reach"
	"github.com/PuraFome/meuRPG/backend/internal/play/space"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Combat movement (MR-034, RN-21). The geometry is package
// rules/grid's (the circle, the cost of a straight line, walls, other
// creatures, jumps); this file asks it and keeps the combatant's numbers. The
// browser does no geometry: GetMoveOptions says where a combatant can go.

// TerrainSource gives a combat the layers of the map it runs on: walls,
// difficult terrain and cover. The maps module implements it
// (maps.Service.Terrain) and cmd/api connects it with SetTerrain, after both
// services exist. A nil source, and a map with no layers, are open floor.
type TerrainSource interface {
	// Terrain returns the map's grid and layers, or a `not_found` Connect error
	// when mapID is not a map of the campaign.
	Terrain(ctx context.Context, tx pgx.Tx, campaignID, mapID string) (grid.Terrain, error)
	// Surface returns the map's surface layer alone (water, climbable) as the grid g reads it: one indexed read of one
	// column, for what a combatant stands on (the counter, standing up). The layer of a map with none painted is all floor.
	Surface(ctx context.Context, tx pgx.Tx, mapID string, g grid.Grid) (*grid.SurfaceLayer, error)
}

// DoorKeeper opens the doors a move walks into (MR-010, RN-26). The maps module
// implements it too (maps.Service.OpenDoors and DoorsChanged), and SetTerrain
// picks it up from the same value, so there is nothing more to wire.
type DoorKeeper interface {
	// OpenDoors opens, inside tx, the doors at the squares of the map that are
	// still closed, and returns the ones it opened. It raises the layers' revision
	// of the map.
	OpenDoors(ctx context.Context, tx pgx.Tx, campaignID, mapID string, squares []grid.Square) ([]grid.Square, error)
	// DoorsChanged tells the watchers, after the commit, that doors of the map
	// were opened.
	DoorsChanged(ctx context.Context, campaignID, mapID string)
}

// SetTerrain connects the source of the maps' layers. play and maps need each
// other, so cmd/api calls it once maps exists, before the server starts. A
// source that is also a DoorKeeper opens the doors the moves walk into; without
// one the doors stay as they are.
func (s *Service) SetTerrain(t TerrainSource) {
	s.terrain = t
	s.doors = doorKeeperOf(t)
}

// doorKeeperOf is the source as a DoorKeeper, nil when it is not one.
func doorKeeperOf(t TerrainSource) DoorKeeper {
	d, _ := t.(DoorKeeper)
	return d
}

// terrainOf is the terrain of the encounter's map. The grid is the one copied
// into the encounter when it started: layers sized for another grid (the map's
// grid changed meanwhile, which clears them and is refused while a combat runs)
// are not used, and a map the master deleted is open floor.
func (s *Service) terrainOf(ctx context.Context, tx pgx.Tx, campaignID string, enc playdb.Encounter) (grid.Terrain, error) {
	open := grid.Terrain{Grid: grid.Grid{Columns: int(enc.GridColumns), Rows: int(enc.GridRows)}}
	if s.terrain == nil || enc.MapID == nil {
		return open, nil
	}
	t, err := s.terrain.Terrain(ctx, tx, campaignID, *enc.MapID)
	if err != nil {
		if connect.CodeOf(err) == connect.CodeNotFound {
			return open, nil
		}
		return grid.Terrain{}, fmt.Errorf("read the map's terrain: %w", err)
	}
	layersFit := t.Validate() == nil
	if !layersFit || t.Grid != open.Grid {
		return open, nil
	}
	return s.withZoneTerrain(ctx, tx, enc, t)
}

// The combatants' sizes and covers as the tables store them
// (combatants_size_valid, combatants_cover_mark_valid), and as the rules and the
// API know them.
var (
	sizeToGrid = map[string]grid.Size{
		"tiny": grid.SizeTiny, "small": grid.SizeSmall, "medium": grid.SizeMedium,
		"large": grid.SizeLarge, "huge": grid.SizeHuge, "gargantuan": grid.SizeGargantuan,
	}
	sizeToProto = map[string]rulesv1.CreatureSize{
		"tiny": rulesv1.CreatureSize_CREATURE_SIZE_TINY, "small": rulesv1.CreatureSize_CREATURE_SIZE_SMALL,
		"medium": rulesv1.CreatureSize_CREATURE_SIZE_MEDIUM, "large": rulesv1.CreatureSize_CREATURE_SIZE_LARGE,
		"huge": rulesv1.CreatureSize_CREATURE_SIZE_HUGE, "gargantuan": rulesv1.CreatureSize_CREATURE_SIZE_GARGANTUAN,
	}
	coverToGrid = map[string]grid.Cover{
		"none": grid.CoverNone, "half": grid.CoverHalf, "three_quarters": grid.CoverThreeQuarters, "total": grid.CoverTotal,
	}
)

// The two sides of a combat (combatants_side_valid).
const (
	sidePartyKey = "party"
	sideEnemyKey = "enemy"
)

// sizeKey is the size a link.Character carries, as the table stores it: a name
// the table does not know, and no name, are medium.
func sizeKey(name string) string {
	if _, ok := sizeToGrid[name]; ok {
		return name
	}
	return "medium"
}

// squareOfCombatant is the combatant's square; callers checked placed.
func squareOfCombatant(c playdb.Combatant) grid.Square {
	return grid.Square{Col: int(*c.GridCol), Row: int(*c.GridRow)}
}

// spaceOf is the squares the combatant takes on the grid, by its size and stored square; a rider takes its mount's. A
// stand-in with no encounter (a point of origin, one square of a body) takes its own. Callers checked placed.
func spaceOf(cs []playdb.Combatant, c playdb.Combatant) grid.Space {
	if m := ridingOn(cs, c); m != nil && c.EncounterID != "" && placed(*m) {
		c = *m
	}
	return space.Apply(grid.SpaceOf(squareOfCombatant(c), sizeToGrid[sizeKey(c.Size)]), c.SpaceOff)
}

// moverWith is moverOf with what the combatant's sheet adds: the flags that lift the cost of the map's difficult terrain
// and that let it pass a larger hostile creature.
func (s *Service) moverWith(ctx context.Context, tx pgx.Tx, campaignID string, c playdb.Combatant) (grid.Mover, error) {
	m := moverOf(c)
	sheet, err := s.sheetOf(ctx, tx, campaignID, c)
	if connect.CodeOf(err) == connect.CodeNotFound {
		return m, nil // no sheet to read (the character left the sheet's active state): no flag, and the move goes on
	}
	if err != nil {
		return grid.Mover{}, err
	}
	m.IgnoresMapDifficult = sheet.Traits.HasFlag(rules.FlagIgnoreDifficultTerrain)
	m.ThroughLarger = sheet.Traits.HasFlag(rules.FlagMoveThroughLarger)
	return m, nil
}

// walkerWith is moverWith for a move and its options, which take the whole space of the creature along (a mount's carries
// its rider).
func (s *Service) walkerWith(ctx context.Context, tx pgx.Tx, campaignID string, c playdb.Combatant) (grid.Mover, error) {
	m, err := s.moverWith(ctx, tx, campaignID, c)
	m.Side = sizeToGrid[sizeKey(c.Size)].Side()
	return m, err
}

// placed says whether the combatant has a square on the grid.
func placed(c playdb.Combatant) bool { return c.GridCol != nil && c.GridRow != nil }

// occupantsFor says who stands where, as far as the mover's move goes: every square of the other creatures' spaces
// (space.ForMove). A player plans on the combatants they see (RN-10), which with the fog of war are the ones the mover
// sees, and the real move is then cut short where something unseen is in the way. The master sees everyone.
func occupantsFor(cs []playdb.Combatant, mover playdb.Combatant, v combatViewer) grid.OccupantMap {
	return space.ForMove(spaceOf(cs, mover), bodiesAround(coverPool(cs, v), mover))
}

// walkedOn is who stands where in the walk itself: a creature the walker's player does not see costs once in it.
func (a *moveAttempt) walkedOn() grid.OccupantMap {
	return space.Walked(spaceOf(a.cs, a.target), bodiesAround(a.cs, a.target), bodiesAround(a.c.controllerPool(a.cs, a.actor), a.target))
}

// moveStop is the failed_precondition for a straight move that cannot be made (moving.Stop).
func moveStop(mv grid.Move, occ grid.OccupantMap, to grid.Space, told bool) error {
	reason, why, side := moving.Stop(mv, occ, to, told)
	return errEncounter(reason, why, func(b *playv1.EncounterBlocked) { b.SpaceSquares = side })
}

// errMoveBlocked is the generic refusal of a move that cannot go on: it names no
// creature, so it reveals none.
func errMoveBlocked() error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_MOVE_BLOCKED, moving.MoveBlockedWhy)
}

// tooFar is the TOO_FAR error: the move costs missing tenths of a foot more than
// the movement left (or the jump is that much longer than its limit).
func tooFar(missingDFt int, edit ...func(*playv1.EncounterBlocked)) error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TOO_FAR, "that is beyond your movement",
		append([]func(*playv1.EncounterBlocked){func(b *playv1.EncounterBlocked) {
			b.MissingFt = clamp32((missingDFt+9)/10, 0, math.MaxInt32)
			b.MissingDft = clamp32(missingDFt, 0, math.MaxInt32)
		}}, edit...)...)
}

// moveState is where a combatant stood, and what it had walked, before a move:
// what the undo puts back.
type moveState struct {
	Placed  bool   `json:"placed,omitempty"`
	Col     int32  `json:"col,omitempty"`
	Row     int32  `json:"row,omitempty"`
	UsedDFt int32  `json:"used_dft,omitempty"`
	LastDFt int32  `json:"last_dft,omitempty"`
	Cover   string `json:"cover,omitempty"`
	// Airborne says the mover was in the air; nil in a move written before the combat kept it.
	Airborne *bool `json:"airborne,omitempty"`
	// RiderID and RiderCover are the rider of a mount and the master's cover mark it had: the move clears the mark of a rider that
	// changes square, and the undo gives it back (carryRiderBack).
	RiderID    string `json:"rider_id,omitempty"`
	RiderCover string `json:"rider_cover,omitempty"`
}

func moveStateOf(c playdb.Combatant) *moveState {
	st := &moveState{UsedDFt: c.MovementUsedDft, LastDFt: c.LastMoveDft, Cover: c.CoverMark, Airborne: &c.Airborne}
	if placed(c) {
		st.Placed, st.Col, st.Row = true, *c.GridCol, *c.GridRow
	}
	return st
}

// moveRequest is a MoveCombatant call, read and checked.
type moveRequest struct {
	m             authz.Membership
	key           string
	encID, combID string
	col, row      int32
	jump          playv1.JumpKind
	height        int32
	mode          playv1.MoveMode // the way the move is made; unspecified is as the creature stands
	// forced (a teleport, a token put right) and place (the first square of a
	// combatant that has none) are the master's.
	forced, place bool
	release       bool // release_readied: the master's walk releases the combatant's readied move (readiedMoveOf)
	// legendary is the key of the legendary option of kind "move" the move is made as (the master's, off the
	// creature's own turn, with a budget of its own, see spendLegendaryMove).
	legendary string
}

// walking says whether the move is a walk that pays its way: not a jump, and not
// the master's forced one.
func (r moveRequest) walking() bool {
	return !r.forced && r.jump == playv1.JumpKind_JUMP_KIND_UNSPECIFIED
}

// carries says the move takes the creature the mover holds along: a plain walk or a long jump. The master's forced move and
// placement move nobody else.
func (r moveRequest) carries() bool {
	return !r.forced && !r.place && r.jump != playv1.JumpKind_JUMP_KIND_HIGH
}

// readMoveRequest authorizes the caller and reads what the call asks.
func readMoveRequest(ctx context.Context, msg *playv1.MoveCombatantRequest) (moveRequest, error) {
	m, key, encID, err := memberCall(ctx, msg.GetCampaignId(), msg.GetIdempotencyKey(), msg.GetEncounterId())
	if err != nil {
		return moveRequest{}, err
	}
	combID, err := parseCombatID(msg.GetCombatantId(), "combatant")
	if err != nil {
		return moveRequest{}, err
	}
	if why, denied := moving.MoveProblem(msg, viewerOf(m).master, maxJumpDFt); denied {
		return moveRequest{}, connect.NewError(connect.CodePermissionDenied, errors.New(why))
	} else if why != "" {
		return moveRequest{}, connect.NewError(connect.CodeInvalidArgument, errors.New(why))
	}
	return moveRequest{
		m: m, key: key, encID: encID, combID: combID, col: msg.GetCol(), row: msg.GetRow(),
		jump: msg.GetJump(), height: msg.GetJumpHeightDft(), forced: msg.GetForced(), place: msg.GetPlace(), mode: msg.GetMode(), legendary: msg.GetLegendaryOption(), release: msg.GetReleaseReadied(),
	}, nil
}

// A drag and a crawl each make a foot of path cost this many.
const slowedFoot = 2

// moveAttempt is one run of the move's transaction: what it read, what it worked
// out and what it made, which the publishers read after the commit. The closure
// of the write runs again on a retry, and every run starts from a new one, so
// nothing of a failed attempt stays.
type moveAttempt struct {
	req moveRequest
	// actor is who acts for the move: the mover, or the rider of a controlled mount (its turn, its state).
	actor   playdb.Combatant
	c       *combatTx
	v       combatViewer
	cs      []playdb.Combatant
	target  playdb.Combatant
	mover   grid.Mover // how the target moves (moverWith)
	terrain grid.Terrain
	onTurn  bool
	// paid is an NPC's drag on its turn, walked as a player's (paysItsWay); passesWalls, the master's free walk through walls.
	paid, passesWalls bool
	// dragged is the creature the target holds and drags, if it does; factor is
	// what a foot of path costs after the drag and the crawl.
	dragged    playdb.Combatant
	dragging   bool
	dragHalves bool
	factor     int
	// col and row are the square asked for, or the one a placement chose.
	col, row int32
	// th fires the traps the move enters.
	th *trapHook
	// from is where the target stood, and what it had walked, before the move.
	from *moveState
	// wasAir says the target was in the air before the move; target.Airborne is where the move leaves it. landing says the
	// move is a landing (lands).
	wasAir, landing bool
	// to is where the move ends; cost is what it spends, length how far it goes
	// and last the running start it leaves, all in tenths of a foot.
	to                 grid.Square
	cost, length, last int
	// the row the move writes.
	newCol, newRow int32
	squareChanged  bool
	coverMark      string
	used           int
	// spent is what a legendary move paid, in legendary actions, and speedPct the part of its speed the option
	// lets it walk (rules.LegendaryOption.MoveSpeedPercent).
	spent    int32
	speedPct int
	// readied is the readied move the mover makes off its turn while its READIED window is open (ready_answer.go): it
	// pays its way and offers opportunity attacks as a walk on its turn does.
	readied *readiedUse
	// idle is a readied move that went nowhere (length 0): the call writes no event and tells nobody; only its reply says it
	// stopped early.
	idle bool
	// made is the move's event.
	made actionEvent
	// what the publishers read after the commit.
	moved        playdb.Combatant
	logged       bool     // the move is a line of the combat log
	offered      []string // the reactors the move offered an attack
	markCleared  bool     // the move took the master's cover mark off
	opened       []grid.Square
	draggedMoved *playdb.Combatant // the creature the mover dragged along, where it stands now
	draggedFrom  *grid.Square      // and where it stood
	draggedID    string            // the creature dragged along: it provokes nothing against its grappler
	// order is what the move does to the order of a commanded creature (#874).
	order order
}

// playerPlan is what a player plans and walks on: the terrain they know, the
// creatures they see and the creatures there are.
type playerPlan struct {
	terrain grid.Terrain
	seen    grid.OccupantMap
	all     grid.OccupantMap
	mover   grid.Mover
	origin  grid.Square
	leftDFt int
}

// MoveCombatant implements playv1connect.CombatServiceHandler.
func (s *Service) MoveCombatant(
	ctx context.Context,
	req *connect.Request[playv1.MoveCombatantRequest],
) (*connect.Response[playv1.MoveCombatantResponse], error) {
	mv, err := readMoveRequest(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	var a moveAttempt
	res, err := s.write(ctx, combatWrite{m: mv.m, key: mv.key, hash: idem.Hash(req.Msg), kind: eventCombatantMoved, altKind: eventTrapTriggered, encounterID: mv.encID}, func(c *combatTx) (any, error) {
		a = moveAttempt{req: mv, c: c}
		return s.moveInTx(ctx, &a)
	})
	if err != nil {
		return nil, s.dbError(ctx, "move a combatant", err)
	}
	out, err := s.finish(ctx, mv.m, res, func(ctx context.Context, d *encounterData) { s.publishMove(ctx, mv.m.CampaignID, d, &a) })
	if err != nil {
		return nil, err
	}
	ev, err := resultEvent(res, a.made)
	if err != nil {
		return nil, s.dbError(ctx, "read the move", err)
	}
	return connect.NewResponse(&playv1.MoveCombatantResponse{Encounter: out, StoppedEarly: ev.StoppedEarly, Provoked: ev.MoveID != "", LockedDoor: ev.LockedDoor}), nil
}

// moveInTx is the move's transaction: it finds who moves and where, checks the
// caller may move it now, works out the path (plan), writes the move and what it
// brings with it (write) and fills the event the log keeps (describe).
func (s *Service) moveInTx(ctx context.Context, a *moveAttempt) (any, error) {
	if err := s.loadMover(ctx, a); err != nil {
		return nil, err
	}
	if err := s.spendLegendaryMove(ctx, a); err != nil {
		return nil, err
	}
	if err := s.chooseSquare(ctx, a); err != nil {
		return nil, err
	}
	if err := s.readTerrain(ctx, a); err != nil {
		return nil, err
	}
	if err := s.mayMove(ctx, a); err != nil {
		return nil, err
	}
	if err := s.planMove(ctx, a); err != nil {
		return nil, err
	}
	if a.readied != nil && a.length == 0 { // a release that went nowhere is no move: nothing is written, nothing is told (idle)
		a.idle, a.made.StoppedEarly = true, true
		return nil, nil
	}
	if err := s.writeMove(ctx, a); err != nil {
		return nil, err
	}
	a.describeMove()
	if err := s.spendReadiedMove(ctx, a); err != nil {
		return nil, err
	}
	if err := s.zonesAfterMove(ctx, a); err != nil { // the areas spells keep on the map (zones_hooks.go)
		return nil, err
	}
	return a.th.finish(ctx, a.c, a.made, a.cs, a.moved)
}

// loadMover finds the combatant in the combat as the caller sees it, and what a
// foot of its path costs: a grappler drags the creature it holds, at half speed
// (combat_drag.go).
func (s *Service) loadMover(ctx context.Context, a *moveAttempt) error {
	if err := notEnded(a.c.enc); err != nil {
		return err
	}
	if isTheatre(a.c.enc) {
		return errNeedsAMap() // no squares: a move and a placement are refused; movement and jumps are spent by number (SpendMovement)
	}
	cs, err := listCombatants(ctx, a.c)
	if err != nil {
		return err
	}
	a.cs = cs
	a.v = a.c.viewer(a.req.m, cs) // the fog: an NPC the player does not see is not found
	if a.target, err = findCombatant(cs, a.req.combID, a.v); err != nil {
		return err
	}
	if err := a.v.mayMove(cs, a.target); err != nil {
		return err
	}
	if err := s.readiedMoveOf(ctx, a); err != nil {
		return err
	}
	if a.target.MountedOnID != nil { // the pair moves as its mount does: the rider is carried, whoever asks
		return mountedFor(a.v, cs, a.target, errMoveBlocked())
	}
	a.actor = a.target
	if rider := riderOf(cs, a.target.ID); rider != nil && a.target.MountKind == mountKindControlled {
		a.actor = *rider // a controlled mount moves in its rider's turn, and the rider's player is the one who acts
	}
	if a.dragged, a.dragging, err = s.draggedBy(ctx, a.c.q, cs, a.target); err != nil {
		return err
	}
	if a.dragging && a.dragged.MountedOnID != nil && a.req.carries() {
		return mountedFor(a.v, cs, a.dragged, errMoveBlocked()) // the grappler cannot take a rider off its mount by dragging it
	}
	return s.readMoveOfMover(ctx, a)
}

// readMoveOfMover puts the mover in the way of the move, reads how it moves and what a foot of its path costs.
func (s *Service) readMoveOfMover(ctx context.Context, a *moveAttempt) error {
	err := a.takeWay()
	if err != nil {
		return err
	}
	if a.mover, err = s.walkerWith(ctx, a.c.tx, a.req.m.CampaignID, a.target); err != nil {
		return err
	}
	a.setFactor()
	return nil
}

// takeWay puts the mover in the way the move is made (on the ground or in the air), which the rest of the move reads:
// the way asked, else as it stands, and on the ground for a jump.
func (a *moveAttempt) takeWay() error {
	body := bodyOf(a.target)
	if !body.Allows(a.req.mode) {
		return errNoSuchWay()
	}
	a.wasAir = body.Airborne
	body = body.In(a.req.mode)
	if a.req.jump != playv1.JumpKind_JUMP_KIND_UNSPECIFIED {
		body = body.Jumping()
	}
	a.target.Airborne = body.Airborne
	return nil
}

// errNoSuchWay is the invalid_argument of a way the creature does not have.
func errNoSuchWay() error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New(moving.NoSuchWay))
}

// setFactor works out what a foot of path costs: twice when the mover drags a creature at half speed.
func (a *moveAttempt) setFactor() {
	a.factor = 1
	if a.dragging && a.req.carries() && combat.DragHalvesSpeed(a.target.Size, a.dragged.Size) {
		a.factor, a.dragHalves = slowedFoot, true
	}
	// Crawling is no factor: its extra foot per foot is part of the cost (grid.Mover.Crawls), added to the
	// difficult terrain's and the swim's, as the SRD adds them. A drag halves the speed on top of it.
}

// chooseSquare takes the square the request names, or picks one for a placement.
func (s *Service) chooseSquare(ctx context.Context, a *moveAttempt) error {
	a.col, a.row = a.req.col, a.req.row // the closure runs again on a retry: a placement picks its square afresh
	switch {
	case a.req.place && placed(a.target):
		return errAlreadyPlaced
	case a.req.place:
		p, err := s.placementFor(ctx, a.c, a.cs)
		if err != nil {
			return err
		}
		sq, ok := p.Next(spreadOf(a.cs, a.target, true).Side)
		if !ok {
			return errNoRoom()
		}
		a.col, a.row = clamp32(sq.Col, 0, math.MaxInt32), clamp32(sq.Row, 0, math.MaxInt32)
	case a.req.jump != playv1.JumpKind_JUMP_KIND_HIGH && !inGrid(a.c.enc, a.col, a.row):
		return connect.NewError(connect.CodeInvalidArgument, errors.New("col and row must be a square of the grid"))
	}
	if a.req.jump != playv1.JumpKind_JUMP_KIND_UNSPECIFIED && !placed(a.target) {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "a jump starts from a square of the map")
	}
	return nil
}

// readTerrain reads the map's layers and refuses the master a square where the one moved has no room.
func (s *Service) readTerrain(ctx context.Context, a *moveAttempt) error {
	terrain, err := s.terrainOf(ctx, a.c.tx, a.req.m.CampaignID, a.c.enc)
	if err != nil {
		return err
	}
	a.terrain = terrain
	if a.v.master && a.req.jump != playv1.JumpKind_JUMP_KIND_HIGH {
		return a.mustHaveRoom()
	}
	return nil
}

// mayMove checks that a player may move the combatant now. The master moves
// anyone at any time.
func (s *Service) mayMove(ctx context.Context, a *moveAttempt) error {
	a.onTurn = actsNow(a.c.enc, a.actor)
	if a.v.master {
		return nil
	}
	// RN-21: a player walks only on their own turn.
	switch {
	case a.c.enc.Status != statusActive:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_ACTIVE, "the combat is not running")
	case (!a.onTurn || !actsNow(a.c.enc, a.target)) && a.readied == nil: // not in the turn that is running, or a part of the pair ended: a controlled mount moves in both its rider's part and its own; a readied move is a reaction
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN, "it is not your turn")
	case !placed(a.target):
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "you are not on the map yet; ask the master")
	}
	if err := s.mustNotBeDown(ctx, a.c.tx, a.req.m.CampaignID, a.actor); err != nil {
		return err
	}
	// A surprised creature does not move on its first turn (SRD 5.1, "Surprise").
	return s.mustNotBeSurprised(ctx, a.c, a.actor)
}

// planMove sets the move up, checks that nothing holds the turn and works out
// where the move ends and what it costs.
func (s *Service) planMove(ctx context.Context, a *moveAttempt) error {
	if err := s.startMove(ctx, a); err != nil {
		return err
	}
	if !a.v.master || a.onTurn || a.readied != nil { // the turn's move, and a readied one, wait for the master's answer; his own moves of a token off turn do not
		if err := s.mustNotHold(ctx, a.c); err != nil {
			return err
		}
	}
	if a.target.ActsOnOwnerBonus {
		if err := s.checkWalkOrder(ctx, a); err != nil {
			return err
		}
	}
	if a.v.master {
		return a.planForMaster()
	}
	if a.readied == nil {
		if err := s.mustNotWait(ctx, a.c, a.actor); err != nil {
			return err
		}
	}
	if a.lands() {
		return a.planLanding()
	}
	return s.planPlayerMove(ctx, a)
}

// planForMaster is the master's move: a landing, an NPC's paid walk or a free move.
func (a *moveAttempt) planForMaster() error {
	switch {
	case a.lands():
		return a.planLanding()
	case a.paysItsWay():
		a.paid = true
		return a.planNPCWalk()
	}
	return a.planMasterWalk()
}

// planLanding is a landing: no movement, so nothing to plan, nothing paid and no running start left.
func (a *moveAttempt) planLanding() error {
	a.landing, a.last = true, 0
	return nil
}

// lands says the move is a landing: on foot to the creature's own square, by one in the air that may walk or fly. It is
// no movement, so nothing a move sets off happens, but an area on the ground is entered (zonesAfterMove).
func (a *moveAttempt) lands() bool {
	return a.req.walking() && a.req.mode == playv1.MoveMode_MOVE_MODE_WALK && !a.req.place && a.req.legendary == "" && a.readied == nil &&
		placed(a.target) && a.to == squareOfCombatant(a.target) && a.wasAir && bodyOf(a.target).MayChoose()
}

// startMove opens the move's event and the trap hook, and takes the move to be
// free and as long as the line to the square asked.
func (s *Service) startMove(ctx context.Context, a *moveAttempt) error {
	th, err := s.newTrapHook(ctx, a.c.tx, a.req.m.CampaignID, a.c.enc, a.cs, a.target)
	if err != nil {
		return err
	}
	a.th = th
	a.from = moveStateIn(a.cs, a.target)
	wasAir := a.wasAir
	a.from.Airborne = &wasAir
	a.made = actionEvent{Round: a.c.enc.Round, Secret: a.target.Hidden, Actor: a.target.ID, OnTurn: a.onTurn, From: a.from, SpendCost: a.spent}
	a.to = grid.Square{Col: int(a.col), Row: int(a.row)}
	if a.req.jump == playv1.JumpKind_JUMP_KIND_HIGH {
		a.to = squareOfCombatant(a.target) // a high jump moves nobody
	}
	a.cost, a.length, a.last = 0, 0, int(a.target.LastMoveDft) // the master's move leaves the running start alone
	if placed(a.target) && a.req.jump != playv1.JumpKind_JUMP_KIND_HIGH {
		a.length = grid.LengthDFt(squareOfCombatant(a.target), a.to)
	}
	return a.mustGoSomewhere()
}

// mustGoSomewhere refuses a player's walk, or a legendary move, to the square the mover already stands
// on: it travels nothing, so there is no movement to spend and no step to log,
// and an event for it would only be an undo entry that undoes nothing. A jump has
// its own refusal and a high jump stays where it is by design. The master moves
// tokens for free, as administration (a token put right, a setup step), and is let
// through. A legendary move is no administration: it is refused too, and spends nothing.
func (a *moveAttempt) mustGoSomewhere() error {
	if (a.v.master && a.req.legendary == "") || !a.req.walking() || !placed(a.target) || a.length > 0 || a.lands() {
		return nil
	}
	return connect.NewError(connect.CodeInvalidArgument, errors.New("a move needs another square"))
}

// planPlayerMove works out the move of a player. They plan on what they see
// (RN-10); the real move runs against everyone, and stops before a creature they
// do not see, without saying what it was (D1): the answer only says it was cut
// short.
func (s *Service) planPlayerMove(ctx context.Context, a *moveAttempt) error {
	if a.req.jump != playv1.JumpKind_JUMP_KIND_UNSPECIFIED || (a.target.Airborne && !a.wasAir) { // a jump, or a take-off
		if err := standUpRefusal(a.target, a.v); err != nil {
			return err
		}
	}
	known, err := a.c.sight.knownTerrain(ctx, a.c.tx, a.v) // the mover's is cached by sightForWrite; any other is read in this transaction
	if err != nil {
		return err
	}
	p := playerPlan{
		terrain: planOn(a.v, a.terrain, known), // the walls and rubble the player knows; the rest is floor to them
		seen:    occupantsFor(a.cs, a.target, a.v),
		all:     a.walkedOn(),
		mover:   a.mover,
		origin:  squareOfCombatant(a.target),
		leftDFt: a.movementBudgetDFt() / a.factor, // the path that fits (a jump's: on foot): a drag costs twice its length
	}
	switch a.req.jump {
	case playv1.JumpKind_JUMP_KIND_LONG:
		return a.planLongJump(p)
	case playv1.JumpKind_JUMP_KIND_HIGH:
		return a.planHighJump(p)
	}
	return a.planWalk(p)
}

// planWalk is a player's straight move: refused when a wall or a creature they
// know of is in the way or the path costs more than they have, and cut short by
// what they do not know of.
func (a *moveAttempt) planWalk(p playerPlan) error {
	switch {
	case a.readied != nil: // a readied move has its own budget: each fresh speed, held to the move it readied
		p.mover = moving.WithSpeeds(p.mover, readiedSpeedsOf(a.target, a.readied.row.MoveFt), a.factor)
		p.leftDFt = moving.MostLeftDFt(*p.mover.Speeds)
	case a.req.legendary == "": // a legendary move has its own budget: a share of a fresh speed
		p.mover = moving.WithSpeeds(p.mover, speedsOf(a.target), a.factor)
		p.leftDFt = moving.MostLeftDFt(*p.mover.Speeds) // the circle; the speed of each surface is checked step by step
	}
	mv := p.terrain.Move(p.origin, a.to, p.seen, p.mover)
	if mv.Blocked {
		return moveStop(mv, p.seen, grid.Space{At: a.to, Side: p.mover.Side}, a.v.readsRoomRefused())
	}
	if missing := moving.Missing(mv, p.mover, p.leftDFt); missing > 0 {
		return tooFar(missing)
	}
	st := a.terrain.MoveUntil(p.origin, a.to, p.all, p.mover, a.th.stops(), p.leftDFt)
	a.made.StoppedEarly = st.Reason != grid.StopNone && (st.Reason != grid.StopMarked || st.Reached != a.to) // a trap's area is not "in the way" when it is where the mover went
	if err := a.noteLock(p.terrain, st); err != nil {
		return err
	}
	a.opened = st.Opens
	a.th.marked(st, a.to)
	if st.Reached == p.origin && a.to != p.origin {
		a.stayAsItWas()
	}
	a.to, a.cost = st.Reached, st.CostDFt
	a.length = grid.LengthDFt(p.origin, a.to)
	a.last = moving.RunAfterWalk(a.last, a.length, p.mover.Flier)
	return nil
}

// stayAsItWas is a move stopped before its first square: the mover neither takes off nor comes down.
func (a *moveAttempt) stayAsItWas() { a.target.Airborne = a.wasAir }

// noteLock tells a locked door the player knows of from a creature in the way.
func (a *moveAttempt) noteLock(plan grid.Terrain, st grid.Stopped) error {
	if st.Reason != grid.StopLocked || !doorKnown(plan, st.LockedAt) {
		return nil
	}
	// The player learns the door is locked by trying it (RN-26). A door they
	// do not see (the fog) is "something in the way" like any other.
	a.made.StoppedEarly, a.made.LockedDoor = false, true
	if len(st.Entered) == 0 {
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DOOR_LOCKED, "the door is locked")
	}
	return nil
}

// planLongJump is a player's long jump: within the limit of the jump, over no
// wall, onto no creature and paid for by the movement left.
func (a *moveAttempt) planLongJump(p playerPlan) error {
	if a.length == 0 {
		return connect.NewError(connect.CodeInvalidArgument, errors.New("a jump needs another square"))
	}
	running := combat.HasRunningStart(int(a.target.LastMoveDft))
	limit := bodyOf(a.target).LongJumpDFt(running)
	if a.length > limit {
		return tooFar(a.length-limit, moving.JumpLimit(limit, running))
	}
	mv := p.terrain.Jump(p.origin, a.to, p.seen, p.mover)
	if mv.Blocked {
		return moveStop(mv, p.seen, grid.Space{At: a.to, Side: p.mover.Side}, a.v.readsRoomRefused())
	}
	if mv.CostDFt > p.leftDFt {
		return tooFar(mv.CostDFt - p.leftDFt)
	}
	if a.terrain.Jump(p.origin, a.to, p.all, p.mover).Blocked { // a creature it does not see holds the landing
		a.made.StoppedEarly, a.to, a.length = true, p.origin, 0
		a.stayAsItWas()
		return nil
	}
	a.cost, a.last = mv.CostDFt, 0
	a.th.landed(a.to) // a jump fires a trap only where it lands (D3, D5)
	return nil
}

// planHighJump is a player's high jump: nobody moves, and the height is paid in
// movement.
func (a *moveAttempt) planHighJump(p playerPlan) error {
	height := int(a.req.height)
	running := combat.HasRunningStart(int(a.target.LastMoveDft))
	limit := bodyOf(a.target).HighJumpDFt(running)
	if height > limit {
		return tooFar(height-limit, moving.JumpLimit(limit, running))
	}
	if height > p.leftDFt {
		return tooFar(height - p.leftDFt)
	}
	a.cost, a.last = height, 0
	return nil
}

// paysItsWay says whether the master's drag walks the way a player's move does: an NPC (a combatant no
// player owns) dragged on its own turn, in a plain walk (no jump, no "Movimento forçado", no placement).
// It then costs what the line costs, spends the NPC's movement and stops for the same walls, creatures
// and squares marked "Não dá para passar"; a move past what is left is refused (TOO_FAR) and the master
// decides to force it. Out of turn, for a player's character and when forced, the master's move stays
// free and unlimited: it puts a token right. A readied move (ready_answer.go) pays its way whoever moves
// it, a player's character too, within its own budget (readiedSpeedsOf): each fresh speed, held to the move it readied.
func (a *moveAttempt) paysItsWay() bool {
	if a.readied != nil { // a readied move walks its way whoever moves it
		return true
	}
	return a.v.master && (a.onTurn || a.req.legendary != "") && a.req.walking() && !a.req.place && placed(a.target) && a.target.UserID == nil
}

// planNPCWalk is an NPC's drag on its own turn: a player's straight move, planned on everything there is
// (the master sees all, so nothing cuts it short unseen).
func (a *moveAttempt) planNPCWalk() error {
	all := a.walkedOn()
	return a.planWalk(playerPlan{
		terrain: a.terrain,
		seen:    all,
		all:     all,
		mover:   a.mover,
		origin:  squareOfCombatant(a.target),
		leftDFt: a.movementBudgetDFt() / a.factor,
	})
}

// planMasterWalk is the master's move: free, and no wall stops it, but the doors in its way (grid.Mover.ThroughWalls)
// do what they do for everyone (RN-26): it opens the closed ones on its line, and
// a locked, barred or secret one stops it before. The master unlocks by painting.
func (a *moveAttempt) planMasterWalk() error {
	if !a.req.walking() || !placed(a.target) || a.terrain.Doors.Count() == 0 {
		return nil
	}
	origin := squareOfCombatant(a.target)
	walker := a.mover
	walker.ThroughWalls = true
	st := a.terrain.MoveUntil(origin, a.to, nil, walker, nil, math.MaxInt)
	a.made.StoppedEarly, a.made.LockedDoor = st.Reason != grid.StopNone, st.Reason == grid.StopLocked
	a.to, a.opened, a.passesWalls = st.Reached, st.Opens, true
	if st.Reason != grid.StopNone {
		a.to, a.opened = space.CutShort(a.terrain, grid.Space{At: origin, Side: a.mover.Side}, st, a.roomBodies(), moverOf(a.target))
	}
	if st.Reason == grid.StopLocked && a.to == origin { // the walk goes nowhere: refused, nothing written
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DOOR_LOCKED, "the door is locked")
	}
	a.length = grid.LengthDFt(origin, a.to)
	return nil
}

// writeMove writes the move, the creature it drags, the opportunity offers it
// makes and the doors it opens, in the order the undo takes them back. The row it
// leaves is the square, the master's cover mark (cleared when the combatant
// changes square, not when nobody moved: a high jump, a move to where it stands)
// and the movement walked.
func (s *Service) writeMove(ctx context.Context, a *moveAttempt) error {
	a.newCol, a.newRow = clamp32(a.to.Col, 0, math.MaxInt32), clamp32(a.to.Row, 0, math.MaxInt32)
	a.squareChanged = !placed(a.target) || a.to != squareOfCombatant(a.target)
	a.coverMark = a.target.CoverMark
	if a.squareChanged {
		a.markCleared = a.coverMark != "" && a.coverMark != "none"
		a.coverMark = "none"
	}
	if err := a.giveOrder(ctx); err != nil {
		return err
	}
	a.used = int(a.target.MovementUsedDft) + a.cost*a.factor
	if a.req.legendary != "" || a.readied != nil { // its own budget: the movement of the creature's turn is neither spent nor read
		a.used, a.last = int(a.target.MovementUsedDft), int(a.target.LastMoveDft)
	}
	if err := a.c.q.SetCombatantMove(ctx, playdb.SetCombatantMoveParams{
		ID: a.target.ID, GridCol: &a.newCol, GridRow: &a.newRow,
		MovementUsedFt: clamp32(a.used/10, 0, math.MaxInt32), MovementUsedDft: clamp32(a.used, 0, math.MaxInt32), LastMoveDft: clamp32(a.last, 0, math.MaxInt32), CoverMark: a.coverMark,
	}); err != nil {
		return fmt.Errorf("move the combatant: %w", err)
	}
	if a.target.Airborne != a.wasAir {
		if err := a.c.q.SetCombatantAirborne(ctx, playdb.SetCombatantAirborneParams{ID: a.target.ID, Airborne: a.target.Airborne}); err != nil {
			return fmt.Errorf("keep where the combatant is: %w", err)
		}
	}
	if err := carryRider(ctx, a.c.q, a.target.ID); err != nil { // a mount takes its rider along (combat_mount.go)
		return err
	}
	if err := touch(ctx, a.c); err != nil {
		return err
	}
	if err := s.dragAlong(ctx, a); err != nil {
		return err
	}
	if err := s.offerAttacks(ctx, a); err != nil {
		return err
	}
	if err := s.openMoveFeatures(ctx, a); err != nil {
		return err
	}
	a.moved = a.target // the mover as it stands after the move
	a.moved.GridCol, a.moved.GridRow, a.moved.MovementUsedFt, a.moved.MovementUsedDft = &a.newCol, &a.newRow, clamp32(a.used/10, 0, math.MaxInt32), clamp32(a.used, 0, math.MaxInt32)
	a.moved.LastMoveDft, a.moved.CoverMark = clamp32(a.last, 0, math.MaxInt32), a.coverMark
	a.c.characterID = &a.target.CharacterID
	var err error
	a.opened, err = s.openDoors(ctx, a.c, a.target, a.opened, a.from)
	return err
}

// dragAlong moves the creature the mover holds to where the move leaves it (moving.Drag).
func (s *Service) dragAlong(ctx context.Context, a *moveAttempt) error {
	if !a.dragging || !a.req.carries() || !a.squareChanged || !placed(a.target) {
		return nil
	}
	from := squareOfCombatant(a.dragged)
	sq, err := s.dragPlace(ctx, a)
	if err != nil {
		return err
	}
	moved, err := s.dragTo(ctx, a.c, a.v, a.cs, a.target, a.dragged, sq)
	if err != nil {
		return err
	}
	a.draggedMoved, a.draggedFrom = &moved, &from
	a.draggedID = a.dragged.ID
	a.made.Dragged, a.made.DraggedFrom = a.dragged.ID, moveStateIn(a.cs, a.dragged)
	return nil
}

// offerAttacks makes the opportunity attacks (D1b): a move on foot or a long jump
// (it spends movement), on the mover's turn or as its readied move (a reaction that
// moves it, ready_answer.go), that leaves an enemy's reach lands, and the enemy is
// offered an attack. A high jump moves nobody; a placement out of turn, a forced
// move and a move that stays put offer nothing.
func (s *Service) offerAttacks(ctx context.Context, a *moveAttempt) error {
	if !a.leavesAndLands() {
		return nil
	}
	mover := a.target
	if a.readied != nil { // Disengage covers only the turn it was taken on (SRD 5.1): a readied move is on another's
		mover.Disengaged = false
	}
	moveID, offered, err := s.offerOpportunities(ctx, a.c, a.cs, mover, squareOfCombatant(a.target), a.to, a.req.jump == playv1.JumpKind_JUMP_KIND_LONG, a.draggedID)
	if err != nil {
		return err
	}
	a.offered, a.made.MoveID = offered, moveID
	return nil
}

// leavesAndLands says the move is one that others react to: a walk or a long jump on the mover's turn or as its readied move,
// that changes the mover's square. A high jump moves nobody; a placement out of turn, a forced move and a move that stays put
// are not reacted to.
func (a *moveAttempt) leavesAndLands() bool {
	return a.req.jump != playv1.JumpKind_JUMP_KIND_HIGH && !a.req.forced && (a.onTurn || a.readied != nil) && placed(a.target) && a.squareChanged
}

// openMoveFeatures opens the windows of the features that wait for an enemy to move within their range (feature_window.go),
// at the end of the move that brought it there.
func (s *Service) openMoveFeatures(ctx context.Context, a *moveAttempt) error {
	if !a.leavesAndLands() {
		return nil
	}
	moved, from := a.target, a.target
	moved.GridCol, moved.GridRow = &a.newCol, &a.newRow
	moved = standing([]playdb.Combatant{moved}, a.terrain.WithOpened(a.opened))[0]
	ids, err := s.openFeatureWindows(ctx, a.c, a.cs, featureMoment{kind: rules.FeatureTriggerMoves, mover: moved, from: &from})
	a.made.FeatureWindows = ids
	return err
}

// describeMove fills the event the log keeps. The log tells how far a combatant
// went on its turn: the line between where it was and where it goes, whoever
// moves it.
func (a *moveAttempt) describeMove() {
	made := &a.made
	made.Col, made.Row = a.newCol, a.newRow
	made.CostDFt, made.CostFt = clamp32(a.cost, 0, math.MaxInt32), clamp32(a.cost/10, 0, math.MaxInt32)
	made.DistanceDFt, made.DistanceFt = clamp32(a.length, 0, math.MaxInt32), clamp32(a.length/10, 0, math.MaxInt32)
	if (a.req.walking() || a.dragHalves) && a.cost > 0 && a.req.legendary == "" && a.readied == nil { // what was spent past the line: a walk's cost, doubled by a drag and by a crawl; a jump's, by a drag
		made.SpentDFt, made.Dragging, made.Crawling = clamp32(a.cost*a.factor, 0, math.MaxInt32), a.dragHalves, bodyOf(a.target).Crawls() && !a.req.forced
	}
	switch a.req.jump {
	case playv1.JumpKind_JUMP_KIND_LONG:
		made.Jump, made.JumpRunning = jumpLong, combat.HasRunningStart(int(a.target.LastMoveDft))
		// SRD: landing in difficult terrain asks for a DC 10 Acrobatics check or
		// the jumper falls prone. The app rolls nothing: the master's log says it.
		made.LandingDifficult = grid.Space{At: a.to, Side: a.mover.Side}.Any(func(sq grid.Square) bool { return a.terrain.DifficultFor(sq, a.mover) })
	case playv1.JumpKind_JUMP_KIND_HIGH:
		made.Jump, made.HeightDFt = jumpHigh, a.req.height
	}
	made.Landed = a.landing
	a.logged = a.isALine()
	if a.v.master && a.squareChanged && !a.paid {
		a.th.ground = a.th.ground.WithOpened(a.opened)
		a.th.landed(a.to) // the master's move is not a walk: only where it ends counts
	}
}

// isALine says the move is a line of the combat log: a landing, or a move of the fight that went somewhere.
func (a *moveAttempt) isALine() bool {
	return a.landing || ((a.onTurn || a.req.legendary != "" || a.readied != nil) && (a.length > 0 || a.made.Jump == jumpHigh))
}

// publishMove tells the streams about the move, after the commit.
func (s *Service) publishMove(ctx context.Context, campaignID string, d *encounterData, a *moveAttempt) {
	if a.idle {
		return
	}
	s.publishCombatantMoved(ctx, campaignID, d.enc, a.moved, squareOfState(a.made.From))
	if a.draggedMoved != nil { // the creature it dragged moved too
		s.publishCombatantMoved(ctx, campaignID, d.enc, *a.draggedMoved, a.draggedFrom)
		s.positionChanged(ctx, campaignID, d.enc, *a.draggedMoved, a.draggedFrom)
	}
	if a.made.MoveID != "" { // the offers are in the combat, not in the move's hint
		s.publishOffersMade(campaignID, d, a.moved, a.offered)
	}
	if a.markCleared { // the mark is on the combatant, not in the move's hint: who saw it reads again
		s.publishCoverCleared(ctx, campaignID, d.enc, a.moved)
	}
	s.positionChanged(ctx, campaignID, d.enc, a.moved, squareOfState(a.made.From)) // the fog remembers what it showed
	// A landing changes no square, so the rider has no move to tell.
	if !a.landing {
		s.publishRideAlong(ctx, campaignID, d, a.moved, squareOfState(a.made.From))
	}
	s.publishDoorsOpened(ctx, campaignID, d.enc, a)
	a.th.after(ctx, campaignID, d.enc)
	s.noticeAfterMove(ctx, campaignID, d.enc, d.cs, a.moved) // a trap near where the mover ended may be noticed (MR-035)
}

// publishCoverCleared tells who saw the combatant that its cover mark is gone.
func (s *Service) publishCoverCleared(ctx context.Context, campaignID string, enc playdb.Encounter, moved playdb.Combatant) {
	if moved.Hidden {
		s.sayOf(ctx)(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: encounterChangedMessage(enc)})
		return
	}
	s.publishEncounterChanged(ctx, campaignID, enc)
}

// publishDoorsOpened tells the watchers of the map that its layers changed, and
// of the log that the move, or the doors it opened, are a line of it.
func (s *Service) publishDoorsOpened(ctx context.Context, campaignID string, enc playdb.Encounter, a *moveAttempt) {
	if len(a.opened) > 0 && s.doors != nil && enc.MapID != nil { // the map's layers changed, and what the players see with them
		s.doors.DoorsChanged(ctx, campaignID, *enc.MapID)
	}
	if a.logged || len(a.opened) > 0 {
		s.publishLogChanged(ctx, campaignID, enc.ID, !a.moved.Hidden)
	}
}

// doorKnown says whether the terrain a player plans on has a door on the square:
// they see it, or remember it (a door in the dark is not theirs to know).
func doorKnown(plan grid.Terrain, sq grid.Square) bool {
	return plan.Doors.At(sq) != grid.DoorNone
}

// openDoors opens, inside the move's transaction, the closed doors the mover
// walked into (RN-26): the doors layer changes through the maps module with the
// move's transaction, and a door_opened event is written for each door that
// really opened, before the move's own event. The event is the door's: the
// master's undo of the move puts the mover back but leaves the door open, as a
// door opened stays opened. It returns the doors it opened.
func (s *Service) openDoors(ctx context.Context, c *combatTx, mover playdb.Combatant, squares []grid.Square, from *moveState) ([]grid.Square, error) {
	if len(squares) == 0 || s.doors == nil || c.enc.MapID == nil {
		return nil, nil
	}
	c.spaceTerrain = nil // a door that opens changes where a creature can stand
	opened, err := s.doors.OpenDoors(ctx, c.tx, c.session.CampaignID, *c.enc.MapID, squares)
	if err != nil {
		return nil, fmt.Errorf("open the doors on the way: %w", err)
	}
	for _, sq := range opened {
		if err := insertEvent(ctx, c, eventDoorOpened, &c.actorUserID, nil, actionEvent{
			Round: c.enc.Round, Secret: mover.Hidden, Actor: mover.ID,
			Col: clamp32(sq.Col, 0, math.MaxInt32), Row: clamp32(sq.Row, 0, math.MaxInt32), From: from,
		}); err != nil {
			return nil, err
		}
	}
	return opened, nil
}

// The two jumps as a move event keeps them.
const (
	jumpLong = "long"
	jumpHigh = "high"
)

// jumpKeys are the jumps as a move event keeps them; a move that is no jump has none.
var jumpKeys = map[playv1.JumpKind]string{playv1.JumpKind_JUMP_KIND_LONG: jumpLong, playv1.JumpKind_JUMP_KIND_HIGH: jumpHigh}

// maxJumpDFt is the largest height a request may ask for: 100 ft, far above any
// sheet's limit, so a typo cannot overflow the arithmetic.
const maxJumpDFt = 1000

// breakRun ends the running start of a combatant that acts (an action, an attack,
// a spell): the moves on foot add up only when nothing comes between them. It
// returns the run it broke, for the event's undo.
func breakRun(ctx context.Context, c *combatTx, who playdb.Combatant) (int32, error) {
	if who.LastMoveDft == 0 {
		return 0, nil
	}
	if err := c.q.SetCombatantRun(ctx, playdb.SetCombatantRunParams{ID: who.ID, LastMoveDft: 0}); err != nil {
		return 0, fmt.Errorf("break the running start: %w", err)
	}
	return who.LastMoveDft, nil
}

// markDashed records the Dash action: the combatant's speed counts twice for
// the rest of the turn (RN-21). TakeAction calls it, inside its own
// transaction, when the action is spent; it is here because it is movement's
// rule.
func markDashed(ctx context.Context, q *playdb.Queries, combatantID string) error {
	if err := q.MarkCombatantDashed(ctx, combatantID); err != nil {
		return fmt.Errorf("mark the dash: %w", err)
	}
	return nil
}

// GetMoveOptions implements playv1connect.CombatServiceHandler.
func (s *Service) GetMoveOptions(
	ctx context.Context,
	req *connect.Request[playv1.GetMoveOptionsRequest],
) (*connect.Response[playv1.GetMoveOptionsResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	encID, err := parseCombatID(req.Msg.GetEncounterId(), "encounter")
	if err != nil {
		return nil, err
	}
	combID, err := parseCombatID(req.Msg.GetCombatantId(), "combatant")
	if err != nil {
		return nil, err
	}
	if !moving.Known(req.Msg.GetMode()) {
		return nil, errNoSuchWay()
	}
	_, d, err := s.readEncounter(ctx, m.CampaignID, encID)
	if err != nil {
		return nil, err
	}
	v, sight, err := s.viewerWith(ctx, m, d.enc, d.cs)
	if err != nil {
		return nil, s.dbError(ctx, "work out what the player sees", err)
	}
	who, sight, readied, err := s.moverToPlan(ctx, m, d, v, sight, combID)
	if err != nil {
		return nil, err
	}
	if req.Msg.GetJump() == playv1.JumpKind_JUMP_KIND_LONG {
		if err := standUpRefusal(who, v); err != nil {
			return nil, err
		}
	}
	if isTheatre(d.enc) {
		// Without a map there is nowhere to go: a valid, empty answer, with what
		// SpendMovement can still spend.
		return connect.NewResponse(&playv1.GetMoveOptionsResponse{MovementLeftDft: clamp32(movementLeftAtDFt(who, grid.SurfaceFloor), 0, math.MaxInt32), Flier: bodyOf(who).FliesBest()}), nil
	}
	jump := req.Msg.GetJump()
	asked, err := askedWay(who, v, req.Msg.GetMode(), jump)
	if err != nil {
		return nil, err
	}
	o := &moverOption{who: asked, readied: readied}
	out, halved, err := s.moveOptionsOn(ctx, m, d, v, sight, o, jump)
	if err != nil {
		return nil, err
	}
	sayWays(out, v, who, *o, halved)
	if err := s.markProvokes(ctx, m, d.enc, d.cs, asked, v, sight, o.ground, out); err != nil {
		return nil, s.dbError(ctx, "work out the opportunity attacks", err)
	}
	if !v.master {
		s.markKnownTraps(ctx, m.CampaignID, d.enc, asked, o.ground, spaceOf(d.cs, asked), out, jump == playv1.JumpKind_JUMP_KIND_LONG) // the warning before stepping into a trap the character knows
	}
	return connect.NewResponse(out), nil
}

// askedWay is the combatant as the options are asked for: in the way asked, else as it stands, and on the ground for a
// long jump. A player's take-off is refused as a jump is (standUpRefusal).
func askedWay(who playdb.Combatant, v combatViewer, mode playv1.MoveMode, jump playv1.JumpKind) (playdb.Combatant, error) {
	body := bodyOf(who)
	jumps := jump == playv1.JumpKind_JUMP_KIND_LONG
	if !body.Allows(mode) || (jumps && mode == playv1.MoveMode_MOVE_MODE_FLY) {
		return who, errNoSuchWay()
	}
	way := body.In(mode)
	takesOff := way.Airborne && !body.Airborne
	if jumps {
		way = way.Jumping()
	}
	who.Airborne = way.Airborne
	if takesOff {
		return who, standUpRefusal(who, v)
	}
	return who, nil
}

// sayWays fills what the options say of the ways (moving.Body.SayWays): what is left each way is halved by a drag, as the
// rest of the answer, also when what is dragged is not the caller's to know and the answer does not name it.
func sayWays(out *playv1.GetMoveOptionsResponse, v combatViewer, who playdb.Combatant, asked moverOption, halved bool) {
	body, div := bodyOf(who), 1
	if halved {
		div = slowedFoot
	}
	body.SayWays(out, bodyOf(asked.who).Mode(), v.mustStandUpFirst(who), func(mode playv1.MoveMode) int32 {
		o := asked
		o.who.Airborne = body.In(mode).Airborne
		return clamp32(o.speeds().LeftAt(grid.SurfaceFloor)/div, 0, math.MaxInt32)
	})
}

// moverToPlan finds the combatant whose moves are asked, which the caller may act for, and
// checks that the combat is one it can move in now: not ended and, for a player, running, on
// the combatant's turn (or in its open READIED move window) and with the character on its feet. It returns the
// fog of the master's view too, and the readied move whose window is open for the combatant, if any.
func (s *Service) moverToPlan(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, sight *fogSight, combID string) (playdb.Combatant, *fogSight, *playdb.ReadiedAction, error) {
	enc := d.enc
	who, err := findCombatant(d.cs, combID, v)
	if err != nil {
		return who, sight, nil, err
	}
	if err := v.mayMove(d.cs, who); err != nil {
		return who, sight, nil, err
	}
	if who.MountedOnID != nil { // a rider is moved by its mount, as MoveCombatant says
		return who, sight, nil, mountedFor(v, d.cs, who, errMoveBlocked())
	}
	if sight == nil && v.master { // the master's warning follows the same fog rule as the real offers
		if sight, err = s.fogSightOf(ctx, m.CampaignID, enc); err != nil {
			return who, sight, nil, s.dbError(ctx, "work out what the players see", err)
		}
	}
	if err := notEnded(enc); err != nil {
		return who, sight, nil, err
	}
	if v.master { // his walk is free: the readied move's budget is the player's, and release_readied is not in the options
		return who, sight, nil, nil
	}
	readied, err := s.openReadiedMove(ctx, d, who)
	if err != nil {
		return who, sight, readied, err
	}
	if err := s.playerMovesNow(ctx, m, d, who, readied); err != nil {
		return who, sight, readied, err
	}
	return who, sight, readied, s.orderMoveOptions(ctx, m.CampaignID, v, d, who)
}

// playerMovesNow checks a player's move options: the combat runs, it is the combatant's turn (and its rider's part, for
// a controlled mount; a readied move is a reaction) and the acting character is on its feet.
func (s *Service) playerMovesNow(ctx context.Context, m authz.Membership, d *encounterData, who playdb.Combatant, readied *playdb.ReadiedAction) error {
	actor := who // a controlled mount moves in its rider's turn, and the rider's player is the one who acts
	if rider := riderOf(d.cs, who.ID); rider != nil && who.MountKind == mountKindControlled {
		actor = *rider
	}
	switch {
	case d.enc.Status != statusActive:
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_ACTIVE, "the combat is not running")
	case (!actsNow(d.enc, actor) || !actsNow(d.enc, who)) && readied == nil: // the rider's part and the mount's own; a readied move is a reaction
		return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN, "it is not your turn")
	}
	return s.mustNotBeDown(ctx, nil, m.CampaignID, actor)
}

// moverOption is the combatant whose moves GetMoveOptions works out, and the readied move whose window is open for it.
type moverOption struct {
	who     playdb.Combatant
	readied *playdb.ReadiedAction
	ground  grid.Terrain // what the options are planned on (planOn), set by moveOptionsOn
}

// speeds are the speeds the move walks at: a readied move's own budget (readiedSpeedsOf) while its window is open,
// else the turn's.
func (o moverOption) speeds() grid.Speeds {
	if o.readied != nil {
		return readiedSpeedsOf(o.who, o.readied.MoveFt)
	}
	return speedsOf(o.who)
}

// moveOptionsOn works out the squares the combatant on the map can go to, or land on with
// a long jump.
func (s *Service) moveOptionsOn(ctx context.Context, m authz.Membership, d *encounterData, v combatViewer, sight *fogSight, o *moverOption, jump playv1.JumpKind) (*playv1.GetMoveOptionsResponse, bool, error) {
	who := o.who
	if !placed(who) {
		return nil, false, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "the combatant is not on the map yet")
	}
	terrain, err := s.terrainOf(ctx, nil, m.CampaignID, d.enc)
	if err != nil {
		return nil, false, s.dbError(ctx, "read the terrain", err)
	}
	// A player's reach is worked out on what they know: the squares they do not see
	// are floor, so the reach may offer one that is really a wall, and the move is
	// then cut short (D1). No refusal names a wall or a creature they do not see.
	known, err := sight.knownTerrain(ctx, nil, v)
	if err != nil {
		return nil, false, s.dbError(ctx, "read the terrain the player knows", err)
	}
	mover, err := s.walkerWith(ctx, nil, m.CampaignID, who)
	if err != nil {
		return nil, false, s.dbError(ctx, "read the sheet", err)
	}
	o.ground = planOn(v, terrain, known)
	switch jump {
	case playv1.JumpKind_JUMP_KIND_UNSPECIFIED:
	case playv1.JumpKind_JUMP_KIND_LONG:
		if o.readied != nil && !actsNow(d.enc, who) { // a readied move is a walk: MoveCombatant takes no jump in its window
			return nil, false, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN, "a readied move does not jump")
		}
		out, halves, err := s.jumpOptionsWithDrag(ctx, o.ground, d.cs, who, mover, v)
		if err != nil {
			return nil, false, s.dbError(ctx, "work out the drag", err)
		}
		return out, halves, nil
	default:
		return nil, false, connect.NewError(connect.CodeInvalidArgument, errors.New("jump must be unset or LONG: a high jump moves nobody"))
	}
	out, halves, err := s.moveOptionsWithDrag(ctx, o.ground, d.cs, *o, mover, v)
	if err != nil {
		return nil, false, s.dbError(ctx, "work out the drag", err)
	}
	return out, halves, nil
}

// masterTargetCall is what the master's marks on a combatant read from their requests: who
// asks, the key and the combat and combatant named.
type masterTargetCall struct {
	m                  authz.Membership
	key, encID, combID string
}

// readMasterTargetCall reads and checks the master's call. The refusals come in the order of
// the checks below.
func readMasterTargetCall(ctx context.Context, campaignID, rawKey, encounterID, combatantID string) (masterTargetCall, error) {
	m, key, encID, err := masterCall(ctx, campaignID, rawKey, encounterID)
	if err != nil {
		return masterTargetCall{}, err
	}
	combID, err := parseCombatID(combatantID, "combatant")
	if err != nil {
		return masterTargetCall{}, err
	}
	return masterTargetCall{m: m, key: key, encID: encID, combID: combID}, nil
}

// sideKeyOf is the side as the table stores it, and false for UNSPECIFIED (not a side).
func sideKeyOf(side playv1.CombatantSide) (string, bool) {
	switch side {
	case playv1.CombatantSide_COMBATANT_SIDE_PARTY:
		return sidePartyKey, true
	case playv1.CombatantSide_COMBATANT_SIDE_ENEMY:
		return sideEnemyKey, true
	}
	return "", false
}

// SetCombatantSide implements playv1connect.CombatServiceHandler.
func (s *Service) SetCombatantSide(
	ctx context.Context,
	req *connect.Request[playv1.SetCombatantSideRequest],
) (*connect.Response[playv1.SetCombatantSideResponse], error) {
	call, err := readMasterTargetCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId(), req.Msg.GetCombatantId())
	if err != nil {
		return nil, err
	}
	side, ok := sideKeyOf(req.Msg.GetSide())
	if !ok {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("side must be PARTY or ENEMY"))
	}
	m := call.m
	res, err := s.write(ctx, combatWrite{m: m, key: call.key, hash: idem.Hash(req.Msg), kind: eventSideSet, encounterID: call.encID}, func(c *combatTx) (any, error) {
		return s.sideIn(ctx, c, call, side)
	})
	if err != nil {
		return nil, s.dbError(ctx, "set a combatant's side", err)
	}
	out, err := s.finish(ctx, m, res, s.changedFor(m.CampaignID, call.combID))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.SetCombatantSideResponse{Encounter: out}), nil
}

// sideIn is the change of SetCombatantSide: an NPC changes sides, and the offers that wait
// between what are now allies are passed over.
func (s *Service) sideIn(ctx context.Context, c *combatTx, call masterTargetCall, side string) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	target, err := s.masterTargetOf(ctx, c, call)
	if err != nil {
		return nil, err
	}
	if target.Kind != kindNPC {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("a player's character is always on the party's side"))
	}
	if err := c.q.SetCombatantSide(ctx, playdb.SetCombatantSideParams{ID: target.ID, Side: side}); err != nil {
		return nil, fmt.Errorf("set the side: %w", err)
	}
	// An offer waits for a hostile reactor: one that is now an ally of the
	// mover (or the mover, now an ally of the reactor) no longer attacks.
	now := s.now()
	if _, err := c.q.SkipPendingOpportunityOffersBetweenAllies(ctx, playdb.SkipPendingOpportunityOffersBetweenAlliesParams{
		EncounterID: c.enc.ID, MoverID: target.ID, AnsweredAt: &now,
	}); err != nil {
		return nil, fmt.Errorf("pass over the offers between allies: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	c.characterID = &target.CharacterID
	return actionEvent{Round: c.enc.Round, Secret: target.Hidden, Actor: target.ID, Side: side, SideBefore: target.Side}, nil
}

// masterTargetOf finds the combatant the master's call names, as the master sees it.
func (s *Service) masterTargetOf(ctx context.Context, c *combatTx, call masterTargetCall) (playdb.Combatant, error) {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return playdb.Combatant{}, err
	}
	return findCombatant(cs, call.combID, viewerOf(call.m))
}

// SetCombatantCover implements playv1connect.CombatServiceHandler.
func (s *Service) SetCombatantCover(
	ctx context.Context,
	req *connect.Request[playv1.SetCombatantCoverRequest],
) (*connect.Response[playv1.SetCombatantCoverResponse], error) {
	call, err := readMasterTargetCall(ctx, req.Msg.GetCampaignId(), req.Msg.GetIdempotencyKey(), req.Msg.GetEncounterId(), req.Msg.GetCombatantId())
	if err != nil {
		return nil, err
	}
	mark, ok := reach.CoverMarkKey(req.Msg.GetCover())
	if !ok {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("cover must be NONE, HALF, THREE_QUARTERS or TOTAL"))
	}
	m := call.m
	res, err := s.write(ctx, combatWrite{m: m, key: call.key, hash: idem.Hash(req.Msg), kind: eventCoverSet, encounterID: call.encID}, func(c *combatTx) (any, error) {
		return s.coverIn(ctx, c, call, mark)
	})
	if err != nil {
		return nil, s.dbError(ctx, "mark a combatant's cover", err)
	}
	out, err := s.finish(ctx, m, res, s.changedFor(m.CampaignID, call.combID))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&playv1.SetCombatantCoverResponse{Encounter: out}), nil
}

// coverIn is the change of SetCombatantCover: the master's cover mark on a combatant.
func (s *Service) coverIn(ctx context.Context, c *combatTx, call masterTargetCall, mark string) (any, error) {
	if err := notEnded(c.enc); err != nil {
		return nil, err
	}
	target, err := s.masterTargetOf(ctx, c, call)
	if err != nil {
		return nil, err
	}
	if err := c.q.SetCombatantCoverMark(ctx, playdb.SetCombatantCoverMarkParams{ID: target.ID, CoverMark: mark}); err != nil {
		return nil, fmt.Errorf("set the cover: %w", err)
	}
	if err := touch(ctx, c); err != nil {
		return nil, err
	}
	c.characterID = &target.CharacterID
	return actionEvent{Round: c.enc.Round, Secret: target.Hidden, Actor: target.ID, CoverMark: mark, CoverMarkBefore: target.CoverMark}, nil
}

// sideProto is a combatant's side as the API says it.
func sideProto(side string) playv1.CombatantSide {
	if side == sidePartyKey {
		return playv1.CombatantSide_COMBATANT_SIDE_PARTY
	}
	return playv1.CombatantSide_COMBATANT_SIDE_ENEMY
}

// sideOfKind is the side a combatant joins on: the players' characters are the
// party, the NPCs the enemy (the master marks one "Aliado" later).
func sideOfKind(kind string) string {
	if kind == kindPlayer {
		return sidePartyKey
	}
	return sideEnemyKey
}

// sizeProto is a combatant's size as the API says it.
func sizeProto(size string) rulesv1.CreatureSize { return sizeToProto[sizeKey(strings.ToLower(size))] }
