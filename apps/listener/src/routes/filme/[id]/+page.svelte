<script lang="ts">
	// The film of a "sessão dupla" (docs/adr/0049 and 0050), when the curation
	// points to a video of this platform: an HLS playlist, played with hls.js
	// where the browser does not play HLS itself (Safari does).
	import { player } from '$lib/player.svelte';
	import { labelOf, length } from '$lib/listen';

	let { data } = $props();
	let t = $derived(data.title);
	let video: HTMLVideoElement | undefined = $state();
	let problem = $state('');

	$effect(() => {
		const url = t?.film?.playUrl;
		if (!video || !url) return;
		// The listening stops: the film is the second part of the session.
		if (player.playing) player.toggle();
		if (video.canPlayType('application/vnd.apple.mpegurl')) {
			video.src = url;
			return;
		}
		let stop = () => {};
		import('hls.js').then(({ default: Hls }) => {
			if (!Hls.isSupported() || !video) {
				problem = 'Este navegador não toca o filme.';
				return;
			}
			const hls = new Hls();
			hls.on(Hls.Events.ERROR, (_e, d) => {
				if (d.fatal) problem = 'Não foi possível tocar o filme agora.';
			});
			hls.loadSource(url);
			hls.attachMedia(video);
			stop = () => hls.destroy();
		});
		return () => stop();
	});
</script>

<svelte:head>
	<title>{t?.film ? t.film.title : 'Filme'} · UOL Ouvir</title>
</svelte:head>

{#if !t || !t.film}
	<section class="sem-filme">
		<h1>Filme não encontrado</h1>
		<p>{data.error || 'Este título não tem um filme.'}</p>
		<a class="botao secundario" href="/">Voltar ao início</a>
	</section>
{:else}
	<article class="filme" data-testid="film-page">
		<p class="olho">Sessão dupla · depois do {labelOf(t)} de <a href="/titulo/{t.id}">{t.title}</a></p>
		<h1>{t.film.title}{t.film.year ? ` (${t.film.year})` : ''}</h1>
		<p class="meta">
			{[t.film.director ? 'de ' + t.film.director : '', t.film.durationSeconds ? length(t.film.durationSeconds) : ''].filter(Boolean).join(' · ')}
		</p>
		<!-- svelte-ignore a11y_media_has_caption -->
		<video bind:this={video} controls playsinline autoplay data-testid="film-video"></video>
		{#if problem}<p class="erro" role="alert">{problem}</p>{/if}
	</article>
{/if}

<style>
	.sem-filme {
		padding: var(--espaco-10) 0;
	}
	.olho {
		margin: 0 0 var(--espaco-2);
	}
	.meta {
		margin: var(--espaco-2) 0 var(--espaco-5);
		color: var(--esmaecido);
	}
	video {
		display: block;
		width: 100%;
		aspect-ratio: 16 / 9;
		background: #000;
		border-radius: var(--raio-cartao);
	}
	.erro {
		color: var(--erro);
	}
</style>
