# Module map

## Capabilities

Install `tigr-deflate` with `daomai install tigr-deflate`. Import `deflate` (`deflate.tg`) is the decoder, import `deflate_encoder` (`deflate_encoder.tg`) the encoder. `deflate.tg` imports `hexcodec` from `tigr-bytesutil` for the legacy hexadecimal API. `deflate_encoder.tg` imports the RFC tables from `deflate`.

| Capability | API | Verified targets |
| --- | --- | --- |
| Streaming decode with output, window and ratio limits | `Inflater`, `inflater`, `Inflater.feed`, `finished`, `unused`, `total_in`, `total_out`, `set_dictionary` | windows-x64, linux-x64 |
| One-shot decode | `inflate_all`, `inflate_bytes`, `inflate_source`, `inflate_at`, `inflate_at_window`, `inflate_into`, `State` | windows-x64, linux-x64 |
| Legacy hex decode | `inflate` | windows-x64, linux-x64 |
| Streaming encode, levels 0-9, flush modes, dictionary | `Deflater`, `deflater`, `Deflater.feed`, `flush`, `finish`, `finished`, `set_dictionary`, `FLUSH_SYNC`, `FLUSH_FULL`, `FLUSH_FINISH` | windows-x64, linux-x64 |
| One-shot encode | `deflate_level`, `deflate_bytes` | windows-x64, linux-x64 |
| RFC 1951 tables and helpers | `POW2`, `LEN_BASE`, `LEN_EXTRA`, `DIST_BASE`, `DIST_EXTRA`, `CLC_ORDER`, `REV8`, `append_n` | windows-x64, linux-x64 |

## Source ownership

- `deflate.tg`: tables, legacy puff-style decoder, `Inflater` engine, one-shot API.
- `deflate_encoder.tg`: match finders (stored, greedy, lazy), Huffman length generation, block writer, `Deflater`.

## Dependencies

- `deflate.tg` -> `hexcodec` (`tigr-bytesutil`)
- `deflate_encoder.tg` -> `deflate` (same distribution)

Consumers in the ecosystem: `tigr-compression` (`deflate`, `deflate_encoder`), `tigr-zip` (`State`, `inflate_bytes`), `tigr-image` (`State`, `inflate_bytes`, `deflate_bytes`), and `DaoMaiViewPhone-Tigr` (`core/update/dmv_zipfile.tg`, `core/ops/bundle.tg` through tigr-zip).
