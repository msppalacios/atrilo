# Website

The GitHub Pages site: static files, built by `build.mjs` into `website/dist`.

    pnpm install && pnpm build

- `src/`: the pages, style and script.
- `assets/`: screens taken from the app and book covers.
- `../docs/wiki/`: the guides. The site's wiki and the repository wiki are both made from them.
- The gradient is the app's own (`web/src/lib/light.ts`), copied in at build time.

Follow `../docs/design/principles.md`.

A push to `main` publishes the site to GitHub Pages and copies the guides to the repository wiki
(`.github/workflows/site.yml`). Changes are reviewed by the maintainer before they reach `main`.
