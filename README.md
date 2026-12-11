# tigr-deflate

Decode and compress raw DEFLATE streams.

## Capabilities

- Compress binary buffers with fixed Huffman codes and back-references up to 32 KiB away. Use stored blocks when they are smaller.
- Decode stored, fixed-Huffman and dynamic-Huffman raw DEFLATE streams.
- Start at a specified byte offset, enforce an output cap during decoding, and obtain the next byte position.
- Enforce a wrapper's advertised backward-distance limit while reusing an input buffer.
- Reuse one input buffer to decode independently wrapped DEFLATE streams, including gzip members.

Distribution `tigr-deflate` exposes import `deflate` and uses `hexcodec` from `tigr-bytesutil` for its legacy hexadecimal API. Interpreter and native builds are verified on Windows x64 and glibc Linux x64. The binary APIs and the `deflate_encoder` import are source previews.

## Install

Run from the consumer project's directory.

```sh
daomai install tigr-bytesutil-0.1.5
daomai install tigr-deflate
```

You can also pass the ZIP URL from the [latest release](https://github.com/conkiubebong/tigr-deflate/releases/latest) to `daomai install`.

## Import

Save as `app.tg` and run `daomai run app.tg` after installation.

```tigr
from deflate import inflate

assert inflate("010200fdff4142") == "4142"
assert inflate("0300") == ""
print("DEFLATE checks passed")
```

The distribution exposes `deflate.tg` as `deflate`. It imports hex utilities from `tigr-bytesutil`.

## Decode a bounded byte prefix

```tigr
from deflate import inflate_bytes

data: list[int] = [99, 1, 2, 0, 253, 255, 65, 66, 77]
result = inflate_bytes(data, 1, 2)
expected: list[int] = [65, 66]
assert result.pos == 8 and result.out == expected
```

Use `inflate_source(data)` to own a reusable copy of an input buffer. Call `inflate_at(state, start, max_output)` for each stream. On success `state.pos` is the first byte following the DEFLATE stream and `state.out` holds that stream's decoded bytes. A negative cap, an invalid starting offset, a decoder error, or output beyond the cap raises `ValueError`. Use `inflate_at_window(state, start, max_output, max_distance)` when a wrapper advertises a smaller LZ77 window. The default bound used by `inflate_at` is 32,768 bytes.

## Compress raw bytes

For a source checkout, include `deflate_encoder.tg` and `deflate.tg` on the import path together with their dependencies.

```tigr
from deflate import inflate_bytes
from deflate_encoder import deflate_bytes

plain: list[int] = [84, 105, 103, 114, 84, 105, 103, 114]
compressed: list[int] = deflate_bytes(plain)
assert inflate_bytes(compressed, 0, len(plain)).out == plain
```

`deflate_bytes(data: list[int]) -> list[int]` accepts integer bytes in `0..255` and raises `ValueError` outside that range. It returns a complete raw RFC 1951 stream. For repetitive input it writes fixed Huffman codes with a bounded search for matching substrings. If fixed coding would use more bytes, it writes stored blocks of up to 65,535 bytes. This buffer API leaves dynamic Huffman encoding, streaming and zlib/gzip framing to future work or wrapper modules.

## Test

From this repository, check out any dependency repos beside it and run the release-profile test.

```sh
daomai build tests/test_deflate.tg --path . --path ../tigr-bytesutil --path ../tigr-bytesutil/bytes_utils/exports --release -o module-test
./module-test
```

Generate the encoder inputs with `python tests/deflate_oracle.py INPUT_DIR`. Build `tests/encode_deflate.tg` with the same paths and run it from an empty output directory, passing the absolute `INPUT_DIR`. Then run `python tests/deflate_oracle.py INPUT_DIR --verify OUTPUT_DIR` to check the result with zlib.

On Windows use `module-test.exe` for the output and executable. Verified native hosts: windows-x64, linux-x64.

## Metadata and license

[update.json](update.json) records the release ZIP, SHA-256, public imports and dependencies.

[LICENSE-APACHE](LICENSE-APACHE), [LICENSE-MIT](LICENSE-MIT)

## API reference

Use `from deflate import inflate` for whole buffers. `inflate(hexdata: str) -> str` accepts complete lowercase hex representing a raw RFC 1951 stream and returns decoded bytes as lowercase hex. It handles stored, fixed and dynamic blocks. A valid empty stream returns `""`; a detected corrupt or truncated stream raises `ValueError`. The API has no caller-configurable output limit, so use it with input whose expansion you can bound. Zlib and gzip wrappers require separate handling.

The following lower-level symbols are available from `deflate` for callers that manage the decoder state and scratch buffers:

| API | Behavior |
| --- | --- |
| `State`, `State.setup(hexdata)` | Hold decoder input, output, bit position and error state. Initialize a state with a hex-encoded input before reading. |
| `hexval(c)`, `hex_to_byte(s, idx)` | Convert a lowercase hex digit or a pair at character offset `idx` to an integer. |
| `append_n(out, value, count)` | Append `count` copies of an integer to the supplied list. |
| `next_byte(state)`, `read_bits(state, need)` | Consume one input byte or `need` bits from the decoder's bit buffer. Exhausted input marks the state as failed. |
| `construct(lengths, offset, n, count, symbol)` | Build a canonical Huffman table from `n` code lengths starting at `offset`, filling the supplied tables. |
| `decode_symbol(state, count, symbol)` | Consume the next Huffman symbol using a previously constructed table. |
| `process_stored(state)` | Align to a byte boundary and append bytes from an uncompressed block. |
| `process_fixed(state)` | Decode a block using the built-in fixed Huffman codes. |
| `process_dynamic(state, lengths, cl_count, cl_symbol, lit_count, lit_symbol, dist_count, dist_symbol)` | Build block-specific Huffman tables in the caller's scratch buffers and decode the block. |
| `block_decode_loop(state, lit_count, lit_symbol, dist_count, dist_symbol)` | Decode literals and copy length/distance matches until the block ends or the state records an error. |

### Low-level signatures

- `def hexval(c: str) -> int:`
- `def hex_to_byte(s: str, idx: int) -> int:`
- `def append_n(out: list[int], value: int, count: int):`
- `def setup(self, hexdata: str):`
- `def next_byte(state: State) -> int:`
- `def read_bits(state: State, need: int) -> int:`
- `def construct(lengths: list[int], offset: int, n: int, count: list[int], symbol: list[int]) -> int:`
- `def decode_symbol(state: State, count: list[int], symbol: list[int]) -> int:`
- `def process_stored(state: State):`
- `def block_decode_loop(state: State, lit_count: list[int], lit_symbol: list[int], dist_count: list[int], dist_symbol: list[int]):`
- `def process_fixed(state: State):`
- `def process_dynamic(state: State, lengths: list[int], cl_count: list[int], cl_symbol: list[int], lit_count: list[int], lit_symbol: list[int], dist_count: list[int], dist_symbol: list[int]):`
- `def inflate(hexdata: str) -> str:`


## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.

