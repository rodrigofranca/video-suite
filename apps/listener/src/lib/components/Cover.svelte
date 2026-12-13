<script lang="ts">
	// A title's cover: its image, a video's frame, or a typographic cover in
	// one of the tones (the curation's lines and tone, docs/adr/0049, or ones
	// made from its name), so every title has one.
	import type { Title } from '$lib/api';
	import { initials, labelOf, length, picture, toneOf } from '$lib/listen';

	let {
		title,
		size = 'media'
	}: {
		title: Pick<Title, 'id' | 'title' | 'author' | 'format' | 'coverUrl' | 'thumbnailUrl' | 'label' | 'cover' | 'durationSeconds'>;
		size?: 'pequena' | 'media' | 'grande';
	} = $props();

	let src = $derived(picture(title));
	let failed = $state(false);
	$effect(() => {
		void src;
		failed = false;
	});
	let lines = $derived(title.cover?.lines?.length ? title.cover.lines : null);
	// The longest line sets the type size, so the title fills the cover.
	let longest = $derived(Math.max(3, ...(lines ?? [title.title]).map((l) => [...l].length)));
</script>

<div class="capa {size} tom-{toneOf(title)}" class:desenhada={!src || failed} style="--letras: {longest}; --linhas: {lines?.length ?? 1}">
	{#if src && !failed}
		<img {src} alt="" loading="lazy" onerror={() => (failed = true)} />
	{:else if size === 'pequena'}
		<span class="iniciais" aria-hidden="true">{initials(title.title)}</span>
	{:else if lines}
		<span class="linhas" aria-hidden="true">
			{#each lines as l, i (i)}<span>{l}</span>{/each}
		</span>
		<span class="rodape">
			<span class="autor">{title.author}</span>
			<span class="tipo">{labelOf(title)}{title.durationSeconds ? ' · ' + length(title.durationSeconds) : ''}</span>
		</span>
	{:else}
		<span class="formato">{labelOf(title)}</span>
		<span class="nome">{title.title}</span>
		{#if title.author}<span class="autor">{title.author}</span>{/if}
	{/if}
</div>

<style>
	.capa {
		position: relative;
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		gap: var(--espaco-1);
		aspect-ratio: 3 / 4;
		width: 100%;
		overflow: hidden;
		padding: var(--espaco-3);
		border-radius: var(--raio-cartao);
		background: var(--chip);
		container-type: inline-size;
	}
	img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	/* The tones of the curation (docs/adr/0049). */
	.tom-amarelo {
		--capa-fundo: var(--amarelo);
		--capa-texto: #121316;
	}
	.tom-laranja {
		--capa-fundo: var(--laranja);
		--capa-texto: #121316;
	}
	.tom-vermelho {
		--capa-fundo: var(--vermelho);
		--capa-texto: #fff;
	}
	.tom-papel {
		--capa-fundo: #f4f2ee;
		--capa-texto: #121316;
	}
	.tom-escuro {
		--capa-fundo: #16181d;
		--capa-texto: #f4f2ee;
	}
	.desenhada {
		color: var(--capa-texto);
		background: var(--capa-fundo);
		box-shadow: inset 0 0 0 1px rgba(0, 0, 0, 0.08);
	}
	.tom-escuro.desenhada {
		box-shadow: inset 0 0 0 1px #3a3d45;
	}
	.linhas {
		display: flex;
		flex: 1;
		flex-direction: column;
		justify-content: center;
		font-weight: 700;
		/* Fits the longest line in the cover's width and every line in its
		   height (a 3:4 cover, less the foot). */
		font-size: min(calc(100cqi / (var(--letras) * 0.72)), calc(88cqi / (var(--linhas) * 0.95)), 34cqi);
		line-height: 0.92;
		letter-spacing: -0.02em;
		text-transform: uppercase;
	}
	.rodape {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding-top: var(--espaco-2);
		border-top: 2px solid currentColor;
		font-size: max(11px, 6.5cqi);
	}
	.rodape .autor {
		font-size: inherit;
	}
	.tipo {
		font-weight: 700;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		font-size: 0.85em;
		opacity: 0.85;
	}
	.formato {
		position: absolute;
		top: var(--espaco-3);
		left: var(--espaco-3);
		font-size: 11px;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		opacity: 0.85;
	}
	.nome {
		display: -webkit-box;
		-webkit-line-clamp: 4;
		line-clamp: 4;
		-webkit-box-orient: vertical;
		overflow: hidden;
		font-size: 19px;
		font-weight: 700;
		line-height: 1.1;
		letter-spacing: -0.01em;
		overflow-wrap: anywhere;
	}
	.autor {
		font-family: var(--font-leitura);
		font-size: 14px;
		font-style: italic;
		opacity: 0.9;
	}
	.grande .nome {
		font-size: 28px;
	}
	.grande .formato {
		font-size: 12px;
	}
	.pequena {
		aspect-ratio: 1;
		justify-content: center;
		align-items: center;
		padding: var(--espaco-2);
		border-radius: var(--raio-controle);
	}
	.iniciais {
		font-size: 20px;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
</style>
