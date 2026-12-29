# Linux window spike

Throwaway test of the riskiest part of the Linux app: the system web view (WebKitGTK).
Known trouble elsewhere: a memory leak with blur in WebKitGTK 2.54.0 and 2.54.1, and blank
windows on some NVIDIA systems.

On Ubuntu 24.04 or later, with [Rust](https://rustup.rs) installed:

    sudo apt install libgtk-4-dev libwebkitgtk-6.0-dev \
      gstreamer1.0-plugins-good gstreamer1.0-plugins-bad gstreamer1.0-libav
    cargo run --release                 # blur and motion page
    cargo run --release -- <url>        # any page, such as the phone spike's address

Report: the WebKitGTK version it prints, your graphics card, whether the window is blank,
and whether memory keeps climbing after five minutes.

## Result so far (cloud machine, virtual screen, Ubuntu 24.04, WebKitGTK 2.52.6)

- WebKitGTK ships with HLS turned off; the audio element failed with error 4. Setting
  `WEBKIT_GST_ENABLE_HLS_SUPPORT=1` before the web view starts fixed it. The phone spike then
  played and moved to chapter 2 in this window, into a silent test audio device.
- The blur page's web process held at about 258 MB over two minutes, with software rendering.
- Not tested: real graphics hardware (NVIDIA in particular), sound by ear, WebKitGTK 2.54.
