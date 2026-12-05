<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Job } from '$lib/api';

	// A view of the video page that shows what a step made: the content once
	// there is some, else what the step is doing, with the way to the steps.
	let {
		job,
		ready,
		empty = false,
		failed,
		emptyText,
		runningText,
		runningId,
		waiting,
		ondetails,
		children
	}: {
		/** The step; before it exists the view waits. */
		job?: Job;
		/** There is something to show. */
		ready: boolean;
		/** The step finished with nothing to show. */
		empty?: boolean;
		failed: string;
		emptyText: string;
		runningText: string;
		/** data-testid of the running message. */
		runningId: string;
		/** Before the step runs. */
		waiting: string;
		/** Opens the steps, offered when this one failed. */
		ondetails?: () => void;
		children: Snippet;
	} = $props();
</script>

{#if ready}
	{@render children()}
{:else}
	<div class="nota">
		{#if job?.status === 'failed'}
			<p><strong class="estado erro">✗ Falhou.</strong> {failed}</p>
			{#if ondetails}<button class="botao secundario" onclick={ondetails}>Ver em Detalhes</button>{/if}
		{:else if job?.status === 'done' && empty}
			<p>{emptyText}</p>
		{:else if job?.status === 'running'}
			<p data-testid={runningId} role="status">{runningText}</p>
		{:else}
			<p>{waiting}</p>
		{/if}
	</div>
{/if}

<style>
	.nota {
		display: grid;
		justify-items: start;
		gap: var(--espaco-3);
		padding: var(--espaco-5) var(--espaco-4);
		color: var(--esmaecido);
	}
	p {
		margin: 0;
		max-width: var(--largura-texto-longo);
	}
</style>
