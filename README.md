# go-fluidsynth

FluidSynth for Go without cgo: a [purego](https://github.com/ebitengine/purego) binding to
[FluidSynth](https://www.fluidsynth.org/) 2.x, with optional embedded FluidSynth libraries per platform.

> **Status:** v0.1.0 implements the synthesizer API and embeds the official Windows x64 FluidSynth 2.6.3 libraries.

## Usage

```go
package music

import "github.com/sdml/go-fluidsynth/embedded"

func renderNote(soundFontPath string) ([]float32, error) {
	library, err := embedded.Load()
	if err != nil {
		return nil, err
	}
	defer library.Unload()

	settings, err := library.NewSettings()
	if err != nil {
		return nil, err
	}
	defer settings.Close()
	if err := settings.SetSampleRate(48000); err != nil {
		return nil, err
	}

	synth, err := settings.NewSynth()
	if err != nil {
		return nil, err
	}
	defer synth.Close()
	if _, err := synth.LoadSoundFont(soundFontPath, true); err != nil {
		return nil, err
	}
	if err := synth.NoteOn(0, 60, 100); err != nil {
		return nil, err
	}

	const frames = 512
	pcm := make([]float32, frames*2)
	if err := synth.WriteFloat(frames, pcm, 0, 2, pcm, 1, 2); err != nil {
		return nil, err
	}
	return pcm, nil
}
```

MIDI channels are zero-based. Send channel 10 percussion events to channel 9. Sequence MIDI and
render PCM on demand from the same caller to keep event ordering deterministic. The settings use one
synthesis core. For planar output, pass separate left and right buffers with offsets 0 and strides 1.

### Load external DLLs on Windows

Place `libfluidsynth-3.dll` and `sndfile.dll` together in a `native` directory under the working
directory. Both DLLs must match the executable's architecture. Pass the FluidSynth DLL path to
`fluidsynth.Load`. It opens the adjacent `sndfile.dll` first.

```go
package main

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/sdml/go-fluidsynth"
)

func main() {
	if err := printVersion(); err != nil {
		log.Fatal(err)
	}
}

func printVersion() error {
	path := filepath.Join("native", "libfluidsynth-3.dll")
	library, err := fluidsynth.Load(path)
	if err != nil {
		return err
	}
	defer library.Close()

	version, err := library.Version()
	if err != nil {
		return err
	}
	fmt.Println("FluidSynth", version)
	return nil
}
```

Use the returned library's `NewSettings` method to render PCM as in the embedded example.
Importing the root package adds no embedded libraries to the executable.

## Embedded assets and licences

The Windows x64 build of `embedded` extracts two gzip-compressed DLLs from the official FluidSynth
2.6.3 release to a temporary directory. `Unload` closes the native libraries and removes that
directory. The bundled libsndfile 1.2.2 includes Ogg Vorbis decoding for SF3 SoundFonts.

On other platforms, `embedded.Load` returns `embedded.ErrUnavailable`. Bundles for macOS, Linux,
Windows x86 and Windows arm64 are planned.

The Go code is [MIT licensed](LICENSE). purego is Apache-2.0 licensed. The bundled FluidSynth and
libsndfile DLLs are LGPL-2.1 licensed. The codecs in libsndfile carry their own licences. See
[LICENSES](LICENSES/SOURCES.md) for the upstream archives, source code, checksums, and notices.
Redistributors should include those notices and make the corresponding sources available. Applications
can use the path loader to let users replace the native libraries.
