// Where each title was left, kept in the browser (localStorage): the app has
// no accounts (docs/adr/0046).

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
