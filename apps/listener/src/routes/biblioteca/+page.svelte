<script lang="ts">
	import Cover from '$lib/components/Cover.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { byline, left } from '$lib/listen';
	import { player } from '$lib/player.svelte';
	import { finished, inProgress } from '$lib/progress';
	import type { Title } from '$lib/api';

	let { data } = $props();

	// What was heard is kept in this browser; titles that left the catalog
	// are not shown.
	let byId = $derived(new Map((data.catalog?.titles ?? []).map((t) => [t.id, t])));
	let going = $derived(inProgress(player.shelf).map((id) => byId.get(id)).filter((t): t is Title => !!t));
	let heard = $derived(finished(player.shelf).map((id) => byId.get(id)).filter((t): t is Title => !!t));
	let list = $derived(
		Object.entries(player.saved)
			.filter(([, on]) => on)
			.map(([id]) => byId.get(id))
			.filter((t): t is Title => !!t)
	);
</script>

<svelte:head>
	<title>Biblioteca · UOL Ouvir</title>
</svelte:head>

<h1>Biblioteca</h1>
<p class="apoio">O que você está ouvindo, a sua lista e o que já ouviu. Fica guardado para este navegador, sem precisar de conta.</p>

{#if data.error}
	<p class="erro" role="alert">{data.error}</p>
{/if}

{#snippet item(t: Title, done: boolean, remove: 'progresso' | 'lista' = 'progresso')}
	<li>
		<a href="/titulo/{t.id}">
			<span class="capinha"><Cover title={t} size="pequena" /></span>
			<span class="texto">
				<span class="titulo">{t.title}</span>
				<span class="meta">
					{#if !done && player.shelf[t.id]}
						{[t.author, left(player.shelf[t.id].position, player.shelf[t.id].duration)].filter(Boolean).join(' · ')}
					{:else}
						{byline(t)}
					{/if}
					{#if player.stars[t.id]}<span class="nota" aria-label="Sua nota: {player.stars[t.id]} de 5">{'★'.repeat(player.stars[t.id])}</span>{/if}
				</span>
				{#if !done && player.shelf[t.id]}
					<span class="progresso" role="progressbar" aria-label="Quanto já foi ouvido" aria-valuenow={Math.round((player.shelf[t.id].position / player.shelf[t.id].duration) * 100)} aria-valuemin={0} aria-valuemax={100}>
						<span style="width: {(player.shelf[t.id].position / player.shelf[t.id].duration) * 100}%"></span>
					</span>
				{/if}
			</span>
		</a>
		<button
			class="tirar"
			onclick={() => (remove === 'lista' ? player.toggleSaved(t.id).catch(() => {}) : player.forget(t.id))}
			aria-label={remove === 'lista' ? `Tirar ${t.title} da sua lista` : `Tirar ${t.title} da biblioteca`}
		>
			<Icon name="close" size={18} />
		</button>
	</li>
{/snippet}

<section class="secao" data-testid="in-progress">
	<header><h2>Ouvindo</h2></header>
	{#if going.length}
		<ul class="estante">
			{#each going as t (t.id)}{@render item(t, false)}{/each}
		</ul>
	{:else}
		<p class="vazio">Nada pela metade. <a href="/">Escolha algo para ouvir</a>.</p>
	{/if}
</section>

<section class="secao" data-testid="saved">
	<header><h2>Minha lista</h2></header>
	{#if list.length}
		<ul class="estante">
			{#each list as t (t.id)}{@render item(t, true, 'lista')}{/each}
		</ul>
	{:else}
		<p class="vazio">Use “Guardar na lista” na página de um título para ouvir depois.</p>
	{/if}
</section>

<section class="secao" data-testid="finished">
	<header><h2>Ouvidos</h2></header>
	{#if heard.length}
		<ul class="estante">
			{#each heard as t (t.id)}{@render item(t, true)}{/each}
		</ul>
	{:else}
		<p class="vazio">Os títulos que você ouvir até o fim aparecem aqui.</p>
	{/if}
</section>

<style>
	.apoio {
		margin: var(--espaco-2) 0 0;
		color: var(--esmaecido);
	}
	.erro {
		color: var(--erro);
	}
	.estante {
		margin: 0;
		padding: 0;
		list-style: none;
		background: var(--superficie);
		border: var(--traco) solid var(--borda);
		border-radius: var(--raio-cartao);
		overflow: hidden;
	}
	.estante li {
		display: flex;
		align-items: center;
	}
	.estante li + li {
		border-top: var(--traco) solid var(--borda);
	}
	.estante a {
		display: flex;
		flex: 1;
		align-items: center;
		gap: var(--espaco-3);
		min-width: 0;
		padding: var(--espaco-3) var(--espaco-4);
		color: var(--texto);
		text-decoration: none;
	}
	.estante a:hover {
		background: var(--chip);
	}
	.capinha {
		flex: none;
		width: 56px;
	}
	.texto {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
		flex: 1;
	}
	.titulo {
		font-weight: 700;
	}
	.meta {
		font-size: 13px;
		color: var(--esmaecido);
	}
	.nota {
		display: block;
		color: var(--laranja);
		letter-spacing: 1px;
	}
	.progresso {
		display: block;
		max-width: 320px;
		height: 4px;
		margin-top: var(--espaco-1);
	}
	.progresso > span {
		display: block;
		height: 100%;
		background: var(--laranja);
	}
	.tirar {
		display: grid;
		place-items: center;
		flex: none;
		width: var(--alvo);
		height: var(--alvo);
		margin-right: var(--espaco-2);
		color: var(--esmaecido);
		background: none;
		border: 0;
		border-radius: var(--raio-pilula);
		cursor: pointer;
	}
	.tirar:hover {
		color: var(--texto);
		background: var(--chip);
	}
</style>
