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

## Licences

- The Go code in this repository is MIT licensed (see `LICENSE`).
- The embedded FluidSynth and libsndfile libraries are licensed under LGPL-2.1, and the codecs built into libsndfile carry their
  own licences. Their licence texts and links to the exact source versions used will be kept in `LICENSES/` alongside the
  assets. Applications that embed or ship them must include those notices.
