# SoundFont test fixtures

`tones.sf2` and `tones.sf3` are original fixtures generated with [generate.py](generate.py).
Both are licensed under the repository's [MIT licence](../LICENSE), which permits redistribution.
They contain a generated sine wave mapped to program 0 in both bank 0 and percussion bank 128.
The SF2 stores 16-bit PCM and the SF3 stores the same input waveform encoded as Ogg Vorbis.

To regenerate on Windows x64, run `python testdata/generate.py <path-to-sndfile.dll>` with the DLL
from the [documented upstream archive](../LICENSES/SOURCES.md). The generator is only needed to
rebuild the fixtures. Tests use the checked-in copies and require only Go.

The Vintage Dreams Waves fixtures from FluidSynth are excluded. The upstream copyright notice
records a conversion permission granted to FluidSynth for its public repository.
[Upstream copyright notice](https://github.com/FluidSynth/fluidsynth/blob/v2.6.3/sf2/COPYRIGHT.txt)
