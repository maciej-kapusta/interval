package main

import (
	"bytes"
	"context"
	"strings"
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

	t.Run("optional flags use expected defaults", func(t *testing.T) {
		cfg, err := parseArgs([]string{"-rounds", "4", "-work", "20s"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.Rounds != 4 || cfg.Work != 20*time.Second || cfg.Rest != 0 || cfg.Prep != 5*time.Second || cfg.KeepAwake {
			t.Fatalf("unexpected config: %+v", cfg)
		}
	})

	t.Run("keep-awake flag enables inhibitor", func(t *testing.T) {
		cfg, err := parseArgs([]string{"-rounds", "4", "-work", "20s", "-keep-awake"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !cfg.KeepAwake {
			t.Fatal("expected KeepAwake to be true")
		}
	})

	t.Run("prep can be explicitly set to zero", func(t *testing.T) {
		cfg, err := parseArgs([]string{"-rounds", "4", "-work", "20s", "-prep", "0"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.Prep != 0 {
			t.Fatalf("expected prep 0, got %s", cfg.Prep)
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

func TestRendererBigClock(t *testing.T) {
	cfg := Config{Rounds: 2, Work: 30 * time.Second}
	st := State{
		Phase:          PhaseWork,
		Round:          1,
		TotalRounds:    2,
		StepRemaining:  25 * time.Second,
		StepTotal:      30 * time.Second,
		TotalRemaining: 55 * time.Second,
		TotalDuration:  60 * time.Second,
	}

	var bigOut bytes.Buffer
	bigR := NewRenderer(&bigOut, cfg)
	bigR.termSize = func() (int, int, bool) { return 80, 24, true }
	bigR.Render(st)
	if strings.Contains(bigOut.String(), "Time Left:") {
		t.Fatalf("expected big block clock without compact 'Time Left:' line, got:\n%s", bigOut.String())
	}
	if !strings.Contains(bigOut.String(), "█   █") {
		t.Fatalf("expected big block digits for 80x24 terminal, got:\n%s", bigOut.String())
	}

	var smallOut bytes.Buffer
	smallR := NewRenderer(&smallOut, cfg)
	smallR.termSize = func() (int, int, bool) { return 40, 12, true }
	smallR.Render(st)
	if !strings.Contains(smallOut.String(), "Time Left:") {
		t.Fatalf("expected compact 'Time Left:' layout for 40x12 terminal, got:\n%s", smallOut.String())
	}
	if !strings.Contains(smallOut.String(), "00:25") {
		t.Fatalf("expected compact clock 00:25, got:\n%s", smallOut.String())
	}
}

func TestInhibitorSpecs(t *testing.T) {
	foundAll := func(name string) (string, error) { return "/usr/bin/" + name, nil }

	linuxSpecs := inhibitorSpecs("linux", foundAll)
	if len(linuxSpecs) != 2 {
		t.Fatalf("expected 2 linux inhibitors, got %d", len(linuxSpecs))
	}
	if linuxSpecs[0].name != "systemd-inhibit" || linuxSpecs[1].name != "gnome-session-inhibit" {
		t.Fatalf("unexpected linux inhibitors: %+v", linuxSpecs)
	}

	darwinSpecs := inhibitorSpecs("darwin", foundAll)
	if len(darwinSpecs) != 1 || darwinSpecs[0].name != "caffeinate" {
		t.Fatalf("unexpected darwin inhibitors: %+v", darwinSpecs)
	}
}
