//go:build windows

package main

import (
	"io"
	"os"

	"golang.org/x/sys/windows"
)

func getTerminalSize(out io.Writer) (cols, rows int, ok bool) {
	f, ok := out.(*os.File)
	if !ok {
		return 0, 0, false
	}
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(windows.Handle(f.Fd()), &info); err != nil {
		return 0, 0, false
	}
	cols = int(info.Window.Right - info.Window.Left + 1)
	rows = int(info.Window.Bottom - info.Window.Top + 1)
	return cols, rows, true
}
