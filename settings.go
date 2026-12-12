package fluidsynth

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Settings owns a native settings object. Keep it open until its Synth is closed.
// A Settings must not be copied. Serialize calls involving a Settings and its Synth.
type Settings struct {
	library *Library
	handle  uintptr
	inUse   bool
}

// NewSynth creates a synth using these settings. A Settings can back one open Synth at a time.
func (s *Settings) NewSynth() (*Synth, error) {
	if s.handle == 0 {
		return nil, errSettingsClosed
	}
	if s.inUse {
		return nil, errors.New("fluidsynth: settings already back an open synth")
	}
	handle := s.library.api.newSynth(s.handle)
	if handle == 0 {
		return nil, errors.New("fluidsynth: new_fluid_synth returned NULL")
	}
	s.inUse = true
	return &Synth{settings: s, handle: handle}, nil
}

// SetSampleRate sets the synthesis rate in Hz for the next synth created with these settings.
func (s *Settings) SetSampleRate(hertz float64) error {
	return s.setNum("synth.sample-rate", hertz)
}

// SetPolyphony sets the maximum number of voices.
func (s *Settings) SetPolyphony(voices int32) error {
	return s.setInt("synth.polyphony", voices)
}

// SetGain sets the synth's master gain.
func (s *Settings) SetGain(gain float64) error {
	return s.setNum("synth.gain", gain)
}

// SetReverbEnabled enables or disables the synth's reverb effect.
func (s *Settings) SetReverbEnabled(enabled bool) error {
	return s.setInt("synth.reverb.active", nativeBool(enabled))
}

// SetChorusEnabled enables or disables the synth's chorus effect.
func (s *Settings) SetChorusEnabled(enabled bool) error {
	return s.setInt("synth.chorus.active", nativeBool(enabled))
}

// SetString sets a named FluidSynth string setting, such as synth.midi-bank-select.
func (s *Settings) SetString(name, value string) error {
	if s.handle == 0 {
		return errSettingsClosed
	}
	if strings.ContainsRune(name, 0) || strings.ContainsRune(value, 0) {
		return errors.New("fluidsynth: setting names and values cannot contain NUL")
	}
	return checkStatus(s.library.api.settingsSetString(s.handle, name, value), "set string setting "+name)
}

// Close deletes the settings. It is idempotent and returns an error while the Synth remains open.
func (s *Settings) Close() error {
	if s.handle == 0 {
		return nil
	}
	if s.inUse {
		return errors.New("fluidsynth: close the synth before closing its settings")
	}
	library := s.library
	library.mu.Lock()
	defer library.mu.Unlock()
	library.api.deleteSettings(s.handle)
	s.handle = 0
	library.settingsCount--
	return nil
}

func (s *Settings) setInt(name string, value int32) error {
	if s.handle == 0 {
		return errSettingsClosed
	}
	return checkStatus(s.library.api.settingsSetInt(s.handle, name, value), "set integer setting "+name)
}

func (s *Settings) setNum(name string, value float64) error {
	if s.handle == 0 {
		return errSettingsClosed
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("fluidsynth: %s requires a finite value", name)
	}
	return checkStatus(s.library.api.settingsSetNum(s.handle, name, value), "set numeric setting "+name)
}
