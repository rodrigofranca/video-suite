/**
 * What a page puts in the top band on a phone, in place of the brand
 * (docs/adr/0042): its title, a line of detail and the way back. The frame
 * (routes/+layout.svelte) shows it; on a wide screen the top keeps the brand
 * and the places, and the page shows its own title.
 */
export interface PageTop {
	title: string;
	detail?: string;
	/** Where the arrow goes, and what it says to a screen reader. */
	back: { href: string; label: string };
}

let current = $state.raw<PageTop | null>(null);

export const pageTop = {
	get current() {
		return current;
	}
};

/** Call while a page starts: the top shows what `top` returns, until the page goes. */
export function usePageTop(top: () => PageTop | null) {
	$effect(() => {
		const mine = top();
		current = mine;
		return () => {
			// The next page may have put its own there already.
			if (current === mine) current = null;
		};
	});
}
