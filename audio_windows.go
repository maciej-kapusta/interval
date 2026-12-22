//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	sndSync   uintptr = 0x0000
	sndAsync  uintptr = 0x0001
	sndMemory uintptr = 0x0004
)

var (
	winmm      = windows.NewLazySystemDLL("winmm.dll")
	playSoundW = winmm.NewProc("PlaySoundW")
)

type winmmBackend struct{}

func initPlatformBackend() platformBackend {
	return &winmmBackend{}
}

func (b *winmmBackend) Play(cue Cue, wavData []byte) {
	if len(wavData) == 0 {
		return
	}
	flags := sndMemory | sndAsync
	if cue == CueDone {
		flags = sndMemory | sndSync
	}
	_, _, _ = playSoundW.Call(
		uintptr(unsafe.Pointer(&wavData[0])),
		0,
		flags,
	)
}

func (b *winmmBackend) Close() {}
