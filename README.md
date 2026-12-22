# interval

A command-line interval training timer written in Go with live terminal progress visualization and embedded audio cues.

## Features

- Configurable rounds, work duration, rest between rounds, and pre-workout countdown
- Live ANSI terminal UI showing the current phase (`PREPARE`, `WORK`, `REST`, `DONE`), round progress track, `MM:SS` countdown, step progress bar, and total remaining time
- Distinct audio cues for work start, rest start, 3-2-1 countdown ticks, and workout completion, embedded directly into the binary via `//go:embed`

## Build

### Prerequisites

- Go 1.27 or newer
- For WAV audio playback (`-sound auto` / `-sound beep`), one of `aplay`, `paplay`, or `pw-play` on `PATH` (otherwise `auto` falls back to the terminal bell `\a`)

### Build the binary

```bash
go build -o interval .
```

### Regenerate embedded sound assets (optional)

The `.wav` files in `assets/` are pre-generated and tracked in the repository. To regenerate them using `github.com/gopxl/beep/v2` before building:

```bash
go generate ./...
go build -o interval .
```

### Run tests

```bash
go test -v ./...
```

## Usage

```bash
./interval -rounds <n> -work <dur> [-rest <dur>] [-prep <dur>] [-sound <mode>]
```

### Flags

| Flag | Required | Default | Description |
| --- | --- | --- | --- |
| `-rounds` | Yes | — | Number of workout rounds (must be `> 0`) |
| `-work` | Yes | — | Work duration per round, e.g. `30s`, `1m30s`, or `30` (must be `> 0`) |
| `-rest` | No | `0` | Rest duration between rounds (e.g. `15s` or `15`) |
| `-prep` | No | `0` | Preparation time before workout starts (e.g. `5s` or `5`) |
| `-sound` | No | `auto` | Sound mode: `auto`, `beep`, `bell`, or `none` |

### Examples

5 rounds of 30s work, 15s rest, and 5s prep:

```bash
./interval -rounds 5 -work 30s -rest 15s -prep 5s
```

3 rounds of 45s work with no rest or prep, muted:

```bash
./interval -rounds 3 -work 45 -sound none
```
