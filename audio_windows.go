//go:build windows

package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
	"github.com/go-ole/go-ole"
	"github.com/moutend/go-wca/pkg/wca"
)

var speakerOnce sync.Once

type AudioState struct {
	Volume int
	Muted  bool
}

func initSpeakerOnce(format beep.Format) {
	speakerOnce.Do(func() {
		speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
	})
}

func openJB() (beep.StreamSeekCloser, beep.Format, error) {
	return openWAV("jb.wav")
}

func openDing() (beep.StreamSeekCloser, beep.Format, error) {
	return openWAV("ding.wav")
}

func openWAV(name string) (beep.StreamSeekCloser, beep.Format, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, beep.Format{}, err
	}
	streamer, format, err := wav.Decode(f)
	if err != nil {
		_ = f.Close()
		return nil, beep.Format{}, err
	}
	return streamer, format, nil
}

func playDing() error {
	streamer, format, err := openDing()
	if err != nil {
		return err
	}

	initSpeakerOnce(format)
	done := make(chan struct{})
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		streamer.Close()
		close(done)
	})))

	select {
	case <-done:
		return nil
	case <-time.After(2 * time.Second):
		return fmt.Errorf("ding playback timed out")
	}
}

func setSystemVolume(level int, unmute bool) error {
	level = clamp(level, 0, 100)

	volume, cleanup, err := defaultAudioEndpointVolume()
	if err != nil {
		return err
	}
	defer cleanup()

	scalar := float32(level) / 100.0
	if err := volume.SetMasterVolumeLevelScalar(scalar, nil); err != nil {
		return err
	}
	if unmute {
		if err := volume.SetMute(false, nil); err != nil {
			return err
		}
	}
	return nil
}

func getSystemAudioState() (AudioState, error) {
	volume, cleanup, err := defaultAudioEndpointVolume()
	if err != nil {
		return AudioState{}, err
	}
	defer cleanup()

	var scalar float32
	if err := volume.GetMasterVolumeLevelScalar(&scalar); err != nil {
		return AudioState{}, err
	}

	var muted bool
	if err := volume.GetMute(&muted); err != nil {
		return AudioState{}, err
	}

	return AudioState{
		Volume: clamp(int(scalar*100+0.5), 0, 100),
		Muted:  muted,
	}, nil
}

func restoreSystemAudioState(state AudioState) error {
	volume, cleanup, err := defaultAudioEndpointVolume()
	if err != nil {
		return err
	}
	defer cleanup()

	scalar := float32(clamp(state.Volume, 0, 100)) / 100.0
	if err := volume.SetMasterVolumeLevelScalar(scalar, nil); err != nil {
		return err
	}
	return volume.SetMute(state.Muted, nil)
}

func defaultAudioEndpointVolume() (*wca.IAudioEndpointVolume, func(), error) {
	if err := ole.CoInitialize(0); err != nil {
		return nil, func() {}, err
	}
	cleanup := func() {
		ole.CoUninitialize()
	}

	var enumerator *wca.IMMDeviceEnumerator
	if err := wca.CoCreateInstance(
		wca.CLSID_MMDeviceEnumerator,
		0,
		wca.CLSCTX_ALL,
		wca.IID_IMMDeviceEnumerator,
		&enumerator,
	); err != nil {
		cleanup()
		return nil, func() {}, err
	}
	cleanup = chainCleanup(cleanup, func() { enumerator.Release() })

	var device *wca.IMMDevice
	if err := enumerator.GetDefaultAudioEndpoint(uint32(wca.ERender), uint32(wca.EMultimedia), &device); err != nil {
		cleanup()
		return nil, func() {}, err
	}
	cleanup = chainCleanup(cleanup, func() { device.Release() })

	var volume *wca.IAudioEndpointVolume
	if err := device.Activate(wca.IID_IAudioEndpointVolume, wca.CLSCTX_ALL, nil, &volume); err != nil {
		cleanup()
		return nil, func() {}, err
	}
	cleanup = chainCleanup(cleanup, func() { volume.Release() })

	return volume, cleanup, nil
}

func chainCleanup(first, second func()) func() {
	return func() {
		second()
		first()
	}
}
