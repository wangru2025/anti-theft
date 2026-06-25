# Anti-Theft

A Windows tray application that monitors USB device removal, laptop AC power removal, and optional keyboard activity. When a protected event is detected, it raises system volume, unmutes audio if configured, and loops an alarm sound until the stop hotkey is pressed.

[中文说明](README.zh-CN.md)

## Features

- Runs in the system tray without a console window.
- Monitors USB device changes and laptop AC power unplug events.
- Triggers an alarm only when a monitored removal happens while the app is running.
- Plays `jb.wav` in a loop during alarm.
- Stops the current alarm with `Ctrl + Alt + Shift + Win + F1`.
- Toggles keyboard detection with `Ctrl + Alt + Win + L`.
- Optional setting to restore the previous system volume and mute state after stopping an alarm.
- Native Win32 settings window with keyboard navigation.

## Requirements

- Windows
- Go 1.26 or newer
- GitHub dependencies listed in `go.mod`

## Build

```powershell
go build -ldflags "-H=windowsgui" -o anti-theft.exe .
```

The generated executable expects `jb.wav` and `ding.wav` to be in the same working directory when run.

## Hotkeys

- `Ctrl + Alt + Shift + Win + F1`: stop the current alarm and turn off keyboard detection if it is enabled.
- `Ctrl + Alt + Win + L`: toggle keyboard detection. A short ding sound plays when keyboard detection starts.

## Settings

Open the tray icon menu and choose **Software Settings**. Available settings:

- Unmute when alarm starts.
- Alarm target volume.
- Restore volume state when alarm stops.

## Notes

This app is intended for personal device monitoring on Windows. Test the alarm volume in a controlled environment before relying on it.

