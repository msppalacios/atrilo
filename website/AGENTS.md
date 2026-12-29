# Website

The GitHub Pages site: static files, built by `build.mjs` into `website/dist`.

    pnpm install && pnpm build

- `src/`: the pages, style and script.
- `assets/`: screens taken from the app, book covers, short audio. Screens of features still
  being built come from `docs/design/screens`; retake them from the app when they ship.
- `../docs/wiki/`: the guides. The site's wiki and the repository wiki are both made from them.
- The gradient is the app's own (`web/src/lib/light.ts`), copied in at build time.

Nothing is published until the maintainer has seen it. There is no deploy job yet.
