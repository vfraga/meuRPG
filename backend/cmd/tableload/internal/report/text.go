package report

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/wire"
)

const mib = 1 << 20

// Input is what the report is written from.
type Input struct {
	Seed    int64
	Took    time.Duration
	Summary Summary
	Memory  Memory
	Wire    wire.Stats
	Fight   Fight
}

// Text writes the report.
func Text(in Input) string {
	var b strings.Builder
	calls := 0
	for _, r := range in.Summary.Rows {
		calls += r.Calls
	}
	fmt.Fprintf(&b, "Full table, seed %d: %d calls in %s.\n", in.Seed, calls, in.Took.Round(time.Second))
	b.WriteString("Durations in ms; p50 and p95 by nearest rank; \"-\" where no line says. A client time starts when the call has its slot: the wait for a slot is in no column, it is on the Slots line.\n\n")
	writeFight(&b, in.Fight)
	writeRows(&b, in.Summary.Rows)
	writeRefusals(&b, in.Summary.Refusals)
	writeMemory(&b, in.Memory)
	fmt.Fprintf(&b, "Streams open, peak: %d\n", in.Wire.PeakStreams)
	fmt.Fprintf(&b, "Slots (%d): peak %d (%d streams, %d calls), waits %d (%d given up), waited %s in all, %s at most; all taken for %s in all\n",
		in.Wire.Slots, in.Wire.PeakSlots, in.Wire.PeakSlotStreams, in.Wire.PeakSlots-in.Wire.PeakSlotStreams, in.Wire.Waited, in.Wire.Abandoned,
		in.Wire.TotalWait.Round(time.Millisecond), in.Wire.MaxWait.Round(time.Millisecond), in.Wire.AtLimit.Round(time.Millisecond))
	writeNoLine(&b, in.Summary.NoLine)
	writeBudgets(&b, in)
	return b.String()
}

func writeRows(b *strings.Builder, rows []Row) {
	w := tabwriter.NewWriter(b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "procedure\tcalls\trefused\tserver p50\tp95\tclient p50\tp95\tdb share\tqueries/call\ttx retries")
	for _, r := range rows {
		fmt.Fprintf(w, "%s\t%d\t%d\t%s\t%s\t%.1f\t%.1f\t%s\t%s\t%d\n", r.Procedure, r.Calls, r.Refused,
			number("%.1f", r.ServerP50, r.Joined), number("%.1f", r.ServerP95, r.Joined), r.ClientP50, r.ClientP95,
			number("%.0f%%", 100*r.DBShare, r.HasDB), number("%.1f", r.QueriesPerCall, r.HasDB), r.TxRetries)
	}
	_ = w.Flush() // a strings.Builder takes every write
}

func number(format string, v float64, known bool) string {
	if !known {
		return "-"
	}
	return fmt.Sprintf(format, v)
}

func writeRefusals(b *strings.Builder, refusals map[Refusal]int) {
	b.WriteString("\nRefused or failed, by code and reason:\n")
	if len(refusals) == 0 {
		b.WriteString("  none\n")
	}
	keys := slices.SortedFunc(maps.Keys(refusals), func(x, y Refusal) int {
		return cmp.Or(cmp.Compare(x.Procedure, y.Procedure), cmp.Compare(x.Code, y.Code), cmp.Compare(x.Reason, y.Reason))
	})
	for _, k := range keys {
		fmt.Fprintf(b, "  %s %s %s: %d\n", k.Procedure, k.Code, cmp.Or(k.Reason, "-"), refusals[k])
	}
}

func writeMemory(b *strings.Builder, m Memory) {
	if m.Samples == 0 {
		fmt.Fprintf(b, "\nMemory of the API process: not sampled%s\n", reason(m.Failed))
		return
	}
	fmt.Fprintf(b, "\nMemory of the API process (RSS, %d samples): peak %d MiB, median %d MiB\n", m.Samples, m.Peak/mib, m.Median/mib)
	if m.Failed != "" {
		fmt.Fprintf(b, "Some samples failed%s\n", reason(m.Failed))
	}
}

func reason(failed string) string {
	if failed == "" {
		return ""
	}
	return ": " + failed
}

func writeNoLine(b *strings.Builder, noLine map[string]int) {
	total := 0
	var each []string
	for _, name := range slices.Sorted(maps.Keys(noLine)) {
		total += noLine[name]
		each = append(each, fmt.Sprintf("%s %d", name, noLine[name]))
	}
	fmt.Fprintf(b, "Calls with no log line: %d", total)
	if total > 0 {
		fmt.Fprintf(b, " (%s)", strings.Join(each, ", "))
	}
	b.WriteString("\n")
}
