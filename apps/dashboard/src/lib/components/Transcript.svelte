<script lang="ts">
	import type { Transcript } from '$lib/api';
	import { formatClock, isoDuration } from '$lib/format';
	import { findParts, pickUnit, quoteRange, quoteText, quoteTitle, units, unitsBySegment, type Pick } from '$lib/quote';
	import { segmentAt } from '$lib/search';
	import QuoteBar from './QuoteBar.svelte';
	import type { QuoteActions } from './clip-types';

	// The transcript, set for reading (docs/adr/0042): each line plays from
	// there; text can be found in it; and a quote can be marked, word by word,
	// to make a clip (docs/adr/0039). The lines scroll between the field that
	// finds and the foot, where marking starts and the marked quote shows.

	let {
		transcript,
		currentTime = 0,
		focus = null,
		onseek,
		quote
	}: {
		transcript: Transcript;
		currentTime?: number;
		/** A time to scroll the transcript to, such as a moment found by a search. */
		focus?: number | null;
		onseek?: (seconds: number) => void;
		/** Offers marking a quote to make a clip; left out where it is not offered. */
		quote?: QuoteActions;
	} = $props();

	const id = $props.id();
	let active = $derived(segmentAt(transcript.segments, currentTime));

	// Finding text in the transcript, without minding accents or case.
	let findText = $state('');
	let parts = $derived(transcript.segments.map((s) => findParts(s.text, findText)));
	let found = $derived(parts.flatMap((p, i) => (p ? [i] : [])));
	let at = $state(0);

	// Marking a quote: the words (or the sentences, without word timings).
	let picking = $state(false);
	let pick = $state<Pick | null>(null);
	let list = $derived(units(transcript.segments, transcript.words));
	let bySegment = $derived(unitsBySegment(transcript.segments, list));
	let range = $derived(pick ? quoteRange(list, pick.from, pick.to, quote?.duration ?? 0) : null);
	const inPick = (u: number) => pick !== null && u >= pick.from && u <= pick.to;

	// Scroll the list, not the page, so a line shows a third of the way down.
	let ol = $state<HTMLOListElement>();
	function scrollTo(segment: number) {
		const item = ol?.children[segment] as HTMLElement | undefined;
		if (ol && item) ol.scrollTop = item.offsetTop - ol.clientHeight / 3;
	}
	$effect(() => {
		if (!ol || focus === null) return;
		const t = focus;
		scrollTo(transcript.segments.findIndex((s) => s.end > t));
	});
	$effect(() => {
		// A new search goes to its first match.
		findText;
		at = 0;
	});
	$effect(() => {
		if (found.length > 0) scrollTo(found[Math.min(at, found.length - 1)]);
	});

	function step(by: number) {
		if (found.length > 0) at = (at + by + found.length) % found.length;
	}

	function togglePick() {
		picking = !picking;
		pick = null;
	}

	async function create() {
		if (!quote || !pick || !range) return;
		await quote.oncreate(range.start, range.end, quoteTitle(quoteText(list, pick.from, pick.to)));
		picking = false;
		pick = null;
	}
</script>

<div class="transcricao" data-testid="transcript">
	{#if transcript.segments.length === 0}
		<p class="vazio">Nenhuma fala encontrada.</p>
	{:else}
		<div class="achar">
			<label class="so-leitor" for="{id}-achar">Achar na transcrição</label>
			<input
				class="entrada"
				id="{id}-achar"
				type="search"
				bind:value={findText}
				placeholder="Achar na transcrição"
				enterkeyhint="search"
				onkeydown={(e) => e.key === 'Enter' && step(e.shiftKey ? -1 : 1)}
				data-testid="transcript-find"
			/>
			{#if findText.trim()}
				<span class="legenda" role="status" data-testid="find-count"
					>{found.length ? `${Math.min(at, found.length - 1) + 1} de ${found.length}` : 'Nada encontrado'}</span
				>
				{#if found.length > 1}
					<button class="botao secundario icone" aria-label="Anterior" onclick={() => step(-1)} data-testid="find-previous">
						<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
							<path d="M6 15l6-6 6 6" />
						</svg>
					</button>
					<button class="botao secundario icone" aria-label="Próximo" onclick={() => step(1)} data-testid="find-next">
						<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
							<path d="M6 9l6 6 6-6" />
						</svg>
					</button>
				{/if}
			{/if}
		</div>
		<ol class="falas" class:marcando={picking} bind:this={ol}>
			{#each transcript.segments as seg, i (i)}
				<li class:achada={parts[i] !== null}>
					{#if picking}
						<div>
							<time class="tempo" datetime={isoDuration(seg.start)}>{formatClock(seg.start)}</time>
							{#each bySegment[i] as u (u)}<button
									class="palavra"
									aria-pressed={inPick(u)}
									onclick={() => (pick = pickUnit(pick, u))}
									data-testid="word">{list[u].text}</button
								>{' '}{/each}
						</div>
					{:else}
						<button aria-current={i === active ? 'true' : undefined} onclick={() => onseek?.(seg.start)}>
							<time class="tempo" datetime={isoDuration(seg.start)}>{formatClock(seg.start)}</time>
							{#if parts[i]}{#each parts[i]! as p, k (k)}{#if p.match}<mark>{p.text}</mark>{:else}{p.text}{/if}{/each}{:else}{seg.text}{/if}
						</button>
					{/if}
				</li>
			{/each}
		</ol>
		{#if quote}
			<div class="pe">
				{#if picking}
					<QuoteBar
						{range}
						done={pick?.done ?? false}
						units={transcript.words.length > 0 ? 'words' : 'sentences'}
						busy={quote.busy}
						onpreview={quote.onpreview}
						oncreate={create}
						oncancel={togglePick}
					/>
				{:else}
					<button class="botao secundario largo" onclick={togglePick} data-testid="clip-quote">Marcar citação</button>
				{/if}
			</div>
		{/if}
	{/if}
</div>

<style>
	.transcricao {
		display: flex;
		flex-direction: column;
		height: 100%;
		min-height: 0;
	}
	.vazio {
		margin: 0;
		padding: var(--espaco-5) var(--espaco-4);
	}
	.achar {
		flex: none;
		display: flex;
		align-items: center;
		gap: var(--espaco-2);
		padding: var(--espaco-3) var(--espaco-4) var(--espaco-2);
	}
	.achar .entrada {
		flex: 1 1 0;
	}
	.achar .legenda {
		white-space: nowrap;
	}
	/* The lines scroll here; a line's place is measured from the list. */
	.falas {
		position: relative;
		flex: 1 1 0;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
	}
	/* While a quote is marked the words are what is tapped: the lines where
	   the text was found keep a mark at their side. */
	.marcando .achada {
		box-shadow: inset var(--traco-aba) 0 0 var(--grifo);
	}
	.pe {
		flex: none;
		padding: var(--espaco-2) var(--espaco-3);
		border-top: var(--traco) solid var(--borda);
	}
</style>
