//go:build !windows

package main

import (
	"bytes"
	"encoding/binary"
	"sync"
	"time"

	"github.com/gen2brain/malgo"
)

type malgoBackend struct {
	ctx    *malgo.AllocatedContext
	device *malgo.Device

	mu     sync.Mutex
	pcm    []byte
	offset int
	doneCh chan struct{}
}

func initPlatformBackend() platformBackend {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil
	}

	cfg := malgo.DefaultDeviceConfig(malgo.Playback)
	cfg.Playback.Format = malgo.FormatS16
	cfg.Playback.Channels = 2
	cfg.SampleRate = 44100

	b := &malgoBackend{ctx: ctx}
	callbacks := malgo.DeviceCallbacks{
		Data: b.onData,
	}

	dev, err := malgo.InitDevice(ctx.Context, cfg, callbacks)
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return nil
	}
	if err := dev.Start(); err != nil {
		dev.Uninit()
		_ = ctx.Uninit()
		ctx.Free()
		return nil
	}

	b.device = dev
	return b
}

func (b *malgoBackend) onData(outputSample, _ []byte, framecount uint32) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.offset >= len(b.pcm) {
		clear(outputSample)
		if b.doneCh != nil {
			close(b.doneCh)
			b.doneCh = nil
		}
		return
	}

	n := copy(outputSample, b.pcm[b.offset:])
	b.offset += n
	if n < len(outputSample) {
		clear(outputSample[n:])
	}
	if b.offset >= len(b.pcm) && b.doneCh != nil {
		close(b.doneCh)
		b.doneCh = nil
	}
}

func (b *malgoBackend) Play(cue Cue, wavData []byte) {
	pcm := extractWAVPCM(wavData)
	if len(pcm) == 0 {
		return
	}

	b.mu.Lock()
	if b.doneCh != nil {
		close(b.doneCh)
	}
	b.pcm = pcm
	b.offset = 0
	var done chan struct{}
	if cue == CueDone {
		done = make(chan struct{})
		b.doneCh = done
	} else {
		b.doneCh = nil
	}
	b.mu.Unlock()

	if done != nil {
		select {
		case <-done:
			// Allow the audio device buffer to drain before exiting.
			time.Sleep(150 * time.Millisecond)
		case <-time.After(2 * time.Second):
		}
	}
}

func (b *malgoBackend) Close() {
	if b.device != nil {
		b.device.Uninit()
	}
	if b.ctx != nil {
		_ = b.ctx.Uninit()
		b.ctx.Free()
	}
}

// extractWAVPCM returns the raw PCM payload from a RIFF/WAVE buffer.
func extractWAVPCM(data []byte) []byte {
	if len(data) < 44 || !bytes.Equal(data[0:4], []byte("RIFF")) || !bytes.Equal(data[8:12], []byte("WAVE")) {
		return nil
	}
	pos := 12
	for pos+8 <= len(data) {
		chunkID := data[pos : pos+4]
		chunkSize := int(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		pos += 8
		if bytes.Equal(chunkID, []byte("data")) {
			end := min(pos+chunkSize, len(data))
			return data[pos:end]
		}
		pos += chunkSize
		if chunkSize%2 == 1 {
			pos++
		}
	}
	return nil
}
