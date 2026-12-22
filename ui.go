package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiDim     = "\033[2m"
	ansiYellow  = "\033[33m"
	ansiGreen   = "\033[32m"
	ansiCyan    = "\033[36m"
	ansiWhite   = "\033[97m"
	ansiClearLn = "\033[K"
	ansiHideCur = "\033[?25l"
	ansiShowCur = "\033[?25h"
)

const (
	minBigCols = 44
	minBigRows = 16
)

// Renderer draws the live workout status in the terminal.
type Renderer struct {
	out        io.Writer
	cfg        Config
	termSize   func() (cols, rows int, ok bool)
	linesDrawn int
}

// NewRenderer creates a terminal UI renderer.
func NewRenderer(out io.Writer, cfg Config) *Renderer {
	return &Renderer{
		out: out,
		cfg: cfg,
		termSize: func() (int, int, bool) {
			f, ok := out.(*os.File)
			if !ok {
				return 0, 0, false
			}
			ws, err := unix.IoctlGetWinsize(int(f.Fd()), unix.TIOCGWINSZ)
			if err != nil {
				return 0, 0, false
			}
			return int(ws.Col), int(ws.Row), true
		},
	}
}

// Start hides the terminal cursor before rendering frames.
func (r *Renderer) Start() {
	fmt.Fprint(r.out, ansiHideCur)
}

// Stop restores the terminal cursor.
func (r *Renderer) Stop() {
	fmt.Fprint(r.out, ansiShowCur)
}

// Render updates the terminal display with the current timer state.
func (r *Renderer) Render(st State) {
	lines := r.buildLines(st)
	var b strings.Builder
	if r.linesDrawn > 0 {
		fmt.Fprintf(&b, "\033[%dA", r.linesDrawn)
	}
	for _, line := range lines {
		b.WriteString("\r")
		b.WriteString(line)
		b.WriteString(ansiClearLn)
		b.WriteByte('\n')
	}
	// Clear any leftover lines if the terminal shrank from big to compact mode.
	for i := len(lines); i < r.linesDrawn; i++ {
		b.WriteString("\r")
		b.WriteString(ansiClearLn)
		b.WriteByte('\n')
	}
	if r.linesDrawn > len(lines) {
		fmt.Fprintf(&b, "\033[%dA", r.linesDrawn-len(lines))
	}
	r.linesDrawn = len(lines)
	fmt.Fprint(r.out, b.String())
}

func (r *Renderer) useBigClock() bool {
	if r.termSize == nil {
		return false
	}
	cols, rows, ok := r.termSize()
	return ok && cols >= minBigCols && rows >= minBigRows
}

func (r *Renderer) buildLines(st State) []string {
	header := fmt.Sprintf(
		"%sInterval Timer%s  %srounds:%d  work:%s  rest:%s  prep:%s%s",
		ansiBold, ansiReset,
		ansiDim, r.cfg.Rounds, formatShortDur(r.cfg.Work), formatShortDur(r.cfg.Rest), formatShortDur(r.cfg.Prep), ansiReset,
	)

	phaseColor := phaseColorCode(st.Phase)
	clock := formatClock(st.StepRemaining)
	big := r.useBigClock()

	var phaseSection []string
	if big {
		phaseSection = append(phaseSection,
			fmt.Sprintf("Phase:  %s%s%s%s", ansiBold, phaseColor, st.Phase, ansiReset),
			"",
		)
		for _, row := range formatBigClock(clock) {
			phaseSection = append(phaseSection, fmt.Sprintf("  %s%s%s%s", ansiBold, phaseColor, row, ansiReset))
		}
	} else {
		phaseSection = append(phaseSection, fmt.Sprintf(
			"Phase:  %s%s%-8s%s   Time Left: %s%s%s",
			ansiBold, phaseColor, st.Phase, ansiReset,
			ansiBold+ansiWhite, clock, ansiReset,
		))
	}

	roundLine := fmt.Sprintf(
		"Round:  %s  (%d/%d)",
		formatRoundTrack(st.Phase, st.Round, st.TotalRounds),
		displayedRound(st.Phase, st.Round),
		st.TotalRounds,
	)

	stepPct := progressFraction(st.StepTotal-st.StepRemaining, st.StepTotal)
	if st.Phase == PhaseDone {
		stepPct = 1.0
	}
	stepBar := fmt.Sprintf(
		"Step:   %s%s%s %3.0f%%",
		phaseColor, formatBar(stepPct, 28), ansiReset, stepPct*100,
	)

	totalPct := progressFraction(st.TotalDuration-st.TotalRemaining, st.TotalDuration)
	if st.Phase == PhaseDone {
		totalPct = 1.0
	}
	totalBar := fmt.Sprintf(
		"Total:  %s %3.0f%%   Remaining: %s",
		formatBar(totalPct, 28), totalPct*100, formatClock(st.TotalRemaining),
	)

	footer := fmt.Sprintf("%sPress Ctrl+C to stop%s", ansiDim, ansiReset)
	if st.Phase == PhaseDone {
		footer = fmt.Sprintf("%s%sWorkout complete!%s", ansiBold, ansiGreen, ansiReset)
	}

	lines := make([]string, 0, 16)
	lines = append(lines, header, "")
	lines = append(lines, phaseSection...)
	lines = append(lines, "", roundLine, stepBar, totalBar, "", footer)
	return lines
}

