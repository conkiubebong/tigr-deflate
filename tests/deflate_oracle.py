"""Create raw DEFLATE encoder fixtures and verify them independently with zlib."""

import argparse
import random
import zlib
from pathlib import Path


def vectors():
    rng = random.Random(536)
    marker = bytes([255, 254, 253]) + rng.randbytes(255)
    cases = {
        "empty": b"",
        "low_literal": b"\0",
        "high_literal": b"\xff",
        "all_symbols": bytes(range(256)),
        "repeat_pair": b"\x01\xff" * 384,
        "repeat258": b"A" * 259,
        "repeat257": b"A" * 258,
        "repeating_abc": b"abc" * 109,
        "distance32767": marker + bytes(32767 - len(marker)) + marker,
        "distance32768": marker + bytes(32768 - len(marker)) + marker,
        "distance32769": marker + bytes(32769 - len(marker)) + marker,
        "hash_collision": bytes([0, 0, 251, 0, 1, 0]) * 143,
        "binary_runs": bytes(range(256)) * 15,
        "words": b"apple orange banana lemon lime orange " * 49,
        "tail_two": b"bbcaabbcaabcabbbabbb" * 90 + b"X\x00",
        "late_match": rng.randbytes(4096) + b"repetitions" * 123,
    }
    cases.update({f"random_{size}": rng.randbytes(size)
                  for size in (17, 400, 65534, 65535, 65536, 131071)})
    return cases


def create(directory):
    directory.mkdir(parents=True, exist_ok=True)
    cases = vectors()
    for name, raw in cases.items():
        (directory / f"{name}.raw").write_bytes(raw)
    (directory / "cases.txt").write_text("\n".join(cases) + "\n", encoding="ascii")


def fixed_matches(encoded):
    """Read fixed tokens so the interoperability test proves match coverage."""
    index = 0

    def read_bits(count):
        nonlocal index
        value = 0
        for bit in range(count):
            value |= ((encoded[index // 8] >> (index % 8)) & 1) << bit
            index += 1
        return value

    def read_huffman(width, table):
        code = 0
        for count in range(1, width + 1):
            code = (code << 1) | read_bits(1)
            symbol = table.get((count, code))
            if symbol is not None:
                return symbol
        raise AssertionError("unrecognized fixed Huffman code")

    assert read_bits(3) == 3
    lengths = [8] * 144 + [9] * 112 + [7] * 24 + [8] * 8
    counts = [lengths.count(bits) for bits in range(10)]
    next_code = [0] * 10
    for width in range(1, 10):
        next_code[width] = (next_code[width - 1] + counts[width - 1]) << 1
    table = {}
    for symbol, width in enumerate(lengths):
        table[width, next_code[width]] = symbol
        next_code[width] += 1
    position = 0
    matches = []
    while (symbol := read_huffman(9, table)) != 256:
        if symbol < 256:
            position += 1
            continue
        li = symbol - 257
        if li == 28:
            length = 258
        elif li < 8:
            length = li + 3
        else:
            extra = li // 4 - 1
            length = ((4 + li % 4) << extra) + 3 + read_bits(extra)
        di = read_huffman(5, {(5, i): i for i in range(30)})
        if di < 4:
            distance = di + 1
        else:
            extra = di // 2 - 1
            distance = ((2 + di % 2) << extra) + 1 + read_bits(extra)
        matches.append((position, length, distance))
        position += length
    return matches


def stored_lengths(stream):
    pos = 0
    counts = []
    while True:
        header = stream[pos]
        assert header in (0, 1)
        count = int.from_bytes(stream[pos + 1:pos + 3], "little")
        inverse = int.from_bytes(stream[pos + 3:pos + 5], "little")
        assert count ^ inverse == 65535
        pos += count + 5
        counts.append(count)
        if header == 1:
            assert pos == len(stream)
            return counts


def verify(inputs, output):
    result = {}
    for name in (inputs / "cases.txt").read_text(encoding="ascii").splitlines():
        raw = (inputs / f"{name}.raw").read_bytes()
        stream = (output / f"{name}.deflate").read_bytes()
        reader = zlib.decompressobj(-15)
        assert reader.decompress(stream + b"tail") == raw, name
        assert reader.eof and reader.unused_data == b"tail", name
        assert len(stream) <= len(raw) + 5 * max(1, (len(raw) + 65534) // 65535), name
        result[name] = stream
    assert result["empty"] == bytes([3, 0])
    assert (1, 258, 1) in fixed_matches(result["repeat258"])
    assert (1, 257, 1) in fixed_matches(result["repeat257"])
    for distance in (32767, 32768):
        assert (distance, 258, distance) in fixed_matches(result[f"distance{distance}"])
    assert all(distance < 32769 for _, _, distance in fixed_matches(result["distance32769"]))
    for size, blocks in [(65534, [65534]), (65535, [65535]), (65536, [65535, 1]),
                         (131071, [65535, 65535, 1])]:
        assert stored_lengths(result[f"random_{size}"]) == blocks
    print(f"zlib {zlib.ZLIB_RUNTIME_VERSION}: {len(result)} exact streams, match distances and block boundaries")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("fixtures", type=Path)
    parser.add_argument("--verify", type=Path)
    args = parser.parse_args()
    if args.verify is None:
        create(args.fixtures)
    else:
        verify(args.fixtures, args.verify)
