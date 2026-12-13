<script lang="ts">
	import { goto } from '$app/navigation';
	import Cover from '$lib/components/Cover.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Stars from '$lib/components/Stars.svelte';
	import { clock, filmHref, labelOf, left, length, narratorName, workLine } from '$lib/listen';
	import { player } from '$lib/player.svelte';
	import { resumeAt } from '$lib/progress';

	let { data } = $props();
	let t = $derived(data.title);

	let heard = $derived(t ? player.shelf[t.id] : undefined);
	let resume = $derived(t ? resumeAt(player.shelf, t.id) : 0);
	let isCurrent = $derived(!!t && player.current?.id === t.id);
	let isSaved = $derived(!!t && !!player.saved[t.id]);
	let problem = $state('');

	// The title's own `me` stands in until the API's list arrives.
	$effect(() => {
		if (t) player.learn(t);
	});

	/** A chapter counts as heard when the place is past its end. */
	function heardChapter(end: number) {
		return !!heard && (heard.finished || heard.position >= end - 1);
	}

	async function save() {
		if (!t) return;
		problem = '';
		try {
			await player.toggleSaved(t.id);
		} catch (e) {
			problem = (e as Error).message;
		}
	}

	async function rate(stars: number) {
		if (!t) return;
		problem = '';
		try {
			await player.rateTitle(t.id, stars);
		} catch (e) {
			problem = (e as Error).message;
		}
	}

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
			<p class="olho">{labelOf(t)}{t.category ? ' · ' + t.category : ''}</p>
			<h1>{t.title}</h1>
			{#if t.author}<p class="autor">{t.author}</p>{/if}
			{#if workLine(t)}<p class="obra" data-testid="work">{workLine(t)}</p>{/if}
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
				<button class="botao secundario" aria-pressed={isSaved} onclick={save} data-testid="save">
					{isSaved ? '✓ Na sua lista' : '+ Guardar na lista'}
				</button>
			</div>
			<div class="nota">
				<span class="rotulo" id="nota-rotulo">Sua nota</span>
				<Stars value={player.stars[t.id] ?? 0} onrate={rate} labelledby="nota-rotulo" />
			</div>
			{#if problem}<p class="erro" role="alert">{problem}</p>{/if}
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

	{#if t.film || t.uol}
		<div class="pontes">
			{#if t.film}
				<section class="ponte filme" data-testid="film">
					<p class="olho">Ouça o livro, veja o filme</p>
					<h2>{t.film.title}{t.film.year ? ` (${t.film.year})` : ''}</h2>
					<p class="meta">
						{[t.film.director ? 'de ' + t.film.director : '', t.film.durationSeconds ? length(t.film.durationSeconds) : ''].filter(Boolean).join(' · ')}
					</p>
					{#if t.sessionSeconds}
						<p>Sessão dupla: o {labelOf(t)} e depois o filme, {length(t.sessionSeconds)} ao todo.</p>
					{/if}
					{#if t.film.playUrl}
						{@const href = filmHref(t)}
						<a class="botao secundario" {href} target={href.startsWith('/') ? undefined : '_blank'} rel="noopener" data-testid="watch">
							Ver o filme{href.startsWith('/') ? '' : ' ↗'}
						</a>
					{/if}
				</section>
			{/if}
			{#if t.uol}
				<section class="ponte uol" data-testid="uol">
					<p class="olho">Continue no UOL</p>
					<h2>{t.uol.label}</h2>
					{#if t.uol.why}<p>{t.uol.why}</p>{/if}
					<a class="botao secundario" href={t.uol.url} target="_blank" rel="noopener">Ir para {t.uol.label} ↗</a>
				</section>
			{/if}
		</div>
	{/if}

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
							<span class="numero">{#if heardChapter(c.end)}<span class="ouvido" aria-label="ouvido">✓</span>{:else}{i + 1}{/if}</span>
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
		width: min(240px, 62%);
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
	.obra {
		margin: var(--espaco-1) 0 0;
		color: var(--esmaecido);
	}
	.nota {
		display: flex;
		align-items: center;
		gap: var(--espaco-3);
		margin-top: var(--espaco-4);
	}
	.rotulo {
		font-size: 14px;
		color: var(--esmaecido);
	}
	.erro {
		margin: var(--espaco-2) 0 0;
		color: var(--erro);
	}
	.pontes {
		display: grid;
		gap: var(--espaco-4);
		margin-top: var(--espaco-8);
	}
	@media (min-width: 700px) {
		.pontes {
			grid-template-columns: repeat(auto-fit, minmax(0, 1fr));
		}
	}
	.ponte {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--espaco-2);
		padding: var(--espaco-5);
		border: var(--traco) solid var(--borda);
		border-radius: var(--raio-bloco);
		background: var(--superficie);
	}
	.ponte p {
		margin: 0;
		line-height: 1.5;
	}
	.ponte .olho {
		margin: 0;
	}
	.ponte .botao {
		margin-top: var(--espaco-2);
	}
	.ponte.filme {
		color: var(--faixa-texto);
		background: var(--faixa);
		border-color: var(--faixa-borda);
	}
	.ponte.filme .olho {
		color: var(--amarelo);
	}
	.ponte.filme h2 {
		color: var(--faixa-texto);
	}
	.ponte.filme .meta {
		margin: 0;
		color: var(--faixa-esmaecido);
	}
	.ponte.filme .botao {
		color: var(--faixa);
		background: var(--amarelo);
		border-color: var(--amarelo);
	}
	.ouvido {
		color: var(--ok);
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
			grid-template-columns: 240px minmax(0, 1fr);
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
