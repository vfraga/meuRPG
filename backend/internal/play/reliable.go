package play

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/platform/dice"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// Reliable Talent (SRD 5.1, Rogue, level 11): whenever the character makes an
// ability check that lets it add the proficiency bonus, a d20 of 9 or lower counts
// as 10. The rule is the server's: it is applied wherever the server rolls or takes
// the d20 of a skill check (a scene's action, a puzzle's hint, the search for traps),
// never to an attack, a saving throw, the initiative or a check with no proficiency
// in it (the roster says so, per check: link.SceneOption.ReliableTalent).

// rollFloor and countedRoll are floors.Floor and floors.Roll, the names play's rows, events and holds keep.
type (
	rollFloor   = floors.Floor
	countedRoll = floors.Roll
)

// checkD20 rolls (or takes, from a physical die) the d20 of an ability check, as d20 does, and counts it by the floor.
// The returned roll's total uses the counted number, the face is what came up.
func (s *Service) checkD20(in rollInput, modifier int, f rollFloor) (face int, roll dice.Result, err error) {
	face, roll, err = s.d20(in, modifier)
	if err != nil {
		return 0, dice.Result{}, err
	}
	if counted := floors.CountedFace(face, f); counted != face {
		roll.Total = counted + modifier
	}
	return face, roll, nil
}

// floorOfCharacter is the floor of a d20 of the kind for a character, from the traits of its sheet.
func (s *Service) floorOfCharacter(ctx context.Context, tx pgx.Tx, campaignID, characterID, kind string, reliable bool) (rollFloor, error) {
	sheet, err := s.roster.CombatSheet(ctx, tx, campaignID, characterID)
	if err != nil {
		return rollFloor{}, fmt.Errorf("read the sheet of the roll: %w", err)
	}
	return floors.For(sheet.Traits, kind, reliable), nil
}

// floorOfCombatant is floorOfCharacter for a combatant: a character's sheet, or a creature's stat block.
func (s *Service) floorOfCombatant(ctx context.Context, tx pgx.Tx, campaignID string, c playdb.Combatant, kind string, reliable bool) (rollFloor, error) {
	sheet, err := s.sheetOf(ctx, tx, campaignID, c)
	if err != nil {
		return rollFloor{}, err
	}
	return floors.For(sheet.Traits, kind, reliable), nil
}

// floorD20 counts the die that counts by the floor: it counts as the floor when it came up lower.
// The total uses that number and the faces stay as they came up.
// Treating each die before the pick and treating the one picked give the same number, so the pick stays the mode's.
func floorD20(r d20Roll, modifier int, f rollFloor) d20Roll {
	r.CountedValue, r.CountedBy = 0, ""
	r.Total = r.Face() + modifier
	if f.Value > r.Face() {
		r.CountedValue, r.CountedBy = f.Value, f.Source
		r.Total = f.Value + modifier
	}
	return r
}

// countedOf is what a roll keeps of its floor.
func countedOf(r d20Roll) countedRoll {
	return countedRoll{CountedAs: clamp32(r.CountedValue, 0, 20), CountedBy: r.CountedBy}
}

// checkKeyOf is the scene check key of a trap search's skill: Perception and
// Investigation have theirs; another skill is its own key.
func checkKeyOf(skill string) string {
	if strings.HasPrefix(skill, "skill:") {
		return skill
	}
	return searchCheckKey[skill]
}
