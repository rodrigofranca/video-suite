<script lang="ts">
	import { captionColors, captionLanguages, captionPositions, captionStyles } from '$lib/api';
	import type { CaptionChoice, ExportChoices } from '$lib/export-choices.svelte';
	import { captionColorLabel, captionPositionLabel, captionStyleLabel, languageName } from '$lib/format';

	// How a clip's captions look and their language (docs/adr/0021, 0025,
	// 0029): the options behind "Mais opções de legenda" in the export drawer.
	let {
		choices,
		transcriptLanguage = '',
		translations = []
	}: {
		choices: ExportChoices;
		transcriptLanguage?: string;
		/** Languages the transcript is already translated into. */
		translations?: string[];
	} = $props();

	const id = $props.id();
	let otherLanguages = $derived(captionLanguages.filter((l) => l !== transcriptLanguage));
	const capital = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
</script>

<div class="opcoes" data-testid="caption-look">
	<label class="campo">
		Estilo
		<select
			value={choices.captions}
			onchange={(e) => (choices.captions = e.currentTarget.value as CaptionChoice)}
			data-testid="caption-style"
		>
			{#each captionStyles as style (style)}
				<option value={style} disabled={!choices.available(style)}>{captionStyleLabel(style)}</option>
			{/each}
		</select>
	</label>
	{#if transcriptLanguage}
		<label class="campo">
			Idioma
			<select bind:value={choices.language} data-testid="caption-language">
				<option value="">{capital(languageName(transcriptLanguage))} (o do vídeo)</option>
				{#each otherLanguages as l (l)}<option value={l}>{capital(languageName(l))}</option>{/each}
			</select>
			{#if choices.language && !translations.includes(choices.language)}
				<small data-testid="translate-note">
					A primeira exportação em {languageName(choices.language)} traduz a transcrição com o modelo de linguagem; as
					seguintes aproveitam a tradução.
				</small>
			{/if}
		</label>
	{/if}
	<div class="campo">
		<span id="{id}-posicao">Posição</span>
		<div class="escolha" role="group" aria-labelledby="{id}-posicao" data-testid="caption-position">
			{#each captionPositions as p (p)}
				<button aria-pressed={choices.position === p} onclick={() => (choices.position = p)} data-testid="position-{p}"
					>{captionPositionLabel(p)}</button
				>
			{/each}
		</div>
	</div>
	{#if choices.color}
		<div class="campo">
			<span id="{id}-cor">Cor do destaque: {captionColorLabel(choices.color).toLowerCase()}</span>
			<div class="cores" role="radiogroup" aria-labelledby="{id}-cor" data-testid="caption-color">
				{#each captionColors as c (c.name)}
					<button
						class="cor"
						style="--cor: {c.hex}"
						role="radio"
						aria-checked={choices.color === c.name}
						aria-label={captionColorLabel(c.name)}
						onclick={() => (choices.color = c.name)}
						data-testid="color-{c.name}"
					></button>
				{/each}
			</div>
		</div>
	{/if}
	<label class="marcar">
		<input
			type="checkbox"
			checked={choices.caps}
			onchange={(e) => (choices.caps = e.currentTarget.checked)}
			data-testid="caption-caps"
		/>
		Tudo em maiúsculas
	</label>
</div>

<style>
	.opcoes {
		display: grid;
		gap: var(--espaco-3);
	}
	.cores {
		display: flex;
		gap: var(--espaco-1);
	}
	/* A color to pick: the target is the whole button, the color a disc in it;
	   the picked one has a ring, in the color of the text. */
	.cor {
		display: grid;
		place-items: center;
		width: var(--alvo);
		height: var(--alvo);
		margin: 0;
		padding: 0;
		background: none;
		border: 0;
		border-radius: 50%;
		cursor: pointer;
	}
	.cor::before {
		content: '';
		width: 28px;
		height: 28px;
		background: var(--cor);
		border: var(--traco) solid var(--borda-controle);
		border-radius: 50%;
	}
	.cor[aria-checked='true']::before {
		border-color: var(--superficie);
		box-shadow: 0 0 0 2px var(--texto);
	}
	.cor:focus-visible {
		outline: var(--traco-foco) solid var(--foco);
		outline-offset: -2px;
	}
</style>
