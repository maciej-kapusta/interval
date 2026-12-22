package main

import (
	"embed"
	"fmt"
)

//go:generate go run ./cmd/gen-sounds

//go:embed assets/*.wav
var soundAssets embed.FS

// Player plays embedded audio cues in-process using the platform audio library
// or falls back to the terminal bell.
type Player struct {
	backend platformBackend
	cues    map[Cue][]byte
}

// NewPlayer loads embedded WAV cues and initializes the in-process audio backend.
func NewPlayer() (*Player, error) {
	p := &Player{
		cues: make(map[Cue][]byte),
	}

	if err := p.loadEmbeddedCues(); err != nil {
		return nil, err
	}

	p.backend = initPlatformBackend()
	return p, nil
}

// Close releases platform audio resources.
func (p *Player) Close() {
	if p == nil || p.backend == nil {
		return
	}
	p.backend.Close()
}

// Play triggers an audio cue. CueDone waits for playback to finish before returning.
func (p *Player) Play(cue Cue) {
	data, ok := p.cues[cue]
	if !ok || p.backend == nil {
		fmt.Print("\a")
		return
	}
	p.backend.Play(cue, data)
}

func (p *Player) loadEmbeddedCues() error {
	files := map[Cue]string{
		CueWork: "assets/work.wav",
		CueRest: "assets/rest.wav",
		CueTick: "assets/tick.wav",
		CueDone: "assets/done.wav",
	}

	for cue, path := range files {
		data, err := soundAssets.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read embedded %s: %w", path, err)
		}
		p.cues[cue] = data
	}
	return nil
}

type platformBackend interface {
	Play(cue Cue, wavData []byte)
	Close()
}
