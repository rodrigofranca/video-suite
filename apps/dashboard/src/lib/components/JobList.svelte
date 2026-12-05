<script lang="ts">
	import { getJobLogs, type Job, type JobLog } from '$lib/api';
	import { formatDuration, formatTime, languageName, stateOf } from '$lib/format';

	// The steps a video went through, as the design system's timeline
	// (docs/adr/0042): each with its state in words, and, opened, its records
	// and the way to run it again (docs/adr/0010, 0026).
	let {
		jobs,
		onRerun,
		confirmRerun = {}
	}: {
		jobs: Job[];
		onRerun?: (type: string) => Promise<void>;
		/** Per step type, what running it again changes: asked before it runs. */
		confirmRerun?: Record<string, string>;
	} = $props();

	let confirming = $state<string | null>(null); // step type waiting for a yes
	let openJob = $state<string | null>(null);
	let logs = $state<JobLog[]>([]);
	let logsError = $state('');
	let rerunning = $state<string | null>(null);
	let rerunError = $state('');

	// A state is said with its symbol and its word, never by the color alone.
	const symbols = { ok: '✓', erro: '✗', aberto: '○', atencao: '→' };

	// Translations into different languages are different steps, not attempts.
	const translation = (j: Job) =>
		j.type === 'translate-transcript' ? ((j.input as { language?: string } | null)?.language ?? '') : '';
	const kind = (j: Job) => (translation(j) ? `${j.type}:${translation(j)}` : j.type);
	const label = (j: Job) => (j.label || j.type) + (translation(j) ? ` · ${languageName(translation(j))}` : '');

	// Steps come in creation order; running one again adds a new attempt of its type.
	let busy = $derived(jobs.some((j) => j.status === 'pending' || j.status === 'running'));
	let latest = $derived(new Map(jobs.map((j) => [kind(j), j.id])));
	let attempts = $derived.by(() => {
		const count = new Map<string, number>();
		const byJob = new Map<string, { n: number; total: number }>();
		for (const j of jobs) count.set(kind(j), (count.get(kind(j)) ?? 0) + 1);
		const seen = new Map<string, number>();
		for (const j of jobs) {
			const n = (seen.get(kind(j)) ?? 0) + 1;
			seen.set(kind(j), n);
			byJob.set(j.id, { n, total: count.get(kind(j))! });
		}
		return byJob;
	});

	// The API says which types can run again by hand: a translation runs
	// with an export in its language, not on its own.
	const canRerun = (job: Job) =>
		!!onRerun &&
		!busy &&
		job.canRerun &&
		latest.get(kind(job)) === job.id &&
		(job.status === 'done' || job.status === 'failed');

	async function rerun(job: Job) {
		if (!onRerun) return;
		if (confirmRerun[job.type] && confirming !== job.type) {
			confirming = job.type;
			return;
		}
		confirming = null;
		rerunning = job.type;
		rerunError = '';
		try {
			await onRerun(job.type);
			openJob = null;
		} catch (e) {
			rerunError = (e as Error).message;
		} finally {
			rerunning = null;
		}
	}

	async function toggle(job: Job) {
		if (openJob === job.id) {
			openJob = null;
			return;
		}
		openJob = job.id;
		logs = [];
		logsError = '';
		try {
			logs = await getJobLogs(job.id);
		} catch (e) {
			logsError = (e as Error).message;
		}
	}
</script>

