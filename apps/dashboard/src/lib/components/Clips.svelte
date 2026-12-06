<script lang="ts">
	import { clipFileUrl, type Clip } from '$lib/api';
	import { clipState, groupClips, rowAction, stateInLine } from '$lib/clips';
	import type { ExportChoices } from '$lib/export-choices.svelte';
	import { formatClock, formatLength, isoDuration } from '$lib/format';
	import ClipBar from './ClipBar.svelte';
	import ClipEditor from './ClipEditor.svelte';
	import ExportDrawer from './ExportDrawer.svelte';
	import type { ClipActions, ClipContext } from './clip-types';

	// The clips of a video as a list to choose from (docs/adr/0042): the ones
	// made from a quote, in the order of the video, then the suggested ones,
	// best first (docs/adr/0020, 0039). The chosen clip has a bar at the foot,
	// with what can be done to it; exporting and editing open a drawer.
	// On a wide screen the list is a table, a column for each thing a line
	// says, and each row offers its next step (docs/adr/0043).
	let {
		clips,
		chosen = $bindable(''),
		context,
		choices,
		actions,
		suggestNote = '',
		table = false
	}: {
		clips: Clip[];
		/** The id of the chosen clip, or ''. */
		chosen?: string;
		context: ClipContext;
		/** How a clip is exported: one set of choices for all the clips. */
		choices: ExportChoices;
		actions: ClipActions;
		/** What to say where the suggestions go, while there is none. */
		suggestNote?: string;
		/** The clips as a table, where there is room for one. */
		table?: boolean;
	} = $props();

	let groups = $derived(groupClips(clips));
	let clip = $derived(clips.find((c) => c.id === chosen));
	let drawer = $state<'export' | 'edit' | ''>('');

	// A chosen clip that went away (deleted, or replaced by new suggestions) takes its drawer with it.
	$effect(() => {
		if (!clip) drawer = '';
	});

	function choose(c: Clip) {
		chosen = c.id;
		actions.onshow?.(c.start);
	}

	// A clip chosen from elsewhere (one just made from a quote) is brought into view.
	let list = $state<HTMLElement>();
	$effect(() => {
		if (chosen) list?.querySelector(`#clip-${CSS.escape(chosen)}`)?.scrollIntoView({ block: 'nearest' });
	});
</script>

