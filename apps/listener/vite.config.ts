import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vitest/config';

export default defineConfig({
	plugins: [sveltekit()],
	// The design system lives in the dashboard (svelte.config.js).
	server: { fs: { allow: ['../dashboard/src/lib/ds'] } },
	test: { include: ['src/**/*.test.ts'] }
});
