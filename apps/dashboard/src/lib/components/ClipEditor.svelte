<script lang="ts">
	import { clipLimits, type Clip, type TranscriptSegment } from '$lib/api';
	import { formatClockTenths, formatSeconds } from '$lib/format';
	import Drawer from './Drawer.svelte';

	// The drawer that edits the chosen clip (docs/adr/0024, 0042): its title,
	// where it starts and ends, moved by a sentence or by a second, and, at
	// the end, the way to delete it (docs/adr/0027).
	let {
		clip,
		segments = [],
		duration = 0,
		busy = false,
		onpreview,
		onsave,
		ondelete,
		onclose
	}: {
		clip: Clip;
		/** Transcript segments: the sentences the start and end can snap to. */
		segments?: TranscriptSegment[];
		/** The video's length in seconds, or 0 when unknown. */
		duration?: number;
		/** Another step of the video is pending or running: saving and deleting must wait. */
		busy?: boolean;
		onpreview?: (start: number, end: number) => void;
		onsave: (clipId: string, changes: { start?: number; end?: number; title?: string }) => Promise<void>;
		/** Left out where deleting is not offered. */
		ondelete?: (clipId: string) => Promise<void>;
		onclose: () => void;
	} = $props();

	// The draft starts from the clip as it is when the drawer opens.
	// svelte-ignore state_referenced_locally
	let start = $state(clip.start);
	// svelte-ignore state_referenced_locally
	let end = $state(clip.end);
	// svelte-ignore state_referenced_locally
	let title = $state(clip.title);
	let saving = $state(false);
	let confirmingDelete = $state(false);
	let deleting = $state(false);
	let error = $state('');

	const round = (t: number) => Math.round(t * 1000) / 1000;
	const limit = $derived(duration > 0 ? duration : Infinity);

	// Sentence boundaries: a start snaps to where a sentence starts, an end to where one ends.
	const starts = $derived([...new Set(segments.map((s) => s.start))].sort((a, b) => a - b));
	const ends = $derived([...new Set(segments.map((s) => s.end))].sort((a, b) => a - b));
	const before = (list: number[], t: number) => list.findLast((x) => x < t - 0.05);
	const after = (list: number[], t: number) => list.find((x) => x > t + 0.05);

	const length = $derived(end - start);
	const problem = $derived(
		start < 0 || end <= start
			? 'O início precisa vir antes do fim.'
			: length < clipLimits.minSeconds
				? `Um corte dura pelo menos ${clipLimits.minSeconds} s.`
				: length > clipLimits.maxSeconds
					? `Um corte dura no máximo ${clipLimits.maxSeconds / 60} minutos.`
					: end > limit + 0.05
						? 'O fim passa do fim do vídeo.'
						: title.trim() === ''
							? 'O título não pode ficar vazio.'
							: ''
	);
	const moved = $derived(start !== clip.start || end !== clip.end);
	const changed = $derived(moved || title.trim() !== clip.title);

	function move(which: 'start' | 'end', to: number | undefined) {
		if (to === undefined) return;
		const t = round(Math.min(Math.max(to, 0), limit));
		if (which === 'start') start = t;
		else end = t;
	}

	async function save() {
		saving = true;
		error = '';
		try {
			const changes: { start?: number; end?: number; title?: string } = {};
			if (start !== clip.start) changes.start = start;
			if (end !== clip.end) changes.end = end;
			if (title.trim() !== clip.title) changes.title = title.trim();
			await onsave(clip.id, changes);
			onclose();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			saving = false;
		}
	}

	async function remove() {
		deleting = true;
		error = '';
		try {
			await ondelete?.(clip.id);
			onclose();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			deleting = false;
		}
	}
</script>