{#snippet tableRows(group: Clip[])}
	{#each group as c (c.id)}
		{@const exports = clipState(c)}
		{@const line = stateInLine(exports)}
		{@const next = rowAction(exports)}
		<!-- The row is chosen with the button in its title; a click anywhere on it does the same. -->
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
		<tr id="clip-{c.id}" class:atual={c.id === chosen} data-origin={c.origin} data-testid="clip" onclick={() => choose(c)}>
			<th scope="row">
				<button aria-current={c.id === chosen ? 'true' : undefined}>
					{c.title}{#if c.editedAt && c.origin !== 'quote'}{' '}<span class="legenda">editado</span>{/if}
				</button>
			</th>
			<td><time class="tempo" datetime={isoDuration(c.start)}>{formatClock(c.start)}</time></td>
			<td class="num">{formatLength(c.duration)}</td>
			<td class="num">{c.score ?? ''}</td>
			<td>{#if line.text}<span class="estado {line.tone}">{line.text}</span>{/if}</td>
			<td class="num">
				{#if next.kind === 'download'}
					<a class="botao discreto" href={clipFileUrl(c.id, next.format)} data-testid="row-download">Baixar</a>
				{:else if next.kind !== 'none' && actions.onexport}
					<button
						class="botao discreto"
						onclick={(e) => {
							e.stopPropagation();
							choose(c);
							drawer = 'export';
						}}
						data-testid={next.kind === 'files' ? 'row-files' : 'row-export'}>{next.label}</button
					>
				{/if}
			</td>
		</tr>
	{/each}
{/snippet}

{#snippet rows(group: Clip[])}
	<ol class="lista">
		{#each group as c (c.id)}
			{@const line = stateInLine(clipState(c))}
			<li id="clip-{c.id}" data-origin={c.origin} data-testid="clip">
				<button aria-current={c.id === chosen ? 'true' : undefined} onclick={() => choose(c)}>
					<span class="titulo">{c.title}</span>
					<span class="meta">
						<time class="tempo" datetime={isoDuration(c.start)}>{formatClock(c.start)}–{formatClock(c.end)}</time>
						<span>{formatLength(c.duration)}{c.score !== null ? ` · nota ${c.score}` : ''}{c.editedAt && c.origin !== 'quote' ? ' · editado' : ''}</span>
						{#if line.text}<span class="estado {line.tone}">{line.text}</span>{/if}
					</span>
				</button>
			</li>
		{/each}
	</ol>
{/snippet}

<div class="cortes" data-testid="clips">
	<div class="rolar" bind:this={list}>
		{#if table}
			<table class="escolher">
				<thead>
					<tr>
						<th scope="col">Corte</th>
						<th scope="col">Início</th>
						<th scope="col" class="num">Duração</th>
						<th scope="col" class="num">Nota</th>
						<th scope="col">Estado</th>
						<th scope="col"><span class="so-leitor">Ação</span></th>
					</tr>
				</thead>
				{#if groups.quotes.length > 0}
					<tbody>
						<tr>
							<th colspan="6" scope="rowgroup">Suas citações · {groups.quotes.length} <span class="legenda">na ordem do vídeo</span></th>
						</tr>
						{@render tableRows(groups.quotes)}
					</tbody>
				{/if}
				<tbody>
					<tr>
						<th colspan="6" scope="rowgroup"
							>Sugestões da IA{groups.suggested.length > 0 ? ` · ${groups.suggested.length}` : ''}
							{#if groups.suggested.length > 0}<span class="legenda">maior nota primeiro</span>{/if}</th
						>
					</tr>
					{@render tableRows(groups.suggested)}
				</tbody>
			</table>
		{:else}
			{#if groups.quotes.length > 0}
				<div class="grupo">
					<h3 class="olho">Suas citações · {groups.quotes.length}</h3>
					<span class="legenda">na ordem do vídeo</span>
				</div>
				{@render rows(groups.quotes)}
			{/if}
			<div class="grupo">
				<h3 class="olho">Sugestões da IA{groups.suggested.length > 0 ? ` · ${groups.suggested.length}` : ''}</h3>
				{#if groups.suggested.length > 0}<span class="legenda">maior nota primeiro</span>{/if}
			</div>
			{#if groups.suggested.length > 0}
				{@render rows(groups.suggested)}
			{/if}
		{/if}
		{#if groups.suggested.length === 0}
			<p class="nota" data-testid="suggest-note">{suggestNote}</p>
		{/if}
		{#if context.hasSubtitles && !context.wordTimings}
			<p class="nota">
				A legenda que acompanha cada palavra pede uma transcrição nova: rode a etapa Transcrição de novo, em Detalhes.
			</p>
		{/if}
	</div>
	{#if clip}
		<div class="pe">
			<ClipBar
				{clip}
				onpreview={() => actions.onpreview?.(clip.start, clip.end)}
				onexport={actions.onexport && (() => (drawer = 'export'))}
				onedit={actions.onedit && (() => (drawer = 'edit'))}
			/>
		</div>
	{:else if clips.length > 0}
		<p class="pe dica">Escolha um corte para ver, editar ou exportar.</p>
	{/if}
</div>

{#if clip && drawer === 'export' && actions.onexport}
	<ExportDrawer {clip} {context} {choices} onexport={actions.onexport} onclose={() => (drawer = '')} />
{:else if clip && drawer === 'edit' && actions.onedit}
	<ClipEditor
		{clip}
		segments={context.segments}
		duration={context.duration}
		busy={context.busy}
		onpreview={actions.onpreview}
		onsave={actions.onedit}
		ondelete={actions.ondelete}
		onclose={() => (drawer = '')}
	/>
{/if}

<style>
	.cortes {
		display: flex;
		flex-direction: column;
		height: 100%;
		min-height: 0;
	}
	.rolar {
		flex: 1 1 0;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
	}
	/* The table's head stays while its rows scroll; the line under it is drawn,
	   since a border does not follow a cell that sticks. */
	thead th {
		position: sticky;
		top: 0;
		z-index: 1;
		background: var(--superficie);
		border-bottom: 0;
		box-shadow: inset 0 calc(-1 * var(--traco)) 0 var(--borda);
	}
	table .botao {
		min-height: var(--alvo);
	}
	table + .nota {
		padding-top: var(--espaco-2);
	}
	.nota {
		margin: 0;
		padding: var(--espaco-1) var(--espaco-4) var(--espaco-4);
		font-size: 14px;
		line-height: 1.5;
		color: var(--esmaecido);
	}
	.pe {
		flex: none;
		margin: 0;
		padding: var(--espaco-2) var(--espaco-3);
		border-top: var(--traco) solid var(--borda);
	}
	.dica {
		padding-block: var(--espaco-3);
		font-size: 14px;
		line-height: 1.4;
		text-align: center;
		color: var(--esmaecido);
	}
</style>
