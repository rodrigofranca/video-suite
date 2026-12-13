import type { Clip, Job } from './api';

// Rules about a video's jobs that the pages show (docs/adr/0037). Plain
// functions, so they are tested without a browser.

/** A job (or an export) that has not finished: pending or running. */
export const isActive = (job: { status: string } | undefined): boolean =>
	job?.status === 'pending' || job?.status === 'running';

/** The newest job of a type (jobs come oldest first). */
export const newest = (jobs: Job[], type: string): Job | undefined => jobs.findLast((j) => j.type === type);

/** Whether a job of a type is pending or running. */
export const running = (jobs: Job[], type: string): boolean => jobs.some((j) => j.type === type && isActive(j));

/** The key that loads a job's result: its completion time, once it is done. */
export const doneKey = (job: Job | undefined): string | null => (job?.status === 'done' && job.completedAt) || null;

/** What the player area says while the video is being processed. A sound
 * file or a text has no video: its audio comes when it is ready. */
export function encodingText(hls: Job | undefined, kind: string = 'video'): string {
	if (kind === 'text') return 'Processando… o áudio aparece aqui quando a narração estiver pronta.';
	if (kind === 'audio') return 'Processando… o áudio aparece aqui quando estiver pronto.';
	if (hls?.status !== 'running') return 'Processando… o vídeo aparece aqui quando a codificação terminar.';
	return hls.progress > 0 ? `Codificando o vídeo… ${hls.progress}%` : 'Codificando o vídeo…';
}

/** What suggesting clips again does, asked before it runs (docs/adr/0026); empty without clips. */
export function resuggestNote(clips: Pick<Clip, 'editedAt' | 'origin'>[] | null | undefined): string {
	if (!clips || clips.length === 0) return '';
	// Clips made from a quote stay too (docs/adr/0039).
	const kept = clips.filter((c) => c.editedAt || c.origin === 'quote').length;
	const others = clips.length - kept;
	if (kept === 0) {
		return `Isso troca ${others === 1 ? 'o corte sugerido' : `os ${others} cortes sugeridos`} por sugestões novas.`;
	}
	const keep = kept === 1 ? 'O corte que você criou ou editou fica' : `Os ${kept} cortes que você criou ou editou ficam`;
	return others === 0
		? `${keep}; as sugestões novas entram ao lado ${kept === 1 ? 'dele' : 'deles'}.`
		: `Isso troca ${others === 1 ? 'o outro corte' : `os outros ${others} cortes`} por sugestões novas. ${keep}.`;
}
