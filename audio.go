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
	mode    string
	cmdName string
	cues    map[Cue][]byte
}

// NewPlayer initializes an audio player for the requested sound mode:
// "auto", "beep", "bell", or "none".
func NewPlayer(mode string) (*Player, error) {
	p := &Player{
		mode: mode,
		cues: make(map[Cue][]byte),
	}

	if mode == "none" || mode == "bell" {
		return p, nil
	}

	if err := p.loadEmbeddedCues(); err != nil {
		return nil, err
	}

	if cmd := findAudioPlayer(); cmd != "" {
		p.cmdName = cmd
		p.mode = "beep"
		return p, nil
	}

	if mode == "beep" {
		return nil, fmt.Errorf("no supported audio player found (tried aplay, paplay, pw-play)")
	}

	// "auto" falls back to terminal bell when no system audio player is available.
	p.mode = "bell"
	return p, nil
}

// Close is a no-op since all audio assets are embedded in memory.
func (p *Player) Close() {}

// ModeDescription returns a human-readable description of the active sound backend.
func (p *Player) ModeDescription() string {
	switch p.mode {
	case "none":
		return "muted"
	case "bell":
		return `terminal bell (\a)`
	default:
		return fmt.Sprintf("embedded WAV (%s)", p.cmdName)
	}
}

// Play triggers an audio cue. CueDone waits for playback to finish before returning.
func (p *Player) Play(cue Cue) {
	switch p.mode {
	case "none":
		return
	case "bell":
		fmt.Print("\a")
		return
	default:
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
