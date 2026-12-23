// Package memory samples the resident memory of the API process.
package memory

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/report"
	"github.com/PuraFome/meuRPG/backend/internal/platform/safego"
)

// PID reads a process id from a pid file.
func PID(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

// Watch samples the process every interval until the returned function is
// called, which returns the samples and, when a sample failed, the last reason.
func Watch(ctx context.Context, logger *slog.Logger, pid int, interval time.Duration) func() ([]report.Sample, error) {
	ctx, cancel := context.WithCancel(ctx)
	type result struct {
		samples []report.Sample
		err     error
	}
	done := make(chan result, 1)
	safego.Go(logger, "sample the API's memory", func() {
		var got result
		start := time.Now()
		tick := time.NewTicker(interval)
		defer tick.Stop()
		for {
			switch rss, err := RSS(ctx, pid); {
			case err == nil:
				got.samples = append(got.samples, report.Sample{At: time.Since(start), RSS: rss})
			case ctx.Err() == nil:
				got.err = err
			}
			select {
			case <-ctx.Done():
				done <- got
				return
			case <-tick.C:
			}
		}
	}, func() { done <- result{err: errors.New("the sampler panicked")} })
	return func() ([]report.Sample, error) {
		cancel()
		got := <-done
		return got.samples, got.err
	}
}

// kib is the unit `ps` counts resident memory in.
const kib = 1024

// RSS returns the resident memory of a process in bytes, as `ps` reports it.
func RSS(ctx context.Context, pid int) (int64, error) {
	// Every process is listed, so that no argument comes from outside.
	out, err := exec.CommandContext(ctx, "ps", "-A", "-o", "pid=,rss=").Output()
	if err != nil {
		return 0, fmt.Errorf("ps: %w", err)
	}
	want := strconv.Itoa(pid)
	for line := range strings.Lines(string(out)) {
		if f := strings.Fields(line); len(f) == 2 && f[0] == want {
			n, err := strconv.ParseInt(f[1], 10, 64)
			return n * kib, err
		}
	}
	return 0, fmt.Errorf("ps lists no process %d", pid)
}
