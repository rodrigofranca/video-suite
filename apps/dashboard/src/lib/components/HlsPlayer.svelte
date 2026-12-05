<script lang="ts" module>
	/** A quality of the stream: the index hls.js knows it by, and its name ("720p"). */
	export type Quality = { index: number; label: string };
</script>

<script lang="ts">
	// Plays an HLS playlist: hls.js where Media Source Extensions exist,
	// native HLS otherwise (Safari on iOS). UltraMedia replaces this later
	// (docs/adr/0012). It goes inside the design system's Quadro
	// (figure.quadro), which gives it its shape.
	import { untrack } from 'svelte';
	import type { Subtitles } from '$lib/api';
	import { languageName } from '$lib/format';

	let {
		src,
		poster,
		subtitles = [],
		start = null,
		ontime,
		qualities = $bindable([]),
		quality = $bindable(-1),
		playing = $bindable('')
	}: {
		src: string;
		poster?: string | null;
		subtitles?: Subtitles[];
		/** Where to start, in seconds, such as a moment found by a search; the start of the video if null. */
		start?: number | null;
		/** Called with the current time, in seconds, while the video plays. */
		ontime?: (seconds: number) => void;
		/** The stream's qualities, best first, when hls.js plays one with several (docs/adr/0028). */
		qualities?: Quality[];
		/** The quality chosen, by its index; -1 leaves it to the connection. */
		quality?: number;
		/** The name of the quality being played. */
		playing?: string;
	} = $props();

	let video: HTMLVideoElement;
	let error = $state('');
	let player: { currentLevel: number } | undefined;

	$effect(() => {
		const index = quality;
		if (player) player.currentLevel = index; // -1 turns automatic switching back on
	});

	// End of the range playRange is playing, if any.
	let stopAt: number | null = null;

	/** Go to a time (seconds), without starting to play. */
	export function show(seconds: number) {
		stopAt = null;
		video.currentTime = seconds;
	}

	/** Jump to a time (seconds) and play. */
	export function seek(seconds: number) {
		show(seconds);
		video.play().catch(() => {}); // autoplay may be blocked; the jump still happens
	}

	/** Play from start to end (seconds), then pause. */
	export function playRange(start: number, end: number) {
		seek(start);
		stopAt = end;
	}

	function timeUpdate() {
		if (stopAt !== null && video.currentTime >= stopAt) {
			stopAt = null;
			video.pause();
		}
		ontime?.(video.currentTime);
	}

	$effect(() => {
		const url = src;
		const at = untrack(() => start); // a new start alone does not reload the video
		let destroyed = false;
		let hls: { destroy(): void } | undefined;
		error = '';

		import('hls.js').then(({ default: Hls }) => {
			if (destroyed) return;
			if (Hls.isSupported()) {
				const instance = new Hls(at !== null ? { startPosition: at } : {});
				instance.on(Hls.Events.ERROR, (_event, data) => {
					if (data.fatal) error = `Erro ao reproduzir: ${data.details}`;
				});
				instance.on(Hls.Events.MANIFEST_PARSED, (_event, data) => {
					qualities = data.levels
						.map((l, index) => {
							const short = Math.min(l.width, l.height);
							return { index, height: short, label: short ? `${short}p` : `${Math.round(l.bitrate / 1000)} kbps` };
						})
						.sort((a, b) => b.height - a.height)
						.map(({ index, label }) => ({ index, label }));
				});
				instance.on(Hls.Events.LEVEL_SWITCHED, (_event, data) => {
					playing = untrack(() => qualities).find((l) => l.index === data.level)?.label ?? '';
				});
				instance.loadSource(url);
				instance.attachMedia(video);
				hls = instance;
				player = instance;
			} else if (video.canPlayType('application/vnd.apple.mpegurl')) {
				if (at !== null) video.addEventListener('loadedmetadata', () => (video.currentTime = at), { once: true });
				video.src = url;
			} else {
				error = 'Este navegador não reproduz vídeo em HLS.';
			}
		});

		return () => {
			destroyed = true;
			hls?.destroy();
			player = undefined;
			qualities = [];
			quality = -1;
			playing = '';
		};
	});
</script>

<!-- Subtitles are sidecar WebVTT files read from storage, hence crossorigin. -->
<!-- svelte-ignore a11y_media_has_caption -->
<video
	bind:this={video}
	controls
	playsinline
	preload="metadata"
	crossorigin="anonymous"
	poster={poster ?? undefined}
	ontimeupdate={timeUpdate}
	data-testid="player"
>
	{#each subtitles as sub, i (sub.url)}
		<track kind="subtitles" src={sub.url} srclang={sub.language} label={languageName(sub.language) + (sub.translatedFrom ? ' (traduzida)' : '')} default={i === 0} />
	{/each}
</video>
{#if error}
	<p class="erro" role="alert">{error}</p>
{/if}

<style>
	/* Over the frame, at its top: the video's own controls are at its foot. */
	.erro {
		position: absolute;
		inset: 0 0 auto;
		margin: 0;
		padding: var(--espaco-2) var(--espaco-3);
		font-size: 14px;
		line-height: 1.4;
		color: var(--faixa-texto);
		background: var(--veu);
	}
</style>
