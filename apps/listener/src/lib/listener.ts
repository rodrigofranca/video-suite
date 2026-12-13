// Who is listening: there are no accounts, only an anonymous id made once in
// this browser and sent in X-Listener (docs/adr/0049). An account, later,
// only changes where this id comes from.

const KEY = 'ouvir.ouvinte';
const VALID = /^[A-Za-z0-9_-]{6,64}$/;

/** A new id: "ouvinte-" and 16 random hex digits. */
export function newListenerId(random: (n: number) => Uint8Array = (n) => crypto.getRandomValues(new Uint8Array(n))): string {
	return 'ouvinte-' + [...random(8)].map((b) => b.toString(16).padStart(2, '0')).join('');
}

/** This browser's id, made and kept the first time. Empty without storage. */
export function listenerId(storage: Pick<Storage, 'getItem' | 'setItem'> | undefined): string {
	if (!storage) return '';
	try {
		const kept = storage.getItem(KEY);
		if (kept && VALID.test(kept)) return kept;
		const id = newListenerId();
		storage.setItem(KEY, id);
		return id;
	} catch {
		// Private browsing: the app still works, without what was heard.
		return '';
	}
}
