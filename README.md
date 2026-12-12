# tigr-deflate

Raw DEFLATE (RFC 1951) inflate and deflate for Tigr. Streaming decoder with output bomb protection, and a zlib-level encoder with dynamic Huffman blocks. Runs on Windows x64 and Linux x64.

## Install

```
daomai install tigr-deflate
```

## Quick start

```tigr
from deflate import inflate_all, deflate_bytes

data: list[int] = [72, 101, 108, 108, 111]   # b"Hello"
compressed: list[int] = deflate_bytes(data)
restored: list[int] = inflate_all(compressed, 1048576)
```

## API

### `inflate_all(data: list[int], max_output: int) -> list[int]`
Decode a complete raw DEFLATE buffer; trailing bytes after the stream are ignored. Raises `ValueError` for malformed input or if the output exceeds `max_output` bytes.

### `inflate(hexdata: str) -> str`
Decode raw DEFLATE bytes supplied as a hex string and return decoded bytes as hex. Useful for quick testing.

### `inflate_bytes(data: list[int], start: int, max_output: int) -> State`
Decode one raw DEFLATE stream starting at `start` with a byte limit. Returns a `State` with output in `state.out`.

### `inflate_source(data: list[int]) -> State`
Copy an input buffer for decoding streams at multiple offsets. Pass the returned state to `inflate_at`.

### `inflate_at(state: State, start: int, max_output: int) -> None`
Decode at an absolute offset into an existing state. Raises `ValueError` for malformed input.

### `inflate_into(data: list[int], start: int, end: int, output: bytearray, max_distance: int = 32768) -> int`

Decode within the half-open input range `[start, end)` into a preallocated byte buffer. The decoded size must equal the buffer length. Return the first unused byte index in the original input. An invalid range, malformed stream, invalid window or size mismatch raises `ValueError`. A failed decode can leave partial output in the buffer.

### `deflate_bytes(data: list[int]) -> list[int]`
Compress a byte list to raw DEFLATE format at the default compression level (6).

### `deflate_level(data: list[int], level: int) -> list[int]`
Compress a byte list to raw DEFLATE format at compression level 0 to 9.

### `Inflater`
Streaming inflater. Create with `inflater(max_output: int) -> Inflater`. Call `feed(chunk) -> list[int]` for each chunk and check `status` when done.

### `Deflater`
Streaming deflater. Create with `deflater(level: int) -> Deflater`. Call `feed(chunk) -> list[int]` and `finish() -> list[int]`.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.
