//go:build windows

package main

import (
	"strconv"
	"sync"
	"syscall"
	"unsafe"
)

const (
	settingsWindowClass = "AntiTheftSettingsWindow"

	idUnmuteCheck  = 1001
	idRestoreCheck = 1002
	idVolumeEdit   = 1003
	idOKButton     = 1004
	idCancelButton = 1005

	bsAutoCheckbox = 0x00000003
	bstChecked     = 1

	cwUseDefault = -2147483648

	esNumber = 0x2000

	swShow = 5

	wmClose   = 0x0010
	wmCommand = 0x0111
	wmDestroy = 0x0002

	wsBorder           = 0x00800000
	wsCaption          = 0x00C00000
	wsChild            = 0x40000000
	wsClipChildren     = 0x02000000
	wsClipSiblings     = 0x04000000
	wsDlgFrame         = 0x00400000
	wsGroup            = 0x00020000
	wsMaximizeBox      = 0x00010000
	wsMinimizeBox      = 0x00020000
	wsOverlapped       = 0x00000000
	wsOverlappedWindow = wsOverlapped | wsCaption | wsSysMenu | wsThickFrame | wsMinimizeBox | wsMaximizeBox
	wsSysMenu          = 0x00080000
	wsTabStop          = 0x00010000
	wsThickFrame       = 0x00040000
	wsVisible          = 0x10000000

	wsExAppWindow     = 0x00040000
	wsExClientEdge    = 0x00000200
	wsExWindowEdge    = 0x00000100
	wsExDlgModalFrame = 0x00000001
)

var (
	settingsOnce sync.Once
	settingsMu   sync.Mutex
	settingsOpen bool
	settingsData = map[uintptr]*settingsState{}

	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procSendMessageW     = user32.NewProc("SendMessageW")
	procGetDlgItem       = user32.NewProc("GetDlgItem")
	procSetWindowTextW   = user32.NewProc("SetWindowTextW")
	procGetWindowTextW   = user32.NewProc("GetWindowTextW")
	procSetFocus         = user32.NewProc("SetFocus")
	procIsDialogMessageW = user32.NewProc("IsDialogMessageW")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

type settingsState struct {
	cfg      Config
	result   Config
	accepted bool
	done     chan struct{}

	checkHWND   uintptr
	restoreHWND uintptr
	editHWND    uintptr
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type nativeMsg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	PtX     int32
	PtY     int32
}

func runSettingsDialog(cfg Config) (Config, bool) {
	settingsMu.Lock()
	if settingsOpen {
		settingsMu.Unlock()
		return cfg, false
	}
	settingsOpen = true
	settingsMu.Unlock()
	defer func() {
		settingsMu.Lock()
		settingsOpen = false
		settingsMu.Unlock()
	}()

	registerSettingsClass()

	state := &settingsState{
		cfg:    cfg,
		result: cfg,
		done:   make(chan struct{}),
	}

	instance := getModuleHandle()
	hwnd := createWindowEx(
		wsExAppWindow|wsExWindowEdge,
		settingsWindowClass,
		"防盗窃 软件设置",
		wsOverlappedWindow|wsVisible|wsClipChildren,
		int32(cwUseDefault),
		int32(cwUseDefault),
		430,
		250,
		0,
		0,
		instance,
		0,
	)
	if hwnd == 0 {
		return cfg, false
	}

	settingsMu.Lock()
	settingsData[hwnd] = state
	settingsMu.Unlock()

	state.createControls(hwnd, instance)

	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)
	procSetFocus.Call(state.checkHWND)

	messageLoop(hwnd, state.done)

	settingsMu.Lock()
	delete(settingsData, hwnd)
	settingsMu.Unlock()

	if state.accepted {
		return state.result, true
	}
	return cfg, false
}

