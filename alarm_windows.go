//go:build windows

package main

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"

	"github.com/faiface/beep"
	"github.com/faiface/beep/speaker"
)

type AlarmController struct {
	mu sync.Mutex

	cfg atomic.Value

	active     bool
	suppressed bool
	stopCh     chan struct{}
	savedAudio *AudioState
}

func NewAlarmController(cfg *Config) *AlarmController {
	c := &AlarmController{}
	c.cfg.Store(*cfg)
	return c
}

func (a *AlarmController) UpdateConfig(cfg *Config) {
	a.cfg.Store(*cfg)
}

func (a *AlarmController) Trigger(reason string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.active || a.suppressed {
		return
	}
	a.active = true
	a.stopCh = make(chan struct{})

	cfg := a.cfg.Load().(Config)
	a.savedAudio = nil
	if cfg.RestoreAudioOnStop {
		state, err := getSystemAudioState()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		} else {
			a.savedAudio = &state
		}
	}

	go a.playLoop(cfg)

	if err := setSystemVolume(cfg.AlarmVolume, cfg.UnmuteOnAlarm); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func (a *AlarmController) playLoop(cfg Config) {
	defer func() {
		a.mu.Lock()
		a.active = false
		a.mu.Unlock()
	}()

	streamer, format, err := openJB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer streamer.Close()

	initSpeakerOnce(format)

	loop := beep.Loop(-1, streamer)
	done := make(chan struct{})
	speaker.Play(beep.Seq(loop))

	select {
	case <-a.stopCh:
		speaker.Clear()
		close(done)
	case <-done:
	}
}

func (a *AlarmController) Stop() {
	a.mu.Lock()

	if a.active {
		close(a.stopCh)
		a.stopCh = nil
	}
	savedAudio := a.savedAudio
	a.savedAudio = nil
	a.suppressed = true
	a.active = false
	a.mu.Unlock()

	if savedAudio != nil {
		if err := restoreSystemAudioState(*savedAudio); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func (a *AlarmController) ClearSuppression() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.suppressed = false
}
