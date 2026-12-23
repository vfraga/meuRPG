package battleplan

import (
	"fmt"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/encounter"
)

// Party is what the measure of an encounter reads of the party: its members and their levels, how many combatants it brings
// to a combat, and the most a combat holds.
type Party struct {
	Members                 []*playv1.EncounterPartyMember
	Levels                  []int
	Fighters, MaxCombatants int
}

var bandOf = map[encounter.Band]playv1.EncounterBand{
	encounter.BandLow:      playv1.EncounterBand_ENCOUNTER_BAND_LOW,
	encounter.BandModerate: playv1.EncounterBand_ENCOUNTER_BAND_MODERATE,
	encounter.BandHigh:     playv1.EncounterBand_ENCOUNTER_BAND_HIGH,
	encounter.BandAbove:    playv1.EncounterBand_ENCOUNTER_BAND_ABOVE_HIGH,
}

// Evaluation measures the entries against the party and writes the answer. base are the
// base names saved with the entries, or nil.
func Evaluation(c *rules.Content, p Party, entries []encounter.Entry, base []string) (*playv1.EncounterEvaluation, error) {
	ev, err := c.EvaluateEncounter(p.Levels, entries)
	if err != nil {
		return nil, fmt.Errorf("measure an encounter: %w", err)
	}
	out := &playv1.EncounterEvaluation{
		Party: p.Members, Budget: &playv1.XpBudget{Low: n32(ev.Budget.Low), Moderate: n32(ev.Budget.Moderate), High: n32(ev.Budget.High)},
		TotalXp: n32(ev.TotalXP), CreatureCount: n32(ev.Creatures), Band: bandOf[ev.Band], OverXp: n32(ev.OverXP),
		MaxCr: ev.MaxCR, LowestLevel: n32(ev.LowestLevel),
	}
	aboveCap := false
	for i, l := range ev.Lines {
		line := &playv1.EncounterLine{Creature: SummaryOf(l.Creature), Count: n32(l.Count), SubtotalXp: n32(l.Subtotal), AboveCap: l.AboveCap}
		if i < len(base) {
			line.Name = base[i]
		}
		out.Lines = append(out.Lines, line)
		aboveCap = aboveCap || l.AboveCap
	}
	if ev.Band == encounter.BandAbove && len(p.Levels) > 0 {
		out.Warnings = append(out.Warnings, playv1.EncounterWarning_ENCOUNTER_WARNING_ABOVE_HIGH)
	}
	if aboveCap {
		out.Warnings = append(out.Warnings, playv1.EncounterWarning_ENCOUNTER_WARNING_ABOVE_CR_CAP)
	}
	if len(p.Levels) == 0 {
		out.Warnings = append(out.Warnings, playv1.EncounterWarning_ENCOUNTER_WARNING_NO_PARTY)
	}
	if ev.Creatures+p.Fighters > p.MaxCombatants {
		out.Warnings = append(out.Warnings, playv1.EncounterWarning_ENCOUNTER_WARNING_TOO_MANY)
	}
	return out, nil
}
