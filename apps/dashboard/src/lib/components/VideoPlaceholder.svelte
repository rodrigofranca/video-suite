<script lang="ts">
	import type { AssetDetail, Job } from '$lib/api';

	// What the video's frame (figure.quadro) shows until the video is playable:
	// the thumbnail, with how processing goes, or why it failed. Every thumbnail
	// on the dashboard is asked for with crossorigin, as the player asks for its
	// poster: the browser keeps one copy of the file, and a copy answered without
	// it is refused there.
	let { asset, hlsJob, text }: { asset: AssetDetail; hlsJob?: Job; text: string } = $props();
</script>

{#if asset.thumbnailUrl}<img crossorigin="anonymous" src={asset.thumbnailUrl} alt="" />{/if}
<div class="sobre" class:com-imagem={!!asset.thumbnailUrl} data-testid={asset.status === 'failed' ? 'failed' : 'processing'}>
	{#if asset.status === 'failed'}
		<p><strong>✗ Este vídeo não pôde ser processado.</strong></p>
		{#if hlsJob?.error}<p class="menor">{hlsJob.error}</p>{/if}
	{:else}
		<span class="girando" aria-hidden="true"></span>
		<p data-testid="encoding-status" role="status">{text}</p>
	{/if}
</div>

<style>
	/* Over the thumbnail the words are on the veil; the frame is dark in both themes. */
	.sobre {
		position: absolute;
		inset: 0;
		display: grid;
		place-content: center;
		justify-items: center;
		gap: var(--espaco-3);
		padding: var(--espaco-4);
		text-align: center;
		font-size: 15px;
		line-height: 1.4;
		color: var(--faixa-texto);
	}
	.com-imagem {
		background: var(--veu);
	}
	p {
		margin: 0;
		max-width: 28rem;
	}
	.menor {
		font-size: 13px;
		overflow-wrap: anywhere;
		color: var(--faixa-esmaecido);
	}
	.girando {
		width: 28px;
		height: 28px;
		border: 3px solid var(--faixa-borda);
		border-top-color: var(--laranja);
		border-radius: 50%;
		animation: girar 0.9s linear infinite;
	}
	@keyframes girar {
		to {
			transform: rotate(360deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.girando {
			animation: none;
		}
	}
</style>
