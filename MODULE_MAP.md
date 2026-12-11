# Module map

## Capabilities

Install `tigr-deflate` with `daomai install tigr-deflate`. Public import `deflate` is implemented in `deflate.tg`, which imports `hexcodec` from `tigr-bytesutil`. Source-preview import `deflate_encoder` is implemented by `deflate_encoder.tg` and uses the RFC length/distance tables in `deflate.tg`. [README examples](README.md#import)

| Capability | API | Verified targets |
| --- | --- | --- |
| Encode raw byte streams with fixed or stored blocks | `deflate_encoder.deflate_bytes` | Windows x64, glibc Linux x64 |
| Decode raw hexadecimal DEFLATE | `inflate` | Windows x64, glibc Linux x64 |
| Decode one bounded raw byte stream and return the consumed boundary | `inflate_bytes`, `State.out`, `State.pos` | Windows x64, glibc Linux x64 |
| Enforce a wrapper-specific backward-distance limit | `inflate_at_window` | Windows x64, glibc Linux x64 |
| Reuse a source across independent streams | `inflate_source`, `inflate_at` | Windows x64, glibc Linux x64 |

The generated function list below predates the binary APIs and encoder.

- Distribution/import identifiers: `deflate`

## Source ownership

- `deflate.tg`

## Public API

- `deflate.tg` — `append_n(out: list[int], value: int, count: int)`
- `deflate.tg` — `block_decode_loop(state: State, lit_count: list[int], lit_symbol: list[int], dist_count: list[int], dist_symbol: list[int])`
- `deflate.tg` — `construct(lengths: list[int], offset: int, n: int, count: list[int], symbol: list[int])`
- `deflate.tg` — `decode_symbol(state: State, count: list[int], symbol: list[int])`
- `deflate.tg` — `hex_to_byte(s: str, idx: int)`
- `deflate.tg` — `hexval(c: str)`
- `deflate.tg` — `inflate(hexdata: str)`
- `deflate.tg` — `next_byte(state: State)`
- `deflate.tg` — `process_dynamic(state: State, lengths: list[int], cl_count: list[int], cl_symbol: list[int], lit_count: list[int], lit_symbol: list[int], dist_count: list[int], dist_symbol: list[int])`
- `deflate.tg` — `process_fixed(state: State)`
- `deflate.tg` — `process_stored(state: State)`
- `deflate.tg` — `read_bits(state: State, need: int)`
- `deflate.tg` — `setup(self, hexdata: str)`

## Dependencies

- `deflate.tg` → `hexcodec`