<Drawer title="Editar corte" {onclose}>
	<div class="editor" data-testid="clip-editor">
		<label class="campo">
			Título
			<input bind:value={title} maxlength={clipLimits.maxTitle} data-testid="edit-title" />
		</label>

		{#each [{ name: 'Início', key: 'start', list: starts }, { name: 'Fim', key: 'end', list: ends }] as const as b (b.key)}
			{@const t = b.key === 'start' ? start : end}
			<div class="ponta" role="group" aria-label={b.name} data-testid="edit-{b.key}">
				<p>
					<span>{b.name}</span>
					<output class="tempo" data-testid="edit-{b.key}-time">{formatClockTenths(t)}</output>
				</p>
				<div class="mover">
					<button
						class="botao secundario"
						disabled={before(b.list, t) === undefined}
						onclick={() => move(b.key, before(b.list, t))}
						data-testid="{b.key}-prev">Frase anterior</button
					>
					<button
						class="botao secundario"
						disabled={after(b.list, t) === undefined}
						onclick={() => move(b.key, after(b.list, t))}
						data-testid="{b.key}-next">Próxima frase</button
					>
					<button class="botao secundario" aria-label="Um segundo antes" onclick={() => move(b.key, t - 1)} data-testid="{b.key}-minus"
						>−1 s</button
					>
					<button class="botao secundario" aria-label="Um segundo depois" onclick={() => move(b.key, t + 1)} data-testid="{b.key}-plus"
						>+1 s</button
					>
				</div>
			</div>
		{/each}

		<p class="legenda" data-testid="edit-length">
			{length > 0 ? formatSeconds(length) : ''}{!problem && changed ? ' · ainda não salvo' : ''}
		</p>
		{#if problem}<p class="legenda erro" data-testid="edit-problem">{problem}</p>{/if}
		{#if !problem && moved}
			<p class="legenda">
				Salvar tempos novos procura os rostos de novo neste corte; os arquivos já exportados ficam até você exportar de novo.
			</p>
		{/if}
		{#if busy}<p class="legenda">Espere o processamento do vídeo terminar para salvar.</p>{/if}
		{#if error}<p class="legenda erro" role="alert">{error}</p>{/if}

		<div class="acoes">
			<button class="botao secundario" onclick={() => onpreview?.(start, end)} data-testid="edit-preview">Ouvir</button>
			<button class="botao" onclick={save} disabled={!!problem || !changed || saving || busy} data-testid="edit-save"
				>{saving ? 'Salvando…' : 'Salvar'}</button
			>
		</div>
	</div>

	{#if ondelete}
		<div class="apagar">
			{#if confirmingDelete}
				<p data-testid="delete-clip-confirm">
					Apagar este corte{clip.exports.some((e) => e.ready) ? ' e os arquivos exportados dele' : ''}? Não dá para desfazer.
				</p>
				<div class="acoes">
					<button class="botao perigo" disabled={deleting || busy} onclick={remove} data-testid="delete-clip-yes"
						>{deleting ? 'Apagando…' : 'Apagar o corte'}</button
					>
					<button class="botao secundario" onclick={() => (confirmingDelete = false)}>Cancelar</button>
				</div>
			{:else}
				<button class="botao perigo" disabled={busy} onclick={() => (confirmingDelete = true)} data-testid="delete-clip"
					>Apagar corte</button
				>
			{/if}
		</div>
	{/if}
</Drawer>

<style>
	.editor {
		display: grid;
		gap: var(--espaco-3);
	}
	p {
		margin: 0;
	}
	.ponta {
		display: grid;
		gap: var(--espaco-1);
	}
	.ponta p {
		display: flex;
		align-items: baseline;
		gap: var(--espaco-2);
		font-size: 14px;
		line-height: 1.4;
		color: var(--esmaecido);
	}
	.ponta output {
		font-size: 15px;
		font-weight: 700;
		color: var(--texto);
	}
	/* Two by two on a phone; in one line where the four fit. */
	.mover {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 6px;
	}
	.mover .botao {
		padding-inline: var(--espaco-2);
	}
	@media (min-width: 480px) {
		.mover {
			grid-template-columns: 1.7fr 1.7fr 1fr 1fr;
		}
	}
	.erro {
		color: var(--erro);
	}
	.apagar {
		display: grid;
		justify-items: start;
		gap: var(--espaco-3);
		padding-top: var(--espaco-4);
		border-top: var(--traco) solid var(--borda);
	}
</style>
