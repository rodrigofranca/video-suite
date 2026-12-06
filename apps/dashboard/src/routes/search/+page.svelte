<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { searchSpeech, type SearchResult } from '$lib/api';
	import { formatClock, formatDay, isoDuration, languageName, plural } from '$lib/format';
	import { maxSearchLength, momentLink, momentsText, moreText, searchLink } from '$lib/search';

	// Where something was said, in every video with a transcript
	// (docs/adr/0038). The query lives in the URL, so a search can be shared
	// and the back button returns to it. Each video is a card, with its
	// moments as lines to read (docs/adr/0044).
	let query = $derived(page.url.searchParams.get('q')?.trim() ?? '');
	let typed = $state('');
	let result = $state<SearchResult | null>(null);
	let loading = $state(false);
	let error = $state('');
	let asked = 0; // the latest request: an earlier answer that arrives late is dropped

	$effect(() => {
		typed = query;
	});

	$effect(() => {
		const q = query;
		result = null;
		error = '';
		if (q) run(q, 0);
	});

	async function run(q: string, offset: number) {
		const n = ++asked;
		loading = true;
		try {
			const r = await searchSpeech(q, offset);
			if (n !== asked) return;
			result = offset && result ? { ...r, videos: [...result.videos, ...r.videos] } : r;
			error = '';
		} catch (e) {
			if (n === asked) error = (e as Error).message;
		} finally {
			if (n === asked) loading = false;
		}
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		goto(searchLink(typed), { keepFocus: true });
	}
</script>

<svelte:head><title>{query ? `${query} · ` : ''}Buscar · UltraMedia</title></svelte:head>

<h1>Buscar</h1>

<!-- On a wide screen the search is the field at the top (routes/+layout.svelte). -->
<form class="busca" role="search" onsubmit={submit}>
	<label class="so-leitor" for="busca-pagina">Buscar o que foi dito nos vídeos</label>
	<input
		class="entrada"
		id="busca-pagina"
		type="search"
		bind:value={typed}
		maxlength={maxSearchLength}
		placeholder="O que foi dito"
		enterkeyhint="search"
		data-testid="search-input"
	/>
	<button class="botao icone" aria-label="Buscar" disabled={!typed.trim()}>
		<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
			<circle cx="11" cy="11" r="6" />
			<path d="M20 20l-4-4" />
		</svg>
	</button>
</form>

{#if !query}
	<p class="dicas">
		Acha onde algo foi dito, em todos os vídeos com transcrição. Acentos e plurais não importam. Use
		<strong>"aspas"</strong> para uma frase exata, <strong>-palavra</strong> para deixar uma palavra de fora e
		<strong>or</strong> entre alternativas.
	</p>
{:else if error}
	<p class="aviso" role="alert">{error}</p>
{:else if !result}
	<p class="esmaecido" role="status">Buscando…</p>
{:else if result.videos.length === 0}
	<p class="cartao" data-testid="no-results">
		{#if result.searched === 0}
			Nenhum vídeo tem transcrição ainda.
		{:else}
			Nada encontrado para <strong>{result.query}</strong> em {plural(result.searched, 'vídeo', 'vídeos')} com transcrição.
		{/if}
	</p>
{:else}
	{@const q = result.query}
	<h2 class="so-leitor">Resultados</h2>
	<div class="resultados" data-testid="search-results">
		{#each result.videos as v (v.asset.id)}
			{@const more = moreText(v.matches, v.moments.length)}
			<article class="cartao">
				<a class="video" href="/assets/{v.asset.id}">
					<figure class="quadro miniatura">
						{#if v.asset.thumbnailUrl}<img crossorigin="anonymous" src={v.asset.thumbnailUrl} alt="" loading="lazy" />{/if}
					</figure>
					<div class="sobre">
						<h3>{v.asset.filename}</h3>
						<span class="legenda">{formatDay(v.asset.createdAt)} · {languageName(v.language)} · {momentsText(v.matches)}</span>
					</div>
				</a>
				<ol class="falas menor linhas">
					{#each v.moments as m (m.start)}
						<li>
							<a href={momentLink(v.asset.id, m.start, q)} data-testid="moment">
								<time class="tempo" datetime={isoDuration(m.start)}>{formatClock(m.start)}</time>
								{#each m.parts as p, i (i)}{#if p.match}<mark>{p.text}</mark>{:else}{p.text}{/if}{/each}
							</a>
						</li>
					{/each}
				</ol>
				{#if more}<p class="legenda mais">{more}.</p>{/if}
			</article>
		{/each}
	</div>
	{#if result.more}
		<button class="botao secundario" onclick={() => run(q, result!.videos.length)} disabled={loading}>
			{loading ? 'Carregando…' : 'Mostrar mais vídeos'}
		</button>
	{/if}
	<p class="legenda dica">Acentos e plurais não importam. Use "aspas" para uma frase exata.</p>
{/if}

<style>
	h1 {
		margin-bottom: var(--espaco-3);
	}
	.busca {
		margin-bottom: var(--espaco-4);
	}
	@media (min-width: 901px) {
		.busca {
			display: none;
		}
	}
	.dicas {
		margin: 0;
		max-width: var(--largura-texto-longo);
		color: var(--esmaecido);
	}
	.resultados {
		display: grid;
		gap: var(--espaco-4);
		margin-bottom: var(--espaco-4);
	}
	/* The video a card is about: its small frame, its name and a line about it. */
	.video {
		display: flex;
		align-items: center;
		gap: var(--espaco-3);
		margin-bottom: var(--espaco-3);
		color: inherit;
		text-decoration: none;
	}
	.video:hover h3 {
		text-decoration: underline;
	}
	.video img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.sobre {
		display: grid;
		min-width: 0;
	}
	.sobre h3 {
		margin: 0;
	}
	.mais {
		margin-top: var(--espaco-2);
	}
	.dica {
		margin: var(--espaco-4) 0 0;
	}
</style>
