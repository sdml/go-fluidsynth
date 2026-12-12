# Embedded Windows x64 binaries

The archive comes from the official [FluidSynth v2.6.3 release][fluid-release]. Only the two DLLs below
are included. The DLLs in `embedded/assets` are gzip-compressed without modification.

| Upstream file | SHA-256 before gzip compression |
| --- | --- |
| [fluidsynth-v2.6.3-win10-x64-cpp11.zip][fluid-zip] | `5522023a247de0e7d27c7678733d5abe7a591ef3b5fa400a520b8b50e0ae3791` |
| `bin/libfluidsynth-3.dll` | `4a7b99879f5166d792f02060b8d9b4d4912ada2042c3698b99a9597ac8c53fb2` |
| `bin/sndfile.dll` | `4e3bd2de8e1485110eaebef8e1239471f73d608773831c323bf528e05645655e` |

- **FluidSynth 2.6.3** is under LGPL-2.1. See the [licence text](FluidSynth-LGPL-2.1.txt),
  [tagged source][fluid-source], and [Windows release build workflow][fluid-build].
- **libsndfile 1.2.2** is under LGPL-2.1. See the [licence text](libsndfile-LGPL-2.1.txt),
  [tagged source][sndfile-source], and [Windows x64 release archive][sndfile-zip] used in the FluidSynth
  workflow. The `sndfile.dll` from that archive was verified to have the same SHA-256 as the copy above.
  The libsndfile archive SHA-256 is `2173935c0c1ed13cf627951d34483f9d405ead2eb473190461c42ba220643a3f`.

## Codecs in sndfile.dll

The DLL contains identifying strings for all six components below. The strings identify versions for Vorbis,
Opus, FLAC, and LAME. The Ogg and mpg123 versions are identified from the corresponding mid-2023 Windows
dependency ports and the mpg123 build path embedded in the DLL. The [vcpkg port tree][ports] contains the
Windows build recipes and patches for these dependencies.

| Component | Evidence in the DLL | Licence notice | Source |
| --- | --- | --- | --- |
| libogg 1.3.5 | `libogg reports a hole` | [BSD-style](libogg-COPYING.txt) | [v1.3.5][ogg-source] |
| libvorbis 1.3.7 | `Xiph.Org libVorbis 1.3.7` | [BSD-style](libvorbis-COPYING.txt) | [v1.3.7][vorbis-source] |
| Opus 1.4 | `libopus 1.4` | [BSD-style](opus-COPYING.txt) | [v1.4][opus-source] |
| FLAC 1.4.2 | `reference libFLAC 1.4.2 20221022` | [BSD-style](flac-COPYING.Xiph.txt) | [1.4.2][flac-source] |
| mpg123 1.31.3 | `A generic mpg123 error.`, `buildtrees\mpg123\src\5dd550e06f` | [LGPL-2.1](mpg123-COPYING.txt) | [1.31.3 source archive][mpg123-source] |
| LAME 3.100 | `LAME3.100` | [LGPL](lame-COPYING.txt) | [3.100 source archive][lame-source] |

[fluid-release]: https://github.com/FluidSynth/fluidsynth/releases/tag/v2.6.3
[fluid-zip]: https://github.com/FluidSynth/fluidsynth/releases/download/v2.6.3/fluidsynth-v2.6.3-win10-x64-cpp11.zip
[fluid-source]: https://github.com/FluidSynth/fluidsynth/tree/v2.6.3
[fluid-build]: https://github.com/FluidSynth/fluidsynth/blob/v2.6.3/.github/workflows/windows.yml
[sndfile-source]: https://github.com/libsndfile/libsndfile/tree/1.2.2
[sndfile-zip]: https://github.com/libsndfile/libsndfile/releases/download/1.2.2/libsndfile-1.2.2-win64.zip
[ports]: https://github.com/microsoft/vcpkg/tree/2023.08.09/ports
[ogg-source]: https://github.com/xiph/ogg/tree/v1.3.5
[vorbis-source]: https://github.com/xiph/vorbis/tree/v1.3.7
[opus-source]: https://github.com/xiph/opus/tree/v1.4
[flac-source]: https://github.com/xiph/flac/tree/1.4.2
[mpg123-source]: https://www.mpg123.de/download/mpg123-1.31.3.tar.bz2
[lame-source]: https://sourceforge.net/projects/lame/files/lame/3.100/lame-3.100.tar.gz/download
