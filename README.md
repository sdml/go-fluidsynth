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

## Why purego, not cgo

purego is a dependency of this module (`go.mod`), not part of it. It opens a native library at run time and calls its C
functions without cgo, implementing each platform's calling convention itself.

- **No C toolchain:** `go build` stays plain Go, cross-compiling stays easy and `CGO_ENABLED=0` builds keep working. With cgo,
  every build machine would need a C compiler, the FluidSynth headers and the library for every target.
- **The library is chosen at run time:** an application can load a user-supplied FluidSynth first and fall back to the embedded
  copy. A missing library is an ordinary error, not a program that fails to start.
- **A good fit for FluidSynth:** its synthesizer API uses only pointers, integers, floats and doubles; even rendering takes buffer
  pointers and counts. There are no structs passed by value, no variadic functions and no callbacks into Go.
- **Comparable performance:** cgo and purego both switch stacks on every call, and rendering dominates the cost anyway.

### Binding rules

With purego, the compiler cannot check a declared signature against the C header: a mismatch compiles and then crashes or
misbehaves at run time. Therefore:

- Every bound function carries its exact C prototype and the FluidSynth version it was checked against in a comment.
- Every bound function has a test that calls it against the real library, using the embedded copy so that no installation is
  needed.
- Functions that need structs by value, variadic arguments or Go callbacks are avoided. Binding one requires an explicit decision.

purego supports Windows, macOS and Linux on amd64 and arm64, matching the planned library assets.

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
