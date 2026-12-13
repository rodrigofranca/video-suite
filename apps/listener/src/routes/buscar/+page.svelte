<script lang="ts">
	import { goto } from '$app/navigation';
	import { getTitle, type Title } from '$lib/api';
	import Cover from '$lib/components/Cover.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { byline, clock, formatName } from '$lib/listen';
	import { player } from '$lib/player.svelte';

	let { data } = $props();
	let typed = $state('');
	$effect(() => {
		typed = data.q;
	});
	let opening = $state('');
	let failed = $state('');

	// Only what is in the catalog: the search also knows videos that are not.
	let found = $derived.by(() => {
		if (!data.result || !data.catalog) return [];
		const byId = new Map(data.catalog.titles.map((t) => [t.id, t]));
		return data.result.videos
			.map((v) => ({ title: byId.get(v.asset.id), matches: v.matches, moments: v.moments }))
			.filter((r): r is { title: Title; matches: number; moments: typeof r.moments } => !!r.title);
	});

	function submit(e: SubmitEvent) {
		e.preventDefault();
		const q = typed.trim();
		goto(q ? `/buscar?q=${encodeURIComponent(q)}` : '/buscar', { keepFocus: true });
	}

	// A moment opens the player right where it is said.
	async function open(id: string, at: number) {
		opening = `${id}@${at}`;
		failed = '';
		try {
			const detail = await getTitle(id);
			player.start(detail, Math.max(0, at - 0.5));
			goto('/ouvindo');
		} catch (e) {
			failed = (e as Error).message;
		} finally {
			opening = '';
		}
	}
</script>

<svelte:head>
	<title>{data.q ? `${data.q} · Buscar` : 'Buscar'} · UOL Ouvir</title>
</svelte:head>

<h1>Buscar</h1>
<p class="apoio">Encontre o momento exato em que alguém falou de um assunto, em qualquer título.</p>

<form class="busca-ouvir" role="search" onsubmit={submit}>
	<label class="so-leitor" for="q">O que você quer ouvir?</label>
	<input class="entrada" id="q" type="search" bind:value={typed} placeholder="Ex.: inteligência artificial, eleições, Machado" maxlength="200" enterkeyhint="search" data-testid="search-input" />
	<button class="botao icone" type="submit" aria-label="Buscar"><Icon name="search" size={20} /></button>
</form>

{#if data.error}
	<p class="erro" role="alert">{data.error}</p>
{:else if failed}
	<p class="erro" role="alert">{failed}</p>
{/if}

{#if data.q && data.result}
	{#if found.length === 0}
		<p class="vazio" data-testid="search-empty">Ninguém falou de “{data.q}” nos títulos do catálogo.</p>
	{:else}
		<p class="quantos">{found.length === 1 ? '1 título' : `${found.length} títulos`} com “{data.q}”</p>
		<ul class="resultados" data-testid="search-results">
			{#each found as r (r.title.id)}
				<li class="cartao">
					<a class="cabeca" href="/titulo/{r.title.id}">
						<span class="capinha"><Cover title={r.title} size="pequena" /></span>
						<span>
							<span class="olho">{formatName(r.title.format)}</span>
							<span class="nome">{r.title.title}</span>
							<span class="meta">{byline(r.title)}</span>
						</span>
					</a>
					<ol class="falas menor">
						{#each r.moments as m, i (i)}
							<li>
								<button onclick={() => open(r.title.id, m.start)} aria-busy={opening === `${r.title.id}@${m.start}`}>
									<time class="tempo">{clock(m.start)}</time>
									{#each m.parts as part, j (j)}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}
								</button>
							</li>
						{/each}
						{#if r.matches > r.moments.length}
							<li class="mais"><span>e mais {r.matches - r.moments.length === 1 ? '1 momento' : `${r.matches - r.moments.length} momentos`} neste título</span></li>
						{/if}
					</ol>
				</li>
			{/each}
		</ul>
	{/if}
{:else if !data.q}
	<div class="dicas">
		<h2>Dicas</h2>
		<ul>
			<li>Use <strong>"aspas"</strong> para uma frase exata.</li>
			<li>Use <strong>-palavra</strong> para deixar uma palavra de fora.</li>
			<li>Acentos e plurais não importam.</li>
		</ul>
	</div>
{/if}

<style>
	.apoio {
		margin: var(--espaco-2) 0 var(--espaco-5);
		color: var(--esmaecido);
	}
	.busca-ouvir {
		display: flex;
		gap: var(--espaco-2);
		max-width: 640px;
	}
	.busca-ouvir .entrada {
		flex: 1;
		min-width: 0;
	}
	.erro {
		color: var(--erro);
	}
	.vazio,
	.quantos {
		margin: var(--espaco-6) 0 var(--espaco-3);
	}
	.quantos {
		color: var(--esmaecido);
		font-size: 14px;
	}
	.resultados {
		display: grid;
		gap: var(--espaco-4);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.cabeca {
		display: flex;
		align-items: center;
		gap: var(--espaco-3);
		color: var(--texto);
		text-decoration: none;
	}
	.cabeca > span:last-child {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.capinha {
		flex: none;
		width: 56px;
	}
	.cabeca .olho {
		margin: 0;
		font-size: 11px;
	}
	.nome {
		font-weight: 700;
	}
	.meta {
		font-size: 13px;
		color: var(--esmaecido);
	}
	.falas button {
		border: 0;
		background: none;
		color: inherit;
	}
	.falas button[aria-busy='true'] {
		opacity: 0.6;
	}
	mark {
		color: var(--sobre-marca);
		background: var(--grifo);
		box-shadow: 0.12em 0 0 var(--grifo), -0.12em 0 0 var(--grifo);
	}
	.dicas {
		margin-top: var(--espaco-8);
		color: var(--esmaecido);
	}
	.dicas h2 {
		margin-bottom: var(--espaco-2);
		font-size: 16px;
		color: var(--texto);
	}
	.dicas ul {
		margin: 0;
		padding-left: var(--espaco-5);
		line-height: 1.8;
	}
</style>
