import { describe, expect, it } from 'vitest';
import { labelOf, sentencesIn, toneOf, wordsOf, workLine, TONES } from './listen';
import { listenerId, newListenerId } from './listener';
import { fromServer, merge } from './progress';

function memory() {
	const data = new Map<string, string>();
	return { getItem: (k: string) => data.get(k) ?? null, setItem: (k: string, v: string) => void data.set(k, v) };
}

describe('listenerId', () => {
	it('is made once and kept', () => {
		const m = memory();
		const id = listenerId(m);
		expect(id).toMatch(/^ouvinte-[0-9a-f]{16}$/);
		expect(listenerId(m)).toBe(id);
	});
	it('replaces a kept id the API would refuse', () => {
		const m = memory();
		m.setItem('ouvir.ouvinte', 'x y');
		expect(listenerId(m)).toMatch(/^ouvinte-/);
	});
	it('is empty without storage', () => {
		expect(listenerId(undefined)).toBe('');
	});
	it('takes its digits from the random source', () => {
		expect(newListenerId((n) => new Uint8Array(n).fill(171))).toBe('ouvinte-abababababababab');
	});
});

describe('the shelf joined with the API', () => {
	const at = (s: string) => Date.parse(s);
	it('reads the places of GET /me', () => {
		const shelf = fromServer([
			{ id: 'a', durationSeconds: 600, me: { id: 'a', position: 120, finished: false, stars: 0, saved: false, updatedAt: '2026-12-10T10:00:00Z' } },
			{ id: 'b', durationSeconds: 300, me: null },
			{ id: 'c', durationSeconds: 0, me: { id: 'c', position: 1, finished: false, stars: 0, saved: false } }
		]);
		expect(shelf).toEqual({ a: { position: 120, duration: 600, at: at('2026-12-10T10:00:00Z'), finished: false } });
	});
	it('keeps the newer place and sends what only this browser knows', () => {
		const local = {
			a: { position: 50, duration: 600, at: at('2026-12-09T10:00:00Z'), finished: false },
			b: { position: 90, duration: 300, at: at('2026-12-11T10:00:00Z'), finished: false },
			c: { position: 10, duration: 100, at: 1, finished: false }
		};
		const server = {
			a: { position: 120, duration: 600, at: at('2026-12-10T10:00:00Z'), finished: false },
			b: { position: 30, duration: 300, at: at('2026-12-10T10:00:00Z'), finished: false }
		};
		const { shelf, send } = merge(local, server);
		expect(shelf.a.position).toBe(120);
		expect(shelf.b.position).toBe(90);
		expect(shelf.c.position).toBe(10);
		expect(send.sort()).toEqual(['b', 'c']);
	});
});

describe('words in time', () => {
	it('shares the sentence time by letters, a pause after punctuation', () => {
		const w = wordsOf({ text: 'Era uma vez, enfim.', start: 10, end: 20 });
		expect(w.map((x) => x.text)).toEqual(['Era', 'uma', 'vez,', 'enfim.']);
		expect(w[0].start).toBe(10);
		expect(w.at(-1)!.end).toBe(20);
		for (let i = 1; i < w.length; i++) expect(w[i].start).toBeCloseTo(w[i - 1].end);
		// "vez," (3 letters and a comma) lasts longer than "uma" (3 letters).
		expect(w[2].end - w[2].start).toBeGreaterThan(w[1].end - w[1].start);
	});
	it('has no words in an empty sentence', () => {
		expect(wordsOf({ text: '  ', start: 0, end: 1 })).toEqual([]);
	});
	it('finds the sentences of a passage by time', () => {
		const p = { start: 3, end: 13, text: 'Uma. Duas.', chapter: 0 };
		const s = [
			{ start: 3, end: 8, text: 'Uma.', chapter: 0 },
			{ start: 8, end: 13, text: 'Duas.', chapter: 0 },
			{ start: 13, end: 20, text: 'Três.', chapter: 0 }
		];
		expect(sentencesIn(p, s).map((x) => x.text)).toEqual(['Uma.', 'Duas.']);
		expect(sentencesIn(p, undefined)).toEqual([p]);
	});
});

describe('curation on screen', () => {
	it('names a title by its label, else its format', () => {
		expect(labelOf({ format: 'audiobook', label: 'conto' })).toBe('conto');
		expect(labelOf({ format: 'podcast' })).toBe('podcast');
	});
	it('says the genre and the year', () => {
		expect(workLine({ genre: 'romance', year: 1899 })).toBe('Romance · 1899');
		expect(workLine({})).toBe('');
	});
	it('uses the tone the curation chose, else one of the brand', () => {
		expect(toneOf({ id: 'x', cover: { lines: ['A'], tone: 'papel' } })).toBe('papel');
		expect(TONES).toContain(toneOf({ id: 'x', cover: { lines: ['A'], tone: 'roxo' } }));
		expect(toneOf({ id: 'x' })).toBe(toneOf({ id: 'x' }));
	});
});
