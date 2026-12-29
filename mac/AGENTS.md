# Mac app

A window around WKWebView, for Apple silicon, built with `swiftc` alone. It signs in to a server,
or runs the server inside the app, with its own small FFmpeg and espeak-ng (`tools.sh`, pinned
sources). `build.sh <version>` makes `bin/mac/Atrilo.app` and the disk image. The first screen is
`web/dist-shell/choose.html`.

[Sparkle](https://sparkle-project.org) (`sparkle.sh`, pinned) updates the app from the releases.
It is on only in a build made with `SPARKLE_PRIVATE_KEY`. `test/update.sh` updates a real build.

The app is signed by us only, not notarized, so the first start needs "Open Anyway".
