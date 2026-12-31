# Atrilo

A free, open source (AGPL-3.0), self-hosted smart book reader. It reads your EPUBs, PDFs and
audiobooks aloud, answers questions about them, and keeps the lines you love. A reader, not a
book manager.

Read this file, then [docs/decisions.md](docs/decisions.md). Work happens on `dev`, which also
holds the approved design (`docs/design/`) and the plan.

## Where things are

| Path | What |
| --- | --- |
| `docs/` | Decisions, plan, approved design. |
| `server/` | The Go server: accounts, books, audio, voice, chat. |
| `web/` | The screens, built into the server. |
| `website/` | The website and its wiki pages (`docs/wiki/`). Not published yet. |
| `linux/` | The Linux app. |
| `mac/` | The Mac app, built on a Mac. |
| `packaging/`, `Dockerfile` | What releases and containers carry. |
| `scripts/check` | Builds, tests and checks everything. CI runs the same script. |
| `scripts/build` | Builds the screens and the server into `bin/atrilo`. |

When a part is added, give it a short `AGENTS.md` of its own and add it to the table and to
`scripts/check`.

## Commands

    ./scripts/check

Needs Go, Rust, Node and pnpm, with FFmpeg and espeak-ng for the audio tests; on Linux also GTK 4 and WebKitGTK 6 development packages (parts whose tools
are missing are skipped with a warning, except in CI, where that fails).

## Rules

- Follow the design. Do not restyle. When asked for a tweak, change only that.
- Get visual changes approved from screenshots or a clip before applying them.
- When the app changes, change what it touches on the website and in `docs/wiki/` in the same
  release, always: names, steps, screens and pictures.
- The onboarding shows the app. When something shown there changes, change the onboarding too, in
  the same release.
- Website changes are reviewed before publishing.
- Setup measures the machine it runs on.
- Be smart for the reader, the machine and whoever pays for it. Make a thing once and keep it,
  store it small, cap what can grow and drop the least used, do work only when it will be
  used, stop idle processes, and never send a paid service the same request twice.
- UI copy is short and plain. Never call the app "it". Say "Mac" only on a Mac. 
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
- A push to `main` publishes the version in `VERSION` as the release `v<version>`, once. Raise
  `VERSION` on the release branch. Binaries are published from `main`, never from `dev`.
- Throwaway tests stay on a branch that is never merged.
- `main` leaves out development-only material. Use `scripts/flow` for merges into `main` and for
  merging a hotfix back into `dev`; it keeps those paths off `main` and safe on `dev`.
