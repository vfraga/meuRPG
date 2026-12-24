package rules

import "testing"

func TestStaysPt(t *testing.T) {
	t.Parallel()
	timed := func(n int, unit string) TableDuration {
		return TableDuration{Kind: DurationTimed, Amount: n, Unit: unit}
	}
	for want, d := range map[string]TableDuration{
		"Fica por até 1 hora.":     timed(1, DurationHour),
		"Fica por até 10 minutos.": timed(10, DurationMinute),
		"Fica por até 2 dias.":     timed(2, DurationDay),
		"Fica por até 1 rodada.":   timed(1, DurationRound),
		"":                         {Kind: DurationInstantaneous},
	} {
		if got := d.StaysPt(); got != want {
			t.Errorf("StaysPt(%+v) = %q, want %q", d, got, want)
		}
	}
}
