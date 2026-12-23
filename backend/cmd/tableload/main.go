// Command tableload plays a full table against a running stack over the
// public API and prints what each procedure cost the server. It is a tool for
// a person at a machine (`make load-table`): it is not in the production
// image, and CI never runs it.
//
//	-base-url  the API, on this machine only (default http://localhost:8280)
//	-log       the API's log file, one JSON line per request
//	-pid       the API's PID file, to sample its memory
//	-duration  how long the fight lasts (default 30m)
//	-seed      the seed of the table and the fight; the dice are the server's (default 1)
//
// The stack must run the devidp with DEVIDP_EXTRA_USERS of 7 or more.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/fight"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/memory"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/plan"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/report"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/table"
	"github.com/PuraFome/meuRPG/backend/cmd/tableload/internal/wire"
)

const (
	// slots is how many requests the deployed instance takes at once.
	slots          = 50
	sampleEvery    = time.Second
	closeTimeout   = 30 * time.Second
	linesWait      = 3 * time.Second
	linesPollEvery = 200 * time.Millisecond
)

type settings struct {
	baseURL, logFile, pidFile string
	duration                  time.Duration
	seed                      int64
}

func main() {
	s, err := parseSettings(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "tableload:", err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = run(ctx, s, os.Stdout)
	stop() // not deferred: os.Exit below would skip a deferred call
	if err != nil {
		fmt.Fprintln(os.Stderr, "tableload:", err)
		os.Exit(1)
	}
}

func parseSettings(args []string) (settings, error) {
	var s settings
	fs := flag.NewFlagSet("tableload", flag.ContinueOnError)
	fs.StringVar(&s.baseURL, "base-url", "http://localhost:8280", "the API, on this machine: localhost or a loopback IP")
	fs.StringVar(&s.logFile, "log", "", "the API's log file")
	fs.StringVar(&s.pidFile, "pid", "", "the API's PID file")
	fs.DurationVar(&s.duration, "duration", 30*time.Minute, "how long the fight lasts")
	fs.Int64Var(&s.seed, "seed", 1, "the seed of the table, the pauses and the picks; the dice are the server's")
	if err := fs.Parse(args); err != nil {
		return settings{}, err
	}
	if !onThisMachine(s.baseURL) {
		return settings{}, fmt.Errorf("-base-url %q: it must be http or https to localhost or a loopback IP", s.baseURL)
	}
	if s.logFile == "" || s.pidFile == "" {
		return settings{}, errors.New("-log and -pid are required")
	}
	return s, nil
}

// onThisMachine says whether the address is this machine's: the driver signs
// invented people in and writes a whole table.
func onThisMachine(address string) bool {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	if u.Hostname() == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(u.Hostname())
	return err == nil && ip.IsLoopback()
}

// run prepares the table, plays, and writes the report. The report is written
// also when the preparation or the fight fails.
func run(ctx context.Context, s settings, out io.Writer) error {
	logStart, err := size(s.logFile)
	if err != nil {
		return err
	}
	pid, err := memory.PID(s.pidFile)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	api := wire.NewTransport(table.Dialer(slots), slots)
	stopMemory := memory.Watch(ctx, logger, pid, sampleEvery)
	start := time.Now()

	fought, played := play(ctx, s, api)

	took := time.Since(start)
	samples, sampled := stopMemory()
	mem := report.SummarizeMemory(samples)
	if sampled != nil {
		mem.Failed = sampled.Error()
	}
	calls := api.Calls()
	lines, err := readLines(s.logFile, logStart, calls)
	if err != nil {
		return errors.Join(played, err)
	}
	_, err = io.WriteString(out, report.Text(report.Input{
		Seed: s.seed, Took: took, Summary: report.Summarize(calls, lines),
		Memory: mem, Wire: api.Stats(), Fight: fought,
	}))
	return errors.Join(played, err)
}

func play(ctx context.Context, s settings, api *wire.Transport) (report.Fight, error) {
	t, err := table.Prepare(ctx, table.Config{BaseURL: s.baseURL, Plan: plan.New(s.seed), API: api, IDP: table.Dialer(1)})
	var played report.Fight
	if err == nil {
		played, err = fight.Play(ctx, t, s.duration)
	}
	// The session is ended even after an interrupt.
	closing, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeTimeout)
	defer cancel()
	return played, errors.Join(err, t.Close(closing))
}

func size(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// readLines reads the server's lines written since the offset, waiting a
// little for the ones of the last calls: a line is written after its response.
func readLines(path string, offset int64, calls []wire.Call) (map[string]report.Line, error) {
	deadline := time.Now().Add(linesWait)
	for {
		lines, err := readFrom(path, offset)
		if err != nil || complete(lines, calls) || time.Now().After(deadline) {
			return lines, err
		}
		time.Sleep(linesPollEvery)
	}
}

func complete(lines map[string]report.Line, calls []wire.Call) bool {
	for _, c := range calls {
		if _, ok := lines[c.RequestID]; !ok && c.RequestID != "" {
			return false
		}
	}
	return true
}

func readFrom(path string, offset int64) (map[string]report.Line, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}
	return report.ReadLog(f)
}
