<script lang="ts">
	import '$lib/ds/tokens.css';
	import '$lib/ds/bundle.css';
	import '../app.css';
	import favicon from '$lib/assets/favicon.svg';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { pageTop } from '$lib/page-top.svelte';
	import { maxSearchLength, searchLink } from '$lib/search';

	let { children } = $props();

	// The frame of every screen, made of the design system's pieces
	// (docs/adr/0041): on a wide screen the compact top carries the places, the
	// search and the upload; on a phone the places are the bottom bar, and the
	// search is the field of the Search page. On a phone a page can put its
	// title and the way back in the top, in place of the brand (docs/adr/0042).
	let typed = $state('');
	let top = $derived(pageTop.current);

	// On the Search page the top's field shows what was searched (docs/adr/0038);
	// leaving it empties the field.
	$effect(() => {
		typed = page.url.pathname.startsWith('/search') ? (page.url.searchParams.get('q')?.trim() ?? '') : '';
	});

	function current(href: string) {
		return page.url.pathname.startsWith(href) ? 'page' : undefined;
	}

	function search(e: SubmitEvent) {
		e.preventDefault();
		goto(searchLink(typed), { keepFocus: true });
	}
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>UltraMedia</title>
</svelte:head>

<div class="faixa" aria-hidden="true"></div>

<header class="topo compacto" class:da-pagina={!!top} lang="pt-BR">
	{#if top}
		<a class="voltar" href={top.back.href} aria-label={top.back.label} data-testid="top-back">
			<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
				<path d="M15 5l-7 7 7 7" />
			</svg>
		</a>
		<div class="titulo">
			<h1 data-testid="top-title">{top.title}</h1>
			{#if top.detail}<p class="detalhe" data-testid="top-detail">{top.detail}</p>{/if}
		</div>
	{/if}
	<a class="home" href="/assets">
		<span class="marca" aria-hidden="true"><i></i><i></i><i></i></span>
		<span class="projeto">UltraMedia</span>
	</a>
	<nav aria-label="Principal">
		<ul>
			<li><a href="/assets" aria-current={current('/assets')}>Vídeos</a></li>
			<li><a href="/presets" aria-current={current('/presets')}>Presets</a></li>
			<li><a href="/usage" aria-current={current('/usage')}>Uso de IA</a></li>
		</ul>
	</nav>
	<form class="busca" role="search" onsubmit={search}>
		<label class="so-leitor" for="top-search">Buscar o que foi dito</label>
		<input
			class="entrada"
			id="top-search"
			type="search"
			bind:value={typed}
			maxlength={maxSearchLength}
			placeholder="Buscar o que foi dito nos vídeos"
			enterkeyhint="search"
			data-testid="top-search"
		/>
		<button class="botao secundario icone" type="submit" aria-label="Buscar">
			<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
				<circle cx="11" cy="11" r="6" />
				<path d="M20 20l-4-4" />
			</svg>
		</button>
	</form>
	<a class="botao" href="/upload">Enviar vídeo</a>
</header>

<main>
	{@render children()}
</main>

<nav class="barra-inferior" aria-label="Principal" lang="pt-BR">
	<a href="/assets" aria-current={current('/assets')}>Vídeos</a>
	<a href="/search" aria-current={current('/search')}>Buscar</a>
	<a href="/upload" aria-current={current('/upload')}>Enviar</a>
	<a href="/presets" aria-current={current('/presets')}>Presets</a>
	<a href="/usage" aria-current={current('/usage')}>Uso de IA</a>
</nav>

<style>
	/* The top is as tall on a phone, where it is only the brand, as with its
	   controls, and its content follows the page's column. */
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
	header nav,
	header .busca,
	header > .botao {
		display: none;
	}
	/* On a phone the page's title takes the place of the brand. */
	.da-pagina .home {
		display: none;
	}
	.barra-inferior {
		position: fixed;
		inset: auto 0 0;
		z-index: 5;
		padding-bottom: env(safe-area-inset-bottom, 0px);
	}
	/* Five places do not fit in equal parts on a narrow phone: each takes the
	   width of its name and a share of what is left. */
	.barra-inferior a {
		flex: 1 1 auto;
		white-space: nowrap;
	}
	/* From here the places fit in the top, in one line, and a page shows its
	   own title. */
	@media (min-width: 901px) {
		header.topo.compacto > .voltar,
		header.topo.compacto > .titulo {
			display: none;
		}
		.da-pagina .home {
			display: flex;
		}
		header nav {
			display: block;
		}
		/* A place is as tall as the other controls of the line, so the top
		   keeps the height the pages count on (--altura-topo). */
		header nav a {
			line-height: 1.5;
		}
		header .busca {
			display: flex;
		}
		header > .botao {
			display: inline-flex;
		}
		.barra-inferior {
			display: none;
		}
	}
</style>