func registerSettingsClass() {
	settingsOnce.Do(func() {
		instance := getModuleHandle()
		className := utf16(settingsWindowClass)
		wc := wndClassEx{
			Size:       uint32(unsafe.Sizeof(wndClassEx{})),
			WndProc:    syscall.NewCallback(settingsWndProc),
			Instance:   instance,
			Background: 16,
			ClassName:  className,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
}

func settingsWndProc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmCommand:
		id := int(wparam & 0xffff)
		if id == idOKButton {
			if st := stateForWindow(hwnd); st != nil {
				st.accept(hwnd)
			}
			procDestroyWindow.Call(hwnd)
			return 0
		}
		if id == idCancelButton {
			procDestroyWindow.Call(hwnd)
			return 0
		}
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if st := stateForWindow(hwnd); st != nil {
			select {
			case <-st.done:
			default:
				close(st.done)
			}
		}
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
	return ret
}

func stateForWindow(hwnd uintptr) *settingsState {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return settingsData[hwnd]
}

func (s *settingsState) createControls(hwnd, instance uintptr) {
	createWindowEx(0, "STATIC", "警报时取消静音", wsChild|wsVisible, 24, 24, 180, 24, hwnd, 0, instance, 0)
	s.checkHWND = createWindowEx(0, "BUTTON", "警报时取消静音", wsChild|wsVisible|wsTabStop|wsGroup|bsAutoCheckbox, 220, 20, 160, 28, hwnd, idUnmuteCheck, instance, 0)
	if s.cfg.UnmuteOnAlarm {
		procSendMessageW.Call(s.checkHWND, 0x00F1, bstChecked, 0)
	}

	createWindowEx(0, "STATIC", "停止警报时恢复音量状态", wsChild|wsVisible, 24, 66, 190, 24, hwnd, 0, instance, 0)
	s.restoreHWND = createWindowEx(0, "BUTTON", "停止警报时恢复音量状态", wsChild|wsVisible|wsTabStop|bsAutoCheckbox, 220, 62, 190, 28, hwnd, idRestoreCheck, instance, 0)
	if s.cfg.RestoreAudioOnStop {
		procSendMessageW.Call(s.restoreHWND, 0x00F1, bstChecked, 0)
	}

	createWindowEx(0, "STATIC", "警报音量百分比", wsChild|wsVisible, 24, 108, 180, 24, hwnd, 0, instance, 0)
	s.editHWND = createWindowEx(wsExClientEdge, "EDIT", strconv.Itoa(clamp(s.cfg.AlarmVolume, 0, 100)), wsChild|wsVisible|wsTabStop|wsBorder|esNumber, 220, 104, 80, 28, hwnd, idVolumeEdit, instance, 0)
	createWindowEx(0, "STATIC", "%", wsChild|wsVisible, 310, 108, 30, 24, hwnd, 0, instance, 0)

	createWindowEx(0, "BUTTON", "确定", wsChild|wsVisible|wsTabStop, 210, 164, 80, 32, hwnd, idOKButton, instance, 0)
	createWindowEx(0, "BUTTON", "取消", wsChild|wsVisible|wsTabStop, 304, 164, 80, 32, hwnd, idCancelButton, instance, 0)
}

func (s *settingsState) accept(hwnd uintptr) {
	check, _, _ := procSendMessageW.Call(s.checkHWND, 0x00F0, 0, 0)
	restore, _, _ := procSendMessageW.Call(s.restoreHWND, 0x00F0, 0, 0)
	text := getWindowText(s.editHWND)
	volume, err := strconv.Atoi(text)
	if err != nil {
		volume = s.cfg.AlarmVolume
	}

	s.result.UnmuteOnAlarm = check == bstChecked
	s.result.RestoreAudioOnStop = restore == bstChecked
	s.result.AlarmVolume = clamp(volume, 0, 100)
	s.accepted = true
	_ = hwnd
}

func messageLoop(hwnd uintptr, done <-chan struct{}) {
	var m nativeMsg
	for {
		select {
		case <-done:
			return
		default:
		}

		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		handled, _, _ := procIsDialogMessageW.Call(hwnd, uintptr(unsafe.Pointer(&m)))
		if handled != 0 {
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func createWindowEx(exStyle uint32, className, windowName string, style uint32, x, y, width, height int32, parent uintptr, menuID int, instance uintptr, param uintptr) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(utf16(className))),
		uintptr(unsafe.Pointer(utf16(windowName))),
		uintptr(style),
		uintptr(x),
		uintptr(y),
		uintptr(width),
		uintptr(height),
		parent,
		uintptr(menuID),
		instance,
		param,
	)
	return hwnd
}

func getWindowText(hwnd uintptr) string {
	buf := make([]uint16, 32)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func getModuleHandle() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}
