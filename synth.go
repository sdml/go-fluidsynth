package fluidsynth

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unsafe"
)

// SoundFontID identifies a loaded SoundFont in the synth that loaded it.
type SoundFontID int32

// Synth owns a native synthesizer. MIDI channels are zero-based, so MIDI channel 10 is 9.
// A Synth must not be copied. Serialize calls involving a Synth and its Settings.
type Synth struct {
	settings *Settings
	handle   uintptr
	render   renderCall
}

// Close deletes the synth and releases its SoundFonts. It is idempotent.
func (s *Synth) Close() error {
	if s.handle != 0 {
		s.api().deleteSynth(s.handle)
		s.handle = 0
		s.settings.inUse = false
	}
	return nil
}

// LoadSoundFont loads an SF2 or SF3 file. If resetPresets is true, it reselects presets on all channels.
func (s *Synth) LoadSoundFont(path string, resetPresets bool) (SoundFontID, error) {
	if s.handle == 0 {
		return 0, errSynthClosed
	}
	if path == "" || strings.ContainsRune(path, 0) {
		return 0, errors.New("fluidsynth: SoundFont path must be nonempty and contain no NUL")
	}
	id := s.api().sfLoad(s.handle, path, nativeBool(resetPresets))
	if id == fluidFailed {
		return 0, fmt.Errorf("fluidsynth: fluid_synth_sfload returned FLUID_FAILED for %q", path)
	}
	return SoundFontID(id), nil
}

// UnloadSoundFont unloads a SoundFont. If resetPresets is true, it reselects presets on all channels.
func (s *Synth) UnloadSoundFont(id SoundFontID, resetPresets bool) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().sfUnload(s.handle, int32(id), nativeBool(resetPresets)), "fluid_synth_sfunload")
}

// NoteOn starts a note on a zero-based MIDI channel. A velocity of zero releases the note.
func (s *Synth) NoteOn(channel, key, velocity int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().noteOn(s.handle, channel, key, velocity), "fluid_synth_noteon")
}

// NoteOff releases a note on a zero-based MIDI channel.
func (s *Synth) NoteOff(channel, key int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().noteOff(s.handle, channel, key), "fluid_synth_noteoff")
}

// ProgramChange selects a program in the channel's current bank.
func (s *Synth) ProgramChange(channel, program int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().programChange(s.handle, channel, program), "fluid_synth_program_change")
}

// BankSelect sets the bank used by the channel's next program change.
func (s *Synth) BankSelect(channel, bank int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().bankSelect(s.handle, channel, bank), "fluid_synth_bank_select")
}

// ControlChange sets a MIDI controller on a channel.
func (s *Synth) ControlChange(channel, controller, value int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().cc(s.handle, channel, controller, value), "fluid_synth_cc")
}

// PitchBend sets the channel's 14-bit pitch wheel. The center value is 8192.
func (s *Synth) PitchBend(channel, value int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().pitchBend(s.handle, channel, value), "fluid_synth_pitch_bend")
}

// ChannelPressure sets channel aftertouch.
func (s *Synth) ChannelPressure(channel, value int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().channelPressure(s.handle, channel, value), "fluid_synth_channel_pressure")
}

// KeyPressure sets polyphonic aftertouch for a key on a channel.
func (s *Synth) KeyPressure(channel, key, value int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().keyPressure(s.handle, channel, key, value), "fluid_synth_key_pressure")
}

// AllNotesOff releases all notes on a channel. Use -1 to release notes on every channel.
func (s *Synth) AllNotesOff(channel int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().allNotesOff(s.handle, channel), "fluid_synth_all_notes_off")
}

// AllSoundsOff stops all voices immediately on a channel. Use -1 to stop voices on every channel.
func (s *Synth) AllSoundsOff(channel int32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().allSoundsOff(s.handle, channel), "fluid_synth_all_sounds_off")
}

// SystemReset stops all voices and resets the MIDI channels.
func (s *Synth) SystemReset() error {
	if s.handle == 0 {
		return errSynthClosed
	}
	return checkStatus(s.api().systemReset(s.handle), "fluid_synth_system_reset")
}

// SysEx processes a MIDI SysEx payload without the leading 0xF0 or trailing 0xF7.
// Pass a nil response to discard any reply. If dryRun is true, FluidSynth checks recognition without applying the message.
// It returns whether the message was handled and the reply length, which may be the required size on a short-buffer error.
func (s *Synth) SysEx(data, response []byte, dryRun bool) (handled bool, responseLen int, err error) {
	if s.handle == 0 {
		return false, 0, errSynthClosed
	}
	if len(data) == 0 || len(data) > math.MaxInt32 || len(response) > math.MaxInt32 {
		return false, 0, errors.New("fluidsynth: invalid SysEx data or response length")
	}

	var wasHandled int32
	resultLength := int32(len(response))
	var length *int32
	var buffer *byte
	if response != nil {
		length = &resultLength
		buffer = unsafe.SliceData(response)
	}
	result := s.api().sysEx(s.handle, &data[0], int32(len(data)), buffer, length, &wasHandled, nativeBool(dryRun))
	return wasHandled != 0, int(resultLength), checkStatus(result, "fluid_synth_sysex")
}

// SetGain sets the master gain. FluidSynth clamps finite values to its supported range.
func (s *Synth) SetGain(gain float32) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	if math.IsNaN(float64(gain)) || math.IsInf(float64(gain), 0) {
		return errors.New("fluidsynth: gain requires a finite value")
	}
	s.api().setGain(s.handle, gain)
	return nil
}

// WriteFloat renders frames of stereo PCM into caller-owned buffers. Offsets and strides are in float32 samples.
// For planar PCM, use separate buffers with offset 0 and stride 1. For interleaved PCM, pass the same buffer for both
// channels with offsets 0 and 1 and strides 2. A zero-frame write leaves the buffers untouched.
func (s *Synth) WriteFloat(frames int, left []float32, leftOffset, leftStride int,
	right []float32, rightOffset, rightStride int,
) error {
	if s.handle == 0 {
		return errSynthClosed
	}
	if frames == 0 {
		return nil
	}
	if frames < 0 || frames > math.MaxInt32 {
		return errors.New("fluidsynth: invalid render frame count")
	}
	if !renderFits(len(left), frames, leftOffset, leftStride) {
		return errors.New("fluidsynth: invalid left render buffer, offset or stride")
	}
	if !renderFits(len(right), frames, rightOffset, rightStride) {
		return errors.New("fluidsynth: invalid right render buffer, offset or stride")
	}
	result := s.render.writeFloat(s.api().writeFloat, s.handle, int32(frames), &left[0], int32(leftOffset), int32(leftStride),
		&right[0], int32(rightOffset), int32(rightStride))
	return checkStatus(result, "fluid_synth_write_float")
}

func (s *Synth) api() *bindings {
	return &s.settings.library.api
}

func renderFits(length, frames, offset, stride int) bool {
	last := min(length-1, math.MaxInt32)
	return offset >= 0 && offset <= last && stride > 0 && stride <= math.MaxInt32 && frames-1 <= (last-offset)/stride
}
