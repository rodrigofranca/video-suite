<script lang="ts">
	// A row of titles that scrolls sideways on a phone and wraps into a grid
	// on a wide screen.
	import type { Title } from '$lib/api';
	import TitleCard from './TitleCard.svelte';

	let { titles, grid = false }: { titles: Title[]; grid?: boolean } = $props();
</script>

<ul class="fileira" class:grade={grid}>
	{#each titles as title (title.id)}
		<li><TitleCard {title} /></li>
	{/each}
</ul>

<style>
	.fileira {
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: minmax(140px, 42%);
		gap: var(--espaco-4);
		margin: 0 calc(-1 * var(--espaco-4));
		padding: 0 var(--espaco-4) var(--espaco-2);
		overflow-x: auto;
		scroll-snap-type: x mandatory;
		scroll-padding-inline: var(--espaco-4);
		list-style: none;
		scrollbar-width: none;
	}
	.fileira li {
		scroll-snap-align: start;
		min-width: 0;
	}
	.grade {
		grid-auto-flow: row;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin: 0;
		padding: 0;
		overflow: visible;
	}
	@media (min-width: 640px) {
		.fileira {
			grid-auto-columns: minmax(160px, 28%);
		}
		.grade {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	@media (min-width: 901px) {
		.fileira {
			grid-auto-flow: row;
			grid-template-columns: repeat(5, minmax(0, 1fr));
			margin: 0;
			padding: 0;
			overflow: visible;
		}
	}
</style>
