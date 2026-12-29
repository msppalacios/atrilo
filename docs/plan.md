# Build order

1. **Prove the risky parts** (`spikes/`):
   - [ ] Locked iPhone audio: screen off, next chapter, a stream still being written, lock
         screen buttons, long pause. Needs a real iPhone.
   - [ ] Soundscape mixed into narration. Segments are pre-mixed in the spike; mixing live on
         the server is still to be tested.
   - [ ] Built-in voice and word box, judged by ear.
   - [ ] Tailscale public address. Needs a real Tailscale account.
   - [x] Linux window: loads, plays HLS once enabled, flat memory with blur (virtual screen).
   - [ ] Linux window on real graphics hardware.
   - [ ] Voice speed on Apple silicon.
2. Server, accounts and book import.
3. Library and reading.
4. Voices and listening.
5. Chat, Underlines, Echoes and summaries.
6. Setup, family and settings.
7. Mac app, Linux app, server release, with automatic publishing to GitHub Releases.
8. Security review, then the website (shown to the maintainer first), wiki and README.

Measure from the first week (targets, not results): under 100 MB of memory when idle without
models, library on screen in under a second, speech within 3 seconds of pressing play.

## Findings from the spikes

- WebKitGTK ships with HLS off. The Linux shell must set `WEBKIT_GST_ENABLE_HLS_SUPPORT=1`, and
  packages must depend on the GStreamer good, bad and libav plugins.
- Go takes file types from the machine's table, which can label `.ts` segments as Qt
  translation files. Set media types in code and test them.
