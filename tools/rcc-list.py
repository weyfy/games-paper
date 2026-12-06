#!/usr/bin/env python3
"""Lists a Qt binary resource file (.rcc): one line per file with its path, its size and the sha256 of its
content after decompression. Two builds of the same sources give the same list; the .rcc files themselves differ
in each file's modification time, which rcc stores too. Needs the command zstd.
  tools/rcc-list.py dist/gamespaper/resources.rcc
"""
import hashlib, struct, subprocess, sys, zlib


def files(blob):
    magic, version, tree, data, names = struct.unpack('>4sIIII', blob[:20])
    assert magic == b'qres', 'not a Qt resource file'
    node = 22 if version >= 2 else 14

    def name(off):
        n, = struct.unpack('>H', blob[names + off:names + off + 2])
        return blob[names + off + 6:names + off + 6 + 2 * n].decode('utf-16-be')

    def walk(i, path):
        off = tree + i * node
        name_off, flags = struct.unpack('>IH', blob[off:off + 6])
        p = path + '/' + name(name_off) if i else ''
        if flags & 2:
            count, first = struct.unpack('>II', blob[off + 6:off + 14])
            for c in range(first, first + count):
                yield from walk(c, p)
            return
        d, = struct.unpack('>I', blob[off + 10:off + 14])
        size, = struct.unpack('>I', blob[data + d:data + d + 4])
        raw = blob[data + d + 4:data + d + 4 + size]
        if flags & 1:
            raw = zlib.decompress(raw[4:])
        elif flags & 4:
            raw = subprocess.run(['zstd', '-dc'], input=raw, capture_output=True, check=True).stdout
        yield p, raw

    yield from walk(0, '')


if __name__ == '__main__':
    for p, raw in sorted(files(open(sys.argv[1], 'rb').read())):
        print(f'{hashlib.sha256(raw).hexdigest()}  {len(raw):8d}  {p}')
