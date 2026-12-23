package report

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// maxStreams is the streams one instance should hold (docs/performance.md).
const maxStreams = 40

// Fight is what the fight did, as the players of it saw.
type Fight struct {
	Rounds, Turns   int
	Hints, Reopened int // of every tab's stream
	Retried         int
	OutOfTurn       int // refusals the script asked for
	// What the combatants did in their turns, and the hit points the master
	// gave back.
	Attacks, Spells, Dashes, Dodges, HealedHP int
	Unplanned                                 map[string]int
}

func writeFight(b *strings.Builder, f Fight) {
	fmt.Fprintf(b, "Fight: %d rounds, %d turns, %d hints received, %d streams opened again, %d calls retried, %d out of turn on purpose.\n",
		f.Rounds, f.Turns, f.Hints, f.Reopened, f.Retried, f.OutOfTurn)
	fmt.Fprintf(b, "Actions: %d attacks, %d spells, %d dashes, %d dodges; %d hit points brought back.\n",
		f.Attacks, f.Spells, f.Dashes, f.Dodges, f.HealedHP)
	b.WriteString("Unplanned refusals:")
	if len(f.Unplanned) == 0 {
		b.WriteString(" none")
	}
	b.WriteString("\n")
	for _, k := range slices.Sorted(maps.Keys(f.Unplanned)) {
		fmt.Fprintf(b, "  %s: %d\n", k, f.Unplanned[k])
	}
	b.WriteString("\n")
}

// broken is each budget the run passed.
func broken(in Input) []string {
	var out []string
	if in.Memory.Over {
		out = append(out, fmt.Sprintf("memory passed 1 GiB %s into the run (Cloud Run would have stopped the instance)", in.Memory.OverAt.Round(time.Second)))
	}
	if in.Wire.Slots > 0 && in.Wire.PeakSlots >= in.Wire.Slots {
		out = append(out, fmt.Sprintf("all %d request slots were taken", in.Wire.Slots))
	}
	if in.Wire.PeakStreams > maxStreams {
		out = append(out, fmt.Sprintf("%d streams open at once, over %d", in.Wire.PeakStreams, maxStreams))
	}
	limited := 0
	for r, n := range in.Summary.Refusals {
		if code := cmp.Or(r.Code, "-"); code == "resource_exhausted" || code == "http 429" {
			limited += n
		}
	}
	if limited > 0 {
		out = append(out, fmt.Sprintf("%d requests refused by a rate limit or a quota", limited))
	}
	return out
}

func writeBudgets(b *strings.Builder, in Input) {
	b.WriteString("\nBudgets:\n")
	all := broken(in)
	if len(all) == 0 {
		b.WriteString("  none broken\n")
	}
	for _, line := range all {
		fmt.Fprintf(b, "  BROKEN: %s\n", line)
	}
}
