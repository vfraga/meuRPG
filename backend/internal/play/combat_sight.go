package play

import (
	"context"
	"fmt"
	"slices"

	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/sight"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
	"github.com/PuraFome/meuRPG/backend/internal/rules/vision"
)

// eyes is the one place that makes a sight.Look of two combatants, for a reaction window, an opportunity attack and the
// master's warning of one: the hides, the effects, the areas of the combat and its fog (nil without one).
type eyes struct {
	hiding  []playdb.CombatHiding
	states  map[string][]playdb.CombatantState
	zones   []*zone
	theatre bool
	board   grid.Grid
	fog     *fogSight
	all     []playdb.Combatant // the combatants as read with the eyes, for the mount of a rider
}

// eyesOf reads the eyes of a change, once for all the pairs it asks about.
func (s *Service) eyesOf(ctx context.Context, c *combatTx) (e eyes, err error) {
	if c.eyes != nil {
		return *c.eyes, nil
	}
	e, err = readEyes(ctx, c.q, c.enc, c.sight)
	c.eyes = &e // an error ends the change, so a half read one is never asked again
	return e, err
}

// readEyes reads the eyes of a combat with this fog.
func readEyes(ctx context.Context, q *playdb.Queries, enc playdb.Encounter, fog *fogSight) (e eyes, err error) {
	e = eyes{theatre: isTheatre(enc), board: boardOf(enc), fog: fog}
	if e.hiding, err = q.ListHiding(ctx, enc.ID); err != nil {
		return e, fmt.Errorf("list the hides: %w", err)
	}
	if e.all, err = q.ListCombatants(ctx, enc.ID); err != nil {
		return e, fmt.Errorf("list the combatants: %w", err)
	}
	states, err := q.ListCombatantStates(ctx, enc.ID)
	if e.states = statesOf(states); err == nil {
		e.zones, err = readZonesOf(ctx, q, enc.ID)
	}
	return e, err
}

// knows is the half of perceives that is RN-10's and no sense of the observer: a player never learns of an NPC the master
// hides, or whose square the player does not see on the fog.
func (e eyes) knows(obs, subj playdb.Combatant) bool {
	if obs.Kind != kindPlayer || subj.Kind != kindNPC {
		return true
	}
	return !subj.Hidden && (e.fog == nil || obs.UserID == nil || e.fog.seesNPC(*obs.UserID, e.all, subj))
}

// inAir says the subject is in the air, as the combat keeps it: a pair is when its mount is, whatever its rider's own.
func (e eyes) inAir(subj playdb.Combatant) bool {
	if mount := ridingOn(e.all, subj); mount != nil {
		subj = *mount
	}
	return bodyOf(subj).InTheAir()
}

// perceives says whether the observer, with the senses of its sheet, sees the subject now: any square of the one sees any
// of the other, the observer from the squares that look out of its space, at the distance from such a square. No
// sense passes the master's hidden mark against a player, whose player must also see the token (RN-10).
func (e eyes) perceives(obs, subj playdb.Combatant, senses link.Senses) bool {
	if !e.knows(obs, subj) {
		return false
	}
	return e.look(obs, subj, senses).sees()
}

// view is a sight.Look with what the fog map lets those senses see: onMap for an observer that looks out of one square
// (nil without a fog map), from, to and see for one that looks out of several.
type view struct {
	sight.Look
	onMap func(vision.Senses) bool
	from  []grid.Square
	to    grid.Space
	see   func(grid.Space, vision.Senses) bool
}

func (v view) sees() bool {
	if v.from != nil {
		return v.SeesFromAny(v.from, v.to, v.see)
	}
	return v.Sees(v.onMap)
}

func (v view) withoutSight() bool {
	if v.from != nil {
		return v.WithoutSightFromAny(v.from, v.to, v.see)
	}
	return v.WithoutSight(v.onMap)
}

