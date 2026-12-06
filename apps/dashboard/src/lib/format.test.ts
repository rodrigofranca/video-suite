import { describe, expect, it } from 'vitest';
import { describeCaptions, formatBytes, formatClock, formatCost, formatClockTenths, formatDay, formatDuration, formatLength, formatSeconds, formatTokens, formatUsd, inWords, isoDuration, languageName, plural, stateOf } from './format';

describe('numbers and names, as Brazilian Portuguese writes them', () => {
	it('uses the decimal comma', () => {
		expect(formatBytes(4_400_000)).toBe('4,2 MB');
		expect(formatBytes(432_000_000)).toBe('412 MB');
		expect(formatBytes(950)).toBe('950 B');
		expect(formatSeconds(4.73)).toBe('4,7 s');
		expect(formatTokens(12_300)).toBe('12K');
		expect(formatTokens(4_100)).toBe('4,1K');
		expect(formatUsd(0.00035)).toBe('US$ 0,00035');
		expect(formatUsd(3.4)).toBe('US$ 3,40');
		expect(formatDuration('2026-12-05T10:00:00Z', '2026-12-05T10:00:03.44Z')).toBe('3,4 s');
		expect(formatDuration('2026-12-05T10:00:00Z', '2026-12-05T10:02:05Z')).toBe('2 min 5 s');
	});

	it('names a language and a state', () => {
		expect(languageName('en')).toBe('inglês');
		expect(languageName('pt')).toBe('português');
		expect(stateOf('ready')).toEqual({ word: 'Pronto', tone: 'ok' });
		expect(stateOf('running')).toEqual({ word: 'Rodando', tone: 'atencao' });
		expect(stateOf('other')).toEqual({ word: 'other', tone: 'aberto' });
	});

	it('counts and lists in words', () => {
		expect(plural(1, 'corte', 'cortes')).toBe('1 corte');
		expect(plural(3, 'corte', 'cortes')).toBe('3 cortes');
		expect(inWords([])).toBe('');
		expect(inWords(['a'])).toBe('a');
		expect(inWords(['a', 'b'])).toBe('a e b');
		expect(inWords(['a', 'b', 'c'])).toBe('a, b e c');
	});
});

describe('times', () => {
	it('writes a day short, with the year when it is another one', () => {
		const today = new Date('2026-12-05T12:00:00');
		expect(formatDay('2026-12-04T12:00:00', today)).toBe('4 dez');
		expect(formatDay('2025-03-21T12:00:00', today)).toBe('21 mar 2025');
	});

	it('writes how long a video is in round words', () => {
		expect(formatLength(44.6)).toBe('45 s');
		expect(formatLength(38 * 60 + 10)).toBe('38 min');
		expect(formatLength(2 * 3600 + 14 * 60)).toBe('2 h 14 min');
		expect(formatLength(3600)).toBe('1 h');
	});

	it('writes a moment of the video, and its datetime', () => {
		expect(formatClock(763)).toBe('12:43');
		expect(formatClock(3737)).toBe('1:02:17');
		expect(formatClockTenths(68.44)).toBe('1:08,4');
		expect(isoDuration(763)).toBe('PT12M43S');
		expect(isoDuration(3737)).toBe('PT1H2M17S');
		expect(isoDuration(5)).toBe('PT5S');
		expect(isoDuration(3600)).toBe('PT1H0M0S');
	});
});

describe('the cost of a group of calls', () => {
	it('marks what has no price', () => {
		expect(formatCost({ calls: 3, unpricedCalls: 0, costUsd: 0.00039 })).toBe('US$ 0,00039');
		expect(formatCost({ calls: 3, unpricedCalls: 1, costUsd: 0.00039 })).toBe('US$ 0,00039+');
		expect(formatCost({ calls: 3, unpricedCalls: 3, costUsd: 0 })).toBe('—');
	});
});

describe('a preset in words', () => {
	const captions = { captions: true, captionStyle: 'box', captionPosition: 'bottom', captionColor: '', captionCaps: null, captionLanguage: '' };
	it('says what its captions are', () => {
		expect(describeCaptions(captions)).toBe('Caixa na palavra · idioma do vídeo');
		expect(describeCaptions({ ...captions, captionPosition: 'top', captionColor: 'pink', captionCaps: true, captionLanguage: 'en' })).toBe(
			'Caixa na palavra, em cima, rosa, maiúsculas · inglês'
		);
		expect(describeCaptions({ ...captions, captions: false })).toBe('Sem legenda');
	});
});
