// The one player of the app (docs/adr/0046). The audio element lives in the
// layout, so a title keeps playing from screen to screen; every screen reads
// and drives it through this object.
import { browser } from '$app/environment';
import type { TitleDetail } from './api';
import { APP_NAME, chapterAt, nextChapterStart, passageAt, picture, previousChapterStart, SPEEDS } from './listen';
import * as progress from './progress';

const RATE_KEY = 'ouvir.velocidade';
const LAST_KEY = 'ouvir.ultimo';
const SAVE_EVERY_MS = 5000;

class Player {
	/** The title loaded, playing or paused; null before the first. */
	current = $state<TitleDetail | null>(null);
	playing = $state(false);
	/** Waiting for the audio to arrive. */
	waiting = $state(false);
	time = $state(0);
	duration = $state(0);
	rate = $state(1);
	error = $state('');
	/** Where each title was left (lib/progress). */
	shelf = $state<progress.Shelf>({});

	passage = $derived(this.current ? passageAt(this.current.passages, this.time) : -1);
	chapter = $derived(this.current?.chapters.length ? chapterAt(this.current.chapters, this.time) : -1);
	total = $derived(this.duration || this.current?.durationSeconds || 0);

	#audio: HTMLAudioElement | null = null;
	#seekOnLoad: number | null = null;
	#savedAt = 0;
	// Whether the title was played or moved since it was loaded: only then is
	// its place recorded (a title brought back after a reload is not).
	#moved = false;

	constructor() {
		if (!browser) return;
		this.shelf = progress.read(localStorage);
		const r = Number(localStorage.getItem(RATE_KEY));
		if ((SPEEDS as readonly number[]).includes(r)) this.rate = r;
	}

	/** Connects the layout's audio element; returns what disconnects it. */
	attach(audio: HTMLAudioElement): () => void {
		this.#audio = audio;
		audio.defaultPlaybackRate = this.rate;
		const on: Record<string, () => void> = {
			loadedmetadata: () => {
				if (Number.isFinite(audio.duration)) this.duration = audio.duration;
				if (this.#seekOnLoad !== null) {
					audio.currentTime = this.#seekOnLoad;
					this.#seekOnLoad = null;
				}
				audio.playbackRate = this.rate;
			},
			timeupdate: () => {
				this.time = audio.currentTime;
				if (Date.now() - this.#savedAt > SAVE_EVERY_MS) this.save();
			},
			play: () => {
				this.playing = true;
				this.#moved = true;
			},
			playing: () => (this.waiting = false),
			canplay: () => (this.waiting = false),
			waiting: () => (this.waiting = true),
			pause: () => {
				this.playing = false;
				this.save();
			},
			ended: () => {
				this.playing = false;
				this.time = this.total;
				this.save();
			},
			error: () => {
				this.playing = false;
				this.waiting = false;
				if (this.current) this.error = 'Não foi possível tocar este áudio agora.';
			}
		};
		for (const [name, fn] of Object.entries(on)) audio.addEventListener(name, fn);
		this.#mediaSessionActions();
		return () => {
			for (const [name, fn] of Object.entries(on)) audio.removeEventListener(name, fn);
			this.#audio = null;
		};
	}

	/** The id of the last title played, to bring it back after a reload. */
	get lastId(): string {
		return browser ? (localStorage.getItem(LAST_KEY) ?? '') : '';
	}

	/** Loads a title paused where it was left, as after a reload: the bar of
	 * what is playing comes back, and playing goes on from there. */
	restore(title: TitleDetail) {
		const audio = this.#audio;
		if (!audio || this.current) return;
		this.current = title;
		this.time = progress.resumeAt(this.shelf, title.id);
		this.duration = title.durationSeconds;
		this.#seekOnLoad = this.time > 0 ? this.time : null;
		this.#moved = false;
		audio.preload = 'metadata';
		audio.src = title.audioUrl;
		this.#mediaSessionMetadata(title);
	}

	/** Plays a title: from at, or from where it was left. */
	start(title: TitleDetail, at?: number) {
		const audio = this.#audio;
		if (!audio) return;
		this.error = '';
		if (this.current?.id === title.id && audio.src) {
			this.current = title;
			if (at !== undefined) this.seek(at);
			audio.play().catch(() => {});
			return;
		}
		this.save();
		this.current = title;
		this.#moved = false;
		if (browser) localStorage.setItem(LAST_KEY, title.id);
		const from = at ?? progress.resumeAt(this.shelf, title.id);
		this.time = from;
		this.duration = title.durationSeconds;
		this.#seekOnLoad = from > 0 ? from : null;
		this.waiting = true;
		audio.src = title.audioUrl;
		audio.defaultPlaybackRate = this.rate;
		audio.playbackRate = this.rate;
		audio.play().catch(() => (this.waiting = false));
		this.#mediaSessionMetadata(title);
	}

	toggle() {
		const audio = this.#audio;
		if (!audio || !this.current) return;
		if (audio.paused) audio.play().catch(() => {});
		else audio.pause();
	}

	seek(t: number) {
		const audio = this.#audio;
		if (!audio || !this.current) return;
		const to = Math.min(Math.max(0, t), this.total || t);
		this.#moved = true;
		if (audio.readyState >= 1) audio.currentTime = to;
		else this.#seekOnLoad = to;
		this.time = to;
	}

	skip(seconds: number) {
		this.seek(this.time + seconds);
	}

	previousChapter() {
		if (this.current) this.seek(previousChapterStart(this.current.chapters, this.time));
	}

	nextChapter() {
		const next = this.current ? nextChapterStart(this.current.chapters, this.time) : null;
		if (next !== null) this.seek(next);
	}

	setRate(r: number) {
		this.rate = r;
		if (this.#audio) {
			this.#audio.playbackRate = r;
			this.#audio.defaultPlaybackRate = r;
		}
		if (browser) localStorage.setItem(RATE_KEY, String(r));
	}

	/** Records where the current title is. */
	save() {
		this.#savedAt = Date.now();
		if (!this.current || !browser || !this.#moved) return;
		this.shelf = progress.record(this.shelf, this.current.id, this.time, this.total);
		progress.write(localStorage, this.shelf);
	}

	forget(id: string) {
		this.shelf = progress.forget(this.shelf, id);
		if (browser) progress.write(localStorage, this.shelf);
	}

	// The lock screen and the headphones' buttons.
	#mediaSessionMetadata(t: TitleDetail) {
		if (!browser || !('mediaSession' in navigator) || typeof MediaMetadata === 'undefined') return;
		const pic = picture(t);
		navigator.mediaSession.metadata = new MediaMetadata({
			title: t.title,
			artist: t.author,
			album: APP_NAME,
			artwork: pic ? [{ src: pic }] : []
		});
	}

	#mediaSessionActions() {
		if (!browser || !('mediaSession' in navigator)) return;
		const actions: [MediaSessionAction, MediaSessionActionHandler][] = [
			['play', () => this.toggle()],
			['pause', () => this.toggle()],
			['seekbackward', () => this.skip(-15)],
			['seekforward', () => this.skip(30)],
			['previoustrack', () => this.previousChapter()],
			['nexttrack', () => this.nextChapter()]
		];
		for (const [action, handler] of actions) {
			try {
				navigator.mediaSession.setActionHandler(action, handler);
			} catch {
				// An action this browser does not know.
			}
		}
	}
}

export const player = new Player();
