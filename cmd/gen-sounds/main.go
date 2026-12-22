package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/generators"
	"github.com/gopxl/beep/v2/wav"
)

const sampleRate = beep.SampleRate(44100)

type segment struct {
	freq float64
	dur  time.Duration
}

func main() {
	outDir := "assets"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatalf("mkdir %s: %v", outDir, err)
	}

	cues := map[string][]segment{
		"work.wav": {
			{freq: 880, dur: 120 * time.Millisecond},
			{freq: 0, dur: 40 * time.Millisecond},
			{freq: 1046.5, dur: 160 * time.Millisecond},
		},
		"rest.wav": {
			{freq: 523.25, dur: 220 * time.Millisecond},
		},
		"tick.wav": {
			{freq: 660, dur: 65 * time.Millisecond},
		},
		"done.wav": {
			{freq: 523.25, dur: 110 * time.Millisecond},
			{freq: 659.25, dur: 110 * time.Millisecond},
			{freq: 783.99, dur: 110 * time.Millisecond},
			{freq: 1046.5, dur: 260 * time.Millisecond},
		},
	}

	format := beep.Format{
		SampleRate:  sampleRate,
		NumChannels: 2,
		Precision:   2,
	}

	for name, segs := range cues {
		s, err := buildStreamer(segs)
		if err != nil {
			fatalf("build %s: %v", name, err)
		}
		path := filepath.Join(outDir, name)
		f, err := os.Create(path)
		if err != nil {
			fatalf("create %s: %v", path, err)
		}
		if err := wav.Encode(f, s, format); err != nil {
			_ = f.Close()
			fatalf("encode %s: %v", path, err)
		}
		if err := f.Close(); err != nil {
			fatalf("close %s: %v", path, err)
		}
		fmt.Printf("generated %s\n", path)
	}
}

func buildStreamer(segs []segment) (beep.Streamer, error) {
	parts := make([]beep.Streamer, 0, len(segs))
	for _, seg := range segs {
		n := sampleRate.N(seg.dur)
		if seg.freq <= 0 {
			parts = append(parts, generators.Silence(n))
			continue
		}
		tone, err := generators.SineTone(sampleRate, seg.freq)
		if err != nil {
			return nil, err
		}
		parts = append(parts, envelope(beep.Take(n, tone), n))
	}
	return beep.Seq(parts...), nil
}

// envelope applies a short fade-in/fade-out and scales amplitude to avoid clicks.
func envelope(s beep.Streamer, totalSamples int) beep.Streamer {
	const gain = 0.35
	fade := min(totalSamples/10, sampleRate.N(10*time.Millisecond))
	pos := 0
	return beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		n, ok := s.Stream(samples)
		for i := range n {
			env := 1.0
			if fade > 0 {
				if pos < fade {
					env = float64(pos) / float64(fade)
				} else if pos > totalSamples-fade {
					env = float64(totalSamples-pos) / float64(fade)
				}
			}
			samples[i][0] *= gain * env
			samples[i][1] *= gain * env
			pos++
		}
		return n, ok
	})
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
