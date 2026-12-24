package play

import (
	"context"
	"errors"
	"math"
	"slices"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/play/apiwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/statblock"
	"github.com/PuraFome/meuRPG/backend/internal/play/wall"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// An area spell placed on the map (SRD 5.1, "Areas of Effect", "Spell Range",
// "Targets" and "Cover"). On a map with a grid the caster does not list who the
// spell touches: they choose where it lands (a point for a sphere or a cylinder, a
// direction for a cone, a line or a cube that come out of them) and the server
// works out who is inside, each one's cover from the point of origin, and who the
// cast hits. The shapes and the line of effect are package grid's
// (grid.Area, Terrain.OpenArea); this file puts them on a combat.
//
//   - Everyone inside is affected, the caster's allies and the caster too. A
//     hidden creature is affected like any other: the table rule decides only
//     whether the cast reveals it (combat_reveal.go).
//   - Cover is measured from the point of origin, not from the caster, and only a
//     Dexterity save counts it (SRD, "Cover"); the effect's own rules apply it
//     (resolveOnTarget). A creature with total cover from the origin is not inside,
//     except for what a spell that spreads around corners reaches: there the walls
//     on the straight line mean nothing, and the creature gets no automatic cover
//     (the master's mark still counts).
//   - A player's point that a wall hides comes into being on the near side of it
//     (SRD, "Targets"); the master's does not. A player's range is the spell's,
//     measured to the point they asked for; the master's point past it is warned
//     (SPELL_RANGE).

// placedRangeFt is how far the point of origin may be from the caster: the spell's
// range for a point, 0 for the rest.
func placedRangeFt(sp link.Spell) int32 {
	if zonedef.PlacementOf(sp) != playv1.AreaPlacement_AREA_PLACEMENT_POINT {
		return 0
	}
	return clamp32(sp.RangeFt, 0, math.MaxInt32)
}

// areaChoice is what the caster chose: a point or a direction, neither for a spell
// centered on the caster.
type areaChoice struct {
	origin *grid.Square
	dir    *grid.Direction
}

// areaChoiceOf reads the request's point or direction. It checks only what
// the numbers themselves say (a point is on the map, a direction is one of the
// eight); that it is the choice the spell takes is for areaPlan.
func areaChoiceOf(origin *playv1.SpellOrigin, dir *playv1.SpellDirection, g grid.Grid) (areaChoice, error) {
	var out areaChoice
	if origin != nil {
		sq := grid.Square{Col: int(origin.GetCol()), Row: int(origin.GetRow())}
		if !g.Contains(sq) {
			return areaChoice{}, connect.NewError(connect.CodeInvalidArgument, errors.New("the point of origin must be a square of the map"))
		}
		out.origin = &sq
	}
	if dir != nil {
		d := grid.Direction{Dx: int(dir.GetDx()), Dy: int(dir.GetDy())}
		if !d.Valid() {
			return areaChoice{}, connect.NewError(connect.CodeInvalidArgument, errors.New("the direction must be one of the eight: dx and dy from -1 to 1, not both 0"))
		}
		out.dir = &d
	}
	if out.origin != nil && out.dir != nil {
		return areaChoice{}, connect.NewError(connect.CodeInvalidArgument, errors.New("set the point of origin or the direction, not both"))
	}
	return out, nil
}

// areaTarget is a creature inside the area.
type areaTarget struct {
	who playdb.Combatant
	// distanceFt is from where the area starts to the creature's nearest square.
	distanceFt int
	// cp is the cover it has against the point of origin.
	cp coverPair
}

// areaPlan is where an area landed and who is inside, every creature, the ones the
// caster cannot see too. What a viewer is told of it is for the caller to filter.
type areaPlan struct {
	// asked is the square the caster chose, origin the one the area really has; for a
	// direction both are the edge of the caster it leaves from.
	asked, origin grid.Square
	// from is where the area starts: the point, or the caster's space for one centered on it.
	from    grid.Space
	squares []grid.Square
	targets []areaTarget
	corners bool
	// wall is how a wall was laid (Wall of Fire); nil for any other area.
	wall *wall.Spec
	// missingFt is how far the master's point is past the spell's range; 0 within it.
	missingFt int32
}

// areaCoverFn is the cover a target has against an origin: a combatant standing on
// the point of origin. The cast reads it with its transaction (coverOf); the
// preview from what the viewer knows.
type areaCoverFn func(origin, target playdb.Combatant) (coverPair, error)

// areaInput is what the plan is made from.
type areaInput struct {
	v       combatViewer
	terrain grid.Terrain // what the area runs over: the real terrain for a cast
	cs      []playdb.Combatant
	caster  playdb.Combatant
	sp      link.Spell
	choice  areaChoice
	cover   areaCoverFn
	// wall is the wall the caster laid, for a spell that lays one.
	wall *wall.Spec
}

func badArea(msg string) error { return connect.NewError(connect.CodeInvalidArgument, errors.New(msg)) }

// planArea places the area and finds who is inside.
func planArea(in areaInput) (areaPlan, error) {
	placement := zonedef.PlacementOf(in.sp)
	if placement == playv1.AreaPlacement_AREA_PLACEMENT_UNSPECIFIED {
		return areaPlan{}, badArea("this spell has no area to place on the map")
	}
	if !placed(in.caster) {
		return areaPlan{}, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_PLACED, "the caster must be on the map")
	}
	from := spaceOf(coverPool(in.cs, in.v), in.caster)
	plan := areaPlan{asked: from.At, origin: from.At, from: grid.Space{At: from.At}, corners: in.sp.SpreadsAroundCorners, wall: in.wall}
	if err := plan.place(in, placement, from); err != nil {
		return areaPlan{}, err
	}
	if err := plan.findTargets(in, from); err != nil {
		return areaPlan{}, err
	}
	return plan, nil
}

