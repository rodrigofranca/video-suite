<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import Cover from '$lib/components/Cover.svelte';
	import Row from '$lib/components/Row.svelte';
	import type { Title } from '$lib/api';
	import { byFormat, byline, formatAbout, formatName, labelOf, length, workLine } from '$lib/listen';
	import { player } from '$lib/player.svelte';
	import { inProgress } from '$lib/progress';

	let { data } = $props();

	let titles = $derived(data.catalog?.titles ?? []);
	// The category chosen, kept in the address so it can be shared.
	let category = $derived(page.url.searchParams.get('categoria') ?? '');
	let shown = $derived(category ? titles.filter((t) => t.category === category) : titles);
	let groups = $derived(byFormat(shown));
	// The API's rails, but "Continue ouvindo" from what this browser knows
	// now, so it changes as soon as something is heard.
	let rails = $derived((data.home?.rails ?? []).filter((r) => r.id !== 'continuar'));
	let featured = $derived<Title | undefined>(
		data.home?.featured ?? shown.find((t) => t.featured) ?? shown.find((t) => t.format === 'microbook') ?? shown[0]
	);
	let going = $derived(
		inProgress(player.shelf)
			.map((id) => titles.find((t) => t.id === id))
			.filter((t) => t !== undefined)
	);

	function choose(name: string) {
		const url = new URL(page.url);
		if (name) url.searchParams.set('categoria', name);
		else url.searchParams.delete('categoria');
		goto(url, { keepFocus: true, noScroll: true, replaceState: true });
	}
</script>

<svelte:head>
	<title>Início · UOL Ouvir</title>
</svelte:head>

{#if data.error}
	<section class="aviso-vazio" data-testid="home-error">
		<h1>Não deu para carregar o catálogo</h1>
		<p>{data.error}</p>
		<button class="botao" onclick={() => location.reload()}>Tentar de novo</button>
	</section>
{:else if titles.length === 0}
	<section class="aviso-vazio" data-testid="home-empty">
		<h1>Nada para ouvir ainda</h1>
		<p>
			O catálogo mostra o que já tem áudio pronto. Envie um texto para narrar
			(<code>make text FILE=livro.txt TITLE="..."</code>) ou ponha um vídeo ou podcast no catálogo pelo
			<code>PUT /assets/&#123;id&#125;/catalog</code>.
		</p>
	</section>
{:else}
	{#if featured && !category}
		<a class="destaque" href="/titulo/{featured.id}" data-testid="featured">
			<div class="destaque-capa"><Cover title={featured} size="grande" /></div>
			<div class="destaque-texto">
				<p class="olho">Em destaque · {labelOf(featured)}{workLine(featured) ? ' · ' + workLine(featured) : ''}</p>
				<h1>{featured.title}</h1>
				<p class="autor">{byline(featured)}</p>
				{#if featured.description}<p class="resumo">{featured.description}</p>{/if}
				<span class="acoes-destaque">
					<span class="botao">Ouvir agora</span>
					{#if featured.film && featured.sessionSeconds}
						<span class="sessao" data-testid="featured-session">
							Sessão dupla com <em>{featured.film.title}</em> · {length(featured.sessionSeconds)}
						</span>
					{/if}
				</span>
			</div>
		</a>
	{/if}

	{#if data.catalog && data.catalog.categories.length > 1}
		<div class="categorias" role="group" aria-label="Categorias">
			<button class="categoria" aria-pressed={!category} onclick={() => choose('')}>Tudo</button>
			{#each data.catalog.categories as c (c.name)}
				<button class="categoria" aria-pressed={category === c.name} onclick={() => choose(c.name)}>{c.name}</button>
			{/each}
		</div>
	{/if}

	{#if going.length && !category}
		<section class="secao" data-testid="continue">
			<header><h2>Continue ouvindo</h2></header>
			<Row titles={going} />
		</section>
	{/if}

	{#if rails.length && !category}
		{#each rails as r (r.id)}
			<section class="secao" data-testid="rail-{r.id}">
				<header>
					<div>
						<h2>{r.title}</h2>
						{#if r.subtitle}<p>{r.subtitle}</p>{/if}
					</div>
				</header>
				<Row titles={r.items} />
			</section>
		{/each}
	{:else}
	{#each groups as g (g.format)}
		<section class="secao" data-testid="format-{g.format}">
			<header>
				<div>
					<h2>{formatName(g.format, true)}</h2>
					<p>{formatAbout(g.format)}</p>
				</div>
			</header>
			<Row titles={g.titles} grid={!!category} />
		</section>
	{/each}
	{/if}
{/if}

<style>
	.aviso-vazio {
		max-width: 620px;
		padding: var(--espaco-10) 0;
	}
	.aviso-vazio p {
		margin: var(--espaco-3) 0 var(--espaco-5);
		color: var(--esmaecido);
		line-height: 1.6;
	}
	.destaque {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--espaco-5);
		padding: var(--espaco-5);
		color: var(--faixa-texto);
		text-decoration: none;
		background: var(--faixa);
		border-radius: var(--raio-bloco);
	}
	.destaque-capa {
		width: min(160px, 44%);
	}
	.destaque-capa :global(.capa) {
		box-shadow: 0 0 0 1px var(--faixa-borda);
	}
	.destaque .olho {
		margin: 0 0 var(--espaco-2);
		color: var(--amarelo);
	}
	.destaque h1 {
		color: var(--faixa-texto);
	}
	.autor {
		margin: var(--espaco-2) 0 0;
		color: var(--faixa-esmaecido);
	}
	.resumo {
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
		max-width: 60ch;
		margin: var(--espaco-4) 0 0;
		font-family: var(--font-leitura);
		font-size: 17px;
		line-height: 1.5;
		color: var(--faixa-texto);
	}
	.acoes-destaque {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--espaco-3) var(--espaco-4);
		margin-top: var(--espaco-5);
	}
	.sessao {
		font-size: 14px;
		color: var(--faixa-esmaecido);
	}
	.sessao em {
		font-style: normal;
		font-weight: 700;
		color: var(--faixa-texto);
	}
	.destaque .botao {
		color: var(--faixa);
		background: var(--amarelo);
		border-color: var(--amarelo);
	}
	.destaque:hover .botao {
		background: var(--faixa-texto);
		border-color: var(--faixa-texto);
	}
	@media (min-width: 700px) {
		.destaque {
			grid-template-columns: 240px minmax(0, 1fr);
			align-items: center;
			padding: var(--espaco-8);
			gap: var(--espaco-8);
		}
		.destaque-capa {
			width: 100%;
		}
	}
	.categorias {
		display: flex;
		gap: var(--espaco-2);
		margin: var(--espaco-6) calc(-1 * var(--espaco-4)) 0;
		padding: 0 var(--espaco-4);
		overflow-x: auto;
		scrollbar-width: none;
	}
	.categoria {
		flex: none;
		min-height: 36px;
		padding: 0 var(--espaco-4);
		font: inherit;
		font-size: 14px;
		color: var(--texto);
		background: var(--superficie);
		border: var(--traco) solid var(--borda-controle);
		border-radius: var(--raio-pilula);
		cursor: pointer;
	}
	.categoria:hover {
		background: var(--chip);
	}
	.categoria[aria-pressed='true'] {
		font-weight: 700;
		color: var(--sobre-marca);
		background: var(--grifo);
		border-color: var(--texto);
	}
	.categoria:focus-visible {
		outline: var(--traco-foco) solid var(--foco);
		outline-offset: 2px;
	}
</style>