// look is one combatant looking at another.
func (e eyes) look(obs, subj playdb.Combatant, senses link.Senses) view {
	look := sight.Look{
		Senses:    senses,
		Blinded:   slices.Contains(obs.Conditions, "condition:blinded"),
		Deafened:  slices.Contains(obs.Conditions, conditionDeafened) || silencedBy(e.zones, e.board, e.all, obs),
		Invisible: slices.Contains(subj.Conditions, "condition:invisible"),
		Outlined:  hasEffect(e.states, subj.ID, "spell:faerie-fire"),
		Unnoticed: slices.ContainsFunc(e.hiding, func(h playdb.CombatHiding) bool { return h.HiderID == subj.ID && h.ObserverID == obs.ID && !h.Noticed }),
		Airborne:  e.inAir(subj),
	}
	out := view{}
	if placed(obs) && placed(subj) {
		from, to := spreadOf(e.all, obs, true), spreadOf(e.all, subj, obs.UserID == nil)
		dc, dr := grid.Gap(from, to)
		look.DistanceSqFt, look.Measured = vision.DistSqFt(grid.Square{}, grid.Square{Col: dc, Row: dr}), !e.theatre
		if e.fog != nil {
			see := func(sq grid.Space, v vision.Senses) bool { return maplink.CanSeeSpace(e.fog.sight, sq, v, to) }
			if squares := maplink.Looking(e.fog.sight, from); squares != nil {
				out.from, out.to, out.see = squares, to, see
			} else {
				out.onMap = func(v vision.Senses) bool { return see(from, v) }
			}
		}
	}
	out.Look = look
	return out
}

// seesMover is perceives for the mover of an opportunity attack: a mount and its rider are seen when either is.
func (e eyes) seesMover(obs, mover playdb.Combatant, cs []playdb.Combatant, senses link.Senses) bool {
	e.all = append([]playdb.Combatant{mover}, e.all...) // a rider is where the move leaves its mount, in the air or not
	return e.perceives(obs, mover, senses) || slices.ContainsFunc(cs, func(c playdb.Combatant) bool {
		c.GridCol, c.GridRow = mover.GridCol, mover.GridRow // the pair stands on the mover's square
		return samePair(c, mover) && e.perceives(obs, c, senses)
	})
}

// sees says whether the reactor sees the actor now, with the senses of its sheet.
func (s *Service) sees(ctx context.Context, c *combatTx, r, actor playdb.Combatant) (bool, error) {
	e, err := s.eyesOf(ctx, c)
	if err != nil {
		return false, err
	}
	sheet, err := s.sheetOf(ctx, c.tx, c.session.CampaignID, r)
	return err == nil && e.perceives(r, actor, sheet.Senses), err
}

// pair is what the attacker and the target perceive of each other. The hidden mark of the master changes no roll, so
// knows is not asked. A sense only adds to what a creature perceives, so the target's sheet is read only when it does
// not perceive the attacker without one.
func (e eyes) pair(attacker, target playdb.Combatant, senses link.Senses, targetSheet func() (link.Sheet, error)) (sight.Pair, error) {
	out, back := e.look(attacker, target, senses), e.look(target, attacker, link.Senses{})
	seen := sight.Pair{TargetPerceived: out.sees(), AttackerPerceived: back.sees(), AttackerNeedsNoSight: out.withoutSight()}
	if seen.AttackerPerceived {
		return seen, nil
	}
	sheet, err := targetSheet()
	back.Senses = sheet.Senses
	seen.AttackerPerceived = err == nil && back.sees()
	return seen, err
}

// perceiving is the facts of one attack with what its two sides perceive of each other.
func (s *Service) perceiving(ctx context.Context, c *combatTx, f modeFacts, attacker, target playdb.Combatant, senses link.Senses) (modeFacts, error) {
	e, err := s.eyesOf(ctx, c)
	if err != nil {
		return f, err
	}
	f.seen, err = e.pair(attacker, target, senses, func() (link.Sheet, error) {
		return s.bareSheetOf(ctx, c.tx, c.session.CampaignID, target)
	})
	return f, err
}

// pairsOf is perceiving for the targets a combatant's attacks list, over what a read of the combat already has: once for
// each, and nothing when no attack lists a target. The caller checks Err after the lists.
func (s *Service) pairsOf(ctx context.Context, campaignID string, e eyes, who playdb.Combatant, senses link.Senses) *sight.Book[playdb.Combatant, sight.Pair] {
	return sight.NewBook(func(c playdb.Combatant) (sight.Pair, error) {
		return e.pair(who, c, senses, func() (link.Sheet, error) { return s.bareSheetOf(ctx, nil, campaignID, c) })
	})
}
