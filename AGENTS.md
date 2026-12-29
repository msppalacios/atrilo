# Atrilo

A free, open source (AGPL-3.0), self-hosted smart book reader. It reads your EPUBs, PDFs and
audiobooks aloud, answers questions about them, and keeps the lines you love. A reader, not a
book manager.

Read this file, then [docs/decisions.md](docs/decisions.md). For anything visible, also read
[docs/design](docs/design/README.md). The build order is in [docs/plan.md](docs/plan.md).

## Where things are

| Path | What |
| --- | --- |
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
- Be smart for the reader, the machine and whoever pays for it. Make a thing once and keep it,
  store it small, cap what can grow and drop the least used, do work only when it will be
  used, stop idle processes, and never send a paid service the same request twice.
- UI copy is short and plain. Never call the app "it". Say "Mac" only on a Mac. No personal
  use cases in copy.
- Never render a book's own HTML or scripts. Parse to plain blocks and draw those.
- Every route requires sign-in unless listed by exact name. Test that one user cannot read
  another's data.
- No secrets in the repository. Few dependencies, pinned by lockfile or checksum.
- Say what you did not test.
- Follow the branching rules below; never commit to `main` or `dev` directly.

## Branches (Git Flow)

We follow [Git Flow](https://nvie.com/posts/a-successful-git-branching-model/), with `develop`
called `dev`. Every merge is `--no-ff`.

| Branch | From | Merges into | For |
| --- | --- | --- | --- |
| `main` | | | What people use. Every commit on it is a tagged release. |
| `dev` | | | The next release being built. |
| `feature/<name>` | `dev` | `dev` | All work. |
| `release-<version>` | `dev` | `main` and `dev` | Fixes and version notes only. |
| `hotfix-<version>` | `main` | `main` and `dev` | Urgent fixes to a release. |

- Merge when the checks pass.
- A `v<version>` tag on `main` is a release. Binaries are published from it, never from `dev`.
- Throwaway tests stay on a branch that is never merged.
- `main` leaves out development-only material. Use `scripts/flow` for merges into `main` and for
  merging a hotfix back into `dev`; it keeps those paths off `main` and safe on `dev`.
