# go-fluidsynth

FluidSynth for Go without cgo: a [purego](https://github.com/ebitengine/purego) binding to
[FluidSynth](https://www.fluidsynth.org/) 2.x, with optional embedded FluidSynth libraries per platform.

> **Status:** not started. This repository holds no code yet; the plan below describes the intended design.

## Planned design

- **Binding:** purego (no cgo, no C compiler needed). It covers the synthesizer API: settings, synth creation, SoundFont loading,
  MIDI channel messages, SysEx and float rendering. It does not use FluidSynth's file player, audio drivers or threads: the
  caller renders PCM on demand, which keeps output deterministic.
- **Library loading:** the caller can load a FluidSynth library from a path it chooses, for example one placed next to the
  executable, so users can always replace the library. Optionally, it can load gzip-compressed libraries embedded in this
  module, which are extracted to a temporary folder at run time (the approach used by
  [go-sdl3](https://github.com/Zyko0/go-sdl3)). On Windows, `sndfile.dll` is loaded before `libfluidsynth-3.dll`.
- **Assets:** one build-tagged package per OS and CPU, so only the matching libraries are embedded. Windows x64 starts from the
  official FluidSynth release, whose `sndfile.dll` includes Ogg Vorbis, so SF3 SoundFonts are supported. macOS and Linux
  libraries will be built or fetched by CI.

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

## Licences

- The Go code in this repository is MIT licensed (see `LICENSE`). Its dependency purego is Apache-2.0 licensed.
- The embedded FluidSynth and libsndfile libraries are licensed under LGPL-2.1, and the codecs built into libsndfile carry their
  own licences. Their licence texts and links to the exact source versions used will be kept in `LICENSES/` alongside the
  assets. Applications that embed or ship them must include those notices.
