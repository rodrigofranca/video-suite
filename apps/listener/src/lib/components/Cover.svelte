<script lang="ts">
	// A title's cover: its image, a video's frame, or one drawn from its name
	// in a brand color, so every title has one.
	import type { Title } from '$lib/api';
	import { coverColor, formatName, initials, picture } from '$lib/listen';

	let { title, size = 'media' }: { title: Pick<Title, 'id' | 'title' | 'author' | 'format' | 'coverUrl' | 'thumbnailUrl'>; size?: 'pequena' | 'media' | 'grande' } = $props();

	let src = $derived(picture(title));
	let failed = $state(false);
	$effect(() => {
		void src;
		failed = false;
	});
</script>

<div class="capa {size} cor-{coverColor(title.id)}" class:desenhada={!src || failed}>
	{#if src && !failed}
		<img {src} alt="" loading="lazy" onerror={() => (failed = true)} />
	{:else}
		{#if size === 'pequena'}
			<span class="iniciais" aria-hidden="true">{initials(title.title)}</span>
		{:else}
			<span class="formato">{formatName(title.format)}</span>
			<span class="nome">{title.title}</span>
			{#if title.author}<span class="autor">{title.author}</span>{/if}
		{/if}
	{/if}
</div>

<style>
	.capa {
		position: relative;
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		gap: var(--espaco-1);
		aspect-ratio: 1;
		width: 100%;
		overflow: hidden;
		padding: var(--espaco-3);
		border-radius: var(--raio-cartao);
		background: var(--chip);
	}
	img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.cor-amarelo {
		--capa-fundo: var(--amarelo);
		--capa-texto: var(--faixa);
	}
	.cor-laranja {
		--capa-fundo: var(--laranja);
		--capa-texto: var(--faixa);
	}
	.cor-vermelho {
		--capa-fundo: var(--vermelho);
		--capa-texto: #fff;
	}
	.cor-faixa {
		--capa-fundo: var(--faixa);
		--capa-texto: var(--faixa-texto);
	}
	.desenhada {
		color: var(--capa-texto);
		background: var(--capa-fundo);
		/* The three colors of the brand, as on the top band. */
		background-image: linear-gradient(90deg, var(--amarelo) 0 34%, var(--laranja) 34% 67%, var(--vermelho) 67% 100%);
		background-size: 100% 6px;
		background-repeat: no-repeat;
		background-position: top;
	}
	.cor-amarelo.desenhada,
	.cor-laranja.desenhada {
		background-image: linear-gradient(90deg, var(--faixa) 0 100%);
	}
	.formato {
		position: absolute;
		top: calc(var(--espaco-3) + 6px);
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
		padding: var(--espaco-2);
		border-radius: var(--raio-controle);
	}
	.pequena {
		justify-content: center;
		align-items: center;
		background-size: 100% 3px;
	}
	.iniciais {
		font-size: 20px;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
</style>