// place sets where the area lands from the caster's choice and its squares, walls taken out: the choice
// must be the one the spell's placement takes.
func (p *areaPlan) place(in areaInput, placement playv1.AreaPlacement, from grid.Space) error {
	area := zonedef.AreaOf(in.sp)
	var raw []grid.Square
	switch placement {
	case playv1.AreaPlacement_AREA_PLACEMENT_POINT:
		if in.choice.origin == nil || in.choice.dir != nil {
			return badArea("this spell is placed at a point: set origin")
		}
		p.asked = *in.choice.origin
		if err := p.settleOrigin(in, from); err != nil {
			return err
		}
		p.from = grid.Space{At: p.origin}
		if in.wall != nil {
			raw = in.wall.Laid(in.terrain, p.origin)
		} else {
			raw = area.FromPoint(p.origin)
		}
	case playv1.AreaPlacement_AREA_PLACEMENT_DIRECTION:
		if in.choice.dir == nil || in.choice.origin != nil {
			return badArea("this spell comes out of the caster: set direction")
		}
		p.origin = in.terrain.OpenEdge(from, *in.choice.dir)
		p.asked, p.from = p.origin, grid.Space{At: p.origin}
		raw = area.FromCaster(p.origin, *in.choice.dir)
	default: // centered on the caster: it spreads from every square of it
		if in.choice.origin != nil || in.choice.dir != nil {
			return badArea("this spell is centered on the caster: set neither origin nor direction")
		}
		p.from = from
		p.squares = in.terrain.OpenAround(area, from, p.corners)
		return nil
	}
	p.squares = in.terrain.OpenArea(p.origin, raw, p.corners)
	return nil
}

