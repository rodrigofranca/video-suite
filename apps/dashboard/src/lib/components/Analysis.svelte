<script lang="ts">
	import type { Analysis } from '$lib/api';
	import { formatClock, isoDuration, languageName } from '$lib/format';

	// What a language model wrote from the transcript (docs/adr/0017): the
	// summary, set for reading, the tags, and the chapters, each playing from
	// where it starts.
	let {
		analysis,
		currentTime = 0,
		onseek
	}: {
		analysis: Analysis;
		currentTime?: number;
		onseek?: (seconds: number) => void;
	} = $props();

	// The chapter being played: the last one that started before currentTime.
	let active = $derived(analysis.chapters.findLastIndex((c) => currentTime >= c.start));
</script>

<div class="resumo" data-testid="analysis">
	<div class="leitura"><p>{analysis.summary}</p></div>
	{#if analysis.tags.length > 0}
		<ul class="assuntos" aria-label="Assuntos">
			{#each analysis.tags as tag (tag)}
				<li class="chip">{tag}</li>
			{/each}
		</ul>
	{/if}
	{#if analysis.chapters.length > 0}
		<h2>Capítulos</h2>
		<ol class="falas menor linhas ao-lado">
			{#each analysis.chapters as chapter, i (i)}
				<li>
					<button aria-current={i === active ? 'true' : undefined} onclick={() => onseek?.(chapter.start)}>
						<time class="tempo" datetime={isoDuration(chapter.start)}>{formatClock(chapter.start)}</time>{chapter.title}
					</button>
				</li>
			{/each}
		</ol>
	{/if}
	<p class="legenda">Escrito por {analysis.model}, da transcrição em {languageName(analysis.language)}.</p>
</div>

<style>
	.resumo {
		display: grid;
		gap: var(--espaco-4);
		padding: var(--espaco-4) 0 var(--espaco-5);
	}
	.leitura,
	.assuntos,
	h2,
	.legenda {
		margin: 0;
		padding-inline: var(--espaco-4);
	}
	.assuntos {
		display: flex;
		flex-wrap: wrap;
		gap: var(--espaco-2);
		list-style: none;
	}
	h2 {
		margin-bottom: calc(-1 * var(--espaco-2));
	}
	.falas {
		border-block: var(--traco) solid var(--borda);
	}
</style>
