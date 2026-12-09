<script lang="ts">
	import { goto } from '$app/navigation';
	import Cover from '$lib/components/Cover.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { clock, formatName, left, length, narratorName } from '$lib/listen';
	import { player } from '$lib/player.svelte';
	import { resumeAt } from '$lib/progress';

	let { data } = $props();
	let t = $derived(data.title);

	let heard = $derived(t ? player.shelf[t.id] : undefined);
	let resume = $derived(t ? resumeAt(player.shelf, t.id) : 0);
	let isCurrent = $derived(!!t && player.current?.id === t.id);

	function listen(at?: number) {
		if (!t) return;
		player.start(t, at);
		goto('/ouvindo');
	}
</script>

<svelte:head>
	<title>{t ? t.title : 'Título'} · UOL Ouvir</title>
</svelte:head>

{#if !t}
	<section class="sem-titulo">
		<h1>Título não encontrado</h1>
		<p>{data.error}</p>
		<a class="botao secundario" href="/">Voltar ao início</a>
	</section>
{:else}
	<article class="titulo" data-testid="title-page">
		<div class="capa-grande"><Cover title={t} size="grande" /></div>
		<div class="sobre">
			<p class="olho">{formatName(t.format)}{t.category ? ' · ' + t.category : ''}</p>
			<h1>{t.title}</h1>
			{#if t.author}<p class="autor">{t.author}</p>{/if}
			<p class="meta">
				{length(t.durationSeconds)}
				{#if t.chapters.length > 1}· {t.chapters.length} capítulos{/if}
				{#if t.kind === 'text' && t.narrator}· voz sintética ({narratorName(t.narrator)}){/if}
			</p>

			<div class="acoes">
				{#if isCurrent && player.playing}
					<a class="botao" href="/ouvindo" data-testid="listen">
						<Icon name="pause" size={20} /> Tocando agora
					</a>
				{:else if resume > 0}
					<button class="botao" onclick={() => listen()} data-testid="listen">
						<Icon name="play" size={20} /> Continuar de {clock(resume)}
					</button>
					<button class="botao secundario" onclick={() => listen(0)}>Do começo</button>
				{:else}
					<button class="botao" onclick={() => listen()} data-testid="listen">
						<Icon name="play" size={20} /> Ouvir
					</button>
				{/if}
			</div>
			{#if t.sourceUrl}
				<p class="fonte">
					<a href={t.sourceUrl} target="_blank" rel="noopener" data-testid="source">Ler a matéria no UOL ↗</a>
				</p>
			{/if}
			{#if heard && !heard.finished && resume > 0}
				<p class="falta">{left(heard.position, heard.duration)}</p>
			{:else if heard?.finished}
				<p class="falta ok">Você já ouviu este título.</p>
			{/if}
		</div>
	</article>

	{#if t.description}
		<section class="secao">
			<header><h2>Sobre</h2></header>
			<div class="leitura"><p>{t.description}</p></div>
			{#if t.tags.length}
				<ul class="etiquetas" aria-label="Assuntos">
					{#each t.tags as tag (tag)}<li class="chip">{tag}</li>{/each}
				</ul>
			{/if}
		</section>
	{/if}

	{#if t.chapters.length > 1}
		<section class="secao" data-testid="chapters">
			<header><h2>Capítulos</h2></header>
			<ol class="lista capitulos">
				{#each t.chapters as c, i (i)}
					<li>
						<button onclick={() => listen(c.start)} aria-current={isCurrent && player.chapter === i ? 'true' : undefined}>
							<span class="numero">{i + 1}</span>
							<span class="titulo">{c.title}</span>
							<span class="meta"><time class="tempo">{clock(c.start)}</time> · {length(c.end - c.start)}</span>
						</button>
					</li>
				{/each}
			</ol>
		</section>
	{/if}
{/if}

<style>
	.sem-titulo {
		padding: var(--espaco-10) 0;
	}
	.sem-titulo p {
		color: var(--esmaecido);
	}
	.titulo {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--espaco-5);
	}
	.capa-grande {
		width: min(280px, 72%);
		margin: 0 auto;
	}
	.olho {
		margin: 0 0 var(--espaco-2);
	}
	.autor {
		margin: var(--espaco-2) 0 0;
		font-family: var(--font-leitura);
		font-size: 19px;
		font-style: italic;
	}
	.meta {
		margin: var(--espaco-2) 0 0;
		color: var(--esmaecido);
	}
	.acoes {
		display: flex;
		flex-wrap: wrap;
		gap: var(--espaco-2);
		margin-top: var(--espaco-5);
	}
	.falta {
		margin: var(--espaco-2) 0 0;
		font-size: 14px;
		color: var(--esmaecido);
	}
	.falta.ok {
		color: var(--ok);
	}
	.fonte {
		margin: var(--espaco-3) 0 0;
		font-size: 14px;
	}
	@media (min-width: 700px) {
		.titulo {
			grid-template-columns: 280px minmax(0, 1fr);
			align-items: end;
			gap: var(--espaco-8);
		}
		.capa-grande {
			width: 100%;
		}
	}
	.etiquetas {
		display: flex;
		flex-wrap: wrap;
		gap: var(--espaco-2);
		margin: var(--espaco-4) 0 0;
		padding: 0;
		list-style: none;
	}
	.capitulos {
		border: var(--traco) solid var(--borda);
		border-radius: var(--raio-cartao);
		overflow: hidden;
		background: var(--superficie);
	}
	.capitulos button {
		display: grid;
		grid-template-columns: 32px minmax(0, 1fr);
		column-gap: var(--espaco-2);
		padding-block: var(--espaco-3);
		cursor: pointer;
		border: 0;
		font: inherit;
	}
	.numero {
		grid-row: span 2;
		align-self: center;
		font-weight: 700;
		color: var(--esmaecido);
		font-variant-numeric: tabular-nums;
	}
</style>