// settleOrigin works out the origin of an area placed at a point. A player's point must be within range; the master's past
// it is not refused: the feet missed are kept in missingFt (SPELL_RANGE). The range is measured from the nearest square of
// from, the space the caster holds as the viewer sees it (RN-10); a player's point a wall hides moves to the near side.
func (p *areaPlan) settleOrigin(in areaInput, from grid.Space) error {
	// The point must be within the spell's range, measured to the square they
	// chose, even when a wall hides it (SRD, "Spell Range").
	near := from.Nearest(p.asked)
	if over := int32(grid.RangeFt(near, p.asked)) - placedRangeFt(in.sp); over > 0 { //nolint:gosec // a distance on a grid
		if !in.v.mayGoPast() {
			return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH, "the point is beyond the spell's range",
				func(b *playv1.EncounterBlocked) { b.MissingFt = over })
		}
		if _, limited := reachOf(in.sp); limited { // sight and unlimited ranges are the table's to judge
			p.missingFt = over
		}
	}
	if in.v.master {
		p.origin = p.asked
		return nil
	}
	p.origin = in.terrain.NearSide(near, p.asked) // a point behind a wall comes into being on the near side
	return nil
}

// findTargets lists the creatures with a square in the area, each with its cover from the point of origin.
func (p *areaPlan) findTargets(in areaInput, from grid.Space) error {
	origin := p.originStandIn(in, from)
	for _, o := range in.cs {
		if o.Defeated || !placed(o) {
			continue
		}
		space := spaceOf(in.cs, o)
		cp, inside, err := p.leastCover(in, origin, o, space)
		if err != nil {
			return err
		}
		if !inside {
			continue
		}
		if cp.real.total() {
			// A straight line that crosses a wall means nothing to a spell that spreads
			// around corners: the creature is inside, with no cover of the map's, and only
			// the master's mark counts (SRD does not give a cover for a corner).
			if !p.corners || cp.real.source != playv1.CoverSource_COVER_SOURCE_MAP {
				continue
			}
			cp = markOnly(cp, o)
		}
		p.targets = append(p.targets, areaTarget{who: o, cp: cp, distanceFt: grid.SpaceRangeFt(p.from, space)})
	}
	return nil
}

// originStandIn is the creature that stands for the point of origin when the cover is measured. It is the
// caster when the area starts from the caster's space (neither it nor its mount counts as cover there, and
// the caster has none from itself); a point elsewhere has no one on it, so the caster is a body like any other.
func (p *areaPlan) originStandIn(in areaInput, from grid.Space) playdb.Combatant {
	origin := playdb.Combatant{Kind: in.caster.Kind}
	origin.GridCol, origin.GridRow = squareRef(p.from.At)
	if p.from.Side > 1 { // centered on a big body
		origin.Size = in.caster.Size
		if m := ridingOn(in.cs, in.caster); m != nil {
			origin.Size = m.Size
		}
	}
	if from.Has(p.origin) {
		origin.ID, origin.MountedOnID = in.caster.ID, in.caster.MountedOnID
	}
	return origin
}

// leastCover is the creature's cover from the origin, real and shown each the least over its squares in the area (false: none).
func (p *areaPlan) leastCover(in areaInput, origin, o playdb.Combatant, space grid.Space) (best coverPair, inside bool, err error) {
	for _, sq := range space.Squares() {
		if !slices.Contains(p.squares, sq) {
			continue
		}
		part := o // one square of the body, a stand-in (spaceOf)
		part.EncounterID, part.Size = "", ""
		part.GridCol, part.GridRow = squareRef(sq)
		cp, err := in.cover(origin, part)
		if err != nil {
			return best, false, err
		}
		shown := best.shown
		if !inside || cp.shown.degree < shown.degree {
			shown = cp.shown
		}
		if !inside || cp.real.degree < best.real.degree {
			best = cp
		}
		best.shown, inside = shown, true
	}
	return best, inside, nil
}

// squareRef is the square as a combatant stores it.
func squareRef(sq grid.Square) (col, row *int32) {
	return new(clamp32(sq.Col, 0, math.MaxInt32)), new(clamp32(sq.Row, 0, math.MaxInt32))
}