<ol class="linha-do-tempo">
	{#each jobs as job (job.id)}
		{@const attempt = attempts.get(job.id)}
		{@const st = stateOf(job.status)}
		{@const took = formatDuration(job.startedAt, job.completedAt)}
		<li class={st.tone} class:antiga={latest.get(kind(job)) !== job.id} data-testid="job-{job.type}">
			<button class="abrir" onclick={() => toggle(job)} aria-expanded={openJob === job.id}>
				<strong
					>{label(job)}{#if attempt && attempt.total > 1}<span class="tentativa">{` · tentativa ${attempt.n}`}</span>{/if}</strong
				>
				<span class="como">
					<span class="estado {st.tone === 'aberto' ? '' : st.tone}" data-testid="job-state">{symbols[st.tone]} {st.word}</span
					>{#if job.status === 'running' && job.progress > 0}{' '}· {job.progress}%{:else if took}{' '}· {took}{/if}
				</span>
			</button>
			{#if job.status === 'running' && job.progress > 0}
				<div
					class="progresso"
					role="progressbar"
					aria-label={label(job)}
					aria-valuemin="0"
					aria-valuemax="100"
					aria-valuenow={job.progress}
					data-testid="job-progress"
				>
					<div style="width: {job.progress}%"></div>
				</div>
			{/if}
			{#if job.error}
				<p class="erro">{job.error}</p>
			{/if}
			{#if canRerun(job) && (job.status === 'failed' || openJob === job.id)}
				{#if confirming === job.type}
					<p data-testid="rerun-confirm">{confirmRerun[job.type]}</p>
				{/if}
				<div class="acoes">
					<button
						class="botao"
						class:secundario={confirming !== job.type}
						onclick={() => rerun(job)}
						disabled={rerunning !== null}
						data-testid="rerun"
					>
						{rerunning === job.type ? 'Começando…' : confirming === job.type ? 'Rodar de novo mesmo assim' : 'Rodar de novo'}
					</button>
					{#if confirming === job.type}
						<button class="botao secundario" onclick={() => (confirming = null)}>Cancelar</button>
					{/if}
				</div>
				{#if rerunError && rerunning === null}<p class="erro" role="alert">{rerunError}</p>{/if}
			{/if}
			{#if openJob === job.id}
				<div class="registros" data-testid="logs">
					<h3 class="olho">Registros</h3>
					{#if logsError}
						<p class="erro">{logsError}</p>
					{:else if logs.length === 0}
						<p class="legenda">Nenhum registro ainda.</p>
					{:else}
						<ul>
							{#each logs as log (log.id)}
								<li class={log.level}>
									<time class="tempo">{formatTime(log.timestamp)}</time>
									<span
										>{#if log.level === 'error'}✗{' '}{:else if log.level === 'warning'}!{' '}{/if}{log.message}</span
									>
								</li>
							{/each}
						</ul>
					{/if}
				</div>
			{/if}
		</li>
	{/each}
</ol>

<style>
	.linha-do-tempo {
		margin-bottom: 0;
	}
	/* The step's line is its button: the whole line opens it. */
	.abrir {
		display: block;
		width: 100%;
		min-height: var(--alvo);
		margin: 0;
		padding: 0;
		font: inherit;
		text-align: left;
		color: inherit;
		background: none;
		border: 0;
		border-radius: var(--raio-controle);
		cursor: pointer;
	}
	.abrir:focus-visible {
		outline: var(--traco-foco) solid var(--foco);
		outline-offset: 2px;
	}
	.abrir:hover strong {
		text-decoration: underline;
	}
	.tentativa {
		font-weight: 400;
		color: var(--esmaecido);
	}
	.como {
		display: block;
		font-size: 0.85rem;
		color: var(--esmaecido);
	}
	/* An earlier attempt stays in the list, behind the newest one. */
	.antiga strong {
		font-weight: 400;
		color: var(--esmaecido);
	}
	.progresso {
		height: 6px;
		margin-top: var(--espaco-1);
		overflow: hidden;
		background: var(--chip);
		border-radius: var(--raio-barra);
	}
	.progresso div {
		height: 100%;
		background: var(--laranja);
		transition: width 0.3s;
	}
	.erro {
		color: var(--erro);
		overflow-wrap: anywhere;
	}
	.acoes {
		margin-top: var(--espaco-2);
	}
	.registros {
		margin-top: var(--espaco-3);
	}
	.registros h3 {
		margin: 0 0 var(--espaco-1);
	}
	.registros ul {
		display: grid;
		gap: var(--espaco-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	/* A record is a line of its own, not a step of the timeline. */
	.registros li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		gap: var(--espaco-2);
		align-items: baseline;
		margin: 0;
		padding: 0;
		font-family: var(--font-mono);
		font-size: 12px;
		line-height: 1.5;
		overflow-wrap: anywhere;
		border: 0;
	}
	.registros li::before {
		content: none;
	}
	.registros li.error {
		color: var(--erro);
	}
	.registros li.warning {
		color: var(--aviso);
	}
</style>
