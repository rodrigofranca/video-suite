<script lang="ts">
	// The few icons of the app, drawn in the text's color.
	type Name = 'play' | 'pause' | 'back' | 'forward' | 'previous' | 'next' | 'search' | 'close' | 'text' | 'chapters';
	let { name, size = 24 }: { name: Name; size?: number } = $props();
</script>

<svg aria-hidden="true" width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
	{#if name === 'play'}
		<path d="M7 4.5v15l12.5-7.5z" fill="currentColor" stroke="none" />
	{:else if name === 'pause'}
		<rect x="6" y="4.5" width="4" height="15" rx="1" fill="currentColor" stroke="none" />
		<rect x="14" y="4.5" width="4" height="15" rx="1" fill="currentColor" stroke="none" />
	{:else if name === 'back'}
		<path d="M4 12a8 8 0 1 0 2.4-5.7" />
		<path d="M4 4v4h4" />
		<text x="12" y="15.5" font-size="7.5" font-weight="700" text-anchor="middle" fill="currentColor" stroke="none">15</text>
	{:else if name === 'forward'}
		<path d="M20 12a8 8 0 1 1-2.4-5.7" />
		<path d="M20 4v4h-4" />
		<text x="12" y="15.5" font-size="7.5" font-weight="700" text-anchor="middle" fill="currentColor" stroke="none">30</text>
	{:else if name === 'previous'}
		<path d="M6 5v14" />
		<path d="M19 5.5v13L9 12z" fill="currentColor" stroke="none" />
	{:else if name === 'next'}
		<path d="M18 5v14" />
		<path d="M5 5.5v13L15 12z" fill="currentColor" stroke="none" />
	{:else if name === 'search'}
		<circle cx="11" cy="11" r="6" />
		<path d="M20 20l-4-4" />
	{:else if name === 'close'}
		<path d="M6 6l12 12M18 6L6 18" />
	{:else if name === 'text'}
		<path d="M4 6h16M4 10h16M4 14h10M4 18h7" />
	{:else if name === 'chapters'}
		<path d="M8 6h12M8 12h12M8 18h12" />
		<circle cx="4" cy="6" r="1" fill="currentColor" />
		<circle cx="4" cy="12" r="1" fill="currentColor" />
		<circle cx="4" cy="18" r="1" fill="currentColor" />
	{/if}
</svg>
