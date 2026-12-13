import { describe, expect, it } from 'vitest';
import {
	byFormat,
	byline,
	narratorName,
	chapterAt,
	clock,
	coverColor,
	COVER_COLORS,
	formatName,
	initials,
	left,
	length,
	nextChapterStart,
	passageAt,
	picture,
	previousChapterStart,
	speedName
} from './listen';

describe('lengths and times', () => {
	it('says a length as people do', () => {
		expect(length(45)).toBe('45 s');
		expect(length(12 * 60 + 20)).toBe('12 min');
		expect(length(3909)).toBe('1 h 05 min');
		expect(length(-3)).toBe('0 s');
	});
	it('writes a position in the audio', () => {
		expect(clock(0)).toBe('0:00');
		expect(clock(245.9)).toBe('4:05');
		expect(clock(3729)).toBe('1:02:09');
	});
	it('says what is left', () => {
		expect(left(100, 600)).toBe('faltam 8 min');
		expect(left(0, 70)).toBe('falta 1 min');
		expect(left(590, 600)).toBe('falta menos de 1 min');
	});
	it('writes a speed the Brazilian way', () => {
		expect(speedName(1.25)).toBe('1,25×');
		expect(speedName(1)).toBe('1×');
	});
});

const chapters = [
	{ title: 'Abertura', start: 0, end: 10 },
	{ title: 'Um', start: 10, end: 60 },
	{ title: 'Dois', start: 60, end: 120 }
];
const passages = [
	{ start: 1, end: 4, text: 'a', chapter: 0 },
	{ start: 5, end: 9, text: 'b', chapter: 0 },
	{ start: 11, end: 30, text: 'c', chapter: 1 }
];

describe('where a title is', () => {
	it('finds the passage being said, keeping it through the pause after it', () => {
		expect(passageAt(passages, 0.5)).toBe(-1);
		expect(passageAt(passages, 1)).toBe(0);
		expect(passageAt(passages, 4.5)).toBe(0);
		expect(passageAt(passages, 5)).toBe(1);
		expect(passageAt(passages, 99)).toBe(2);
		expect(passageAt([], 3)).toBe(-1);
	});
	it('finds the chapter', () => {
		expect(chapterAt(chapters, 0)).toBe(0);
		expect(chapterAt(chapters, 59.9)).toBe(1);
		expect(chapterAt(chapters, 60)).toBe(2);
	});
	it('goes back to the start of the chapter, or to the one before right after it starts', () => {
		expect(previousChapterStart(chapters, 30)).toBe(10);
		expect(previousChapterStart(chapters, 11)).toBe(0);
		expect(previousChapterStart(chapters, 2)).toBe(0);
		expect(previousChapterStart([], 2)).toBe(0);
	});
	it('goes to the next chapter, or nowhere after the last', () => {
		expect(nextChapterStart(chapters, 5)).toBe(10);
		expect(nextChapterStart(chapters, 61)).toBeNull();
	});
});

describe('titles', () => {
	it('names formats', () => {
		expect(formatName('audiobook')).toBe('Audiolivro');
		expect(formatName('documentary', true)).toBe('Documentários em áudio');
	});
	it('writes the line under a title', () => {
		expect(byline({ author: 'Machado de Assis', durationSeconds: 720 })).toBe('Machado de Assis · 12 min');
		expect(byline({ author: '', durationSeconds: 720 })).toBe('12 min');
	});
	it('picks the picture', () => {
		expect(picture({ coverUrl: 'c', thumbnailUrl: 't' })).toBe('c');
		expect(picture({ coverUrl: null, thumbnailUrl: 't' })).toBe('t');
		expect(picture({ coverUrl: null, thumbnailUrl: null })).toBeNull();
	});
	it('draws a cover in a brand color, always the same for a title', () => {
		expect(COVER_COLORS).toContain(coverColor('abc'));
		expect(coverColor('abc')).toBe(coverColor('abc'));
		const ids = ['1', '2', '3', '4', '5', '6', '7', '8'].map((d) => `${d.repeat(8)}-${d.repeat(4)}-4${d.repeat(3)}`);
		expect(new Set(ids.map(coverColor)).size).toBeGreaterThan(2);
	});
	it('writes the initials of a small cover', () => {
		expect(initials('Dom Casmurro')).toBe('DC');
		expect(initials('O Alienista')).toBe('A');
		expect(initials('Conversa de Redação #12: a eleição em dados')).toBe('CR');
		expect(initials('A')).toBe('A');
		expect(initials('')).toBe('');
	});
	it('groups by format in the home order, leaving out empty ones', () => {
		const groups = byFormat([
			{ id: 1, format: 'audiobook' as const },
			{ id: 2, format: 'microbook' as const },
			{ id: 3, format: 'audiobook' as const }
		]);
		expect(groups.map((g) => [g.format, g.titles.map((t) => t.id)])).toEqual([
			['microbook', [2]],
			['audiobook', [1, 3]]
		]);
	});
});

describe('narratorName', () => {
	it('names the service and the voice', () => {
		expect(narratorName('elevenlabs/nPczCjzI2devNBz1zQrb')).toBe('ElevenLabs, Brian');
		expect(narratorName('edge/pt-BR-AntonioNeural')).toBe('Edge, Antonio');
		expect(narratorName('edge/pt-BR-ThalitaMultilingualNeural')).toBe('Edge, Thalita');
		expect(narratorName('google/pt-BR-Chirp3-HD-Charon')).toBe('Google, Charon');
		expect(narratorName('gemini/Kore')).toBe('Gemini, Kore');
		expect(narratorName('elevenlabs/outra-voz')).toBe('ElevenLabs, outra-voz');
		expect(narratorName('tone/tone')).toBe('tom de teste');
		expect(narratorName('')).toBe('');
	});
});
