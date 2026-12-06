<script lang="ts">
	import { formatClockTenths, formatSeconds } from '$lib/format';
	import { quoteProblem } from '$lib/quote';

	// The bar at the foot of the transcript while a quote is marked
	// (docs/adr/0039, 0042): what to tap next, then the quote's range and the
	// way to hear it and to make the clip. The clip is named after the quote;
	// the name can be changed later, with the clip.
	let {
		range,
		done,
		units,
		busy = false,
		onpreview,
		oncreate,
		oncancel
	}: {
		/** The range of what is marked, or null before the first tap. */
		range: { start: number; end: number } | null;
		/** The last word was tapped too. */
		done: boolean;
		/** What is tapped: words, or whole sentences in a transcript without word timings. */
		units: 'words' | 'sentences';
		/** Another step of the video is pending or running: the clip must wait. */
		busy?: boolean;
		onpreview?: (start: number, end: number) => void;
		oncreate: () => Promise<void>;
		oncancel: () => void;
	} = $props();

	let saving = $state(false);
	let error = $state('');

	let problem = $derived(range && done ? quoteProblem(range.start, range.end) : '');
	let hint = $derived(
		!range
			? units === 'words'
				? 'Toque na primeira palavra da citação.'
				: 'Esta transcrição não tem o tempo de cada palavra: toque na primeira frase da citação.'
			: !done
				? units === 'words'
					? 'Agora toque na última palavra.'
					: 'Agora toque na última frase.'
				: ''
	);

	async function create() {
		saving = true;
		error = '';
		try {
			await oncreate();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			saving = false;
		}
	}
</script>

<div class="cartao destaque citacao" data-testid="quote-bar">
	<div class="sobre">
		<strong>{range && done ? 'Citação marcada' : 'Marcando a citação'}</strong>
		{#if range}
			<span class="tempo" data-testid="quote-range"
				>{formatClockTenths(range.start)}–{formatClockTenths(range.end)} · {formatSeconds(range.end - range.start)}</span
			>
		{/if}
		{#if hint}<p data-testid="pick-hint">{hint}</p>{/if}
		{#if problem}<p class="problema" data-testid="quote-problem">{problem}</p>{/if}
		{#if busy && range && done && !problem}<p>Espere o processamento do vídeo terminar para criar o corte.</p>{/if}
		{#if error}<p class="problema" role="alert">{error}</p>{/if}
	</div>
	<div class="acoes">
		<button class="botao secundario icone" aria-label="Parar de marcar" onclick={oncancel} data-testid="quote-cancel">
			<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
				<path d="M6 6l12 12M18 6L6 18" />
			</svg>
		</button>
		{#if range}
			<button class="botao secundario" onclick={() => onpreview?.(range.start, range.end)} data-testid="quote-preview"
				>Ouvir</button
			>
			<button class="botao" disabled={!done || !!problem || busy || saving} onclick={create} data-testid="quote-create">
				{saving ? 'Criando…' : 'Criar corte →'}
			</button>
		{/if}
	</div>
</div>

<style>
	.citacao {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--espaco-2) var(--espaco-3);
		padding: var(--espaco-3);
	}
	.sobre {
		flex: 1 1 200px;
		display: grid;
		gap: 2px;
		min-width: 0;
		line-height: 1.3;
	}
	.sobre p {
		font-size: 14px;
		line-height: 1.4;
	}
	.sobre .problema {
		color: var(--erro);
	}
</style>
