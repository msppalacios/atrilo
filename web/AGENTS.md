# Web screens

Svelte 5 and TypeScript, built by Vite into `server/internal/web/dist` and served by the server.
The approved design is in `docs/design`.

- `src/lib`: API calls, state, the player, the gradient shader.
- `src/ui`: shared pieces. `src/screens`: one file per screen.
- `pnpm check` and `pnpm build`. `pnpm dev` proxies `/api` to a server on port 8484.
- No inline scripts and no `data:` fonts: the server's security policy refuses them.
