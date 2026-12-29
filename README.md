# Atrilo

**The books you own, wide awake.**

Listen to them, ask them anything, keep the lines you love. Free, open source and self-hosted.

Atrilo reads EPUB and PDF books and plays your own audiobooks (MP3, M4B, or a zip of them). Over HTTPS,
chapters can be saved to a device and heard without a connection. This is an early release: expect rough edges.

## Install

Get the files from [Releases](https://github.com/msppalacios/atrilo/releases).

**Mac** (Apple silicon, macOS 14 or later). Open the `.dmg` and drag Atrilo to Applications.
Atrilo is not notarized by Apple, so the first start is blocked: open System Settings, then
Privacy & Security, and choose [Open Anyway](https://support.apple.com/en-us/102445).

**Linux app** (Ubuntu 24.04, Debian 13, Fedora 40 or later).

    sudo apt install ./atrilo-<version>-linux-amd64.deb     # Debian, Ubuntu
    sudo dnf install ./atrilo-<version>-linux-amd64.rpm     # Fedora

**Server** (a VPS or any machine that stays on). With Docker:

    curl -O https://raw.githubusercontent.com/msppalacios/atrilo/main/compose.yaml
    docker compose up -d
    docker compose logs          # shows the setup code

Or with the `atrilo-server` package, which starts it for you:

    sudo apt install ./atrilo-server-<version>-linux-amd64.deb     # or dnf install the .rpm
    sudo cat /var/lib/atrilo/setup-code

Then open `http://<your server>:8484` and create your account. Open port 8484 if your provider has
a firewall. To use another port, a path such as `/atrilo`, or HTTPS, see
[docs/server.md](docs/server.md).

## Build

    ./scripts/build

See [AGENTS.md](AGENTS.md).

[AGPL-3.0](LICENSE)