// markOnly is the cover pair of a creature reached around a corner: no cover of the
// map's, only the master's mark.
func markOnly(cp coverPair, target playdb.Combatant) coverPair {
	mark := coverView{}
	if m := coverToGrid[target.CoverMark]; m > grid.CoverNone {
		mark = coverView{degree: m, source: playv1.CoverSource_COVER_SOURCE_MARK}
	}
	cp.real, cp.shown, cp.restricted, cp.seenBy = mark, mark, false, nil
	return cp
}

// sideOf says which side of the table a combatant is on, for the warning that an
// area hits the caster's allies: the players' (their characters and creatures) or
// the master's.
func sideOf(c playdb.Combatant) bool { return c.Kind != kindNPC }

// coverCounts says the spell's saving throw is one cover helps with: a Dexterity
// save (SRD 5.1, "Cover": +2 or +5 to AC and Dexterity saving throws), and not one of
// the spells that ignore it (Chama Sagrada).
func coverCounts(sp link.Spell) bool { return sp.SaveAbility == "dex" && !sp.IgnoresCover }

// previewTarget is a creature of the plan as the preview tells it.
func previewTarget(t areaTarget, caster playdb.Combatant, counts bool, v combatViewer) *playv1.AreaTarget {
	out := &playv1.AreaTarget{
		CombatantId: t.who.ID, Label: t.who.Label, State: stateOf(t.who),
		Ally: sideOf(t.who) == sideOf(caster), Self: t.who.ID == caster.ID,
		DistanceFt: clamp32(t.distanceFt, 0, math.MaxInt32),
		Hidden:     v.master && t.who.Hidden,
	}
	if counts {
		shown := t.cp.shown
		out.Cover, out.CoverSource = apiwords.CoverDegree(shown.key()), shown.source
		if shown.degree == grid.CoverNone {
			out.CoverSource = playv1.CoverSource_COVER_SOURCE_UNSPECIFIED
		}
	}
	return out
}

// squaresProto lists squares for the API.
func squaresProto(sq []grid.Square) []*playv1.SpellOrigin {
	out := make([]*playv1.SpellOrigin, len(sq))
	for i, s := range sq {
		out[i] = originProto(s)
	}
	return out
}

func originProto(s grid.Square) *playv1.SpellOrigin {
	return &playv1.SpellOrigin{Col: clamp32(s.Col, 0, math.MaxInt32), Row: clamp32(s.Row, 0, math.MaxInt32)}
}

// PreviewSpellArea implements playv1connect.CombatServiceHandler.
func (s *Service) PreviewSpellArea(
	ctx context.Context,
	req *connect.Request[playv1.PreviewSpellAreaRequest],
) (*connect.Response[playv1.PreviewSpellAreaResponse], error) {
	m, err := authz.RequireCampaignMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	encID, err := parseCombatID(req.Msg.GetEncounterId(), "encounter")
	if err != nil {
		return nil, err
	}
	casterID, err := parseCombatID(req.Msg.GetCasterId(), "combatant")
	if err != nil {
		return nil, err
	}
	spellKey := req.Msg.GetSpellKey()
	if spellKey == "" || len(spellKey) > 100 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("spell_key must name one of the caster's spells"))
	}
	_, d, err := s.readEncounter(ctx, m.CampaignID, encID)
	if err != nil {
		return nil, err
	}
	enc := d.enc
	if enc.Status != statusActive {
		return nil, errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_ACTIVE, "the combat is not running")
	}
	v, sight, err := s.viewerWith(ctx, m, enc, d.cs)
	if err != nil {
		return nil, s.dbError(ctx, "work out what the player sees", err)
	}
	caster, err := findCombatant(d.cs, casterID, v)
	if err != nil {
		return nil, err
	}
	if err := v.mayAct(caster); err != nil {
		return nil, err
	}
	if isTheatre(enc) {
		return nil, badArea("a combat without a map has no area to place: the master decides who is inside")
	}
	sp, err := s.previewSpell(ctx, m, req.Msg, caster)
	if err != nil {
		return nil, err
	}
	plan, err := s.previewPlan(ctx, m, req.Msg, enc, d.cs, v, sight, caster, sp)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(previewResponse(plan, sp, caster, v)), nil
}

