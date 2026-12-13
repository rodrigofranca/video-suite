import adapter from '@sveltejs/adapter-static';

/** @type {import('@sveltejs/kit').Config} */
const config = {
	compilerOptions: {
		runes: ({ filename }) => (filename.split(/[/\\]/).includes('node_modules') ? undefined : true)
	},
	kit: {
		// A single-page app, like the dashboard: every route falls back to
		// index.html. PUBLIC_API_URL is read when building.
		adapter: adapter({ fallback: 'index.html' }),
		// The uol design system is the dashboard's copy (apps/dashboard/src/lib/ds),
		// not a second one (docs/adr/0046).
		alias: { $ds: '../dashboard/src/lib/ds' }
	}
};

export default config;
