# Approved design

The maintainer approved these screens. Build them as they are; ask before changing anything.

## Look

- OLED black (`#000`). Accent `#ff8a63`. Text `#f1efeb`, muted `#99968f`.
- Headings Bricolage Grotesque, book text Literata, interface Inter. All open fonts; ship them
  with the app, never load them from the network.
- One visual language on every screen.
- Navigation is icons only, on phone and desktop. Keep accessible names.
- Small covers; a real cover is mostly text, so never blow one up. Title and author are always
  shown as text.
- Each book has a palette taken from its cover (`reference/cover-palettes.json`).
- Cover gradients: `reference/cover-gradient.js`, the `cov` branch. No shapes, balls, blobs or
  streak lines. Do not swap in another technique.
- Setup gradient: as shown, with a slow drift and a coral-to-rose shift on a 16 s loop. Still
  when the user asks for reduced motion.
- The "moving lines" treatment belongs to onboarding and voices only.
- Everything animates smoothly; nothing pops in or out. Respect reduced motion.
- Subtle glass here and there.

## Behavior

- Unsupported files are turned down with a small note.
- Soundscapes: Off plus Shore, Rain, Drift, Hush, Lamplight. One seamless loop each, the same
  every time, about 16 dB under the voice. No track names or Next button. Credits live under
  Settings, each with artist, track and license links.
- Soundscape lines: Shore "Waves on a beach." Rain "Steady rain." Drift "Soft, bright and slow."
  Hush "A low, quiet tone." Lamplight "Warm and slow, for the evening."
- Phone setup exists only for the server-only release, and never takes a password over plain
  HTTP.
- Character voices only for books with characters. An expressiveness control only where the
  voice service supports one.
- Say that free model services may train on what you send.

## Icon

Not final. Use a plain placeholder.

## Files

- `screens/`: stills. Names starting with `d` are desktop, the rest phone. Books in them are
  public domain or invented.
- `reference/`: the mockup code the stills were drawn with. Read it for exact values. It is not
  app code.
