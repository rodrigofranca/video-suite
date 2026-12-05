<script lang="ts">
	import type { AssetDetail, Job } from '$lib/api';

	// Where the player goes until the video is playable: the thumbnail, with
	// how processing goes, or why it failed. Every thumbnail on the dashboard is
	// asked for with crossorigin, as the player asks for its poster: the browser
	// keeps one copy of the file, and a copy answered without it is refused there.
	let { asset, hlsJob, text }: { asset: AssetDetail; hlsJob?: Job; text: string } = $props();
</script>

<div
	class="placeholder card"
	class:with-image={!!asset.thumbnailUrl}
	data-testid={asset.status === 'failed' ? 'failed' : 'processing'}
>
	{#if asset.thumbnailUrl}<img crossorigin="anonymous" src={asset.thumbnailUrl} alt="" />{/if}
	<div class="overlay" data-theme={asset.thumbnailUrl ? 'escuro' : undefined}>
		{#if asset.status === 'failed'}
			<p class="error">This video could not be processed.</p>
			{#if hlsJob?.error}<p class="small">{hlsJob.error}</p>{/if}
		{:else}
			<span class="spinner" aria-hidden="true"></span>
			<p data-testid="encoding-status">{text}</p>
		{/if}
	</div>
</div>

<style>
	.placeholder {
		position: relative;
		aspect-ratio: 16 / 9;
		padding: 0;
		overflow: hidden;
	}
	img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.overlay {
		position: relative;
		height: 100%;
		display: grid;
		place-content: center;
		justify-items: center;
		gap: 0.75rem;
		padding: 1rem;
		text-align: center;
	}
	/* Over the thumbnail the words are on a dark veil in both themes, so this
	   part wears the dark one; the failure is said in bold, as its red does not
	   read over a picture. */
	.with-image .overlay {
		background: var(--veu);
		color: var(--texto);
	}
	.with-image .error {
		color: inherit;
		font-weight: 700;
	}
	.overlay p {
		margin: 0;
		max-width: 28rem;
	}
	.small {
		font-size: 0.85rem;
		overflow-wrap: anywhere;
		opacity: 0.85;
	}
	.spinner {
		width: 28px;
		height: 28px;
		border: 3px solid var(--borda-controle);
		border-top-color: var(--laranja);
		border-radius: 50%;
		animation: spin 0.9s linear infinite;
	}
	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}
</style>
