import { describe, expect, it } from 'vitest';
import type { Clip, ClipExport, Preset } from './api';
import { clipState, describeExport, faceStatus, groupClips, presetExtras, rowAction, stateInBar, stateInLine } from './clips';
import { blankPreset } from './presets';

const ex = (extra: Partial<ClipExport>): ClipExport => ({
	format: 'vertical',
	jobId: 'j',
	status: 'done',
	progress: 100,
	error: null,
	captions: false,
	ready: true,
	...extra
});

const clip = (id: string, extra: Partial<Clip>) => ({ id, start: 0, origin: 'suggested', score: null, rank: 1, exports: [], ...extra }) as Clip;

describe('the list of clips', () => {
	it('has the quotes in the order of the video and the suggestions best first', () => {
		const groups = groupClips([
			clip('q-late', { origin: 'quote', start: 90 }),
			clip('s-7', { score: 7, rank: 2 }),
			clip('q-early', { origin: 'quote', start: 12 }),
			clip('s-9', { score: 9, rank: 1 }),
			clip('s-7-first', { score: 7, rank: 1 })
		]);
		expect(groups.quotes.map((c) => c.id)).toEqual(['q-early', 'q-late']);
		expect(groups.suggested.map((c) => c.id)).toEqual(['s-9', 's-7-first', 's-7']);
	});

	it('says how the exports of a clip stand, taken together', () => {
		expect(clipState({ exports: [] })).toEqual({ kind: 'none' });
		const running = ex({ format: 'vertical-face', status: 'running', progress: 40, ready: false });
		const ready = ex({ format: 'original' });
		const failed = ex({ format: 'vertical-blur', status: 'failed', ready: false, error: 'no disk' });
		// One being made is said first, then the files, then the failure.
		expect(clipState({ exports: [ready, running] })).toEqual({ kind: 'exporting', export: running });
		expect(clipState({ exports: [failed, ready] })).toEqual({ kind: 'ready', files: [ready], outdated: false });
		expect(clipState({ exports: [failed] })).toEqual({ kind: 'failed', export: failed });
		// Files cut before the clip was edited ask for a new export, unless a newer one exists.
		const old = ex({ format: 'vertical', outdated: true });
		expect(clipState({ exports: [old] })).toMatchObject({ kind: 'ready', outdated: true });
		expect(clipState({ exports: [old, ready] })).toMatchObject({ kind: 'ready', outdated: false });
	});

	it('writes the state in the line and in the bar of the chosen clip', () => {
		const running = clipState({ exports: [ex({ format: 'vertical-face', status: 'running', progress: 40, ready: false })] });
		expect(stateInLine(running)).toEqual({ text: 'exportando… 40%', tone: '' });
		expect(stateInBar(running)).toEqual({ text: 'exportando 9:16 rosto…', tone: '' });
		const pending = clipState({ exports: [ex({ status: 'pending', progress: 0, ready: false })] });
		expect(stateInLine(pending).text).toBe('exportando…');

		const one = clipState({ exports: [ex({ format: 'vertical-face' })] });
		expect(stateInLine(one)).toEqual({ text: '✓ pronto', tone: 'ok' });
		expect(stateInBar(one)).toEqual({ text: '✓ 9:16 rosto pronto', tone: 'ok' });
		const two = clipState({ exports: [ex({ format: 'vertical-face' }), ex({ format: 'original' })] });
		expect(stateInLine(two).text).toBe('✓ 2 prontos');
		expect(stateInBar(two).text).toBe('✓ 2 arquivos prontos');

		const old = clipState({ exports: [ex({ outdated: true })] });
		expect(stateInLine(old)).toEqual({ text: '! exportar de novo', tone: 'atencao' });
		expect(stateInBar(old)).toEqual({ text: '! feito antes da edição', tone: 'atencao' });

		const failed = clipState({ exports: [ex({ format: 'original', status: 'failed', ready: false })] });
		expect(stateInLine(failed)).toEqual({ text: '✗ falhou', tone: 'erro' });
		expect(stateInBar(failed)).toEqual({ text: '✗ Original falhou', tone: 'erro' });

		expect(stateInLine(clipState({ exports: [] }))).toEqual({ text: '', tone: '' });
		expect(stateInBar(clipState({ exports: [] }))).toEqual({ text: '', tone: '' });
	});
});