// previewSpell reads the spell of a preview at the slot the caster would use.
func (s *Service) previewSpell(ctx context.Context, m authz.Membership, msg *playv1.PreviewSpellAreaRequest, caster playdb.Combatant) (link.Spell, error) {
	opts, err := s.optionsOf(ctx, nil, m.CampaignID, caster)
	if err != nil {
		return link.Spell{}, s.dbError(ctx, "work out the turn options", err)
	}
	cast, err := castableOf(opts, msg.GetSpellKey(), msg.GetGrantedBy())
	if err != nil {
		return link.Spell{}, err
	}
	slotLevel, err := s.previewSlotLevel(ctx, msg, caster, cast)
	if err != nil {
		return link.Spell{}, err
	}
	sp, err := s.roster.GrantedCombatSpell(ctx, nil, m.CampaignID, caster.CharacterID, msg.GetSpellKey(), msg.GetGrantedBy(), slotLevel, "")
	if err != nil {
		return link.Spell{}, s.dbError(ctx, "read the spell", err)
	}
	if _, ok := zonedef.OfSpell(sp); ok && msg.GetOrigin() != nil {
		sp.ZoneLaid = true // the preview of a cast that would lay the area as a zone
		sp = zonedef.WithSize(sp, slotLevel)
	}
	return sp, nil
}

// previewSlotLevel is the level a preview reads the spell at: the slot the request names, which must be a free one of the
// caster's, else the cast level of the grant, else the spell's own. A caster whose open READIED window holds the spell previews it at the slot it spent at Ready, and the
// request's slot is not read.
func (s *Service) previewSlotLevel(ctx context.Context, msg *playv1.PreviewSpellAreaRequest, caster playdb.Combatant, cast castable) (int, error) {
	_, row, held, err := heldByWindow(ctx, s.queries, caster.EncounterID, caster.ID, msg.GetSpellKey())
	if err != nil {
		return 0, s.dbError(ctx, "find the readied spell", err)
	}
	if held && msg.GetGrantedBy() == "" { // a preview that names a grant is the grant's, not the held spell's
		return int(row.SlotLevel), nil
	}
	slot, err := slotOf(msg.GetSlot(), cast)
	if err != nil {
		return 0, err
	}
	return cast.levelWith(slot), nil
}

// previewPlan places the area of a preview on the map as the viewer knows it.
func (s *Service) previewPlan(
	ctx context.Context, m authz.Membership, msg *playv1.PreviewSpellAreaRequest, enc playdb.Encounter, cs []playdb.Combatant,
	v combatViewer, sight *fogSight, caster playdb.Combatant, sp link.Spell,
) (areaPlan, error) {
	choice, err := areaChoiceOf(msg.GetOrigin(), msg.GetDirection(), grid.Grid{Columns: int(enc.GridColumns), Rows: int(enc.GridRows)})
	if err != nil {
		return areaPlan{}, err
	}
	wall, err := wallFor(sp, msg.GetWall(), msg.GetOrigin())
	if err != nil {
		return areaPlan{}, err
	}
	terrain, err := s.terrainOf(ctx, nil, m.CampaignID, enc)
	if err != nil {
		return areaPlan{}, s.dbError(ctx, "read the terrain", err)
	}
	known, err := sight.knownTerrain(ctx, nil, v)
	if err != nil {
		return areaPlan{}, s.dbError(ctx, "read the terrain the player knows", err)
	}
	// The player is shown the map as they know it: a wall they have not seen is no
	// edge of an area they are told about (RN-10).
	terrain = planOn(v, terrain, known)
	return planArea(areaInput{
		v: v, terrain: terrain, cs: coverPool(cs, v), caster: caster, sp: sp, choice: choice, wall: wall,
		cover: func(origin, target playdb.Combatant) (coverPair, error) {
			cv := coverAgainst(terrain, origin, target, coverPool(cs, v))
			return coverPair{real: cv, shown: cv}, nil
		},
	})
}

