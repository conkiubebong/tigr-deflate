# Module map

Generated from the current .tg source tree for **tigr-deflate**.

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
