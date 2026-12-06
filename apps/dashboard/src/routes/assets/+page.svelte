<script lang="ts">
	import { goto } from '$app/navigation';
	import { listAssets, type Asset } from '$lib/api';
	import { formatDay, formatLength, formatResolution, stateOf, stateSymbol } from '$lib/format';
	import { poll } from '$lib/poll.svelte';
	import { maxSearchLength, searchLink } from '$lib/search';

	// The videos, newest first, as the design system's Lista (docs/adr/0044):
	// a line says a state only while the video is not ready.
	let assets = $state<Asset[] | null>(null);
	let error = $state('');
	let typed = $state('');

	function search(e: SubmitEvent) {
		e.preventDefault();
		if (typed.trim()) goto(searchLink(typed));
	}

	const about = (asset: Asset) =>
		[
			formatDay(asset.createdAt),
			asset.metadata?.durationSeconds ? formatLength(asset.metadata.durationSeconds) : '',
			formatResolution(asset.metadata?.width, asset.metadata?.height)
		]
			.filter(Boolean)
			.join(' · ');

	poll(async () => {
		try {
			assets = await listAssets();
			error = '';
		} catch (e) {
			error = (e as Error).message;
		}
	});
</script>

<svelte:head><title>Vídeos · UltraMedia</title></svelte:head>

<div class="cabeca">
	<h1>Vídeos</h1>
	<!-- On a wide screen the search is the field at the top (routes/+layout.svelte). -->
	<form class="busca" role="search" onsubmit={search}>
		<label class="so-leitor" for="videos-busca">Buscar o que foi dito nos vídeos</label>
		<input
			class="entrada"
			id="videos-busca"
			type="search"
			bind:value={typed}
			maxlength={maxSearchLength}
			placeholder="Buscar o que foi dito"
			enterkeyhint="search"
			data-testid="videos-search"
		/>
		<button class="botao secundario icone" aria-label="Buscar">
			<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
				<circle cx="11" cy="11" r="6" />
				<path d="M20 20l-4-4" />
			</svg>
		</button>
	</form>
</div>

{#if error}
	<p class="aviso" role="alert">{error}</p>
{:else if assets === null}
	<p class="esmaecido">Carregando…</p>
{:else if assets.length === 0}
	<div class="cartao vazio">
		<p>Nenhum vídeo ainda.</p>
		<a class="botao" href="/upload">Enviar vídeo →</a>
	</div>
{:else}
	<ul class="lista videos">
		{#each assets as asset (asset.id)}
			{@const st = stateOf(asset.status)}
			<li>
				<a href="/assets/{asset.id}" data-testid="asset-row">
					<figure class="quadro miniatura">
						{#if asset.thumbnailUrl}
							<img crossorigin="anonymous" src={asset.thumbnailUrl} alt="" loading="lazy" data-testid="thumbnail" />
						{/if}
					</figure>
					<span class="sobre">
						<span class="titulo">{asset.filename}</span>
						<span class="meta">
							<span>{about(asset)}</span>
							{#if asset.status !== 'ready'}
								<span class="estado {st.tone === 'aberto' ? '' : st.tone}" data-testid="status">{stateSymbol[st.tone]} {st.word}</span>
							{/if}
						</span>
					</span>
				</a>
			</li>
		{/each}
	</ul>
{/if}

<style>
	.cabeca {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--espaco-2) var(--espaco-4);
		margin-bottom: var(--espaco-4);
	}
	.busca {
		flex: 1 1 240px;
		max-width: 400px;
	}
	@media (min-width: 901px) {
		.busca {
			display: none;
		}
	}
	.vazio {
		display: grid;
		justify-items: center;
		gap: var(--espaco-4);
		padding: var(--espaco-8) var(--espaco-4);
	}
	/* The list in a box of its own; each line has the frame of the video at
	   its side, larger than the design system's small one where there is room. */
	.videos {
		overflow: hidden;
		background: var(--superficie);
		border: var(--traco) solid var(--borda);
		border-radius: var(--raio-cartao);
	}
	.videos li > a {
		display: flex;
		align-items: center;
		gap: var(--espaco-3);
		padding: var(--espaco-3);
	}
	.videos figure.quadro.miniatura {
		width: 96px;
	}
	.videos img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.sobre {
		flex: 1 1 0;
		min-width: 0;
	}
	.meta {
		flex-wrap: wrap;
		gap: 0 var(--espaco-2);
	}
	@media (min-width: 640px) {
		.videos figure.quadro.miniatura {
			width: 128px;
		}
	}
</style>
