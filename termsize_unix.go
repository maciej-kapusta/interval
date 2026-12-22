//go:build !windows

package main

import (
	"io"
	"os"

	"golang.org/x/sys/unix"
)

func getTerminalSize(out io.Writer) (cols, rows int, ok bool) {
	f, ok := out.(*os.File)
	if !ok {
		return 0, 0, false
	}
	ws, err := unix.IoctlGetWinsize(int(f.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		return 0, 0, false
	}
	return int(ws.Col), int(ws.Row), true
}
