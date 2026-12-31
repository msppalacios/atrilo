# Mac app

A window around WKWebView, for Apple silicon, built with `swiftc` alone. It signs in to a server,
or runs the server inside the app, with its own small FFmpeg and espeak-ng (`tools.sh`, pinned
sources). `build.sh <version>` makes `bin/mac/Atrilo.app` and the disk image. The first screen is
`web/dist-shell/choose.html`.

[Sparkle](https://sparkle-project.org) (`sparkle.sh`, pinned) updates the app from the releases.
It is on only in a build made with `SPARKLE_PRIVATE_KEY`. `test/update.sh` updates a real build.

`test/app.sh` opens the packaged app, clicks through it and listens: every build runs it. Never read
pixels from a canvas in the page (WebKit can hold the page for 15 seconds), and start other programs
with `server/internal/child`, never `os/exec` (a copy of the server can hang).

The app is signed by us only, not notarized, so the first start needs "Open Anyway".
