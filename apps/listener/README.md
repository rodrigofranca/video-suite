# The listening app

The catalog, a title's page, a player with the text following the voice, search and a library, for people who listen ([ADR 0046](../../docs/adr/0046-listening-app.md)). It talks to the API's catalog and search (`PUBLIC_API_URL`, `http://localhost:8080` by default) and wears the dashboard's copy of the design system (`$ds`, `apps/dashboard/src/lib/ds`).

| Command | What it does |
|---|---|
| `npm run dev` | Dev server on http://localhost:5174 (or `make dev-listener` at the root) |
| `npm test` | Unit tests of the rules the screens show (`src/lib/*.test.ts`) |
| `npm run check` | Type check |
| `npm run build` | Static build in `build/` (a single-page app) |

| Path | What it is |
|---|---|
| `src/lib/api.ts` | The API's types and calls |
| `src/lib/listen.ts` | Names, lengths, times, where a title is, covers |
| `src/lib/progress.ts` | Where each title was left, in `localStorage` |
| `src/lib/player.svelte.ts` | The one player: the layout's `<audio>`, its state and its controls |
| `src/routes/` | Início, `titulo/[id]`, `ouvindo`, `buscar`, `biblioteca` |

The app's name is `APP_NAME` in `src/lib/listen.ts`.
