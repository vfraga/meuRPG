package rules

import "fmt"

// StaysPt is the line that says until when a summoned creature stays ("Fica por até 1 hora."), from its summon's
// duration; "" when the duration is no time.
func (d TableDuration) StaysPt() string {
	units := map[string][2]string{
		DurationRound: {"rodada", "rodadas"}, DurationMinute: {"minuto", "minutos"},
		DurationHour: {"hora", "horas"}, DurationDay: {"dia", "dias"},
	}
	u, ok := units[d.Unit]
	if d.Kind != DurationTimed || d.Amount < 1 || !ok {
		return ""
	}
	if d.Amount == 1 {
		return fmt.Sprintf("Fica por até 1 %s.", u[0])
	}
	return fmt.Sprintf("Fica por até %d %s.", d.Amount, u[1])
}
