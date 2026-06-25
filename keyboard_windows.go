//go:build windows

package main

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

var (
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

type KeyboardGuard struct {
	alarm *AlarmController

	mu      sync.Mutex
	enabled bool
	stopCh  chan struct{}

	ignoreUntil atomic.Int64
}

func NewKeyboardGuard(alarm *AlarmController) *KeyboardGuard {
	return &KeyboardGuard{alarm: alarm}
}

func (g *KeyboardGuard) Toggle() {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.enabled {
		g.stopLocked()
		return
	}

	if err := playDing(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	g.alarm.ClearSuppression()
	g.enabled = true
	g.stopCh = make(chan struct{})
	g.ignoreUntil.Store(time.Now().Add(700 * time.Millisecond).UnixNano())
	go g.run(g.stopCh)
}

func (g *KeyboardGuard) Stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopLocked()
}

func (g *KeyboardGuard) stopLocked() {
	if !g.enabled {
		return
	}
	g.enabled = false
	if g.stopCh != nil {
		close(g.stopCh)
		g.stopCh = nil
	}
}

func (g *KeyboardGuard) run(stopCh <-chan struct{}) {
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()

	previous := readKeyboardState()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			current := readKeyboardState()
			for vk, down := range current {
				if down && !previous[vk] {
					g.onKeyDown(uint32(vk))
					break
				}
			}
			previous = current
		}
	}
}

func (g *KeyboardGuard) onKeyDown(vk uint32) {
	if !g.isEnabled() || time.Now().UnixNano() < g.ignoreUntil.Load() {
		return
	}
	if isStopAlarmHotkeyKey(vk) || isKeyboardToggleHotkeyKey(vk) {
		return
	}

	g.alarm.ClearSuppression()
	g.alarm.Trigger("keyboard")
}

func (g *KeyboardGuard) isEnabled() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.enabled
}

func isStopAlarmHotkeyKey(vk uint32) bool {
	return vk == vkF1 && keyDown(0x11) && keyDown(0x12) && keyDown(0x10) && winKeyDown()
}

func isKeyboardToggleHotkeyKey(vk uint32) bool {
	return vk == vkL && keyDown(0x11) && keyDown(0x12) && winKeyDown()
}

func winKeyDown() bool {
	return keyDown(0x5B) || keyDown(0x5C)
}

func keyDown(vk int) bool {
	ret, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return ret&0x8000 != 0
}

func readKeyboardState() map[int]bool {
	state := make(map[int]bool, 247)
	for vk := 8; vk <= 254; vk++ {
		state[vk] = keyDown(vk)
	}
	return state
}
