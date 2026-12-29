# Atrilo

A free, open source (AGPL-3.0), self-hosted smart book reader. It reads your EPUBs, PDFs and
audiobooks aloud, answers questions about them, and keeps the lines you love. A reader, not a
book manager.

Read this file, then [docs/decisions.md](docs/decisions.md). For anything visible, also read
[docs/design](docs/design/README.md). The build order is in [docs/plan.md](docs/plan.md).

## Where things are

| Path | What |
| --- | --- |
| `spikes/` | Throwaway tests of risky parts. Never import from them. |
| `docs/` | Decisions, plan, approved design. |
| `scripts/check` | Builds, tests and checks everything. CI runs the same script. |

The product (server, web screens, Mac shell, Linux shell) does not exist yet. When a part is
added, give it a short `AGENTS.md` of its own and add it to the table and to `scripts/check`.

## Commands

    ./scripts/check

Needs Go and Rust; on Linux also GTK 4 and WebKitGTK 6 development packages (parts whose tools
are missing are skipped with a warning, except in CI, where that fails).

## Rules

- Design is approved by the maintainer. Do not restyle. When asked for a tweak, change only that.
- Show visual changes (screenshots or a clip) and get a yes before applying them.
- Nothing is published on the website until the maintainer has seen it.
- Nothing is tuned to one person's machine or habits. Setup measures the machine it runs on.
- UI copy is short and plain. Never call the app "it". Say "Mac" only on a Mac. No personal
  use cases in copy.
- Never render a book's own HTML or scripts. Parse to plain blocks and draw those.
- Every route requires sign-in unless listed by exact name. Test that one user cannot read
  another's data.
- No secrets in the repository. Few dependencies, pinned by lockfile or checksum.
- Say what you did not test.
- Branch and open a pull request; do not push to `main`.
