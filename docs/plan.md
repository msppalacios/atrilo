# Build order

1. **Prove the risky parts.** The throwaway tests are gone from the tree (they are in the
   history). Found: WebKitGTK ships with HLS off, so the Linux app must set
   `WEBKIT_GST_ENABLE_HLS_SUPPORT=1` and depend on the GStreamer good, bad and libav plugins; a
   machine's type table can mislabel `.ts` segments, so media types are set in code. Still to
   check on real devices: locked-iPhone audio, the Tailscale address, Linux on real graphics
   hardware, voice speed on Apple silicon.
2. Server, accounts and book import.
3. Library and reading.
4. Voices and listening.
5. Chat, Underlines, Echoes and summaries.
6. Setup, family and settings.
7. Mac app, Linux app, server release, with automatic publishing to GitHub Releases.
8. Security review, then the website (shown to the maintainer first), wiki and README.

Measure from the first week (targets, not results): under 100 MB of memory when idle without
models, library on screen in under a second, speech within 3 seconds of pressing play.
