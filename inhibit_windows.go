//go:build windows

package main

import (
	"runtime"
	"sync"

	"golang.org/x/sys/windows"
)

const (
	esContinuous      uintptr = 0x80000000
	esSystemRequired  uintptr = 0x00000001
	esDisplayRequired uintptr = 0x00000002
)

var (
	kernel32                = windows.NewLazySystemDLL("kernel32.dll")
	setThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
)

// Inhibitor keeps Windows awake and prevents the screensaver from activating
// while the workout is running.
type Inhibitor struct {
	done chan struct{}
	wg   sync.WaitGroup
}

// StartInhibitor sets the thread execution state on a locked OS thread to
// prevent system sleep and display off/screensaver until Stop is called.
func StartInhibitor() *Inhibitor {
	inh := &Inhibitor{done: make(chan struct{})}
	inh.wg.Add(1)
	go func() {
		defer inh.wg.Done()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		_, _, _ = setThreadExecutionState.Call(esContinuous | esSystemRequired | esDisplayRequired)
		<-inh.done
		_, _, _ = setThreadExecutionState.Call(esContinuous)
	}()
	return inh
}

// Stop clears the Windows thread execution state so normal sleep/screensaver resumes.
func (i *Inhibitor) Stop() {
	if i == nil {
		return
	}
	close(i.done)
	i.wg.Wait()
}
