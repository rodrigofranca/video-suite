<script lang="ts" generics="T extends string">
	// The design system's Abas (src/lib/ds): the views of one subject. The page
	// renders the panels; a panel is `{id}-painel-{tab}` and is labelled by
	// `{id}-aba-{tab}`. The arrows, Home and End move between the tabs.
	let {
		tabs,
		value = $bindable(),
		label,
		id,
		few = false
	}: {
		tabs: { id: T; label: string }[];
		value: T;
		/** What the tabs are of, for a screen reader. */
		label: string;
		/** A prefix for the ids of the tabs and of their panels. */
		id: string;
		/** Two or three tabs with room to spare: each takes the width of its name, from the left. */
		few?: boolean;
	} = $props();

	let list: HTMLElement;

	function key(e: KeyboardEvent) {
		const at = tabs.findIndex((t) => t.id === value);
		const to =
			e.key === 'ArrowRight'
				? (at + 1) % tabs.length
				: e.key === 'ArrowLeft'
					? (at - 1 + tabs.length) % tabs.length
					: e.key === 'Home'
						? 0
						: e.key === 'End'
							? tabs.length - 1
							: -1;
		if (to < 0) return;
		e.preventDefault();
		value = tabs[to].id;
		(list.children[to] as HTMLElement).focus();
	}
</script>

<!-- The keys are handled where the tabs are, as the pattern of tabs asks. -->
<!-- svelte-ignore a11y_interactive_supports_focus -->
<div class="abas" class:muitas={!few} class:justas={few} role="tablist" aria-label={label} bind:this={list} onkeydown={key}>
	{#each tabs as t (t.id)}
		<button
			role="tab"
			id="{id}-aba-{t.id}"
			aria-controls="{id}-painel-{t.id}"
			aria-selected={value === t.id}
			tabindex={value === t.id ? 0 : -1}
			onclick={() => (value = t.id)}
			data-testid="tab-{t.id}">{t.label}</button
		>
	{/each}
</div>
