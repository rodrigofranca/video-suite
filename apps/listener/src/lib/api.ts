// Client for the listening part of the UltraMedia API (docs/adr/0045).
import { env } from '$env/dynamic/public';

export const API_URL = (env.PUBLIC_API_URL || 'http://localhost:8080').replace(/\/$/, '');

export type Format = 'microbook' | 'audiobook' | 'podcast' | 'documentary' | 'article';

/** A title of the catalog: anything that can be listened to. */
export interface Title {
	id: string;
	/** What the asset was: a video, a sound file or a narrated text. */
	kind: 'video' | 'audio' | 'text';
	format: Format;
	title: string;
	author: string;
	category: string;
	/** The entry's, or else the summary a language model wrote. */
	description: string;
	tags: string[];
	coverUrl: string | null;
	/** A video's frame, for a title without a cover. */
	thumbnailUrl: string | null;
	/** The page it came from (a UOL article), or null. */
	sourceUrl: string | null;
	audioUrl: string;
	durationSeconds: number;
	language: string;
	createdAt: string;
}

export interface Chapter {
	title: string;
	start: number;
	end: number;
}

/** A piece of what is said, with when: a paragraph of a narration or a
 * segment of a transcript. */
export interface Passage {
	start: number;
	end: number;
	text: string;
	/** Its index in chapters. */
	chapter: number;
}

export interface TitleDetail extends Title {
	chapters: Chapter[];
	/** The text to follow while listening, in order. */
	passages: Passage[];
	/** Who reads a narrated text ("provider/voice"); empty otherwise. */
	narrator?: string;
}

export interface Catalog {
	titles: Title[];
	categories: { name: string; titles: number }[];
	formats: Format[];
}

/** A moment where the words searched for were said. */
export interface Moment {
	start: number;
	end: number;
	parts: { text: string; match?: boolean }[];
}

export interface SearchResult {
	query: string;
	searched: number;
	videos: { asset: { id: string }; language: string; matches: number; moments: Moment[] }[];
	more: boolean;
}

export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
	}
}

type Fetch = typeof fetch;

async function get<T>(fetcher: Fetch, path: string): Promise<T> {
	let res: Response;
	try {
		res = await fetcher(API_URL + path);
	} catch {
		throw new ApiError(0, `Não foi possível falar com a API em ${API_URL}.`);
	}
	if (!res.ok) {
		const body = await res.json().catch(() => ({}));
		throw new ApiError(res.status, body.error || `A API respondeu ${res.status}.`);
	}
	return res.json();
}

export function getCatalog(fetcher: Fetch = fetch, filter: { category?: string; format?: Format } = {}) {
	const q = new URLSearchParams();
	if (filter.category) q.set('category', filter.category);
	if (filter.format) q.set('format', filter.format);
	const s = q.toString();
	return get<Catalog>(fetcher, '/catalog' + (s ? '?' + s : ''));
}

export function getTitle(id: string, fetcher: Fetch = fetch) {
	return get<TitleDetail>(fetcher, '/catalog/' + encodeURIComponent(id));
}

export function search(query: string, fetcher: Fetch = fetch, offset = 0) {
	const q = new URLSearchParams({ q: query });
	if (offset) q.set('offset', String(offset));
	return get<SearchResult>(fetcher, '/search?' + q);
}