// previewResponse is what the viewer is told of the plan: where it landed and who is inside, leaving
// out a creature they cannot see.
func previewResponse(plan areaPlan, sp link.Spell, caster playdb.Combatant, v combatViewer) *playv1.PreviewSpellAreaResponse {
	counts := coverCounts(sp)
	out := &playv1.PreviewSpellAreaResponse{
		Origin: originProto(plan.origin), Squares: squaresProto(plan.squares), CoverCounts: counts,
		RangeFt: placedRangeFt(sp), Moved: plan.origin != plan.asked,
	}
	if w := plan.wall; w != nil {
		out.BurningSquares, out.LengthFt = squaresProto(w.Burning(plan.origin, plan.squares)), clamp32(w.LengthFt, 0, math.MaxInt32)
	}
	for _, t := range plan.targets {
		if v.sees(t.who) { // a hidden creature, or one in the dark, is not named or counted
			out.Targets = append(out.Targets, previewTarget(t, caster, counts, v))
		}
	}
	return out
}

// areaProto is where a cast's area landed, for the viewer: the master's is the real
// one, a player's the one drawn on the map they know. The cast event keeps only the
// choice, so a retry's answer is drawn again from it. nil for a cast that is not a
// placed area.
func (s *Service) areaProto(ctx context.Context, res combatResult, ev actionEvent, v combatViewer) (*playv1.SpellArea, error) {
	if !ev.Placed {
		return nil, nil
	}
	enc, err := s.queries.GetEncounterInSession(ctx, playdb.GetEncounterInSessionParams{GameSessionID: res.session.ID, ID: res.encounterID})
	if err != nil {
		return nil, s.dbError(ctx, "find the encounter", err)
	}
	cs, err := s.queries.ListCombatants(ctx, enc.ID)
	if err != nil {
		return nil, s.dbError(ctx, "list the combatants", err)
	}
	i := slices.IndexFunc(cs, func(c playdb.Combatant) bool { return c.ID == ev.Actor })
	if i < 0 || !placed(cs[i]) {
		return nil, nil // the caster left the combat meanwhile
	}
	caster := cs[i]
	sp, err := s.areaSpellOf(ctx, res.session.CampaignID, caster, ev)
	if err != nil {
		return nil, s.dbError(ctx, "read the spell", err)
	}
	if _, ok := zonedef.OfSpell(sp); ok && ev.Placed {
		sp.ZoneLaid = true // a placed cast of a spell that keeps its area laid it out as the zone says
		sp = zonedef.WithSize(sp, slotLevelOf(ev))
	}
	terrain, err := s.terrainOf(ctx, nil, res.session.CampaignID, enc)
	if err != nil {
		return nil, s.dbError(ctx, "read the terrain", err)
	}
	if !v.master {
		known, err := s.fogKnown(ctx, res.session.CampaignID, enc, v, cs)
		if err != nil {
			return nil, err
		}
		terrain = planOn(v, terrain, known)
	}
	var choice areaChoice
	switch zonedef.PlacementOf(sp) {
	case playv1.AreaPlacement_AREA_PLACEMENT_DIRECTION:
		d := grid.Direction{Dx: int(ev.Dx), Dy: int(ev.Dy)}
		choice.dir = &d
	case playv1.AreaPlacement_AREA_PLACEMENT_POINT:
		sq := grid.Square{Col: int(ev.AreaCol), Row: int(ev.AreaRow)}
		choice.origin = &sq
	}
	plan, err := planArea(areaInput{
		v: v, terrain: terrain, cs: coverPool(cs, v), caster: caster, sp: sp, choice: choice, wall: ev.Wall,
		cover: func(_, _ playdb.Combatant) (coverPair, error) { return coverPair{}, nil },
	})
	if err != nil {
		return nil, nil //nolint:nilerr // the map changed since: the cast keeps its answer, only without a drawing
	}
	return &playv1.SpellArea{Origin: originProto(plan.origin), Squares: squaresProto(plan.squares)}, nil
}

