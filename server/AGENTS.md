# Server

One Go program, `atrilo`. `CGO_ENABLED=0` must keep working.

| Package | What |
| --- | --- |
| `internal/api` | HTTP routes. A route needs sign-in unless registered with `public`. Books are only reached through `owned`/`ownedID`. |
| `internal/store` | SQLite schema, the library folder, key encryption. |
| `internal/book` | EPUB and PDF into plain blocks. Input is hostile. |
| `internal/audio` | Sentences to an HLS stream with the soundscape mixed in (FFmpeg). |
| `internal/voice` | Built-in Kokoro voice in a child process (ONNX Runtime without cgo, espeak-ng). |
| `internal/ai` | The chat and voice services a person brings. |
| `internal/web` | Embeds the built screens from `web/`. |

Test: `go test ./...`. The real voice test needs `ATRILO_VOICE_DIR=<folder>` and downloads 100 MB.
