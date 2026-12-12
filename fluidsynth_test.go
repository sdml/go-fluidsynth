package fluidsynth_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sdml/go-fluidsynth"
	"github.com/sdml/go-fluidsynth/embedded"
)

const blockFrames = 512

func loadEmbedded(t *testing.T) *embedded.Library {
	t.Helper()
	library, err := embedded.Load()
	if errors.Is(err, embedded.ErrUnavailable) {
		t.Skip(err)
	}
	requireOK(t, err)
	t.Cleanup(func() { requireOK(t, library.Unload()) })
	return library
}

func newSynth(t *testing.T, library *embedded.Library) *fluidsynth.Synth {
	t.Helper()
	settings, err := library.NewSettings()
	requireOK(t, err)
	t.Cleanup(func() { requireOK(t, settings.Close()) })

	requireOK(t, settings.SetSampleRate(44100))
	requireOK(t, settings.SetPolyphony(64))
	requireOK(t, settings.SetGain(0.35))
	requireOK(t, settings.SetReverbEnabled(false))
	requireOK(t, settings.SetChorusEnabled(false))
	requireOK(t, settings.SetString("synth.midi-bank-select", "gs"))

	synth, err := settings.NewSynth()
	requireOK(t, err)
	t.Cleanup(func() { requireOK(t, synth.Close()) })
	return synth
}

func TestSynthAPI(t *testing.T) {
	library := loadEmbedded(t)
	version, err := library.Version()
	requireOK(t, err)
	if version != "2.6.3" {
		t.Fatalf("Version() = %q, want 2.6.3", version)
	}
	synth := newSynth(t, library)
	id, err := synth.LoadSoundFont("testdata/tones.sf2", true)
	requireOK(t, err)

	requireOK(t, synth.BankSelect(0, 0))
	requireOK(t, synth.ProgramChange(0, 0))
	requireOK(t, synth.ControlChange(0, 7, 100))
	requireOK(t, synth.PitchBend(0, 9000))
	requireOK(t, synth.ChannelPressure(0, 40))
	requireOK(t, synth.NoteOn(0, 60, 100))
	requireOK(t, synth.KeyPressure(0, 60, 65))
	pcm := make([]float32, blockFrames*2)
	requireOK(t, synth.WriteFloat(blockFrames, pcm, 0, 2, pcm, 1, 2))
	requireNonSilent(t, pcm)
	requireOK(t, synth.NoteOff(0, 60))
	requireOK(t, synth.AllNotesOff(-1))
	requireOK(t, synth.AllSoundsOff(-1))
	requireOK(t, synth.SystemReset())

	gmOn := []byte{0x7e, 0x7f, 0x09, 0x01}
	handled, size, err := synth.SysEx(gmOn, nil, false)
	requireOK(t, err)
	if !handled || size != 0 {
		t.Fatalf("GM System On returned handled=%t, response length=%d", handled, size)
	}
	// MIDI Tuning Standard bulk dump request for tuning program 0.
	bulkDump := []byte{0x7e, 0x7f, 0x08, 0x00, 0x00}
	handled, size, err = synth.SysEx(bulkDump, make([]byte, 1), false)
	requireError(t, err, "FLUID_FAILED")
	if handled || size != 406 {
		t.Fatalf("short SysEx buffer returned handled=%t, required size=%d", handled, size)
	}
	handled, size, err = synth.SysEx(bulkDump, make([]byte, 1), true)
	requireOK(t, err)
	if !handled || size != 406 {
		t.Fatalf("SysEx dry run returned handled=%t, required size=%d", handled, size)
	}

	requireOK(t, synth.SetGain(0))
	requireOK(t, synth.NoteOn(0, 60, 100))
	requireOK(t, synth.WriteFloat(blockFrames, pcm, 0, 2, pcm, 1, 2))
	for _, sample := range pcm {
		if math.Abs(float64(sample)) > 1e-6 {
			t.Fatal("SetGain(0) did not reduce the new voice to FluidSynth's gain floor")
		}
	}
	requireOK(t, synth.UnloadSoundFont(id, false))
	requireError(t, synth.UnloadSoundFont(id, false), "FLUID_FAILED")
}

func TestDeterministicRendering(t *testing.T) {
	library := loadEmbedded(t)
	for _, filename := range []string{"tones.sf2", "tones.sf3"} {
		t.Run(filename, func(t *testing.T) {
			path := filepath.Join("testdata", filename)
			first := renderTwoChannels(t, library, path, false)
			second := renderTwoChannels(t, library, path, false)
			interleaved := renderTwoChannels(t, library, path, true)
			for i := range first {
				if math.Float32bits(first[i]) != math.Float32bits(second[i]) {
					t.Fatalf("render differed at sample %d: %08x vs %08x",
						i, math.Float32bits(first[i]), math.Float32bits(second[i]))
				}
				if math.Float32bits(first[i]) != math.Float32bits(interleaved[i]) {
					t.Fatalf("planar and interleaved PCM differed at sample %d", i)
				}
			}
		})
	}
}

