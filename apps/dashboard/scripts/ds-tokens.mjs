// Writes src/lib/ds/tokens.css from src/lib/ds/tokens.json. Run it after
// copying a new tokens.json from the design system: npm run ds:tokens
import { readFileSync, writeFileSync } from 'node:fs';
import { tokensCss } from '../src/lib/ds/tokens-css.js';

const dir = new URL('../src/lib/ds/', import.meta.url);
const tokens = JSON.parse(readFileSync(new URL('tokens.json', dir), 'utf8'));
writeFileSync(new URL('tokens.css', dir), tokensCss(tokens));