func phaseColorCode(p Phase) string {
	switch p {
	case PhasePrep:
		return ansiYellow
	case PhaseWork:
		return ansiGreen
	case PhaseRest:
		return ansiCyan
	case PhaseDone:
		return ansiGreen
	default:
		return ansiWhite
	}
}

func displayedRound(p Phase, round int) int {
	if p == PhasePrep {
		return 0
	}
	return round
}

func formatRoundTrack(p Phase, current, total int) string {
	if total <= 0 {
		return "[]"
	}
	var b strings.Builder
	b.WriteByte('[')
	for i := 1; i <= total; i++ {
		if i > 1 {
			b.WriteByte(' ')
		}
		switch {
		case p == PhaseDone || i < current:
			b.WriteString(ansiGreen + "■" + ansiReset)
		case p == PhasePrep:
			b.WriteString(ansiDim + "□" + ansiReset)
		case i == current && p == PhaseWork:
			b.WriteString(ansiBold + ansiGreen + "▶" + ansiReset)
		case i == current && p == PhaseRest:
			b.WriteString(ansiBold + ansiCyan + "⏸" + ansiReset)
		default:
			b.WriteString(ansiDim + "□" + ansiReset)
		}
	}
	b.WriteByte(']')
	return b.String()
}

func formatBar(fraction float64, width int) string {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	filled := int(fraction*float64(width) + 0.5)
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

func progressFraction(done, total time.Duration) float64 {
	if total <= 0 {
		return 1.0
	}
	if done <= 0 {
		return 0.0
	}
	if done >= total {
		return 1.0
	}
	return float64(done) / float64(total)
}

func formatClock(d time.Duration) string {
	if d <= 0 {
		return "00:00"
	}
	// Round up to the nearest second so "10s" starts at 00:10 and hits 00:00 at finish.
	totalSec := int((d + 999*time.Millisecond) / time.Second)
	mins := totalSec / 60
	secs := totalSec % 60
	return fmt.Sprintf("%02d:%02d", mins, secs)
}

func formatShortDur(d time.Duration) string {
	if d == 0 {
		return "0s"
	}
	return d.String()
}

var bigDigits = map[rune][5]string{
	'0': {"█████", "█   █", "█   █", "█   █", "█████"},
	'1': {"  ██ ", "   █ ", "   █ ", "   █ ", " ████"},
	'2': {"█████", "    █", "█████", "█    ", "█████"},
	'3': {"█████", "    █", "█████", "    █", "█████"},
	'4': {"█   █", "█   █", "█████", "    █", "    █"},
	'5': {"█████", "█    ", "█████", "    █", "█████"},
	'6': {"█████", "█    ", "█████", "█   █", "█████"},
	'7': {"█████", "    █", "    █", "    █", "    █"},
	'8': {"█████", "█   █", "█████", "█   █", "█████"},
	'9': {"█████", "█   █", "█████", "    █", "█████"},
	':': {"  ", "██", "  ", "██", "  "},
}

func formatBigClock(clock string) [5]string {
	var rows [5]string
	for i, ch := range clock {
		glyph, ok := bigDigits[ch]
		if !ok {
			continue
		}
		for r := range 5 {
			if i > 0 {
				rows[r] += " "
			}
			rows[r] += glyph[r]
		}
	}
	return rows
}