// areaSpellOf is the spell whose area a cast event placed: the caster's spell, or the spell made from the
// action of a stat block that a creature used (statblock.Spell).
func (s *Service) areaSpellOf(ctx context.Context, campaignID string, caster playdb.Combatant, ev actionEvent) (link.Spell, error) {
	if ev.CreatureAct == nil {
		return s.roster.CombatSpell(ctx, nil, campaignID, caster.CharacterID, ev.Key, slotLevelOf(ev), "")
	}
	content, err := s.roster.RulesContent(ctx, nil, campaignID)
	if err != nil {
		return link.Spell{}, err
	}
	plan, ok := content.MonsterActionPlan(ev.Key)
	if !ok {
		return link.Spell{}, errCombatantNotFound()
	}
	return statblock.Spell(plan), nil
}

// slotLevelOf is the level a cast was made at, for reading the spell again: the slot's, else the cast level
// of the grant it went through, else 0 (a cantrip, or a cast at the spell's own level).
func slotLevelOf(ev actionEvent) int {
	if ev.Slot == nil {
		return int(ev.CastLevel)
	}
	return int(ev.Slot.Level)
}

// fogKnown is the terrain a player knows of a combat's map on a fog map, nil without
// the fog and for the master (planOn then uses what the player may be told).
func (s *Service) fogKnown(ctx context.Context, campaignID string, enc playdb.Encounter, v combatViewer, cs []playdb.Combatant) (*grid.Terrain, error) {
	_, sight, err := s.viewerWith(ctx, authz.Membership{CampaignID: campaignID, UserID: v.userID, Role: authz.RolePlayer}, enc, cs)
	if err != nil {
		return nil, s.dbError(ctx, "work out what the player sees", err)
	}
	known, err := sight.knownTerrain(ctx, nil, v)
	if err != nil {
		return nil, s.dbError(ctx, "read the terrain the player knows", err)
	}
	return known, nil
}

// placementFor is the placement a combat's mode gives a spell: without a grid the
// caster lists who the spell touches, whatever its shape.
func placementFor(sp link.Spell, theatre bool) playv1.AreaPlacement {
	if theatre {
		return playv1.AreaPlacement_AREA_PLACEMENT_UNSPECIFIED
	}
	return zonedef.PlacementOf(sp)
}

func areaShapeProto(sp link.Spell, theatre bool) rulesv1.SpellAreaShape {
	if placementFor(sp, theatre) == playv1.AreaPlacement_AREA_PLACEMENT_UNSPECIFIED {
		return rulesv1.SpellAreaShape_SPELL_AREA_SHAPE_UNSPECIFIED
	}
	return apiwords.Shape(zonedef.AreaOf(sp).Shape)
}

func areaSizeFor(sp link.Spell, theatre bool) int32 {
	if placementFor(sp, theatre) == playv1.AreaPlacement_AREA_PLACEMENT_UNSPECIFIED {
		return 0
	}
	return clamp32(zonedef.AreaOf(sp).SizeFt, 0, math.MaxInt32)
}

func areaWidthFor(sp link.Spell, theatre bool) int32 {
	if placementFor(sp, theatre) == playv1.AreaPlacement_AREA_PLACEMENT_UNSPECIFIED || zonedef.AreaOf(sp).Shape != grid.ShapeLine {
		return 0
	}
	return clamp32(sp.AreaWidthFt, 0, math.MaxInt32)
}

func placedRangeFor(sp link.Spell, theatre bool) int32 {
	if theatre {
		return 0
	}
	return placedRangeFt(sp)
}
