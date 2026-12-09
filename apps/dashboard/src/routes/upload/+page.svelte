<script lang="ts">
	import { goto } from '$app/navigation';
	import { createTextFromUrl, uploadAsset } from '$lib/api';
	import { articleError, isArticleUrl } from '$lib/article';
	import { formatBytes } from '$lib/format';
	import { GENDERS, SERVICES, voiceFields, type Gender } from '$lib/voices';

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

	// A UOL article, read from its address (docs/adr/0047).
	let address = $state('');
	let mode = $state<'summary' | 'full'>('summary');
	// Who reads it (docs/adr/0048).
	let gender = $state<Gender>('female');
	let service = $state('');
	let reading = $state(false);
	let articleProblem = $state('');
	let addressOk = $derived(isArticleUrl(address));

	async function readArticle(e: SubmitEvent) {
		e.preventDefault();
		if (!addressOk || reading) return;
		reading = true;
		articleProblem = '';
		try {
			const { assetId } = await createTextFromUrl(address.trim(), mode, 0, voiceFields(gender, service));
			await goto(`/assets/${assetId}`);
		} catch (err) {
			articleProblem = articleError((err as Error).message);
			reading = false;
		}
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

<svelte:head><title>Enviar · UltraMedia</title></svelte:head>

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

<h2>Matéria do UOL</h2>
<p class="legenda intro">Cole o endereço de uma matéria. O título, o autor, a editoria e a imagem vêm da página, e o áudio entra no app como artigo.</p>

<form class="cartao" onsubmit={readArticle} data-testid="article-form">
	<label class="campo" class:erro={!!articleProblem || (address.trim() !== '' && !addressOk)}>
		Endereço da matéria
		<input type="url" placeholder="https://noticias.uol.com.br/..." bind:value={address} disabled={reading} data-testid="article-url" />
		{#if articleProblem}
			<small role="alert" data-testid="article-error">✗ {articleProblem}</small>
		{:else if address.trim() !== '' && !addressOk}
			<small>Só matérias do UOL (endereços em uol.com.br).</small>
		{/if}
	</label>
	<label class="campo">
		Como ouvir
		<select bind:value={mode} disabled={reading} data-testid="article-mode">
			<option value="summary">Resumo de uns 2 minutos</option>
			<option value="full">A matéria inteira</option>
		</select>
	</label>
	<div class="dupla">
		<label class="campo">
			Voz
			<select bind:value={gender} disabled={reading} data-testid="article-gender">
				{#each GENDERS as g (g.value)}<option value={g.value}>{g.label}</option>{/each}
			</select>
		</label>
		<label class="campo">
			Serviço de voz
			<select bind:value={service} disabled={reading} data-testid="article-service">
				{#each SERVICES as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
			</select>
		</label>
	</div>
	{#if reading}<p class="legenda" role="status">Lendo a página…</p>{/if}
	<button class="botao" type="submit" disabled={!addressOk || reading}>Ouvir esta matéria →</button>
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
	.dupla {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
		gap: var(--espaco-4);
	}
	h2 {
		margin-top: var(--espaco-6);
	}
</style>