describe('the table of clips', () => {
	it('offers each row its next step', () => {
		expect(rowAction(clipState({ exports: [] }))).toEqual({ kind: 'export', label: 'Exportar' });
		expect(rowAction(clipState({ exports: [ex({ status: 'failed', ready: false })] }))).toEqual({ kind: 'export', label: 'Exportar' });
		expect(rowAction(clipState({ exports: [ex({ status: 'running', ready: false, progress: 40 })] }))).toEqual({ kind: 'none' });
		expect(rowAction(clipState({ exports: [ex({ format: 'vertical-face' })] }))).toEqual({ kind: 'download', format: 'vertical-face' });
		expect(rowAction(clipState({ exports: [ex({}), ex({ format: 'original' })] }))).toEqual({ kind: 'files', label: 'Baixar · 2' });
		expect(rowAction(clipState({ exports: [ex({ outdated: true })] }))).toEqual({ kind: 'export', label: 'Exportar de novo' });
	});
});

describe('clips in words', () => {
	it('says how a 9:16 face export will be framed', () => {
		const clip = (faceCoverage: number | null, faceFollows: 'speaker' | 'face' | null = null, facePeople: number | null = null) => ({
			faceCoverage,
			faceFollows,
			facePeople
		});
		expect(faceStatus(clip(null), true)).toBe('Procurando rostos…');
		expect(faceStatus(clip(null), false)).toBe('Os rostos ainda não foram procurados: sai centralizado');
		expect(faceStatus(clip(0.2), false)).toBe('Poucos rostos encontrados: sai centralizado');
		expect(faceStatus(clip(0.9, 'speaker', 2), false)).toBe('Segue quem fala · 2 pessoas');
		expect(faceStatus(clip(0.756, 'face', 1), false)).toBe('Rosto em 76% do corte');
	});

	it('describes an exported file', () => {
		expect(describeExport(ex({}))).toBe('');
		expect(describeExport(ex({ framing: 'center' }))).toBe('centralizado');
		expect(describeExport(ex({ jumpCuts: true, durationSeconds: 30.6, framing: 'center' }))).toBe('31 s, cortes secos · centralizado');
		// The style's own color and the one-word style's capitals go unsaid.
		expect(describeExport(ex({ captions: true, captionStyle: 'highlight', captionColor: 'yellow' }))).toBe('Palavra destacada');
		expect(describeExport(ex({ captions: true, captionStyle: 'one-word', captionCaps: true }))).toBe('Uma palavra por vez');
		expect(
			describeExport(
				ex({
					captions: true,
					captionStyle: 'box',
					captionPosition: 'top',
					captionColor: 'pink',
					captionCaps: true,
					captionLanguage: 'es',
					translatedFrom: 'en',
					preset: 'Canal',
					intro: true,
					watermark: true
				})
			)
		).toBe("Caixa na palavra, em cima, rosa, maiúsculas, espanhol · Canal (abertura + marca-d'água)");
	});

	it('says what a preset adds', () => {
		const p = { ...blankPreset(), id: 'p', createdAt: '', updatedAt: '' } as Preset;
		const vignettes = [
			{ id: 'v1', name: 'Wide logo', filename: '', sizeBytes: 1, createdAt: '', usedBy: [] },
			{ id: 'v2', name: 'Tall logo', filename: '', sizeBytes: 1, createdAt: '', usedBy: [] }
		];
		const marks = [{ id: 'w', name: 'Badge', filename: '', sizeBytes: 1, width: 8, height: 8, createdAt: '', usedBy: [] }];
		expect(presetExtras(p, vignettes, marks)).toBe('');
		// The vertical version is named first; either one is enough.
		expect(presetExtras({ ...p, introHorizontalId: 'v1', introVerticalId: 'v2' }, vignettes, marks)).toBe('a abertura “Tall logo”');
		expect(presetExtras({ ...p, outroHorizontalId: 'v1', watermarkId: 'w' }, vignettes, marks)).toBe(
			"o encerramento “Wide logo” e a marca-d'água “Badge”"
		);
		expect(
			presetExtras({ ...p, introVerticalId: 'v2', outroHorizontalId: 'v1', watermarkId: 'w' }, vignettes, marks)
		).toBe("a abertura “Tall logo”, o encerramento “Wide logo” e a marca-d'água “Badge”");
	});
});
