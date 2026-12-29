# Atrilo

**The books you own, wide awake.**

Listen to them, ask them anything, keep the lines you love. Free, open source and self-hosted.

Atrilo reads EPUB and PDF books. This is an early release: expect rough edges.

## Install

Get the files from [Releases](https://github.com/msppalacios/atrilo/releases).

**Mac** (Apple silicon, macOS 14 or later). Open the `.dmg` and drag Atrilo to Applications.
Atrilo is not notarized by Apple, so the first start is blocked: open System Settings, then
Privacy & Security, and choose [Open Anyway](https://support.apple.com/en-us/102445).

**Linux app** (Ubuntu 24.04, Debian 13, Fedora 40 or later).

    sudo apt install ./atrilo-<version>-linux-amd64.deb     # Debian, Ubuntu
    sudo dnf install ./atrilo-<version>-linux-amd64.rpm     # Fedora

**Server.** Use `atrilo-server` `.deb` or `.rpm`, then:

    sudo systemctl enable --now atrilo
    sudo journalctl -u atrilo      # shows the setup code

Or unpack a `atrilo-server` tarball and run `./atrilo` (needs FFmpeg and espeak-ng). Or build the
container from this repository:

    docker build -t atrilo . && docker run -p 8484:8484 -v atrilo:/data atrilo

Atrilo listens on this computer only unless told otherwise. To reach it from a phone, turn that on
in the app, or start the server with `-tailscale`. Never put it on the open internet over plain
HTTP.

## Build

    ./scripts/build

See [AGENTS.md](AGENTS.md).

[AGPL-3.0](LICENSE)
