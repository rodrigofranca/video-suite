import { expect, test } from 'vitest';
import css from './tokens.css?raw';
import tokens from './tokens.json';
import { tokensCss } from './tokens-css.js';

// tokens.css is compiled from tokens.json (docs/adr/0041): a tokens.json
// copied from the design system without "npm run ds:tokens" fails here.
test('tokens.css is what tokens.json compiles to', () => {
	expect(tokensCss(tokens)).toBe(css);
});
