import { getCatalog } from '$lib/api';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
	try {
		return { catalog: await getCatalog(fetch), error: '' };
	} catch (e) {
		return { catalog: null, error: (e as Error).message };
	}
};
