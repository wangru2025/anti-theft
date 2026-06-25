//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

const (
	modAlt     = 0x0001
	modControl = 0x0002
	modShift   = 0x0004
	modWin     = 0x0008
	vkF1       = 0x70
	vkL        = 0x4C

	hotkeyStopAlarmID = 1
	hotkeyKeyboardID  = 2
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	procRegisterHotKey       = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey     = user32.NewProc("UnregisterHotKey")
	procGetMessageW          = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGetSystemPowerStatus = kernel32.NewProc("GetSystemPowerStatus")
)

type msg struct {
	HWnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	PtX      int32
	PtY      int32
	LPrivate uint32
}

func runHotkeyListener(stop func()) {
	runHotkeyListenerWithKeyboard(stop, func() {})
}

func runHotkeyListenerWithKeyboard(stop, toggleKeyboard func()) {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		ret, _, _ := procRegisterHotKey.Call(0, hotkeyStopAlarmID, modAlt|modControl|modShift|modWin, vkF1)
		if ret == 0 {
			return
		}
		defer procUnregisterHotKey.Call(0, hotkeyStopAlarmID)

		ret, _, _ = procRegisterHotKey.Call(0, hotkeyKeyboardID, modAlt|modControl|modWin, vkL)
		if ret == 0 {
			return
		}
		defer procUnregisterHotKey.Call(0, hotkeyKeyboardID)

		var m msg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if m.Message == 0x0312 && m.WParam == hotkeyStopAlarmID {
				stop()
			} else if m.Message == 0x0312 && m.WParam == hotkeyKeyboardID {
				toggleKeyboard()
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
}
