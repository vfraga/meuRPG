package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// What Silence does (SRD 5.1) to a creature entirely inside its sphere: it is immune to thunder damage, it is
// deafened, and it cannot cast a spell with a verbal component. "Entirely inside" is every square of
// occupiedSquares being in the zone. The zone asks nobody and has no trigger: the three effects are read where they matter, from the
// zones of the combat. The deafened condition is derived, never stored, so it ends with the zone or the step out.

const (
	// silenceImmune is the damage type a creature in Silence is immune to.
	silenceImmune = "damage-type:thunder"
	// conditionDeafened is the condition a creature in Silence has.
	conditionDeafened = "condition:deafened"
)

// occupiedSquares are the squares of the combatant's space that are on the grid: the ones past its edge do not exist.
// cs are for a rider's mount. A combatant that is not on the map has none.
func occupiedSquares(board grid.Grid, cs []playdb.Combatant, c playdb.Combatant) []grid.Square {
	if !placed(c) {
		return nil
	}
	return spaceOf(cs, c).On(board)
}

// boardOf is the grid of the encounter.
func boardOf(enc playdb.Encounter) grid.Grid {
	return grid.Grid{Columns: int(enc.GridColumns), Rows: int(enc.GridRows)}
}

// mountsOf reads the combatants for a rider alone, whose space is its mount's, when some zone of zs asks for it.
func mountsOf(ctx context.Context, q *playdb.Queries, encounterID string, who playdb.Combatant, zs []*zone) ([]playdb.Combatant, error) {
	if who.MountedOnID == nil || len(zs) == 0 {
		return nil, nil
	}
	cs, err := q.ListCombatants(ctx, encounterID)
	if err != nil {
		return nil, fmt.Errorf("list the combatants: %w", err)
	}
	return cs, nil
}

// silencedBy says the combatant is entirely inside a Silence among the zones.
func silencedBy(zs []*zone, board grid.Grid, cs []playdb.Combatant, c playdb.Combatant) bool {
	return slices.ContainsFunc(zs, func(z *zone) bool { return z.def.Silences && z.holds(board, cs, c) })
}

// holds says the creature is inside the zone as the zone asks it (zonedef.Def.Wholly).
func (z *zone) holds(board grid.Grid, cs []playdb.Combatant, c playdb.Combatant) bool {
	sq := occupiedSquares(board, cs, c)
	if !z.def.Wholly {
		return slices.ContainsFunc(sq, z.has)
	}
	return len(sq) > 0 && !slices.ContainsFunc(sq, func(s grid.Square) bool { return !z.has(s) })
}

// silenceImmunity is the immunity to thunder damage that a Silence gives, as a step of the damage.
// The step names no source, so it tells a player nothing of a hidden caster's spell.
func silenceImmunity() combat.Modifier {
	return combat.Modifier{Kind: combat.StepImmunity, DamageTypes: []string{silenceImmune}}
}

// withSilenceDeaf gives each combatant entirely inside a Silence the deafened condition, for the view. The slice
// is a copy where it changes, so nothing stored is touched; a creature already deafened is left as it is.
func withSilenceDeaf(board grid.Grid, cs []playdb.Combatant, zs []*zone) []playdb.Combatant {
	var out []playdb.Combatant
	for i, c := range cs {
		if c.Defeated || !silencedBy(zs, board, cs, c) || slices.Contains(c.Conditions, conditionDeafened) {
			continue
		}
		if out == nil {
			out = append([]playdb.Combatant(nil), cs...)
		}
		out[i].Conditions = append(append([]string(nil), c.Conditions...), conditionDeafened)
	}
	if out == nil {
		return cs
	}
	return out
}

// errMute is the refusal of a spell with a verbal component to a caster who cannot speak where it stands.
// It names no spell, so it tells a player nothing of a hidden caster's Silence.
func errMute() error {
	return connect.NewError(connect.CodeFailedPrecondition, errors.New("the caster cannot speak where it stands: a spell with a verbal component cannot be cast"))
}

// silencing are the zones that are a Silence.
func silencing(zs []*zone) []*zone {
	return slices.DeleteFunc(slices.Clone(zs), func(z *zone) bool { return !z.def.Silences })
}

// mutedIn says the combatant is entirely inside a Silence of the combat. held are the combatants when the caller has
// them, else nil.
func mutedIn(ctx context.Context, q *playdb.Queries, encounterID string, who playdb.Combatant, held []playdb.Combatant) (bool, error) {
	if !placed(who) {
		return false, nil
	}
	zs, err := readZonesOf(ctx, q, encounterID)
	if zs = silencing(zs); err != nil || len(zs) == 0 {
		return false, err
	}
	cs := held
	if cs == nil {
		if cs, err = mountsOf(ctx, q, encounterID, who, zs); err != nil {
			return false, err
		}
	}
	var board grid.Grid
	if spaceOf(cs, who).Side > 1 { // one square is always on the grid
		enc, err := q.GetEncounterByID(ctx, encounterID)
		if err != nil {
			return false, fmt.Errorf("read the encounter: %w", err)
		}
		board = boardOf(enc)
	}
	return silencedBy(zs, board, cs, who), nil
}

// refuseMuted refuses the cast of a spell with a verbal component to a caster entirely inside a Silence.
func refuseMuted(ctx context.Context, c *combatTx, caster playdb.Combatant, held []playdb.Combatant) error {
	muted, err := mutedIn(ctx, c.q, c.enc.ID, caster, held)
	if err != nil {
		return err
	}
	if muted {
		return errMute()
	}
	return nil
}

// checkSilence is the cast's refusal of a spell with a verbal component.
func (f *castFlow) checkSilence(ctx context.Context) error {
	if !f.sp.Verbal {
		return nil
	}
	return refuseMuted(ctx, f.c, f.caster, f.cs)
}
