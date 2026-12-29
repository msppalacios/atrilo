# Decisions

"Decided" was chosen by the maintainer. "Proposed" comes from research and may change with a
reason written here.

## Product (decided)

- Name Atrilo. Free and open source, AGPL-3.0: anyone running a changed copy as a service must
  share the changes.
- Books and own audiobooks only (EPUB, PDF). No comics. No book-manager features. Providers
  only where there is an official way to bring content in.
- Releases: Mac (client and host), Linux (client and host), server only (Mac and Linux). The Mac
  host and client app is Apple silicon only: macOS 27 dropped Intel, and ONNX Runtime stopped
  shipping Intel Mac builds. No Windows.
- No paid Apple notarization. The Mac app installs from a DMG and the first open needs
  "Open Anyway".
- Bring your own model, from any provider. Each provider gets a button to the exact key or
  download page, then paste and check.
- Voice, chat, both or neither. Chat answers from the book in the third person, never as the
  author.
- Chapter summaries for non-fiction only, about half length, labeled as lossy.
- No built-in Spanish voices in the first release.
- Family accounts with private libraries. Books cannot be shared between users. Underlines and
  Echoes can, with title and author on every card.
- A library on a computer must move to a server seamlessly: one portable folder, copied, with
  the original kept.
- Away from home: Tailscale.
- Highlight the current sentence when a voice gives no word timing.
- Screens are written once, in web technology, inside native shells.

## Stack (approved with the build plan)

- Server: Go, with the built web app embedded. One binary.
- Database: SQLite 3.51.3 or later (earlier versions have a WAL corruption bug), with FTS5.
- Web: Svelte 5, TypeScript, Vite.
- Built-in voice: Kokoro (Apache 2.0) in its own process. Word timing comes from the timestamped
  export's `durations`. espeak-ng (GPL-3.0) does pronunciation.
- Optional local chat: llama.cpp with Gemma 4 E2B, reachable only from the same computer.
- Audio: FFmpeg. One stream per chapter with the soundscape already mixed in, because iOS does
  not let a web page set volume.
- PDF: PDFium compiled to WebAssembly.
- Mac shell: Swift menu bar app with the system web view, Sparkle updates, one self-made signing
  certificate for every release.
- Linux shell: Rust, GTK 4, WebKitGTK. `.deb` and `.rpm` first.

## Security (approved with the build plan)

- The first owner account needs a one-time code from the installer. Argon2id, rate limits,
  single-use invites, a device list with sign-out. Passwords first, passkeys later (passkeys
  break when the address changes).
- Books are untrusted input. Cap sizes against zip bombs.
- Service keys are encrypted on disk and never sent back to the browser.
- Only the owner can enter local network addresses for services.
- The chat model gets no tools; its answers cannot load links or images.

## Releases, website and wiki (decided)

- Built binaries and installers are published to GitHub Releases automatically. Not to GitHub
  Packages.
- The website is on GitHub Pages. The maintainer sees it before anything is published.
- The website's wiki and the repository's wiki are mirrors. Proposed: write pages once in
  `docs/wiki/` and have CI copy them to both.
- README: short and beautiful; the depth lives on the website and wiki.

## Saved speech

A sentence is made once and saved per person as Opus at 24 kbit/s
([Xiph's setting for mono audiobooks](https://wiki.xiph.org/Opus_Recommended_Settings)), about
11 MB an hour. The limit is a tenth of the free space (`-cache-mb` sets it); the least recently heard goes first. A stream
runs past the chapter's end, so a locked phone does not stop there.

Atrilo measures the machine at start. More processors make more speech ahead (2 to 30 minutes),
more memory keeps the voice loaded longer (3 minutes to an hour). The voice uses all the
processors but one.

## Model services

- A key is entered once per address. A provider that does both chat and voices sets up both,
  each with its own switch, and each is tried on its own, because a key can be allowed one and
  not the other.

## Phones

- The web app serves iPhone and Android alike. Nothing in its copy assumes either.

## Desktop apps and packages

- Both apps run the server as a child that stops when its input closes, so it never outlives them.
- The Mac app carries its own small FFmpeg and espeak-ng, built from pinned sources with no
  network code, so nobody needs Homebrew. It needs macOS 14 and Apple silicon.
- Linux packages use the distribution's FFmpeg and espeak-ng. They are built on Ubuntu 24.04,
  so older distributions are not supported.
- The server ships as tarballs, packages and a Dockerfile. No images are published.

## The server

- It behaves like other self-hosted apps: listens on every address at port 8484, works over plain
  HTTP, and leaves HTTPS to a reverse proxy. Tailscale is optional. The desktop apps stay on
  their own computer unless asked.
- No container image is published: the maintainer chose Releases only. compose.yaml builds it.
