import { describe, expect, it } from 'vitest';
import type { Job } from './api';
import { doneKey, encodingText, isActive, newest, resuggestNote, running } from './jobs';

const job = (type: string, status: Job['status'], extra: Partial<Job> = {}): Job => ({
	id: `${type}-${status}`,
	assetId: 'a',
	type,
	label: type,
	canRerun: true,
	status,
	progress: 0,
	error: null,
	input: null,
	createdAt: '',
	startedAt: null,
	completedAt: null,
	...extra
});

describe('jobs', () => {
	it('knows which jobs are still going', () => {
		expect(isActive(job('x', 'pending'))).toBe(true);
		expect(isActive(job('x', 'running'))).toBe(true);
		expect(isActive(job('x', 'done'))).toBe(false);
		expect(isActive(undefined)).toBe(false);
		const jobs = [job('hls', 'failed', { id: 'old' }), job('hls', 'running', { id: 'new' }), job('audio', 'pending')];
		expect(newest(jobs, 'hls')?.id).toBe('new');
		expect(running(jobs, 'audio')).toBe(true);
		expect(running(jobs, 'thumb')).toBe(false);
	});

	it('loads a result once per finished run', () => {
		expect(doneKey(job('x', 'done', { completedAt: 't1' }))).toBe('t1');
		expect(doneKey(job('x', 'failed', { completedAt: 't1' }))).toBeNull();
		expect(doneKey(job('x', 'running'))).toBeNull();
		expect(doneKey(undefined)).toBeNull();
	});

	it('says how encoding goes', () => {
		expect(encodingText(undefined)).toMatch(/aparece aqui quando a codificação terminar/);
		expect(encodingText(undefined, 'text')).toMatch(/narração/);
		expect(encodingText(undefined, 'audio')).toMatch(/o áudio aparece aqui/);
		expect(encodingText(job('transcode-hls', 'running'))).toBe('Codificando o vídeo…');
		expect(encodingText(job('transcode-hls', 'running', { progress: 42 }))).toBe('Codificando o vídeo… 42%');
	});

	it('says what suggesting clips again does', () => {
		const clip = (edited: boolean, origin: 'suggested' | 'quote' = 'suggested') => ({
			editedAt: edited ? '2026-11-10' : null,
			origin
		});
		expect(resuggestNote(null)).toBe('');
		expect(resuggestNote([])).toBe('');
		expect(resuggestNote([clip(false), clip(false)])).toBe('Isso troca os 2 cortes sugeridos por sugestões novas.');
		expect(resuggestNote([clip(true)])).toBe('O corte que você criou ou editou fica; as sugestões novas entram ao lado dele.');
		expect(resuggestNote([clip(true), clip(false, 'quote'), clip(false)])).toBe(
			'Isso troca o outro corte por sugestões novas. Os 2 cortes que você criou ou editou ficam.'
		);
	});
});
