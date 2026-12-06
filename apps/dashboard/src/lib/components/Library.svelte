<script lang="ts" generics="T extends LibraryItem">
	import { inWords } from '$lib/format';
	import type { LibraryItem, LibraryKind } from '$lib/library';

	// One kind of file in the brand library: the upload form and the list
	// (docs/adr/0037). The kind says what it accepts and how it shows a file.
	let {
		kind,
		items,
		emptyText,
		onchange
	}: {
		kind: LibraryKind<T>;
		items: T[] | null;
		emptyText: string;
		/** After an upload or a delete: load the library again. */
		onchange: () => Promise<void>;
	} = $props();

	let file = $state<File | null>(null);
	let name = $state('');
	let note = $state('');
	let problem = $state('');
	let progress = $state<number | null>(null);
	let listError = $state('');
	let playing = $state(''); // id of the file playing

	async function pick(e: Event) {
		file = (e.currentTarget as HTMLInputElement).files?.[0] ?? null;
		problem = note = '';
		if (!file) return;
		problem = kind.check(file);
		if (!name) name = kind.nameOf(file);
		const picked = file;
		const found = await kind.inspect?.(picked);
		if (found && file === picked) {
			note = found.note;
			problem ||= found.problem;
		}
	}

	async function upload(e: SubmitEvent) {
		e.preventDefault();
		const form = e.currentTarget as HTMLFormElement; // gone from the event after the first await
		if (!file || problem) return;
		progress = 0;
		try {
			await kind.upload(name, file, (p) => (progress = p));
			file = null;
			name = note = '';
			form.reset();
			await onchange();
		} catch (err) {
			problem = (err as Error).message;
		} finally {
			progress = null;
		}
	}

	async function remove(id: string) {
		listError = '';
		try {
			await kind.remove(id);
			await onchange();
		} catch (e) {
			listError = (e as Error).message;
		}
	}
</script>

<form class="cartao envio" onsubmit={upload}>
	<label class="campo">
		Nome
		<input bind:value={name} maxlength="60" placeholder={kind.namePlaceholder} data-testid="{kind.id}-name" />
	</label>
	<label class="campo" class:erro={!!problem}>
		Arquivo
		<input type="file" accept={kind.accept} onchange={pick} disabled={progress !== null} data-testid="{kind.id}-file" />
		{#if problem}
			<small role="alert">✗ {problem}</small>
		{:else if note}
			<small>{note}</small>
		{/if}
	</label>
	<button class="botao secundario" disabled={!file || !!problem || progress !== null} data-testid="{kind.id}-upload">
		{progress === null ? 'Enviar' : `Enviando… ${Math.round(progress * 100)}%`}
	</button>
</form>

{#if listError}<p class="aviso" role="alert">{listError}</p>{/if}
{#if items && items.length > 0}
	<ul class="arquivos" data-testid="{kind.id}s">
		{#each items as item (item.id)}
			{@const used = item.usedBy.length > 0}
			<li class="cartao">
				<div class="linha">
					{#if kind.preview === 'image'}<img class="amostra" src={kind.fileUrl(item.id)} alt="" />{/if}
					<div class="sobre">
						<strong>{item.name}</strong>
						<span class="legenda">{kind.details(item)}</span>
					</div>
					<div class="acoes">
						{#if kind.preview === 'video'}
							<button
								class="botao secundario"
								aria-expanded={playing === item.id}
								onclick={() => (playing = playing === item.id ? '' : item.id)}>{playing === item.id ? 'Fechar' : 'Ver'}</button
							>
						{/if}
						<button class="botao perigo" disabled={used} aria-label="Apagar {item.name}" onclick={() => remove(item.id)}
							>Apagar</button
						>
					</div>
				</div>
				{#if used}
					<p class="legenda">Em uso no preset {inWords(item.usedBy)}: tire de lá antes de apagar.</p>
				{/if}
				{#if playing === item.id}
					<figure class="quadro">
						<!-- svelte-ignore a11y_media_has_caption -->
						<video src={kind.fileUrl(item.id)} controls playsinline autoplay></video>
					</figure>
				{/if}
			</li>
		{/each}
	</ul>
{:else if items}
	<p class="legenda vazio">{emptyText}</p>
{/if}

<style>
	.envio {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
		align-items: end;
		gap: var(--espaco-3);
		margin: var(--espaco-3) 0;
	}
	.envio .campo {
		align-self: start;
	}
	.envio .botao {
		justify-self: start;
	}
	.arquivos {
		display: grid;
		gap: var(--espaco-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.arquivos .cartao {
		display: grid;
		gap: var(--espaco-2);
		padding: var(--espaco-3) var(--espaco-4);
	}
	.linha {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--espaco-2) var(--espaco-3);
	}
	.sobre {
		flex: 1 1 160px;
		display: grid;
		min-width: 0;
	}
	/* A checkerboard shows the image's transparency. */
	.amostra {
		height: 40px;
		max-width: 96px;
		object-fit: contain;
		border-radius: var(--raio-codigo);
		background: repeating-conic-gradient(var(--borda) 0% 25%, var(--superficie) 0% 50%) 50% / 12px 12px;
	}
	figure.quadro {
		width: 100%;
		max-width: 480px;
	}
	.vazio {
		margin: 0;
	}
</style>
