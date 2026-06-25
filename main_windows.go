//go:build windows

package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/getlantern/systray"
)

func main() {
	runtime.GOMAXPROCS(1)

	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	app := newApp(cfg)
	runHotkeyListenerWithKeyboard(app.stopAlarmHotkey, app.toggleKeyboardHotkey)
	systray.Run(app.onReady, app.onExit)
}

type app struct {
	cfgMu sync.Mutex
	cfg   *Config

	alarm *AlarmController
	mon   *Monitor
	kbd   *KeyboardGuard
}

func newApp(cfg *Config) *app {
	a := &app{
		cfg:   cfg,
		alarm: NewAlarmController(cfg),
	}
	a.kbd = NewKeyboardGuard(a.alarm)
	return a
}

func (a *app) onReady() {
	systray.SetTitle("防盗窃")
	systray.SetTooltip("防盗窃后台监控")
	systray.SetIcon(makeTrayIcon())

	mSettings := systray.AddMenuItem("软件设置", "打开设置")
	mQuit := systray.AddMenuItem("退出软件", "退出程序")

	a.mon = NewMonitor(a.alarm)
	go a.mon.Run()

	go func() {
		for {
			select {
			case <-mSettings.ClickedCh:
				go a.openSettings()
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func (a *app) onExit() {
	if a.mon != nil {
		a.mon.Stop()
	}
	if a.kbd != nil {
		a.kbd.Stop()
	}
	a.alarm.Stop()
}

func (a *app) openSettings() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cfgCopy := a.getConfig()
	updated, ok := runSettingsDialog(cfgCopy)
	if !ok {
		return
	}

	a.setConfig(updated)
	if err := saveConfig(&updated); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	a.alarm.UpdateConfig(&updated)
}

func (a *app) getConfig() Config {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	return *a.cfg
}

func (a *app) setConfig(cfg Config) {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	c := cfg
	a.cfg = &c
}

func (a *app) stopAlarmHotkey() {
	if a.kbd != nil {
		a.kbd.Stop()
	}
	a.alarm.Stop()
}

func (a *app) toggleKeyboardHotkey() {
	a.kbd.Toggle()
}

func makeTrayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{R: 28, G: 28, B: 28, A: 255}}, image.Point{}, draw.Src)
	for y := 3; y < 13; y++ {
		for x := 6; x < 10; x++ {
			img.Set(x, y, color.RGBA{R: 233, G: 79, B: 55, A: 255})
		}
	}
	for y := 8; y < 13; y++ {
		for x := 5; x < 11; x++ {
			if x == 5 || x == 10 || y == 12 {
				img.Set(x, y, color.RGBA{R: 250, G: 210, B: 90, A: 255})
			}
		}
	}
	img.Set(7, 2, color.White)
	img.Set(8, 2, color.White)
	img.Set(7, 3, color.White)
	img.Set(8, 3, color.White)

	var buf []byte
	w := &byteSliceWriter{buf: &buf}
	_ = png.Encode(w, img)
	return buf
}

type byteSliceWriter struct {
	buf *[]byte
}

func (w *byteSliceWriter) Write(p []byte) (int, error) {
	*w.buf = append(*w.buf, p...)
	return len(p), nil
}

func appConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "anti-theft", "config.json"), nil
}
