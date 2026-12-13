<script lang="ts">
	// A rating of 1 to 5 stars: a tap on the stars given takes them back.
	let { value, onrate, labelledby }: { value: number; onrate: (stars: number) => void; labelledby?: string } = $props();
	const NAMES = ['', 'Ruim', 'Fraco', 'Bom', 'Muito bom', 'Excelente'];
</script>

<span class="estrelas" role="group" aria-labelledby={labelledby} data-testid="stars">
	{#each [1, 2, 3, 4, 5] as n (n)}
		<button
			class:cheia={n <= value}
			aria-pressed={n === value}
			aria-label="{n} {n === 1 ? 'estrela' : 'estrelas'}: {NAMES[n]}"
			onclick={() => onrate(n)}
		>★</button>
	{/each}
</span>

<style>
	.estrelas {
		display: inline-flex;
		gap: 2px;
	}
	button {
		width: 36px;
		height: 36px;
		padding: 0;
		font-size: 24px;
		line-height: 1;
		color: var(--borda-controle);
		background: none;
		border: 0;
		border-radius: var(--raio-pilula);
		cursor: pointer;
	}
	button.cheia {
		color: var(--laranja);
	}
	button:hover {
		background: var(--chip);
	}
	button:focus-visible {
		outline: var(--traco-foco) solid var(--foco);
		outline-offset: 2px;
	}
</style>
