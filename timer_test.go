package main

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	t.Run("missing rounds fails", func(t *testing.T) {
		if _, err := parseArgs([]string{"-work", "30s"}); err == nil {
			t.Fatal("expected error when -rounds is missing")
		}
	})

	t.Run("zero rounds fails", func(t *testing.T) {
		if _, err := parseArgs([]string{"-rounds", "0", "-work", "30s"}); err == nil {
			t.Fatal("expected error when -rounds is 0")
		}
	})

	t.Run("missing work fails", func(t *testing.T) {
		if _, err := parseArgs([]string{"-rounds", "4"}); err == nil {
			t.Fatal("expected error when -work is missing")
		}
	})

	t.Run("zero work fails", func(t *testing.T) {
		if _, err := parseArgs([]string{"-rounds", "4", "-work", "0"}); err == nil {
			t.Fatal("expected error when -work is 0")
		}
	})

	t.Run("missing optional flags default to zero", func(t *testing.T) {
		cfg, err := parseArgs([]string{"-rounds", "4", "-work", "20s"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.Rounds != 4 || cfg.Work != 20*time.Second || cfg.Rest != 0 || cfg.Prep != 0 {
			t.Fatalf("unexpected config: %+v", cfg)
		}
		if cfg.Sound != "auto" {
			t.Fatalf("expected default sound auto, got %q", cfg.Sound)
		}
	})

	t.Run("supports duration strings and plain seconds", func(t *testing.T) {
		cfg, err := parseArgs([]string{"-rounds", "3", "-work", "45", "-rest", "15s", "-prep", "1m"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.Work != 45*time.Second || cfg.Rest != 15*time.Second || cfg.Prep != time.Minute {
			t.Fatalf("unexpected durations: %+v", cfg)
		}
	})

	t.Run("invalid sound mode fails", func(t *testing.T) {
		if _, err := parseArgs([]string{"-rounds", "2", "-work", "30s", "-sound", "loud"}); err == nil {
			t.Fatal("expected error for invalid -sound")
		}
	})
}

func TestBuildSchedule(t *testing.T) {
	cfg := Config{
		Rounds: 3,
		Work:   30 * time.Second,
		Rest:   10 * time.Second,
		Prep:   5 * time.Second,
	}
	steps := BuildSchedule(cfg)

	want := []Step{
		{Phase: PhasePrep, Round: 0, TotalRounds: 3, Duration: 5 * time.Second},
		{Phase: PhaseWork, Round: 1, TotalRounds: 3, Duration: 30 * time.Second},
		{Phase: PhaseRest, Round: 1, TotalRounds: 3, Duration: 10 * time.Second},
		{Phase: PhaseWork, Round: 2, TotalRounds: 3, Duration: 30 * time.Second},
		{Phase: PhaseRest, Round: 2, TotalRounds: 3, Duration: 10 * time.Second},
		{Phase: PhaseWork, Round: 3, TotalRounds: 3, Duration: 30 * time.Second},
	}

	if len(steps) != len(want) {
		t.Fatalf("got %d steps, want %d", len(steps), len(want))
	}
	for i := range want {
		if steps[i] != want[i] {
			t.Fatalf("step %d: got %+v, want %+v", i, steps[i], want[i])
		}
	}
	if got := TotalDuration(steps); got != 115*time.Second {
		t.Fatalf("total duration: got %s, want 115s", got)
	}
}

func TestEmbeddedSoundAssets(t *testing.T) {
	p := &Player{cues: make(map[Cue][]byte)}
	if err := p.loadEmbeddedCues(); err != nil {
		t.Fatalf("loadEmbeddedCues failed: %v", err)
	}
	for _, cue := range []Cue{CueWork, CueRest, CueTick, CueDone} {
		data, ok := p.cues[cue]
		if !ok {
			t.Fatalf("missing embedded WAV for cue %v", cue)
		}
		if len(data) <= 44 || !bytes.Equal(data[0:4], []byte("RIFF")) || !bytes.Equal(data[8:12], []byte("WAVE")) {
			t.Fatalf("invalid embedded WAV for cue %v (len=%d)", cue, len(data))
		}
	}
}

func TestFormatClock(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, "00:00"},
		{100 * time.Millisecond, "00:01"},
		{5 * time.Second, "00:05"},
		{65 * time.Second, "01:05"},
	}
	for _, tc := range cases {
		if got := formatClock(tc.in); got != tc.want {
			t.Errorf("formatClock(%s) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRunCompletesAndCancels(t *testing.T) {
	cfg := Config{
		Rounds: 2,
		Work:   120 * time.Millisecond,
		Rest:   80 * time.Millisecond,
		Prep:   50 * time.Millisecond,
	}

	var phases []Phase
	var cues []Cue
	err := Run(context.Background(), cfg, func(st State) {
		if len(phases) == 0 || phases[len(phases)-1] != st.Phase {
			phases = append(phases, st.Phase)
		}
	}, func(c Cue) {
		cues = append(cues, c)
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if len(phases) == 0 || phases[len(phases)-1] != PhaseDone {
		t.Fatalf("expected final phase DONE, got %v", phases)
	}
	if len(cues) == 0 || cues[len(cues)-1] != CueDone {
		t.Fatalf("expected final cue CueDone, got %v", cues)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Run(ctx, cfg, nil, nil); err == nil {
		t.Fatal("expected error on cancelled context")
	}
}