func renderTwoChannels(t *testing.T, library *embedded.Library, path string, interleaved bool) []float32 {
	t.Helper()
	// Close the synth and settings at the end of each run, before the next synth is created.
	var pcm []float32
	if !t.Run("render", func(t *testing.T) {
		synth := newSynth(t, library)
		_, err := synth.LoadSoundFont(path, true)
		requireOK(t, err)
		pcm = make([]float32, blockFrames*2*2)
		for index, channel := range []int32{0, 9} {
			requireOK(t, synth.NoteOn(channel, 60, 100))
			block := pcm[index*blockFrames*2 : (index+1)*blockFrames*2]
			if interleaved {
				requireOK(t, synth.WriteFloat(blockFrames, block, 0, 2, block, 1, 2))
			} else {
				left, right := make([]float32, blockFrames), make([]float32, blockFrames)
				requireOK(t, synth.WriteFloat(blockFrames, left, 0, 1, right, 0, 1))
				for frame := range left {
					block[frame*2], block[frame*2+1] = left[frame], right[frame]
				}
			}
			requireNonSilent(t, block)
			requireOK(t, synth.AllSoundsOff(channel))
		}
	}) {
		t.FailNow()
	}
	return pcm
}

func TestRenderBuffers(t *testing.T) {
	synth := newSynth(t, loadEmbedded(t))
	pcm := make([]float32, 9)
	for i := range pcm {
		pcm[i] = 123
	}
	requireOK(t, synth.WriteFloat(0, nil, 0, 0, nil, 0, 0))
	requireError(t, synth.WriteFloat(-1, pcm, 0, 1, pcm, 0, 1), "frame count")
	requireError(t, synth.WriteFloat(2, pcm, 0, 9, pcm, 1, 1), "left render buffer")
	requireError(t, synth.WriteFloat(2, pcm, 0, 1, pcm, -1, 1), "right render buffer")
	requireError(t, synth.WriteFloat(2, pcm, 0, 1, pcm, 0, 0), "right render buffer")
	requireOK(t, synth.WriteFloat(2, pcm, 1, 3, pcm, 2, 3))
	for i, sample := range pcm {
		expected := float32(123)
		if i == 1 || i == 2 || i == 4 || i == 5 {
			expected = 0
		}
		if sample != expected {
			t.Fatalf("sample %d = %g, want %g", i, sample, expected)
		}
	}
	if allocs := testing.AllocsPerRun(100, func() {
		requireOK(t, synth.WriteFloat(2, pcm, 1, 3, pcm, 2, 3))
	}); allocs != 0 {
		t.Fatalf("WriteFloat allocations per call = %g, want 0", allocs)
	}
}

func TestSoundFontErrors(t *testing.T) {
	synth := newSynth(t, loadEmbedded(t))
	dir := t.TempDir()
	malformed := filepath.Join(dir, "malformed.sf2")
	requireOK(t, os.WriteFile(malformed, []byte("not a SoundFont"), 0600))
	for _, path := range []string{filepath.Join(dir, "missing.sf2"), malformed} {
		_, err := synth.LoadSoundFont(path, true)
		requireError(t, err, "fluid_synth_sfload returned FLUID_FAILED")
		requireError(t, err, filepath.Base(path))
	}
	requireError(t, synth.NoteOn(-1, 60, 100), "FLUID_FAILED")
}

func TestObjectLifetimes(t *testing.T) {
	library := loadEmbedded(t)
	settings, err := library.NewSettings()
	requireOK(t, err)
	t.Cleanup(func() { requireOK(t, settings.Close()) })
	synth, err := settings.NewSynth()
	requireOK(t, err)
	t.Cleanup(func() { requireOK(t, synth.Close()) })
	requireError(t, library.Unload(), "close all settings")
	requireError(t, settings.Close(), "close the synth")
	_, err = settings.NewSynth()
	requireError(t, err, "already back an open synth")

	requireOK(t, synth.Close())
	requireOK(t, synth.Close())
	requireError(t, synth.NoteOn(0, 60, 100), "synth is closed")
	requireOK(t, settings.Close())
	requireOK(t, settings.Close())
	requireError(t, settings.SetSampleRate(44100), "settings are closed")
	requireOK(t, library.Unload())
	requireOK(t, library.Unload())
	_, err = library.Version()
	requireError(t, err, "library is closed")
}

func requireNonSilent(t *testing.T, pcm []float32) {
	t.Helper()
	peak := 0.0
	for _, value := range pcm {
		sample := float64(value)
		if math.IsNaN(sample) || math.IsInf(sample, 0) {
			t.Fatal("rendered a non-finite sample")
		}
		peak = max(peak, math.Abs(sample))
	}
	if peak < 0.001 {
		t.Fatalf("silent render, peak amplitude %g", peak)
	}
}

func requireOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func requireError(t *testing.T, err error, message string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), message) {
		t.Fatalf("error = %v, want text %q", err, message)
	}
}
