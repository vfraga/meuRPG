package report

import (
	"slices"
	"time"
)

// MemoryLimit is the deployed instance's memory, which nothing local enforces.
const MemoryLimit int64 = 1 << 30

// Sample is the API process's resident memory, in bytes, at a time of the run.
type Sample struct {
	At  time.Duration
	RSS int64
}

// Memory is the samples of a run.
type Memory struct {
	Samples      int
	Peak, Median int64
	Over         bool          // a sample passed MemoryLimit
	OverAt       time.Duration // when the first one did
	Failed       string        // why a sample could not be taken
}

// SummarizeMemory returns the peak and the median of the samples.
func SummarizeMemory(samples []Sample) Memory {
	m := Memory{Samples: len(samples)}
	all := make([]int64, 0, len(samples))
	for _, s := range samples {
		all = append(all, s.RSS)
		m.Peak = max(m.Peak, s.RSS)
		if s.RSS > MemoryLimit && !m.Over {
			m.Over, m.OverAt = true, s.At
		}
	}
	slices.Sort(all)
	m.Median = Percentile(all, 50)
	return m
}
