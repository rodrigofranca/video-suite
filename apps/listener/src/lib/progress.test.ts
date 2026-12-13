import { describe, expect, it } from 'vitest';
import { finished, forget, inProgress, isFinished, read, record, resumeAt, write } from './progress';

function memory() {
	const data = new Map<string, string>();
	return { getItem: (k: string) => data.get(k) ?? null, setItem: (k: string, v: string) => void data.set(k, v) };
}

describe('progress', () => {
	it('keeps where each title was left', () => {
		let shelf = record({}, 'a', 120, 720, 1);
		shelf = record(shelf, 'b', 30, 600, 2);
		shelf = record(shelf, 'c', 2, 600, 3); // barely begun
		expect(inProgress(shelf)).toEqual(['b', 'a']);
		expect(resumeAt(shelf, 'a')).toBe(118);
		expect(resumeAt(shelf, 'c')).toBe(0);
		expect(resumeAt(shelf, 'none')).toBe(0);
	});

	it('finishes a title near its end, and starts it over', () => {
		expect(isFinished(705, 720)).toBe(true);
		expect(isFinished(5000, 5050)).toBe(true);
		expect(isFinished(600, 720)).toBe(false);
		const shelf = record({}, 'a', 710, 720, 1);
		expect(finished(shelf)).toEqual(['a']);
		expect(inProgress(shelf)).toEqual([]);
		expect(resumeAt(shelf, 'a')).toBe(0);
		expect(finished(record(shelf, 'a', 1, 720, 2))).toEqual([]);
	});

	it('ignores positions without a length', () => {
		expect(record({}, 'a', 10, 0)).toEqual({});
		expect(record({}, 'a', 10, NaN)).toEqual({});
	});

	it('reads and writes the browser storage, surviving garbage', () => {
		const s = memory();
		expect(read(s)).toEqual({});
		write(s, record({}, 'a', 60, 600, 1));
		expect(read(s).a.position).toBe(60);
		s.setItem('ouvir.progresso', '{nope');
		expect(read(s)).toEqual({});
		s.setItem('ouvir.progresso', '[1]');
		expect(read(s)).toEqual({});
		expect(read(undefined)).toEqual({});
		expect(forget(record({}, 'a', 60, 600), 'a')).toEqual({});
	});
});
