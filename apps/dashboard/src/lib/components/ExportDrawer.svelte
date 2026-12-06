<script lang="ts">
	import { clipFormats, type Clip } from '$lib/api';
	import { faceStatus, presetExtras } from '$lib/clips';
	import type { ExportChoices } from '$lib/export-choices.svelte';
	import { captionStyleLabel, clipFormatLabel, formatLength } from '$lib/format';
	import CaptionLook from './CaptionLook.svelte';
	import Drawer from './Drawer.svelte';
	import ExportFiles from './ExportFiles.svelte';
	import type { ClipActions, ClipContext } from './clip-types';

	// The drawer that exports the chosen clip (docs/adr/0042): the files it
	// already has, then how the next one is made: a preset, the format, the
	// captions and the jump cuts (docs/adr/0020, 0021, 0030, 0040). The choices
	// are the page's: they stay for the next clip.
	let {
		clip,
		context,
		choices,
		onexport,
		onclose
	}: {
		clip: Clip;
		context: ClipContext;
		choices: ExportChoices;
		onexport: NonNullable<ClipActions['onexport']>;
		onclose: () => void;
	} = $props();

	const id = $props.id();
	let more = $state(false);
	let starting = $state(false);
	let error = $state('');
	let extras = $derived(choices.preset ? presetExtras(choices.preset, context.vignettes, context.watermarks) : '');
	let style = $derived(choices.captions === 'off' ? '' : captionStyleLabel(choices.captions).toLowerCase());

	async function start() {
		starting = true;
		error = '';
		try {
			const r = choices.request();
			await onexport(clip.id, choices.format, r.captions, r.style, r.options);
			onclose();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			starting = false;
		}
	}
</script>

<Drawer title="Exportar corte" {onclose}>
	<p class="legenda corte">{clip.title} · {formatLength(clip.duration)}</p>

	<ExportFiles {clip} translating={context.translating} />

	{#if context.presets.length > 0}
		<label class="campo">
			Preset
			<select value={choices.presetId} onchange={(e) => choices.applyPreset(e.currentTarget.value)} data-testid="preset">
				<option value="">Nenhum</option>
				{#each context.presets as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
			</select>
			{#if extras}<small data-testid="preset-vignettes">Com ele: {extras}.</small>{/if}
		</label>
	{/if}

	<div class="campo">
		<span id="{id}-formato">Formato</span>
		<div class="escolha" role="group" aria-labelledby="{id}-formato" data-testid="formats">
			{#each clipFormats as f (f)}
				<button aria-pressed={choices.format === f} onclick={() => (choices.format = f)} data-testid="format-{f}"
					>{clipFormatLabel(f)}</button
				>
			{/each}
		</div>
		{#if choices.format === 'vertical-face'}
			<small data-testid="face-status">{faceStatus(clip, context.tracking)}</small>
		{/if}
	</div>

	<div class="marcas">
		<label class="marcar">
			<input type="checkbox" bind:checked={choices.captionsOn} disabled={!choices.canCaption} data-testid="captions" />
			Legenda{style ? `: ${style}` : ''}
		</label>
		{#if !choices.canCaption}
			<p class="legenda">O vídeo ainda não tem transcrição para a legenda.</p>
		{/if}
		<label class="marcar">
			<input type="checkbox" bind:checked={choices.jumpCuts} disabled={!choices.canJumpCut} data-testid="jump-cuts" />
			Cortes secos: tirar as pausas
		</label>
		{#if !choices.canJumpCut}
			<p class="legenda">Os cortes secos pedem o tempo de cada palavra: rode a etapa Transcrição de novo, em Detalhes.</p>
		{/if}
	</div>

	{#if choices.captionsOn}
		<div class="mais">
			<button class="botao discreto" aria-expanded={more} onclick={() => (more = !more)} data-testid="caption-more"
				>{more ? 'Menos opções de legenda' : 'Mais opções de legenda'}</button
			>
			{#if more}
				<CaptionLook {choices} transcriptLanguage={context.transcriptLanguage} translations={context.translations} />
			{/if}
		</div>
	{/if}

	{#if context.busy}
		<p class="legenda" data-testid="export-wait">Espere o processamento do vídeo terminar para exportar.</p>
	{/if}
	{#if error}<p class="legenda erro" role="alert">{error}</p>{/if}
	<button class="botao largo" disabled={context.busy || starting} onclick={start} data-testid="export">
		{starting ? 'Começando…' : `Exportar ${clipFormatLabel(choices.format)} →`}
	</button>
</Drawer>

<style>
	/* The clip's name, in two lines at most. */
	.corte {
		display: -webkit-box;
		margin: calc(-1 * var(--espaco-3)) 0 0;
		overflow: hidden;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
	}
	.marcas,
	.mais {
		display: grid;
		justify-items: start;
	}
	.mais {
		gap: var(--espaco-3);
		margin-top: calc(-1 * var(--espaco-3));
	}
	.mais > :global(.opcoes) {
		justify-self: stretch;
	}
	p {
		margin: 0;
	}
	.erro {
		color: var(--erro);
	}
</style>
