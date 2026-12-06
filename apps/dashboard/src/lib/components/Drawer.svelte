<script lang="ts">
	import type { Snippet } from 'svelte';

	// The design system's Gaveta (src/lib/ds): the panel that comes up from the
	// foot of the screen for a short task, over the veil; in the middle on a wide
	// screen. It is a modal dialog: the browser keeps the focus in it, gives it
	// back to where it was, and closes it on Esc. A tap on the veil closes it too.
	let {
		title,
		onclose,
		children
	}: {
		title: string;
		onclose: () => void;
		children: Snippet;
	} = $props();

	const id = $props.id();
	let dialog: HTMLDialogElement;

	$effect(() => {
		dialog.showModal();
		return () => dialog.close();
	});
</script>

<!-- The dialog is the veil; a tap on it, outside the panel, closes. Esc is the dialog's own. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
	class="veu"
	aria-labelledby="{id}-titulo"
	bind:this={dialog}
	{onclose}
	onclick={(e) => e.target === dialog && onclose()}
	data-testid="drawer"
>
	<section class="gaveta">
		<header>
			<h2 id="{id}-titulo">{title}</h2>
			<button class="botao secundario icone" aria-label="Fechar" onclick={onclose} data-testid="drawer-close">
				<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
					<path d="M6 6l12 12M18 6L6 18" />
				</svg>
			</button>
		</header>
		{@render children()}
	</section>
</dialog>

<style>
	/* The dialog fills the screen as the veil does; the browser's own frame,
	   margins and backdrop go. */
	dialog {
		width: 100%;
		height: 100%;
		max-width: none;
		max-height: none;
		margin: 0;
		border: 0;
		color: inherit;
		overscroll-behavior: contain;
	}
	dialog::backdrop {
		background: none;
	}
	.gaveta {
		overscroll-behavior: contain;
	}
	/* Up to here the panel touches the foot and the sides of the screen. */
	@media (max-width: 720px) {
		dialog {
			padding: 0;
		}
	}
</style>
