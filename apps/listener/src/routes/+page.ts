import { getCatalog, getHome, type Home } from '$lib/api';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
	try {
		// The rails come from GET /home (docs/adr/0049); an older API without it
		// still works, grouped by format.
		const [catalog, home] = await Promise.all([getCatalog(fetch), getHome(fetch).catch((): Home | null => null)]);
		return { catalog, home, error: '' };
	} catch (e) {
		return { catalog: null, home: null, error: (e as Error).message };
	}
};
