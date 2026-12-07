#!/usr/bin/env python3
"""png-strip.py FILE...: rewrites each PNG with only its image chunks (IHDR, PLTE, tRNS, IDAT, IEND and the
colour chunks gAMA, cHRM, sRGB, sBIT, bKGD, pHYs). Time and text chunks go: the export check refuses them.
The pixels stay as they are. Python's standard library only."""
import struct
import sys

KEEP = {b'IHDR', b'PLTE', b'tRNS', b'IDAT', b'IEND', b'gAMA', b'cHRM', b'sRGB', b'sBIT', b'bKGD', b'pHYs'}
SIG = b'\x89PNG\r\n\x1a\n'


def strip(path):
    data = open(path, 'rb').read()
    if data[:8] != SIG:
        sys.exit(f'{path}: not a PNG')
    out, i = [SIG], 8
    while i + 8 <= len(data):
        n, kind = struct.unpack('>I4s', data[i:i + 8])
        if kind in KEEP:
            out.append(data[i:i + 12 + n])
        i += 12 + n
    new = b''.join(out)
    if new != data:
        open(path, 'wb').write(new)


for p in sys.argv[1:]:
    strip(p)
