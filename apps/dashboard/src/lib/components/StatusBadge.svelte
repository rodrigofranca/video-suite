<script lang="ts">
	let { status }: { status: string } = $props();

	// The design system's Selo (src/lib/ds): the state gives the color, the word says it.
	const tones: Record<string, string> = {
		ready: 'ok',
		done: 'ok',
		processing: 'atencao',
		running: 'atencao',
		uploading: 'atencao',
		failed: 'erro'
	};
</script>

<span class="selo {tones[status] ?? 'aberto'}" data-testid="status">{status}</span>

<style>
	.selo {
		text-transform: capitalize;
	}
</style>
