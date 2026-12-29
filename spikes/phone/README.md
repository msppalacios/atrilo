# Phone spike

Throwaway test of the riskiest parts, run on real devices. Nothing here ships.

It checks, on an iPhone: audio keeps playing with the screen locked, the next chapter starts
on its own, a stream that is still being written keeps playing, the lock screen buttons work,
narration mixed with a soundscape, the word box timing, and the built-in Tailscale address.

## Run it (Mac or Linux)

Needs [Go](https://go.dev/dl/).

    cd spikes/phone
    go run .

The first run prints a Tailscale sign-in link, then the address to open on the phone.
`go run . -local` skips Tailscale and serves the same Wi-Fi only (plain HTTP).

Every address contains a random secret, because the Tailscale address is public while this runs.
Stop with Ctrl-C. Events from the phone are printed and saved to `report.txt` in the
`atrilo-spike` folder of your user config directory. Delete that folder to sign out, and
remove `atrilo-test` from https://login.tailscale.com/admin/machines.

## Audio

- Narration: Kokoro-82M (Apache 2.0), voice `af_heart`, from the timestamped ONNX export.
  Word times in `assets/ch*.json` come from the model's own durations. Text: Moby-Dick (public domain).
- Rain: CC0 recordings from Freesound, by
  [kyles](https://freesound.org/people/kyles/sounds/451154/) and
  [1888software](https://freesound.org/people/1888software/sounds/554576/).
- Drift: "Featherlight" by [Lee Rosevere](https://leerosevere.bandcamp.com/album/music-for-podcasts),
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), lowered and mixed under narration.
- Both sit 16 dB under the voice. Segments were made ahead of time with FFmpeg; mixing on the
  running server is not tested here.
