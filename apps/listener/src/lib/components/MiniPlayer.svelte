<script lang="ts">
	// What is playing, at the foot of every screen but the player's: a tap
	// opens the player, the button plays and pauses.
	import { player } from '$lib/player.svelte';
	import Cover from './Cover.svelte';
	import Icon from './Icon.svelte';

	let t = $derived(player.current);
	let share = $derived(player.total ? Math.min(100, (player.time / player.total) * 100) : 0);
	let chapter = $derived(t && player.chapter >= 0 && t.chapters.length > 1 ? t.chapters[player.chapter].title : '');
</script>

{#if t}
	<aside class="mini" aria-label="Tocando agora" data-testid="mini-player">
		<div class="linha" style="width: {share}%"></div>
		<a class="abrir" href="/ouvindo">
			<span class="capinha"><Cover title={t} size="pequena" /></span>
			<span class="texto">
				<span class="nome">{t.title}</span>
				<span class="meta">{chapter || t.author}</span>
			</span>
		</a>
		<button class="botao icone tocar" onclick={() => player.toggle()} aria-label={player.playing ? 'Pausar' : 'Tocar'} data-testid="mini-toggle">
			<Icon name={player.playing ? 'pause' : 'play'} />
		</button>
	</aside>
{/if}

<style>
	.mini {
		position: fixed;
		inset: auto 0 var(--altura-barra);
		z-index: 6;
		display: flex;
		align-items: center;
		gap: var(--espaco-3);
		height: var(--altura-mini);
		padding: 0 max(var(--espaco-4), calc((100% - var(--largura-app)) / 2 + var(--espaco-4)));
		color: var(--faixa-texto);
		background: var(--faixa);
		border-top: var(--traco) solid var(--faixa-borda);
	}
	.linha {
		position: absolute;
		top: -1px;
		left: 0;
		height: 3px;
		background: var(--laranja);
		transition: width 0.3s linear;
	}
	.abrir {
		display: flex;
		flex: 1;
		align-items: center;
		gap: var(--espaco-3);
		min-width: 0;
		color: inherit;
		text-decoration: none;
	}
	.capinha {
		flex: none;
		width: 48px;
	}
	.texto {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.nome,
	.meta {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.nome {
		font-weight: 700;
	}
	.meta {
		font-size: 13px;
		color: var(--faixa-esmaecido);
	}
	.tocar {
		flex: none;
		color: var(--faixa);
		background: var(--faixa-texto);
		border-color: var(--faixa-texto);
		border-radius: var(--raio-pilula);
	}
	.tocar:hover {
		background: var(--faixa-esmaecido);
		border-color: var(--faixa-esmaecido);
	}
</style>
