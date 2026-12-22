package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// durationFlag parses Go durations ("30s", "1m30s") as well as plain integer
// seconds ("30") and defaults to 0 when omitted.
type durationFlag struct {
	value time.Duration
}

func (d *durationFlag) String() string {
	return d.value.String()
}

func (d *durationFlag) Set(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		d.value = 0
		return nil
	}
	if secs, err := strconv.Atoi(s); err == nil {
		if secs < 0 {
			return fmt.Errorf("duration must be non-negative: %s", s)
		}
		d.value = time.Duration(secs) * time.Second
		return nil
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	if parsed < 0 {
		return fmt.Errorf("duration must be non-negative: %s", s)
	}
	d.value = parsed
	return nil
}

func parseArgs(args []string) (Config, error) {
	fs := flag.NewFlagSet("interval", flag.ContinueOnError)

	var rounds int
	var work, rest, prep durationFlag
	var sound string

	fs.IntVar(&rounds, "rounds", 0, "Number of workout rounds (mandatory, > 0)")
	fs.Var(&work, "work", "Work duration per round, e.g. 30s or 30 (mandatory, > 0)")
	fs.Var(&rest, "rest", "Rest duration between rounds, e.g. 15s or 15 (default 0)")
	fs.Var(&prep, "prep", "Preparation time before workout starts, e.g. 5s or 5 (default 0)")
	fs.StringVar(&sound, "sound", "auto", "Sound mode: auto, beep, bell, or none")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: interval -rounds <n> -work <dur> [-rest <dur>] [-prep <dur>] [-sound <mode>]\n\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if rounds <= 0 {
		return Config{}, errors.New("-rounds is mandatory and must be greater than 0")
	}
	if work.value <= 0 {
		return Config{}, errors.New("-work is mandatory and must be greater than 0")
	}
	switch sound {
	case "auto", "beep", "bell", "none":
	default:
		return Config{}, fmt.Errorf("invalid -sound mode %q (expected auto, beep, bell, or none)", sound)
	}

	return Config{
		Rounds: rounds,
		Work:   work.value,
		Rest:   rest.value,
		Prep:   prep.value,
		Sound:  sound,
	}, nil
}

func main() {
	cfg, err := parseArgs(os.Args[1:])
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintf(os.Stderr, "error: %v\n\n", err)
			fmt.Fprintf(os.Stderr, "Usage: interval -rounds <n> -work <dur> [-rest <dur>] [-prep <dur>] [-sound <mode>]\n")
		}
		os.Exit(2)
	}

	player, err := NewPlayer(cfg.Sound)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer player.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	renderer := NewRenderer(os.Stdout, cfg, player.ModeDescription())
	renderer.Start()
	defer renderer.Stop()

	err = Run(ctx, cfg, renderer.Render, player.Play)
	if errors.Is(err, context.Canceled) {
		fmt.Println("\nWorkout cancelled.")
		os.Exit(130)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nerror: %v\n", err)
		os.Exit(1)
	}
}
