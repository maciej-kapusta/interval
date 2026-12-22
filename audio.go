package main

import (
	"bytes"
	"embed"
	"fmt"
	"os/exec"
)

//go:generate go run ./cmd/gen-sounds

//go:embed assets/*.wav
var soundAssets embed.FS

// Player plays embedded audio cues via a system audio player (piped over stdin,
// no temporary files) or falls back to the terminal bell.
type Player struct {
	cmdName string
	cues    map[Cue][]byte
}

// NewPlayer loads embedded WAV cues and selects an available system audio player,
// falling back to the terminal bell (\a) if none is found.
func NewPlayer() (*Player, error) {
	p := &Player{
		cmdName: findAudioPlayer(),
		cues:    make(map[Cue][]byte),
	}

	if p.cmdName != "" {
		if err := p.loadEmbeddedCues(); err != nil {
			return nil, err
		}
	}

	return p, nil
}

// Close is a no-op since all audio assets are embedded in memory.
func (p *Player) Close() {}

// Play triggers an audio cue. CueDone waits for playback to finish before returning.
func (p *Player) Play(cue Cue) {
	data, ok := p.cues[cue]
	if !ok || p.cmdName == "" {
		fmt.Print("\a")
		return
	}
	if cue == CueDone {
		playBytes(p.cmdName, data)
		return
	}
	go playBytes(p.cmdName, data)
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

func findAudioPlayer() string {
	for _, candidate := range []string{"aplay", "paplay", "pw-play"} {
		if path, err := exec.LookPath(candidate); err == nil && path != "" {
			return candidate
		}
	}
	return ""
}

func playBytes(cmdName string, data []byte) {
	var args []string
	switch cmdName {
	case "aplay":
		args = []string{"-q", "-"}
	case "pw-play":
		args = []string{"-"}
	case "paplay":
		args = nil
	}
	cmd := exec.Command(cmdName, args...)
	cmd.Stdin = bytes.NewReader(data)
	_ = cmd.Run()
}
