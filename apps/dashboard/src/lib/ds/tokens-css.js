// Compiles the design system's tokens.json into tokens.css: every token as a
// CSS variable with the same name, one block per theme, the type styles as
// classes and the fonts as @font-face (docs/adr/0041).

/**
 * @typedef {{ name: string, value: string | Record<string, string | undefined> }} Token
 * @typedef {{ name: string, family?: string, fontSize: string, lineHeight?: number | string, fontWeight?: number | string, letterSpacing?: string }} TypeStyle
 * @typedef {{
 *   name: string,
 *   color: { themes: { id: string }[], tokens: Token[] },
 *   shadow?: { tokens: Token[] },
 *   type: {
 *     fonts: { family: string, file: string, weight: string, style?: string }[],
 *     families: Record<string, string>,
 *     groups: { family: string, styles: TypeStyle[] }[]
 *   },
 *   [family: string]: unknown
 * }} Tokens
 */

/** A token that points at another one, `{laranja}`, becomes `var(--laranja)`. */
function cssValue(/** @type {string} */ value) {
	return value.startsWith('{') && value.endsWith('}') ? `var(--${value.slice(1, -1)})` : value;
}

/** The families whose tokens have one value for every theme (spacing, radius and the like). */
function plainTokens(/** @type {Tokens} */ tokens) {
	/** @type {{ name: string, value: string }[]} */
	const found = [];
	for (const [family, body] of Object.entries(tokens)) {
		if (family === 'color' || family === 'shadow' || family === 'type') continue;
		const list = /** @type {{ tokens?: unknown } | null} */ (typeof body === 'object' ? body : null)?.tokens;
		if (Array.isArray(list)) found.push(...list);
	}
	return found;
}

/**
 * The stylesheet for a tokens.json.
 * @param {Tokens} tokens
 * @returns {string}
 */
export function tokensCss(tokens) {
	const themes = tokens.color.themes.map((t) => t.id);
	const [first, ...others] = themes;
	/** @type {Record<string, string[]>} */
	const perTheme = Object.fromEntries(themes.map((t) => [t, []]));

	for (const token of [...tokens.color.tokens, ...(tokens.shadow?.tokens ?? [])]) {
		const values = typeof token.value === 'string' ? { [first]: token.value } : token.value;
		const base = values[first] ?? Object.values(values).find((v) => v !== undefined) ?? '';
		perTheme[first].push(`  --${token.name}: ${cssValue(base)};`);
		for (const theme of others) {
			// A token that points at another one is declared again, so it follows that one's value in this theme.
			const own = values[theme] ?? (base.startsWith('{') ? base : undefined);
			if (own !== undefined) perTheme[theme].push(`  --${token.name}: ${cssValue(own)};`);
		}
	}

	const lines = [`/* ${tokens.name}: compiled from tokens.json by "npm run ds:tokens". Do not edit. */`];
	lines.push(`:root, [data-theme="${first}"] {`, ...perTheme[first], '}');
	for (const theme of others) lines.push(`[data-theme="${theme}"] {`, ...perTheme[theme], '}');

	lines.push(':root {');
	for (const token of plainTokens(tokens)) lines.push(`  --${token.name}: ${token.value};`);
	for (const [key, stack] of Object.entries(tokens.type.families)) lines.push(`  --font-${key}: ${stack};`);
	lines.push('}');

	for (const group of tokens.type.groups) {
		for (const style of group.styles) {
			const props = [`font-family: var(--font-${style.family ?? group.family})`, `font-size: ${style.fontSize}`];
			if (style.lineHeight !== undefined) props.push(`line-height: ${style.lineHeight}`);
			if (style.fontWeight !== undefined) props.push(`font-weight: ${style.fontWeight}`);
			if (style.letterSpacing !== undefined) props.push(`letter-spacing: ${style.letterSpacing}`);
			lines.push(`.${style.name} { ${props.join('; ')}; }`);
		}
	}

	for (const font of tokens.type.fonts) {
		lines.push(
			`@font-face { font-family: "${font.family}"; src: url("${font.file}") format("woff2"); font-weight: ${font.weight}; font-style: ${font.style ?? 'normal'}; font-display: swap; }`
		);
	}
	return lines.join('\n') + '\n';
}
