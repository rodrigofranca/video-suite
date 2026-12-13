import { getTitle } from '$lib/api';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params }) => {
	try {
		return { title: await getTitle(params.id, fetch), error: '' };
	} catch (e) {
		return { title: null, error: (e as Error).message };
	}
};
