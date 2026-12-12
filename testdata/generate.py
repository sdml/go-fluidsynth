"""Regenerate the original MIT-licensed test fonts with Python and the shipped sndfile.dll."""

import ctypes
import math
from pathlib import Path
import struct
import sys
import tempfile


def pack(form, *values):
    return struct.pack("<" + form, *values)


def chunk(tag, data):
    return tag + pack("I", len(data)) + data + b"\0" * (len(data) % 2)


def list_chunk(tag, data):
    return chunk(b"LIST", tag + data)


def encode_vorbis(dll_path, samples):
    class AudioInfo(ctypes.Structure):
        _fields_ = [
            ("frames", ctypes.c_int64),
            ("rate", ctypes.c_int),
            ("channels", ctypes.c_int),
            ("format", ctypes.c_int),
            ("sections", ctypes.c_int),
            ("seekable", ctypes.c_int),
        ]

    dll = ctypes.CDLL(str(dll_path.resolve()))
    dll.sf_open.argtypes = [ctypes.c_char_p, ctypes.c_int, ctypes.POINTER(AudioInfo)]
    dll.sf_open.restype = ctypes.c_void_p
    dll.sf_write_short.argtypes = [ctypes.c_void_p, ctypes.POINTER(ctypes.c_short), ctypes.c_int64]
    dll.sf_write_short.restype = ctypes.c_int64
    dll.sf_close.argtypes = [ctypes.c_void_p]

    with tempfile.TemporaryDirectory() as directory:
        path = Path(directory) / "sample.ogg"
        info = AudioInfo(0, 44100, 1, 0x200000 | 0x0060)  # SF_FORMAT_OGG | SF_FORMAT_VORBIS
        handle = dll.sf_open(str(path).encode("utf-8"), 0x20, ctypes.byref(info))  # SFM_WRITE
        if handle is None:
            raise RuntimeError("could not open Ogg Vorbis output")
        written = dll.sf_write_short(handle, (ctypes.c_short * len(samples))(*samples), len(samples))
        closed = dll.sf_close(handle)
        if written != len(samples) or closed != 0:
            raise RuntimeError("could not encode complete sample")
        data = path.read_bytes()
        # libsndfile assigns a random Ogg stream serial. Normalize it and recalculate page checksums.
        output = bytearray()
        while data:
            length = 27 + data[26] + sum(data[27 : 27 + data[26]])
            page, data = bytearray(data[:length]), data[length:]
            page[14:18] = pack("I", 1)
            page[22:26] = bytes(4)
            crc = 0
            for byte in page:
                crc ^= byte << 24
                for _ in range(8):
                    crc = ((crc << 1) ^ (0x04C11DB7 if crc & 0x80000000 else 0)) & 0xFFFFFFFF
            page[22:26] = pack("I", crc)
            output.extend(page)
        return bytes(output)


def soundfont(samples, sample_end, compressed):
    info = list_chunk(
        b"INFO",
        chunk(b"ifil", pack("HH", 3 if compressed else 2, 0 if compressed else 1))
        + chunk(b"isng", b"EMU8000\0")
        + chunk(b"INAM", b"Test tones\0\0"),
    )
    sample_data = list_chunk(b"sdta", chunk(b"smpl", samples))
    # Bank 0 and the percussion bank each reference the same single-sample instrument.
    phdr = b"".join(
        pack("20sHHHIII", name, 0, bank, index, 0, 0, 0)
        for index, (name, bank) in enumerate(((b"Tone", 0), (b"Drum", 128), (b"EOP", 0)))
    )
    shdr = pack("20sIIIIIBbHH", b"Sine", 0, sample_end, 0, 0, 44100, 60, 0, 0, 17 if compressed else 1)
    presets = list_chunk(
        b"pdta",
        chunk(b"phdr", phdr)
        + chunk(b"pbag", pack("6H", 0, 0, 1, 0, 2, 0))
        + chunk(b"pmod", bytes(10))
        + chunk(b"pgen", pack("6H", 41, 0, 41, 0, 0, 0))
        + chunk(b"inst", pack("20sH20sH", b"Tone", 0, b"EOI", 1))
        + chunk(b"ibag", pack("4H", 0, 0, 1, 0))
        + chunk(b"imod", bytes(10))
        + chunk(b"igen", pack("4H", 53, 0, 0, 0))
        + chunk(b"shdr", shdr + pack("20s26x", b"EOS")),
    )
    return chunk(b"RIFF", b"sfbk" + info + sample_data + presets)


def main():
    directory = Path(__file__).parent
    samples = [round(16000 * math.sin(2 * math.pi * 261.6256 * i / 44100)) for i in range(4096)]
    pcm = pack("h" * len(samples), *samples) + bytes(92)  # SF2's 46 guard samples.
    (directory / "tones.sf2").write_bytes(soundfont(pcm, len(samples), False))
    ogg = encode_vorbis(Path(sys.argv[1]), samples)
    (directory / "tones.sf3").write_bytes(soundfont(ogg, len(ogg), True))


if __name__ == "__main__":
    main()
