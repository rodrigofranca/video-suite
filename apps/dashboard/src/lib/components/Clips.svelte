<script lang="ts">
	import type { Clip } from '$lib/api';
	import { clipState, groupClips, stateInLine } from '$lib/clips';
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
	let {
		clips,
		chosen = $bindable(''),
		context,
		choices,
		actions,
		suggestNote = ''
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
		{:else}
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
		<p class="pe dica">Toque num corte para ver, editar ou exportar.</p>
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
