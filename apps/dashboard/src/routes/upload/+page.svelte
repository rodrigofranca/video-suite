<script lang="ts">
	import { goto } from '$app/navigation';
	import { uploadAsset } from '$lib/api';
	import { formatBytes } from '$lib/format';

	const MAX_BYTES = 2 * 1024 ** 3; // must match the API limit

	let file = $state<File | null>(null);
	let progress = $state<number | null>(null);
	let error = $state('');
	let percent = $derived(Math.round((progress ?? 0) * 100));

	function pick(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		file = input.files?.[0] ?? null;
		error = '';
		if (file && !/\.(mp4|mp3|m4a|wav)$/i.test(file.name)) error = 'Só vídeos .mp4 e áudios .mp3, .m4a ou .wav são aceitos.';
		else if (file && file.size > MAX_BYTES) error = 'O arquivo tem mais de 2 GB.';
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!file || error) return;
		progress = 0;
		try {
			const { assetId } = await uploadAsset(file, (p) => (progress = p));
			await goto(`/assets/${assetId}`);
		} catch (err) {
			error = (err as Error).message;
			progress = null;
		}
	}
</script>

<svelte:head><title>Enviar vídeo · UltraMedia</title></svelte:head>

<h1>Enviar vídeo</h1>
<p class="legenda intro">Vídeo MP4 ou áudio (MP3, M4A, WAV) de até 2 GB. O processamento começa assim que o envio termina.</p>

<form class="cartao" onsubmit={submit}>
	<label class="campo" class:erro={!!error}>
		Arquivo
		<input type="file" accept="video/mp4,.mp4,audio/mpeg,.mp3,audio/mp4,.m4a,audio/wav,.wav" onchange={pick} disabled={progress !== null} data-testid="file" />
		{#if error}
			<small role="alert" data-testid="upload-error">✗ {error}</small>
		{:else if file}
			<small>{file.name} · {formatBytes(file.size)}</small>
		{/if}
	</label>

	{#if progress !== null}
		<div>
			<div class="progresso" role="progressbar" aria-label="Envio do vídeo" aria-valuenow={percent} aria-valuemin={0} aria-valuemax={100}>
				<div style="width: {percent}%"></div>
			</div>
			<p class="legenda" role="status">{progress < 1 ? `Enviando… ${percent}%` : 'Salvando…'}</p>
		</div>
	{/if}

	<button class="botao" type="submit" disabled={!file || !!error || progress !== null}>Enviar vídeo →</button>
</form>

<style>
	.intro {
		margin: var(--espaco-1) 0 var(--espaco-4);
	}
	form {
		display: grid;
		gap: var(--espaco-4);
		max-width: 560px;
	}
	.progresso + p {
		margin-top: var(--espaco-1);
	}
	.botao {
		justify-self: start;
	}
</style>
