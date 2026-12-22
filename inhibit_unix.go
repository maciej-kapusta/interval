//go:build !windows

package main

import (
	"context"
	"io"
	"os/exec"
	"runtime"
	"sync"
)

// Inhibitor keeps the system awake and prevents the screensaver from
// activating while the workout is running.
type Inhibitor struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// StartInhibitor launches available OS sleep/idle inhibitors in the background.
// Call Stop to release the locks when the workout ends or is cancelled.
func StartInhibitor() *Inhibitor {
	ctx, cancel := context.WithCancel(context.Background())
	inh := &Inhibitor{cancel: cancel}

	for _, spec := range inhibitorSpecs(runtime.GOOS, exec.LookPath) {
		cmd := exec.CommandContext(ctx, spec.name, spec.args...)
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		if err := cmd.Start(); err != nil {
			continue
		}
		inh.wg.Add(1)
		go func(c *exec.Cmd) {
			defer inh.wg.Done()
			_ = c.Wait()
		}(cmd)
	}

	return inh
}

// Stop releases all active sleep and screensaver inhibitors.
func (i *Inhibitor) Stop() {
	if i == nil {
		return
	}
	i.cancel()
	i.wg.Wait()
}
