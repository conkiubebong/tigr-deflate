# tigr-deflate

DEFLATE (RFC 1951) for Tigr: a streaming decoder with decompression-bomb limits and an encoder with zlib's levels 0-9 (hash chains, lazy matching, dynamic Huffman blocks). The output is within 0.01 percent of zlib's size at every level and every stream is accepted by zlib and Go.

## Capabilities

- `Inflater`: sans-IO streaming decoder. Feed chunks of any size, get the output each chunk completes. Hard caps on total output (`max_output`), on the backward distance (a wrapper's advertised window) and optionally on the expansion ratio (`max_ratio`). A symbol cut by the end of a chunk is rolled back and decoded again with the next chunk.
- `Deflater`: sans-IO streaming encoder, levels 0 (stored) to 9, `-1` for 6. `feed`, `flush(2)` sync flush, `flush(3)` full flush (the rest of the stream decodes on its own), `finish`. Preset dictionary support on both sides.
- One-shot helpers: `inflate_all`, `deflate_level`, `deflate_bytes` (level 6).
- Position-aware decoding for container formats (`inflate_bytes`, `inflate_source`, `inflate_at`, `inflate_at_window`): start at an offset and learn where the stream ended.
- The previous hexadecimal API (`inflate`) and the puff-style low-level helpers stay available.

Distribution `tigr-deflate` exposes the imports `deflate` (decoder) and `deflate_encoder` (encoder). It uses `hexcodec` from `tigr-bytesutil` for the legacy hexadecimal API only. gzip and zlib framing, with CRC-32 and Adler-32 checks, is in [tigr-compression](https://github.com/conkiubebong/tigr-compression).

## Install

```sh
daomai install tigr-bytesutil-0.1.5
daomai install tigr-deflate
```

## Decode

```tigr
from deflate import inflate_all, inflater

packed: list[int] = [243, 72, 205, 201, 201, 215, 81, 8, 201, 76, 47, 82, 84, 240, 192, 197, 1, 0]
plain: list[int] = inflate_all(packed, 1000)      # raises ValueError beyond 1000 bytes or on corrupt input
assert len(plain) == 38

# streaming: any chunking gives the same bytes
decoder = inflater(1000000)
out: list[int] = []
for b in packed:
    out.extend(decoder.feed([b]))
assert decoder.finished() and out == plain
assert decoder.unused() == []        # bytes after the end of the stream, e.g. a gzip trailer
```

`Inflater` fields and methods: `feed(chunk) -> list[int]`, `finished()`, `unused()`, `total_in()`, `total_out()`, `set_dictionary(bytes)`, and the settable limits `max_distance` (1 to 32768) and `max_ratio` (output bytes per consumed input byte plus 4 KiB, 0 = off). `feed` raises `ValueError` for a corrupt stream or when a limit is exceeded, and keeps raising afterwards.

## Encode

```tigr
from deflate import inflate_all
from deflate_encoder import deflater, deflate_level, deflate_bytes, FLUSH_SYNC

data: list[int] = [84, 105, 103, 114] * 100
assert inflate_all(deflate_level(data, 9), 400) == data
assert inflate_all(deflate_bytes(data), 400) == data      # level 6

enc = deflater(6)
part: list[int] = enc.feed(data)           # may be empty until a block fills
part.extend(enc.flush(FLUSH_SYNC))          # everything fed so far is now decodable
part.extend(enc.feed(data))
part.extend(enc.finish())
assert inflate_all(part, 800) == data + data
```

Levels follow zlib's configuration table (good length, max lazy, nice length, max chain): levels 1 to 3 match greedily, 4 to 9 match lazily. Every block is written in whichever of stored, fixed Huffman or dynamic Huffman is smallest.

## Design

- **Sans-IO.** The decoder and encoder own all state and do no I/O, so the same code serves files, sockets and test harnesses. A network reader calls `feed` per read and forwards the returned bytes.
- **Resumable without a coroutine.** Tigr has no generators, so the decoder snapshots its position at every symbol and block header and restores it when the input ends in the middle. Whole bytes left in the bit buffer are given back to the caller's buffer at the end of each call, which makes `unused()` exact and lets a gzip trailer follow immediately.
- **Table-driven decoding.** Literal/length codes up to 10 bits and distance codes up to 8 bits resolve in one table lookup; longer codes use a canonical walk. The old bit-at-a-time decoder is gone from the hot path.
- **Bomb limits are part of the API, not an option.** The cap is a required argument, enforced per symbol and per stored block, so a hostile 1 KiB stream cannot allocate more than the caller allows.
- **Absolute positions in the encoder.** The match finder keys hash chains by stream offset instead of sliding tables by 32 KiB as zlib does, so streaming needs no rebasing.
- **Byte data is `list[int]`.** Tigr has no byte-array type yet; each byte takes 8 bytes of memory, which bounds throughput (see below).

## Measured

Native `--release` build, Windows x64, one thread, 8 bytes of memory per data byte. Ratio is compressed size over input size. zlib is 1.4 through `flate2` (C zlib); Go is `compress/flate`. Run `tests/bench.ps1` to reproduce.

| input | level | Tigr ratio | zlib ratio | Go ratio | Tigr MB/s (c / d) | zlib MB/s (c / d) | Go MB/s (c / d) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| English text 200 KB | 1 | 0.4086 | 0.4086 | 0.3975 | 16.7 / 25.6 | 46.2 / 142.9 | 51.2 / 72.2 |
| English text 200 KB | 6 | 0.3646 | 0.3646 | 0.3700 | 3.4 / 24.0 | 11.4 / 180.5 | 21.7 / 82.6 |
| English text 200 KB | 9 | 0.3645 | 0.3645 | 0.3608 | 3.3 / 26.0 | 8.4 / 153.5 | 7.4 / 86.5 |
| x86-64 executable 300 KB | 6 | 0.3733 | 0.3733 | 0.3870 | 4.3 / 17.7 | 12.1 / 153.2 | 26.0 / 68.6 |
| x86-64 executable 300 KB | 9 | 0.3683 | 0.3683 | 0.3727 | 1.4 / 18.9 | 3.7 / 138.6 | 6.6 / 80.1 |
| CSV 120 KB | 6 | 0.3620 | 0.3620 | 0.3773 | 4.9 / 28.8 | 14.1 / 178.3 | 25.4 / 47.4 |
| random 100 KB | 6 | 1.0004 | 1.0004 | 1.0001 | 6.7 / 30.1 | 21.5 / 596.7 | 80.1 / 665.1 |

Across the 35-file corpus (empty, one byte, zeros, random, text, runs, DNA, CSV, periodic data with periods from 1 to 32000, copies at distance 32767, 32768, 32769 and 40000) the total compressed size at levels 0 to 9 is within 0.01 percent of zlib's at every level (for example level 6: 887,070 against 887,089 bytes), and 126 of the 350 streams are byte-for-byte identical to zlib's. Tigr compresses at 0.3 to 0.4 times zlib's speed and decompresses at about a seventh of it; the gap in decoding is the memory traffic of `list[int]`, not the algorithm.

## Test

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 -Daomai <path to daomai> [-Differential] [-Rust]
```

The default run builds and runs `tests/test_deflate.tg` (known zlib streams, every proper prefix of a stream, chunked decoding, limits, 840 round trips over six data shapes and ten levels, sync and full flush, dictionaries, 1,200 byte-mutation fuzz cases that must either decode or raise) and `tests/prefix.tg`. `-Differential` builds the Go reference in `tests/reference/go/zref` and, in both directions, decodes Go's output for 34 corpus files at levels 0 to 9 and has Go decode ours. `-Rust` repeats this against the C zlib library through `flate2` (needs cargo and a C compiler). The last verified run: 840 round trips, 340 reference streams decoded and 340 Tigr streams accepted by each of Go and zlib, none failed. Targets run: windows-x64 natively and linux-x64 (cross-built, run under WSL Debian) for the unit tests.

## Changes in 0.2.0

No exported name was removed and no signature changed. Behavior changes:

- `deflate_bytes` now writes dynamic Huffman blocks with lazy matching (level 6), so its bytes differ from 0.1.x and are usually much smaller.
- The decoder is a new engine; error text is unchanged. `State.error` is still set for one-shot calls that raise.
- `process_stored`, `process_fixed`, `process_dynamic`, `block_decode_loop`, `construct`, `decode_symbol`, `read_bits`, `next_byte`, `State.setup` and the hex helpers are kept for compatibility and are no longer used by the decoder.

## Origin

The encoder follows the structure and tuning of zlib's `deflate.c` and `trees.c` (zlib 1.4, https://github.com/madler/zlib, license in `LICENSE-UPSTREAM`): the level table, the hash of three bytes, `longest_match` with its chain and nice-length cutoffs, lazy evaluation with the 4096-byte distance penalty for three-byte matches, and the stored, fixed or dynamic block decision. The code is a new implementation in Tigr; the Huffman length limiting follows the standard Kraft-sum repair known from miniz. The decoder was written from RFC 1951; the original puff-style helpers came from the earlier 0.1.x. Go's `compress/flate` and the C zlib are used only as test oracles and are not part of the module.

## Public API

See [MODULE_MAP.md](MODULE_MAP.md). Every public function and class carries a docstring.

[LICENSE-APACHE](LICENSE-APACHE), [LICENSE-MIT](LICENSE-MIT), [LICENSE-UPSTREAM](LICENSE-UPSTREAM)
