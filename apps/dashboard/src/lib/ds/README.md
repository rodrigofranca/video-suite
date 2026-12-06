# The uol design system in the dashboard

This folder is a copy of the **DS uol** design system, loaded by every screen from `src/routes/+layout.svelte`. Why, and the plan for the screens, are in [ADR 0041](../../../../../docs/adr/0041-dashboard-with-the-uol-design-system.md).

| File | What it is | Edited here? |
| --- | --- | --- |
| `tokens.json` | the system's tokens: colors per theme, type, spacing, radius, sizes | no, copied from the system |
| `tokens.css` | the tokens as CSS variables with the same names, the type styles as classes, the fonts | no, written by `npm run ds:tokens` |
| `bundle.css` | the system's components (`components/bundle.css`), as they are | no, copied from the system |
| `fonts/` | Source Serif 4 (400, 400 italic, 600) and, when the repository is private, UOL Text (300, 400, 700) | no |
| `licencas/` | the license of Source Serif 4 (SIL OFL 1.1), which goes with its files | no |
| `tokens-css.js`, `tokens.test.ts` | the compiler behind `npm run ds:tokens`, and the test that fails when `tokens.css` is not what `tokens.json` compiles to | yes |

The dashboard's own rules are in `src/app.css`, loaded after these.

## Updating

1. Copy the new `tokens.json`, `components/bundle.css` (as `bundle.css`) and any new font from the design system.
2. `npm run ds:tokens`
3. `npm test`, then look at the screens in both themes, on a phone and on a wide screen.

What the dashboard needs and the system does not have goes into the system first and comes back in a copy.

## Theme

The system reads the theme from `data-theme` on the root: `claro` or `escuro`. `src/app.html` sets it from the operating system's preference before the first paint, and follows a change.

A part of a screen can wear the other theme with the same attribute. Nothing does today: the words over a thumbnail in `VideoPlaceholder` sit on the veil, in the colors of the top band, which are the same in both themes.

## UOL Text

UOL Text is for internal use, so its three files (`fonts/uol-text-300.woff2`, `uol-text-400.woff2`, `uol-text-700.woff2`) are not in the repository while it is public. Without them the text falls back to Arial, the build warns that the files did not resolve, and the browser logs a missing file for each weight it asks for. To see the real font before that, copy the three files from the design system into `fonts/`, and do not commit them.
