import { styleColor, type Clip, type ClipExport, type ClipFormat, type Preset, type Vignette, type Watermark } from './api';
import {
	captionColorLabel,
	captionPositionLabel,
	captionStyleLabel,
	clipFormatLabel,
	inWords,
	languageName
} from './format';
import { isActive } from './jobs';

// What the clips show in words, and how their list is put together
// (docs/adr/0037, 0042, 0043). Plain functions, so they are tested without a browser.

/** The two groups of the list: the clips made from a quote, in the order of the video, and the suggested ones, best first. */
export function groupClips(clips: Clip[]): { quotes: Clip[]; suggested: Clip[] } {
	return {
		quotes: clips.filter((c) => c.origin === 'quote').sort((a, b) => a.start - b.start),
		suggested: clips.filter((c) => c.origin !== 'quote').sort((a, b) => (b.score ?? 0) - (a.score ?? 0) || a.rank - b.rank)
	};
}

/** How a clip's exports stand, taken together: one is being made, files are ready, the last one failed, or there is none. */
export type ClipState =
	| { kind: 'none' }
	| { kind: 'exporting'; export: ClipExport }
	| { kind: 'ready'; files: ClipExport[]; outdated: boolean }
	| { kind: 'failed'; export: ClipExport };

export function clipState(clip: Pick<Clip, 'exports'>): ClipState {
	const active = clip.exports.find(isActive);
	if (active) return { kind: 'exporting', export: active };
	const files = clip.exports.filter((e) => e.ready);
	// Files made before the clip was edited no longer show it: they ask for a new export.
	if (files.length > 0) return { kind: 'ready', files, outdated: files.every((e) => e.outdated) };
	const failed = clip.exports.find((e) => e.status === 'failed');
	return failed ? { kind: 'failed', export: failed } : { kind: 'none' };
}

/** The tone of the design system's states: '' is the plain one. */
export type Tone = '' | 'ok' | 'erro' | 'atencao';

/** A clip's state in its line of the list: "✓ pronto", "exportando… 40%", "✗ falhou". */
export function stateInLine(state: ClipState): { text: string; tone: Tone } {
	switch (state.kind) {
		case 'exporting':
			return { text: `exportando…${state.export.progress > 0 ? ` ${state.export.progress}%` : ''}`, tone: '' };
		case 'ready':
			if (state.outdated) return { text: '! exportar de novo', tone: 'atencao' };
			return { text: state.files.length === 1 ? '✓ pronto' : `✓ ${state.files.length} prontos`, tone: 'ok' };
		case 'failed':
			return { text: '✗ falhou', tone: 'erro' };
		default:
			return { text: '', tone: '' };
	}
}

/** What a clip's row offers in the table of clips (docs/adr/0043): nothing while it exports, its file, its files, or an export. */
export type RowAction =
	| { kind: 'none' }
	| { kind: 'export'; label: string }
	| { kind: 'download'; format: ClipFormat }
	| { kind: 'files'; label: string };

export function rowAction(state: ClipState): RowAction {
	switch (state.kind) {
		case 'exporting':
			return { kind: 'none' };
		case 'ready':
			if (state.outdated) return { kind: 'export', label: 'Exportar de novo' };
			return state.files.length === 1
				? { kind: 'download', format: state.files[0].format }
				: { kind: 'files', label: `Baixar · ${state.files.length}` };
		default:
			return { kind: 'export', label: 'Exportar' };
	}
}

/** A clip's state in the bar of the chosen clip, with the format: "✓ 9:16 rosto pronto". Empty without exports. */
export function stateInBar(state: ClipState): { text: string; tone: Tone } {
	switch (state.kind) {
		case 'exporting':
			return { text: `exportando ${clipFormatLabel(state.export.format)}…`, tone: '' };
		case 'ready':
			if (state.outdated) return { text: '! feito antes da edição', tone: 'atencao' };
			return {
				text:
					state.files.length === 1
						? `✓ ${clipFormatLabel(state.files[0].format)} pronto`
						: `✓ ${state.files.length} arquivos prontos`,
				tone: 'ok'
			};
		case 'failed':
			return { text: `✗ ${clipFormatLabel(state.export.format)} falhou`, tone: 'erro' };
		default:
			return { text: '', tone: '' };
	}
}

/** How a '9:16 rosto' export will be framed, before there is one. */
export function faceStatus(clip: Pick<Clip, 'faceCoverage' | 'faceFollows' | 'facePeople'>, tracking: boolean): string {
	if (clip.faceCoverage === null) return tracking ? 'Procurando rostos…' : 'Os rostos ainda não foram procurados: sai centralizado';
	if (clip.faceCoverage < 0.3) return 'Poucos rostos encontrados: sai centralizado';
	if (clip.faceFollows === 'speaker') return `Segue quem fala · ${clip.facePeople} pessoas`;
	return `Rosto em ${Math.round(clip.faceCoverage * 100)}% do corte`;
}

/** What an exported file has: "31 s, cortes secos · centralizado · Karaokê, em cima, maiúsculas · Canal (abertura + marca-d'água)". */
export function describeExport(ex: ClipExport): string {
	const parts: string[] = [];
	if (ex.jumpCuts) parts.push(`${ex.durationSeconds ? `${Math.round(ex.durationSeconds)} s, ` : ''}cortes secos`);
	if (ex.framing === 'center') parts.push('centralizado');
	if (ex.captions) {
		const style = ex.captionStyle ?? 'lines';
		const look = [captionStyleLabel(style)];
		if (ex.captionPosition && ex.captionPosition !== 'bottom') look.push(captionPositionLabel(ex.captionPosition).toLowerCase());
		if (ex.captionColor && ex.captionColor !== styleColor[style]) look.push(captionColorLabel(ex.captionColor).toLowerCase());
		if (ex.captionCaps && ex.captionStyle !== 'one-word') look.push('maiúsculas');
		if (ex.translatedFrom && ex.captionLanguage) look.push(languageName(ex.captionLanguage));
		parts.push(look.join(', '));
	}
	if (ex.preset) {
		const extras = [ex.intro && 'abertura', ex.outro && 'encerramento', ex.watermark && "marca-d'água"].filter(Boolean);
		parts.push(ex.preset + (extras.length > 0 ? ` (${extras.join(' + ')})` : ''));
	}
	return parts.join(' · ');
}

/** What a preset adds to an export besides captions, or '': "a abertura “Logo” e a marca-d'água “Selo”". */
export function presetExtras(p: Preset, vignettes: Vignette[], watermarks: Watermark[]): string {
	const name = (id: string | null) => vignettes.find((v) => v.id === id)?.name;
	const opening = name(p.introVerticalId) ?? name(p.introHorizontalId);
	const closing = name(p.outroVerticalId) ?? name(p.outroHorizontalId);
	const mark = watermarks.find((w) => w.id === p.watermarkId)?.name;
	return inWords(
		[opening && `a abertura “${opening}”`, closing && `o encerramento “${closing}”`, mark && `a marca-d'água “${mark}”`].filter(
			(part): part is string => !!part
		)
	);
}
