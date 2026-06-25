//go:build windows

package main

import (
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/StackExchange/wmi"
)

type Monitor struct {
	alarm *AlarmController

	stopCh chan struct{}
	once   sync.Once
}

func NewMonitor(alarm *AlarmController) *Monitor {
	return &Monitor{
		alarm:  alarm,
		stopCh: make(chan struct{}),
	}
}

func (m *Monitor) Stop() {
	m.once.Do(func() {
		close(m.stopCh)
	})
}

func (m *Monitor) Run() {
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()

	var usbState usbSnapshot
	var powerState bool
	var powerInitialized bool
	var usbTimer *time.Timer
	var powerTimer *time.Timer
	var usbTimerMu sync.Mutex
	var powerTimerMu sync.Mutex

	checkUSB := func() {
		current, err := getUsbSnapshot()
		if err != nil {
			return
		}

		if len(usbState.present) > 0 && !current.same(usbState) {
			baseline := usbState
			usbTimerMu.Lock()
			if usbTimer != nil {
				usbTimer.Stop()
			}
			usbTimer = time.AfterFunc(time.Second, func() {
				cur, err := getUsbSnapshot()
				if err != nil {
					return
				}
				if !cur.same(baseline) {
					m.alarm.Trigger("usb")
				}
			})
			usbTimerMu.Unlock()
		}

		if current.same(usbState) {
			m.alarm.ClearSuppression()
		}

		usbState = current
	}

	checkPower := func() {
		unplugged, err := getACUnplugged()
		if err != nil {
			return
		}

		if !powerInitialized {
			powerState = unplugged
			powerInitialized = true
			return
		}

		if powerState == false && unplugged {
			powerTimerMu.Lock()
			if powerTimer != nil {
				powerTimer.Stop()
			}
			powerTimer = time.AfterFunc(time.Second, func() {
				cur, err := getACUnplugged()
				if err != nil {
					return
				}
				if cur {
					m.alarm.Trigger("power")
				}
			})
			powerTimerMu.Unlock()
		}
		if !unplugged {
			m.alarm.ClearSuppression()
		}
		powerState = unplugged
	}

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			checkUSB()
			checkPower()
		}
	}
}

type usbSnapshot struct {
	present map[string]struct{}
}

func (s usbSnapshot) same(other usbSnapshot) bool {
	if len(s.present) != len(other.present) {
		return false
	}
	for k := range s.present {
		if _, ok := other.present[k]; !ok {
			return false
		}
	}
	return true
}

func getUsbSnapshot() (usbSnapshot, error) {
	type item struct {
		PNPDeviceID string
		Name        string
	}
	var rows []item
	query := "SELECT PNPDeviceID, Name FROM Win32_PnPEntity WHERE PNPDeviceID LIKE 'USB%'"
	if err := wmi.Query(query, &rows); err != nil {
		return usbSnapshot{}, err
	}
	out := usbSnapshot{present: make(map[string]struct{}, len(rows))}
	for _, row := range rows {
		id := strings.TrimSpace(row.PNPDeviceID)
		if id == "" {
			id = strings.TrimSpace(row.Name)
		}
		if id != "" {
			out.present[id] = struct{}{}
		}
	}
	return out, nil
}

func getACUnplugged() (bool, error) {
	type systemPowerStatus struct {
		ACLineStatus        byte
		BatteryFlag         byte
		BatteryLifePercent  byte
		SystemStatusFlag    byte
		BatteryLifeTime     uint32
		BatteryFullLifeTime uint32
	}
	var status systemPowerStatus
	r1, _, err := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&status)))
	if r1 == 0 {
		return false, err
	}
	return status.ACLineStatus == 0, nil
}
