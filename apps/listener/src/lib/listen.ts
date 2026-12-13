// The rules the screens show: names, lengths, times, where a title is.
import type { Chapter, Format, Passage, Title } from './api';

/** The app's name, in one place. */
export const APP_NAME = 'UOL Ouvir';

const FORMATS: Record<Format, { one: string; many: string; about: string }> = {
	microbook: { one: 'Microbook', many: 'Microbooks', about: 'O essencial de um livro em poucos minutos' },
	audiobook: { one: 'Audiolivro', many: 'Audiolivros', about: 'A obra inteira, lida do começo ao fim' },
	podcast: { one: 'Podcast', many: 'Podcasts', about: 'Conversas e programas do UOL' },
	documentary: { one: 'Documentário', many: 'Documentários em áudio', about: 'As reportagens em vídeo, para ouvir' },
	article: { one: 'Artigo', many: 'Artigos narrados', about: 'Textos do UOL lidos em voz alta' }
};

/** The order the home shows the formats in. */
export const FORMAT_ORDER: Format[] = ['microbook', 'podcast', 'documentary', 'audiobook', 'article'];

export function formatName(f: Format, many = false): string {
	const n = FORMATS[f];
	return n ? (many ? n.many : n.one) : f;
}

export function formatAbout(f: Format): string {
	return FORMATS[f]?.about ?? '';
}

/** A length as people say it: "45 s", "12 min", "1 h 05 min". */
export function length(seconds: number): string {
	const s = Math.max(0, Math.round(seconds));
	if (s < 60) return `${s} s`;
	const m = Math.round(s / 60);
	if (m < 60) return `${m} min`;
	return `${Math.floor(m / 60)} h ${String(m % 60).padStart(2, '0')} min`;
}

/** A position in the audio: "4:05", "1:02:09". */
export function clock(seconds: number): string {
	const s = Math.max(0, Math.floor(seconds));
	const h = Math.floor(s / 3600);
	const m = Math.floor((s % 3600) / 60);
	const ss = String(s % 60).padStart(2, '0');
	return h ? `${h}:${String(m).padStart(2, '0')}:${ss}` : `${m}:${ss}`;
}

/** What is left to hear: "faltam 8 min", "falta 1 min". */
export function left(position: number, duration: number): string {
	const rest = Math.max(0, duration - position);
	if (rest < 60) return 'falta menos de 1 min';
	const l = length(rest);
	return (l === '1 min' ? 'falta ' : 'faltam ') + l;
}

/** The index of the item playing at second t (items in time order), -1 before the first. */
export function indexAt(items: readonly { start: number }[], t: number): number {
	let lo = 0;
	let hi = items.length - 1;
	let found = -1;
	while (lo <= hi) {
		const mid = (lo + hi) >> 1;
		if (items[mid].start <= t + 0.001) {
			found = mid;
			lo = mid + 1;
		} else {
			hi = mid - 1;
		}
	}
	return found;
}

/** The passage being said at t: the last that started, while it lasts or
 * until the next one (pauses keep the one before). */
export function passageAt(passages: readonly Passage[], t: number): number {
	return indexAt(passages, t);
}

export function chapterAt(chapters: readonly Chapter[], t: number): number {
	return Math.max(0, indexAt(chapters, t));
}

/** Where "previous chapter" goes: the start of this chapter, or the one
 * before when this one started less than 3 seconds ago. */
export function previousChapterStart(chapters: readonly Chapter[], t: number): number {
	if (!chapters.length) return 0;
	const i = chapterAt(chapters, t);
	if (t - chapters[i].start > 3 || i === 0) return chapters[i].start;
	return chapters[i - 1].start;
}

export function nextChapterStart(chapters: readonly Chapter[], t: number): number | null {
	const i = indexAt(chapters, t);
	return i + 1 < chapters.length ? chapters[i + 1].start : null;
}

/** "Machado de Assis · 12 min", what goes under a title. */
export function byline(t: Pick<Title, 'author' | 'durationSeconds'>): string {
	return [t.author, t.durationSeconds ? length(t.durationSeconds) : ''].filter(Boolean).join(' · ');
}

/** The image of a title: its cover, else a video's frame, else none (a
 * cover is drawn from its name). */
export function picture(t: Pick<Title, 'coverUrl' | 'thumbnailUrl'>): string | null {
	return t.coverUrl || t.thumbnailUrl || null;
}

/** One of the brand's colors for a drawn cover, always the same for a title. */
export const COVER_COLORS = ['amarelo', 'laranja', 'vermelho', 'faixa'] as const;
export function coverColor(id: string): (typeof COVER_COLORS)[number] {
	// FNV-1a: close ids still land on different colors.
	let h = 0x811c9dc5;
	for (const c of id) {
		h ^= c.charCodeAt(0);
		h = Math.imul(h, 0x01000193) >>> 0;
	}
	return COVER_COLORS[h % COVER_COLORS.length];
}

/** The titles of each format, in FORMAT_ORDER, leaving out formats with none. */
export function byFormat<T extends Pick<Title, 'format'>>(titles: readonly T[]): { format: Format; titles: T[] }[] {
	return FORMAT_ORDER.map((format) => ({ format, titles: titles.filter((t) => t.format === format) })).filter(
		(g) => g.titles.length > 0
	);
}

/** The initials a small drawn cover shows: "Dom Casmurro" → "DC", "O
 * Alienista" → "A" (articles and short words are left out). */
const SMALL = new Set(['o', 'a', 'os', 'as', 'um', 'uma', 'de', 'da', 'do', 'das', 'dos', 'e', 'the', 'el', 'la']);
export function initials(name: string): string {
	const words = name.split(/[\s\-:,.!?#]+/).filter((w) => w && /\p{L}|\p{N}/u.test(w));
	const main = words.filter((w) => !SMALL.has(w.toLowerCase()));
	return (main.length ? main : words)
		.slice(0, 2)
		.map((w) => [...w][0].toUpperCase())
		.join('');
}

export const SPEEDS = [0.8, 1, 1.25, 1.5, 2] as const;

export function speedName(r: number): string {
	return String(r).replace('.', ',') + '×';
}

const SERVICE_NAMES: Record<string, string> = {
	edge: 'Edge',
	google: 'Google',
	azure: 'Azure',
	elevenlabs: 'ElevenLabs',
	gemini: 'Gemini',
	openai: 'OpenAI',
	tone: 'tom de teste'
};
// ElevenLabs names its voices by ID; these are the defaults (docs/adr/0048).
const VOICE_NAMES: Record<string, string> = { EXAVITQu4vr4xnSDxMaL: 'Sarah', nPczCjzI2devNBz1zQrb: 'Brian' };

/** Who narrates, from the API's "provider/voice": "ElevenLabs, Brian", "Edge, Antonio". */
export function narratorName(narrator: string): string {
	const [service, ...rest] = narrator.split('/');
	if (!service) return '';
	const id = rest.join('/');
	const voice = VOICE_NAMES[id] ?? id.match(/(?:Chirp3-HD-|^[a-z]{2}-[A-Z]{2}-)([A-Za-z]+?)(?:Multilingual)?(?:Neural)?$/)?.[1] ?? id;
	const name = SERVICE_NAMES[service] ?? service;
	return voice && service !== 'tone' ? `${name}, ${voice}` : name;
}
