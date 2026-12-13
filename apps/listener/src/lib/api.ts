// Client for the listening part of the UltraMedia API (docs/adr/0045 and
// 0049, docs/listening-api.md). Every request carries the listener's
// anonymous id (lib/listener), so titles come with what this listener did.
import { browser } from '$app/environment';
import { env } from '$env/dynamic/public';
import { listenerId } from './listener';

export const API_URL = (env.PUBLIC_API_URL || 'http://localhost:8080').replace(/\/$/, '');

export type Format = 'microbook' | 'audiobook' | 'podcast' | 'documentary' | 'article';

/** The tones of a drawn cover, chosen by the curation (docs/adr/0049). */
export type Tone = 'amarelo' | 'laranja' | 'vermelho' | 'papel' | 'escuro';

/** Where a title continues on UOL. */
export interface UOLLink {
	label: string;
	why: string;
	url: string;
}

/** The film a book became: the "sessão dupla" is the summary, then the film. */
export interface Film {
	title: string;
	year: number;
	director: string;
	durationSeconds: number;
	imageUrl: string;
	/** A streaming service's address, or an HLS playlist (.m3u8) of this platform. */
	playUrl: string;
}

/** What this listener did with a title. */
export interface Mine {
	id: string;
	position: number;
	finished: boolean;
	stars: number;
	saved: boolean;
	savedAt?: string;
	updatedAt?: string;
}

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

	// The curation (docs/adr/0049); older APIs leave these out.
	/** As the screens say it: resumo, audiolivro, conto, podcast, documentário, artigo. */
	label?: string;
	year?: number;
	genre?: string;
	featured?: boolean;
	/** The typographic cover: the curation's, or one made from the title. */
	cover?: { lines: string[]; tone: Tone | string } | null;
	uol?: UOLLink | null;
	film?: Film | null;
	/** The title and the film together. */
	sessionSeconds?: number;
	me?: Mine | null;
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

/** A sentence of a passage, with its share of the passage's time. */
export type Sentence = Passage;

export interface TitleDetail extends Title {
	chapters: Chapter[];
	/** The text to follow while listening, in order. */
	passages: Passage[];
	/** The passages split into sentences, finer for following word by word. */
	sentences?: Sentence[];
	/** The WebVTT subtitles of the transcript, when there is one. */
	subtitlesUrl?: string | null;
	/** Who reads a narrated text ("provider/voice"); empty otherwise. */
	narrator?: string;
}

export interface Catalog {
	titles: Title[];
	categories: { name: string; titles: number }[];
	formats: Format[];
}

export interface Rail {
	id: string;
	title: string;
	subtitle: string;
	items: Title[];
}

/** The home: a featured title and the rails, empty ones left out. */
export interface Home {
	featured: Title | null;
	rails: Rail[];
}

/** Everything a listener did, each a list of titles with their `me`. */
export interface MeLists {
	listening: Title[];
	finished: Title[];
	saved: Title[];
	rated: Title[];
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

function headers(extra: Record<string, string> = {}): Record<string, string> {
	const who = browser ? listenerId(localStorage) : '';
	return who ? { 'X-Listener': who, ...extra } : extra;
}

async function call<T>(fetcher: Fetch, path: string, init: RequestInit = {}): Promise<T> {
	let res: Response;
	try {
		res = await fetcher(API_URL + path, { ...init, headers: headers(init.headers as Record<string, string>) });
	} catch {
		throw new ApiError(0, `Não foi possível falar com a API em ${API_URL}.`);
	}
	if (!res.ok) {
		const body = await res.json().catch(() => ({}));
		throw new ApiError(res.status, body.error || `A API respondeu ${res.status}.`);
	}
	return res.status === 204 ? (undefined as T) : res.json();
}

export function getCatalog(fetcher: Fetch = fetch, filter: { category?: string; format?: Format } = {}) {
	const q = new URLSearchParams();
	if (filter.category) q.set('category', filter.category);
	if (filter.format) q.set('format', filter.format);
	const s = q.toString();
	return call<Catalog>(fetcher, '/catalog' + (s ? '?' + s : ''));
}

export function getTitle(id: string, fetcher: Fetch = fetch) {
	return call<TitleDetail>(fetcher, '/catalog/' + encodeURIComponent(id));
}

export function getHome(fetcher: Fetch = fetch) {
	return call<Home>(fetcher, '/home');
}

export function getMe(fetcher: Fetch = fetch) {
	return call<MeLists>(fetcher, '/me');
}

function put(path: string, body?: unknown, keepalive = false) {
	return call<void>(fetch, path, {
		method: 'PUT',
		body: body === undefined ? undefined : JSON.stringify(body),
		headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
		keepalive
	});
}

/** Where the listener stopped. keepalive lets it leave with a closing tab. */
export function putProgress(id: string, position: number, finished: boolean, keepalive = false) {
	return put('/me/progress/' + encodeURIComponent(id), { position, finished }, keepalive);
}

/** 1 to 5 stars, or 0 to take the rating away. */
export function putRating(id: string, stars: number) {
	return put('/me/ratings/' + encodeURIComponent(id), { stars });
}

export function setSaved(id: string, saved: boolean) {
	const path = '/me/saved/' + encodeURIComponent(id);
	return saved ? put(path) : call<void>(fetch, path, { method: 'DELETE' });
}

export function search(query: string, fetcher: Fetch = fetch, offset = 0) {
	const q = new URLSearchParams({ q: query });
	if (offset) q.set('offset', String(offset));
	return call<SearchResult>(fetcher, '/search?' + q);
}
