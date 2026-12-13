<script lang="ts">
	import '$ds/tokens.css';
	import '$ds/bundle.css';
	import '../app.css';
	import { page } from '$app/state';
	import { getTitle } from '$lib/api';
	import MiniPlayer from '$lib/components/MiniPlayer.svelte';
	import { APP_NAME } from '$lib/listen';
	import { player } from '$lib/player.svelte';

	let { children } = $props();
	let audio: HTMLAudioElement | undefined = $state();

	// The one audio element: a title keeps playing while people browse.
	$effect(() => {
		if (audio) return player.attach(audio);
	});

	// What this listener did, kept by the API, joins what this browser knows.
	$effect(() => {
		player.sync();
	});

	// After a reload, the last title comes back paused, if it was not finished.
	$effect(() => {
		const id = player.lastId;
		if (!audio || player.current || !id || player.shelf[id]?.finished) return;
		getTitle(id)
			.then((t) => player.restore(t))
			.catch(() => {});
	});

	// Where the title was left survives closing the tab.
	$effect(() => {
		const save = () => player.save(true, true);
		window.addEventListener('pagehide', save);
		return () => window.removeEventListener('pagehide', save);
	});

	function current(href: string) {
		const path = page.url.pathname;
		return (href === '/' ? path === '/' || path.startsWith('/titulo') : path.startsWith(href)) ? 'page' : undefined;
	}

	let onPlayer = $derived(page.url.pathname.startsWith('/ouvindo'));
</script>

<svelte:head>
	<title>{APP_NAME}</title>
</svelte:head>

<div class="faixa" aria-hidden="true"></div>

<header class="topo compacto">
	<a class="home" href="/">
		<span class="marca" aria-hidden="true"><i></i><i></i><i></i></span>
		<span class="projeto">{APP_NAME}</span>
	</a>
	<nav aria-label="Principal">
		<ul>
			<li><a href="/" aria-current={current('/')}>Início</a></li>
			<li><a href="/buscar" aria-current={current('/buscar')}>Buscar</a></li>
			<li><a href="/biblioteca" aria-current={current('/biblioteca')}>Biblioteca</a></li>
		</ul>
	</nav>
</header>

<main>
	{@render children()}
</main>

{#if !onPlayer}
	<MiniPlayer />
{/if}

<nav class="barra-inferior" aria-label="Principal">
	<a href="/" aria-current={current('/')}>Início</a>
	<a href="/buscar" aria-current={current('/buscar')}>Buscar</a>
	<a href="/biblioteca" aria-current={current('/biblioteca')}>Biblioteca</a>
</nav>

<audio bind:this={audio} preload="metadata"></audio>

<style>
	header.topo.compacto {
		min-height: calc(var(--alvo) + 2 * var(--espaco-2));
		padding-inline: max(var(--espaco-4), calc((100% - var(--largura-app)) / 2 + var(--espaco-4)));
	}
	.home {
		display: flex;
		align-items: center;
		gap: 10px;
		text-decoration: none;
	}
	header nav {
		display: none;
	}
	.barra-inferior {
		position: fixed;
		inset: auto 0 0;
		z-index: 5;
		padding-bottom: env(safe-area-inset-bottom, 0px);
	}
	@media (min-width: 901px) {
		header nav {
			display: block;
		}
		header nav a {
			line-height: 1.5;
		}
		.barra-inferior {
			display: none;
		}
	}
</style>
