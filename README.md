# anti-theft

This program exists for a slightly embarrassing reason. I often get so deep into vibe coding that I lose track of everything around me, and my dad has a habit of taking my computer away. The important part is that once he takes it, he does not give it back. So I made this program.

[中文说明](README.zh-CN.md)

## Features

It works somewhat like a simple anti-tamper lock. It monitors USB devices and the laptop power adapter. If something is plugged in or unplugged unexpectedly, it turns the system volume up to 100 and starts screaming through the alarm sound.

I also added a keyboard detection mode. As the name suggests, it watches for keyboard presses. Once a key press is detected, it triggers the same loud alarm behavior.

## Requirements

- Windows
- Go 1.26 or newer
- Dependencies listed in `go.mod`

## Build

```powershell
go build -ldflags "-H=windowsgui" -o anti-theft.exe .
```

When running the generated executable, `jb.wav` and `ding.wav` must be in the same working directory as the executable.

## Hotkeys

- `Ctrl + Alt + Shift + Win + F1`: stop the current alarm. If keyboard detection is enabled, this also disables keyboard detection.
- `Ctrl + Alt + Win + L`: toggle keyboard detection. A short ding sound plays when keyboard detection starts.

## Settings

Right-click the tray icon and choose **Software Settings**. You can configure:

- Whether to unmute when the alarm starts.
- The system volume to set during alarm.
- Whether to restore the previous volume and mute state when the alarm stops.

