# Linux app

A GTK 4 window around WebKitGTK. It signs in to a server, or runs the `atrilo` server beside it
when the library lives on this computer. `web/dist-shell/choose.html` (built from
`web/src/shell`) is its first screen, so build `web` first.

Ctrl+Q quits, Ctrl+Shift+O picks again where the books are.

Built with `LINUX_SIGNING_KEY`, the packages add a signed apt and dnf source, and the app's Update
button runs `packaging/linux/update`. `scripts/repo` signs the indexes; `scripts/test-updates`
upgrades real packages.
