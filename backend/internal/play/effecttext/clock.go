package effecttext

import (
	"fmt"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Clock is what the words of an effect's end are made from: the kind of its duration, the rounds left, the
// round it ends in, the turn it is counted to and the caster's name.
type Clock struct {
	Kind        string
	Left, Round int
	// Turn is "o turno de <name>" as the reader may name it.
	Turn string
	// Caster is the caster's label, empty when the reader may not read it.
	Caster string
	// Uncounted says the reader does not read the rounds left.
	Uncounted bool
}

// WildShapeLeft is the time left of a beast form, by its rounds left.
func WildShapeLeft(roundsLeft int) string {
	return TimeLeft(conv.Int32(min(max(roundsLeft*rules.SecondsPerRound, 0), 1<<30)))
}

// TextPT is the clock as a card reads it: "Restam 8 rodadas: acaba no turno de Tavo, na rodada 11.".
func (c Clock) TextPT() string {
	switch c.Kind {
	case rules.EffectDurationRounds:
		if c.Uncounted {
			return fmt.Sprintf("Resta o tempo da magia: acaba no turno de quem a conjurou, na rodada %d.", c.Round)
		}
		return fmt.Sprintf("%s: acaba no %s, na rodada %d.", RoundsLeft(c.Left), strings.TrimPrefix(c.Turn, "o "), c.Round)
	case rules.EffectDurationUntilStartOfTurnOf:
		return fmt.Sprintf("Até o começo d%s, na rodada %d.", c.Turn, c.Round)
	case rules.EffectDurationUntilEndOfTurnOf:
		return fmt.Sprintf("Até o fim d%s, na rodada %d.", c.Turn, c.Round)
	case rules.EffectDurationConcentration:
		if c.Caster != "" {
			return "Dura enquanto " + c.Caster + " se concentrar."
		}
		return "Dura enquanto quem a conjurou se concentrar."
	case rules.EffectDurationLongRest:
		return "Dura até um descanso longo."
	}
	return "Dura até o mestre encerrar."
}

// EndTextPT is the master's line of how an effect ends by itself; anchor is whose turn it is counted to.
func (c Clock) EndTextPT(anchor string) string {
	switch c.Kind {
	case rules.EffectDurationRounds:
		return fmt.Sprintf("%s: acaba no turno de %s, rodada %d.", RoundsLeft(c.Left), anchor, c.Round)
	case rules.EffectDurationUntilStartOfTurnOf:
		return fmt.Sprintf("Até o começo do turno de %s, rodada %d.", anchor, c.Round)
	case rules.EffectDurationUntilEndOfTurnOf:
		return fmt.Sprintf("Até o fim do turno de %s, rodada %d.", anchor, c.Round)
	case rules.EffectDurationConcentration:
		return "Enquanto " + c.Caster + " se concentrar."
	case rules.EffectDurationLongRest:
		return "Até um descanso longo."
	}
	return "Até o mestre encerrar."
}
