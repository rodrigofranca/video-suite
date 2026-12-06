<script lang="ts">
	import { clipFileUrl, type Clip } from '$lib/api';
	import { clipState, stateInBar } from '$lib/clips';
	import { formatClock, formatLength } from '$lib/format';

	// The bar of the chosen clip, at the foot of the list (docs/adr/0042): what
	// it is, how its exports stand, and what can be done to it. One button is
	// the main one: export, until there is a file; then download.
	let {
		clip,
		onpreview,
		onexport,
		onedit
	}: {
		clip: Clip;
		onpreview: () => void;
		/** Opens the export drawer; left out where exporting is not offered. */
		onexport?: () => void;
		/** Opens the editing drawer; left out where editing is not offered. */
		onedit?: () => void;
	} = $props();

	let exports = $derived(clipState(clip));
	let bar = $derived(stateInBar(exports));
	let files = $derived(clip.exports.filter((e) => e.ready));
	let outdated = $derived(files.length > 0 && files.every((e) => e.outdated));
</script>

<div class="cartao destaque barra" data-testid="clip-bar">
	<div class="cabeca">
		<div class="sobre">
			<strong data-testid="clip-bar-title">{clip.title}</strong>
			<span class="info">
				<span class="tempo">{formatClock(clip.start)}–{formatClock(clip.end)} · {formatLength(clip.duration)}</span>
				{#if bar.text}<span class="estado {bar.tone}" data-testid="clip-bar-state">{bar.text}</span>{/if}
			</span>
		</div>
		<button class="botao secundario icone" aria-label="Ver o corte" onclick={onpreview} data-testid="clip-preview">
			<svg aria-hidden="true" viewBox="0 0 24 24" fill="currentColor"><path d="M8 5v14l11-7z" /></svg>
		</button>
	</div>
	<div class="acoes">
		{#if onedit}
			<button class="botao secundario" onclick={onedit} data-testid="edit-clip">Editar</button>
		{/if}
		{#if onexport}
			{#if exports.kind === 'exporting'}
				<button class="botao" disabled data-testid="clip-exporting"
					>Exportando…{exports.export.progress > 0 ? ` ${exports.export.progress}%` : ''}</button
				>
			{:else if files.length === 0}
				<button class="botao" onclick={onexport} data-testid="export-clip">Exportar →</button>
			{:else}
				<button class="botao" class:secundario={!outdated} onclick={onexport} data-testid="export-clip"
					>{outdated ? 'Exportar de novo' : 'Exportar'}</button
				>
			{/if}
		{/if}
		{#if files.length === 1}
			<a class="botao" class:secundario={outdated} href={clipFileUrl(clip.id, files[0].format)} data-testid="download">Baixar</a>
		{:else if files.length > 1}
			<button class="botao" class:secundario={outdated || !onexport} onclick={onexport} data-testid="downloads"
				>Baixar · {files.length}</button
			>
		{/if}
	</div>
</div>

<style>
	/* What the clip is and the button that plays it; under them, what can be
	   done, in one line: the buttons share it. */
	.barra {
		display: grid;
		gap: var(--espaco-2);
		padding: var(--espaco-2) var(--espaco-3) var(--espaco-3);
	}
	.cabeca {
		display: flex;
		align-items: center;
		gap: var(--espaco-3);
	}
	.sobre {
		flex: 1 1 0;
		display: grid;
		gap: 2px;
		min-width: 0;
		line-height: 1.3;
	}
	.sobre strong {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.info {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0 var(--espaco-2);
		font-size: 13px;
		line-height: 1.4;
	}
	.acoes .botao {
		flex: 1 1 auto;
		padding-inline: var(--espaco-3);
	}
	/* Beside the video, on a wide screen (docs/adr/0043), the bar is one line. */
	@media (min-width: 1200px) {
		.barra {
			grid-template-columns: minmax(0, 1fr) auto;
			align-items: center;
			padding: var(--espaco-2) var(--espaco-3);
		}
		.acoes {
			flex-wrap: nowrap;
		}
		.acoes .botao {
			flex: none;
		}
	}
</style>
