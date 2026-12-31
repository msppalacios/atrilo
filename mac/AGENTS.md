# Mac app

A window around WKWebView, for Apple silicon, built with `swiftc` alone. It signs in to a server,
or runs the server inside the app, with its own small FFmpeg and espeak-ng (`tools.sh`, pinned
sources). `build.sh <version>` makes `bin/mac/Atrilo.app` and the disk image. The first screen is
`web/dist-shell/choose.html`.

[Sparkle](https://sparkle-project.org) (`sparkle.sh`, pinned) updates the app from the releases.
It is on only in a build made with `SPARKLE_PRIVATE_KEY`. `test/update.sh` updates a real build.

`test/app.sh` opens the packaged app, clicks through it and listens: every build runs it. In the screens, never
use view transitions, and never read or copy a canvas that the graphics card draws: WebKit on macOS 27
can hold the page for 15 seconds (`pixels` and `seen` in `web/src/lib/light.ts` are safe). Start other programs with `server/internal/child`, never `os/exec` (a copy of the server can hang).

The app is signed by us only, not notarized, so the first start needs "Open Anyway".
