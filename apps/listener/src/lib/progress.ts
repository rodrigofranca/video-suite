// Where each title was left. Kept in the browser (localStorage), so the app
// answers at once and works offline, and in the API for this listener's
// anonymous id (docs/adr/0049 and 0050): the two are joined when the app
// opens, the newer place winning.
import type { Mine } from './api';

export interface Progress {
	position: number;
	duration: number;
	/** When it was last listened to (ms since the epoch). */
	at: number;
	finished: boolean;
}

export type Shelf = Record<string, Progress>;

const KEY = 'ouvir.progresso';

/** A title counts as heard when less than this is left (or 98% was heard). */
const END_SECONDS = 20;

export function isFinished(position: number, duration: number): boolean {
	return duration > 0 && (duration - position <= END_SECONDS || position / duration >= 0.98);
}

export function read(storage: Pick<Storage, 'getItem'> | undefined): Shelf {
	try {
		const raw = storage?.getItem(KEY);
		const data = raw ? JSON.parse(raw) : {};
		return data && typeof data === 'object' && !Array.isArray(data) ? data : {};
	} catch {
		return {};
	}
}

export function write(storage: Pick<Storage, 'setItem'> | undefined, shelf: Shelf): void {
	try {
		storage?.setItem(KEY, JSON.stringify(shelf));
	} catch {
		// Private browsing or a full storage: progress is a convenience.
	}
}

/** The shelf with id at position. A title heard to the end is finished,
 * and starts over the next time it is played. */
export function record(shelf: Shelf, id: string, position: number, duration: number, now = Date.now()): Shelf {
	if (!(duration > 0) || position < 0) return shelf;
	return { ...shelf, [id]: { position, duration, at: now, finished: isFinished(position, duration) } };
}

export function forget(shelf: Shelf, id: string): Shelf {
	const { [id]: _, ...rest } = shelf;
	return rest;
}

/** Where to start a title: where it was left, or the start when it was
 * finished or barely begun. */
export function resumeAt(shelf: Shelf, id: string): number {
	const p = shelf[id];
	if (!p || p.finished || p.position < 5) return 0;
	return Math.max(0, p.position - 2);
}

/** The ids being listened to (begun, not finished), the latest first. */
export function inProgress(shelf: Shelf): string[] {
	return Object.entries(shelf)
		.filter(([, p]) => !p.finished && p.position >= 5)
		.sort((a, b) => b[1].at - a[1].at)
		.map(([id]) => id);
}

export function finished(shelf: Shelf): string[] {
	return Object.entries(shelf)
		.filter(([, p]) => p.finished)
		.sort((a, b) => b[1].at - a[1].at)
		.map(([id]) => id);
}

/** The places the API keeps (the titles of GET /me), as a shelf. */
export function fromServer(titles: readonly { id: string; durationSeconds: number; me?: Mine | null }[]): Shelf {
	const shelf: Shelf = {};
	for (const t of titles) {
		if (!t.me || !(t.durationSeconds > 0)) continue;
		shelf[t.id] = {
			position: t.me.position,
			duration: t.durationSeconds,
			at: Date.parse(t.me.updatedAt ?? '') || 0,
			finished: t.me.finished
		};
	}
	return shelf;
}

/** This browser's shelf joined with the API's: for each title the newer
 * place wins. send lists the titles whose newer place is only here, to be
 * sent to the API (a place kept before the API knew this listener, too). */
export function merge(local: Shelf, server: Shelf): { shelf: Shelf; send: string[] } {
	const shelf: Shelf = { ...server };
	const send: string[] = [];
	for (const [id, p] of Object.entries(local)) {
		const s = server[id];
		if (!s || p.at > s.at) {
			shelf[id] = p;
			send.push(id);
		}
	}
	return { shelf, send };
}
