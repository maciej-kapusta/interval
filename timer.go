package main

import (
	"context"
	"time"
)

// Phase represents the current stage of the interval workout.
type Phase int

const (
	PhasePrep Phase = iota
	PhaseWork
	PhaseRest
	PhaseDone
)

// String returns the human-readable name of the phase.
func (p Phase) String() string {
	switch p {
	case PhasePrep:
		return "PREPARE"
	case PhaseWork:
		return "WORK"
	case PhaseRest:
		return "REST"
	case PhaseDone:
		return "DONE"
	default:
		return "UNKNOWN"
	}
}

// Cue represents an audio/visual event during the workout.
type Cue int

const (
	CueWork Cue = iota
	CueRest
	CueTick
	CueDone
)

// Config holds the user-provided workout configuration.
type Config struct {
	Rounds    int
	Work      time.Duration
	Rest      time.Duration
	Prep      time.Duration
	KeepAwake bool
}

// Step is a single timed segment in the workout schedule.
type Step struct {
	Phase       Phase
	Round       int
	TotalRounds int
	Duration    time.Duration
}

// State is a snapshot of the running timer for rendering.
type State struct {
	Phase          Phase
	Round          int
	TotalRounds    int
	StepRemaining  time.Duration
	StepTotal      time.Duration
	TotalRemaining time.Duration
	TotalDuration  time.Duration
}

// BuildSchedule expands a Config into an ordered sequence of workout steps.
func BuildSchedule(cfg Config) []Step {
	var steps []Step
	if cfg.Prep > 0 {
		steps = append(steps, Step{
			Phase:       PhasePrep,
			Round:       0,
			TotalRounds: cfg.Rounds,
			Duration:    cfg.Prep,
		})
	}
	for r := 1; r <= cfg.Rounds; r++ {
		if cfg.Work > 0 {
			steps = append(steps, Step{
				Phase:       PhaseWork,
				Round:       r,
				TotalRounds: cfg.Rounds,
				Duration:    cfg.Work,
			})
		}
		if r < cfg.Rounds && cfg.Rest > 0 {
			steps = append(steps, Step{
				Phase:       PhaseRest,
				Round:       r,
				TotalRounds: cfg.Rounds,
				Duration:    cfg.Rest,
			})
		}
	}
	return steps
}

// TotalDuration returns the combined duration of all steps.
func TotalDuration(steps []Step) time.Duration {
	var total time.Duration
	for _, s := range steps {
		total += s.Duration
	}
	return total
}

// Run executes the interval schedule until completion or context cancellation.
func Run(ctx context.Context, cfg Config, onTick func(State), onCue func(Cue)) error {
	steps := BuildSchedule(cfg)
	totalDur := TotalDuration(steps)

	if len(steps) == 0 {
		if onTick != nil {
			onTick(State{
				Phase:       PhaseDone,
				Round:       cfg.Rounds,
				TotalRounds: cfg.Rounds,
			})
		}
		if onCue != nil {
			onCue(CueDone)
		}
		return nil
	}

	var elapsedBeforeStep time.Duration
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for _, step := range steps {
		if onCue != nil {
			switch step.Phase {
			case PhaseWork:
				onCue(CueWork)
			case PhaseRest:
				onCue(CueRest)
			}
		}

		stepStart := time.Now()
		lastWholeSec := int(step.Duration.Seconds()) + 1

		for {
			elapsed := time.Since(stepStart)
			if elapsed >= step.Duration {
				break
			}

			stepRem := step.Duration - elapsed
			totalElapsed := elapsedBeforeStep + elapsed
			totalRem := totalDur - totalElapsed
			if totalRem < 0 {
				totalRem = 0
			}

			wholeSec := int((stepRem + 999*time.Millisecond) / time.Second)
			if wholeSec != lastWholeSec {
				lastWholeSec = wholeSec
				if onCue != nil && wholeSec >= 1 && wholeSec <= 3 {
					onCue(CueTick)
				}
			}

			if onTick != nil {
				onTick(State{
					Phase:          step.Phase,
					Round:          step.Round,
					TotalRounds:    step.TotalRounds,
					StepRemaining:  stepRem,
					StepTotal:      step.Duration,
					TotalRemaining: totalRem,
					TotalDuration:  totalDur,
				})
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
			}
		}

		elapsedBeforeStep += step.Duration
	}

	if onTick != nil {
		onTick(State{
			Phase:          PhaseDone,
			Round:          cfg.Rounds,
			TotalRounds:    cfg.Rounds,
			StepRemaining:  0,
			StepTotal:      0,
			TotalRemaining: 0,
			TotalDuration:  totalDur,
		})
	}
	if onCue != nil {
		onCue(CueDone)
	}
	return nil
}
