<script lang="ts">
	// Deleting the video, asked first, at the end of its details (docs/adr/0027).
	let { filename, busy, ondelete }: { filename: string; busy: boolean; ondelete: () => Promise<void> } = $props();

	let confirming = $state(false);
	let deleting = $state(false);
	let error = $state('');

	async function remove() {
		deleting = true;
		error = '';
		try {
			await ondelete();
		} catch (e) {
			error = (e as Error).message;
			deleting = false;
		}
	}
</script>

<section class="apagar" data-testid="danger-zone">
	<h2>Apagar</h2>
	{#if confirming}
		<p>
			Apagar <strong>{filename}</strong>, os cortes dele e todos os arquivos guardados (o original, o vídeo codificado, a
			miniatura, as legendas e os cortes exportados)? Não dá para desfazer.
		</p>
		<div class="acoes">
			<button class="botao perigo" disabled={deleting || busy} onclick={remove} data-testid="delete-asset-yes"
				>{deleting ? 'Apagando…' : 'Apagar o vídeo'}</button
			>
			<button class="botao secundario" onclick={() => (confirming = false)}>Cancelar</button>
		</div>
	{:else}
		<button class="botao perigo" disabled={busy} onclick={() => (confirming = true)} data-testid="delete-asset"
			>Apagar vídeo</button
		>
		{#if busy}<p class="legenda">Dá para apagar quando o processamento terminar.</p>{/if}
	{/if}
	{#if error}<p class="erro" role="alert">{error}</p>{/if}
</section>

<style>
	.apagar {
		display: grid;
		justify-items: start;
		gap: var(--espaco-3);
	}
	h2,
	p {
		margin: 0;
	}
	.erro {
		color: var(--erro);
	}
</style>
