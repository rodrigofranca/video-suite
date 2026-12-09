<script lang="ts">
	// A title in a row of the home or the library: its cover, name and length,
	// and how much was heard.
	import type { Title } from '$lib/api';
	import { byline } from '$lib/listen';
	import { player } from '$lib/player.svelte';
	import Cover from './Cover.svelte';

	let { title }: { title: Title } = $props();
	let heard = $derived(player.shelf[title.id]);
	let share = $derived(heard && !heard.finished && heard.duration ? Math.min(100, (heard.position / heard.duration) * 100) : 0);
</script>

<a class="titulo-cartao" href="/titulo/{title.id}" data-testid="title-card">
	<Cover {title} />
	{#if share > 0}
		<div class="progresso" role="progressbar" aria-label="Quanto já foi ouvido" aria-valuenow={Math.round(share)} aria-valuemin={0} aria-valuemax={100}>
			<div style="width: {share}%"></div>
		</div>
	{/if}
	<span class="nome">{title.title}</span>
	<span class="meta">
		{byline(title)}
		{#if heard?.finished}· <span class="ouvido">ouvido</span>{/if}
	</span>
</a>

<style>
	.titulo-cartao {
		display: flex;
		flex-direction: column;
		gap: var(--espaco-1);
		min-width: 0;
		color: var(--texto);
		text-decoration: none;
	}
	.titulo-cartao:hover .nome {
		text-decoration: underline;
	}
	.titulo-cartao :global(.capa) {
		margin-bottom: var(--espaco-1);
		transition: transform 0.15s;
	}
	.titulo-cartao:hover :global(.capa) {
		transform: translateY(-2px);
	}
	.progresso {
		height: 4px;
		margin-top: -2px;
	}
	.nome {
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
		font-weight: 700;
		line-height: 1.25;
	}
	.meta {
		font-size: 13px;
		line-height: 1.4;
		color: var(--esmaecido);
	}
	.ouvido {
		color: var(--ok);
		font-weight: 700;
	}
</style>
