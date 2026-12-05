import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vitest/config';

export default defineConfig({
	plugins: [sveltekit()],
	// Unit tests of the rules and state the pages show (docs/adr/0037). Vitest
	// empties the CSS a test imports, except the token stylesheet, which one
	// test reads to compare with tokens.json (docs/adr/0041).
	test: { include: ['src/**/*.test.ts'], css: { include: [/\/ds\/tokens\.css/] } }
});
