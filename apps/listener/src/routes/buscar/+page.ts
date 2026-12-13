import { getCatalog, search, type Catalog, type SearchResult } from '$lib/api';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, url }) => {
	const q = url.searchParams.get('q')?.trim() ?? '';
	if (!q) return { q, result: null as SearchResult | null, catalog: null as Catalog | null, error: '' };
	try {
		const [result, catalog] = await Promise.all([search(q, fetch), getCatalog(fetch)]);
		return { q, result, catalog, error: '' };
	} catch (e) {
		return { q, result: null, catalog: null, error: (e as Error).message };
	}
};
