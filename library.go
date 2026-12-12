// Package fluidsynth loads FluidSynth 2.x and renders MIDI events to stereo PCM without cgo.
package fluidsynth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

var (
	errLibraryClosed  = errors.New("fluidsynth: library is closed")
	errSettingsClosed = errors.New("fluidsynth: settings are closed")
	errSynthClosed    = errors.New("fluidsynth: synth is closed")
)

const fluidFailed = -1

// Library owns the native modules and their synthesizer API. Its zero value is closed.
// A Library must not be copied.
type Library struct {
	mu            sync.Mutex
	synthModule   uintptr
	sndfileModule uintptr
	settingsCount int
	api           bindings
}

// Load opens FluidSynth from path. On Windows it first opens sndfile.dll from the same directory.
// Close the returned Library after closing all Settings and Synth values created from it.
func Load(path string) (*Library, error) {
	if path == "" {
		return nil, errors.New("fluidsynth: empty library path")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("fluidsynth: resolve library path %q: %w", path, err)
	}

	library := new(Library)
	if runtime.GOOS == "windows" {
		library.sndfileModule, err = openLibraryFile(filepath.Join(filepath.Dir(absolute), "sndfile.dll"))
		if err != nil {
			return nil, err
		}
	}

	library.synthModule, err = openLibraryFile(absolute)
	if err != nil {
		return nil, errors.Join(err, library.Close())
	}
	if err := library.api.bind(library.synthModule); err != nil {
		return nil, errors.Join(fmt.Errorf("fluidsynth: bind %q: %w", absolute, err), library.Close())
	}
	return library, nil
}

// Version returns the version reported by the loaded native library.
func (l *Library) Version() (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.synthModule == 0 {
		return "", errLibraryClosed
	}
	return l.api.version(), nil
}

// NewSettings creates settings with FluidSynth defaults and one synthesis core.
func (l *Library) NewSettings() (*Settings, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.synthModule == 0 {
		return nil, errLibraryClosed
	}
	handle := l.api.newSettings()
	if handle == 0 {
		return nil, errors.New("fluidsynth: new_fluid_settings returned NULL")
	}
	settings := &Settings{library: l, handle: handle}
	if err := settings.setInt("synth.cpu-cores", 1); err != nil {
		l.api.deleteSettings(handle)
		return nil, err
	}
	l.settingsCount++
	return settings, nil
}

// Close releases the native modules. It is idempotent and returns an error while any Settings remain open.
func (l *Library) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.settingsCount != 0 {
		return errors.New("fluidsynth: close all settings before closing the library")
	}
	if l.synthModule != 0 {
		if err := closeNative(l.synthModule); err != nil {
			return fmt.Errorf("fluidsynth: close synthesizer library: %w", err)
		}
		l.synthModule = 0
		l.api = bindings{}
	}
	if l.sndfileModule != 0 {
		if err := closeNative(l.sndfileModule); err != nil {
			return fmt.Errorf("fluidsynth: close sndfile.dll: %w", err)
		}
		l.sndfileModule = 0
	}
	return nil
}

func openLibraryFile(path string) (uintptr, error) {
	if _, err := os.Stat(path); err != nil {
		return 0, fmt.Errorf("fluidsynth: open %q: %w", path, err)
	}
	handle, err := openNative(path)
	if err != nil {
		return 0, fmt.Errorf("fluidsynth: open %q: %w", path, err)
	}
	return handle, nil
}

func checkStatus(result int32, function string) error {
	if result == fluidFailed {
		return fmt.Errorf("fluidsynth: %s returned FLUID_FAILED", function)
	}
	return nil
}

func nativeBool(value bool) int32 {
	if value {
		return 1
	}
	return 0
}
