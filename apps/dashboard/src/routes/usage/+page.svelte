<script lang="ts">
	import { getUsage, usagePeriods, type AIUsageGroup, type UsageSummary } from '$lib/api';
	import { formatCost, formatNumber, formatTokens, formatUsd, plural } from '$lib/format';
	import UsageChart from '$lib/components/UsageChart.svelte';

	let days = $state(30);
	let usage = $state<UsageSummary | null>(null);
	let error = $state('');

	$effect(() => {
		const period = days;
		getUsage(period)
			.then((u) => {
				if (period === days) {
					usage = u;
					error = '';
				}
			})
			.catch((e) => (error = (e as Error).message));
	});

	const periodLabel = (d: number) => (d === 0 ? 'Tudo' : d === 1 ? 'Hoje' : `${d} dias`);

	/** Every day of the period, with the days without calls at zero. */
	let chartDays = $derived.by(() => {
		if (!usage) return [];
		const byKey = new Map(usage.byDay.map((d) => [d.key, d]));
		const first = usage.since ?? usage.byDay[0]?.key;
		if (!first) return [];
		const out: AIUsageGroup[] = [];
		const end = new Date(new Date().toISOString().slice(0, 10) + 'T00:00:00Z');
		for (let t = new Date(first.slice(0, 10) + 'T00:00:00Z'); t <= end; t.setUTCDate(t.getUTCDate() + 1)) {
			const key = t.toISOString().slice(0, 10);
			out.push(
				byKey.get(key) ?? {
					key,
					calls: 0,
					promptTokens: 0,
					completionTokens: 0,
					costUsd: 0,
					unpricedCalls: 0,
					fromLogCalls: 0
				}
			);
		}
		return out;
	});

	const tables = (u: UsageSummary) => [
		{ id: 'by-action', title: 'Por ação', what: 'Ação', rows: u.byAction, name: (g: AIUsageGroup) => g.label || g.key, link: () => '' },
		{ id: 'by-model', title: 'Por modelo', what: 'Modelo', rows: u.byModel, name: (g: AIUsageGroup) => g.key, link: () => '' },
		{
			id: 'by-video',
			title: 'Por vídeo',
			what: 'Vídeo',
			rows: u.byVideo,
			name: (g: AIUsageGroup) => (g.key ? g.label || g.key : 'Vídeos apagados'),
			link: (g: AIUsageGroup) => (g.key ? `/assets/${g.key}` : '')
		}
	];
</script>

<svelte:head><title>Uso de IA · UltraMedia</title></svelte:head>

<div class="cabeca">
	<h1>Uso de IA</h1>
	<div class="escolha" role="group" aria-label="Período">
		{#each usagePeriods as p (p)}
			<button aria-pressed={days === p} onclick={() => (days = p)} data-testid="period-{p}">{periodLabel(p)}</button>
		{/each}
	</div>
</div>
<p class="legenda intro">
	Tokens e custo de cada chamada ao modelo de linguagem: resumos, sugestões de cortes e traduções. A transcrição e a busca de
	rostos rodam nesta máquina e não custam nada.
</p>

{#if error}
	<p class="aviso" role="alert">{error}</p>
{:else if !usage}
	<p class="esmaecido">Carregando…</p>
{:else if usage.total.calls === 0}
	<p class="cartao" data-testid="usage-empty">Nenhuma chamada ao modelo de linguagem neste período.</p>
{:else}
	<div class="indicadores" data-testid="usage-total">
		<div class="indicador"><span class="rotulo-ind">Custo</span><strong>{formatUsd(usage.total.costUsd)}</strong></div>
		<div class="indicador">
			<span class="rotulo-ind">Tokens de entrada</span><strong>{formatTokens(usage.total.promptTokens)}</strong>
		</div>
		<div class="indicador">
			<span class="rotulo-ind">Tokens de saída</span><strong>{formatTokens(usage.total.completionTokens)}</strong>
		</div>
		<div class="indicador"><span class="rotulo-ind">Chamadas</span><strong>{formatNumber(usage.total.calls)}</strong></div>
	</div>
	{#if usage.total.unpricedCalls > 0}
		{@const fromLog = usage.total.fromLogCalls}
		{@const unknown = usage.total.unpricedCalls - fromLog}
		<p class="aviso" data-testid="usage-note">
			O custo não inclui
			{#if unknown > 0}{plural(unknown, 'chamada', 'chamadas')} sem preço no gateway{fromLog > 0 ? ' nem ' : ''}{/if}{#if fromLog > 0}{plural(
					fromLog,
					'etapa',
					'etapas'
				)} de antes de as chamadas serem registradas uma a uma, lidas dos registros sem o custo{/if}. O custo real é maior.
		</p>
	{/if}

	<section>
		<h2>Tokens por dia</h2>
		<div class="cartao">
			<UsageChart days={chartDays} />
		</div>
		<details>
			<summary>Ver como tabela</summary>
			<div class="rolagem">
				<table>
					<thead>
						<tr>
							<th scope="col">Dia (UTC)</th>
							<th scope="col" class="num">Chamadas</th>
							<th scope="col" class="num">Entrada</th>
							<th scope="col" class="num">Saída</th>
							<th scope="col" class="num">Custo</th>
						</tr>
					</thead>
					<tbody>
						{#each usage.byDay as d (d.key)}
							<tr>
								<td>{d.key.slice(8, 10)}/{d.key.slice(5, 7)}/{d.key.slice(0, 4)}</td>
								<td class="num">{formatNumber(d.calls)}</td>
								<td class="num">{formatNumber(d.promptTokens)}</td>
								<td class="num">{formatNumber(d.completionTokens)}</td>
								<td class="num">{formatCost(d)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</details>
	</section>

	<div class="grupos">
		{#each tables(usage) as t (t.id)}
			<section data-testid="usage-{t.id}">
				<h2>{t.title}</h2>
				<div class="rolagem">
					<table>
						<thead>
							<tr>
								<th scope="col">{t.what}</th>
								<th scope="col" class="num chamadas">Chamadas</th>
								<th scope="col" class="num">Tokens</th>
								<th scope="col" class="num">Custo</th>
							</tr>
						</thead>
						<tbody>
							{#each t.rows as g (g.key)}
								<tr>
									<td class="nome">
										{#if t.link(g)}<a href={t.link(g)}>{t.name(g)}</a>{:else}{t.name(g)}{/if}
									</td>
									<td class="num chamadas">{formatNumber(g.calls)}</td>
									<td class="num">{formatTokens(g.promptTokens + g.completionTokens)}</td>
									<td class="num" title={g.unpricedCalls > 0 ? `${plural(g.unpricedCalls, 'chamada', 'chamadas')} sem preço` : ''}
										>{formatCost(g)}</td
									>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</section>
		{/each}
	</div>
{/if}

<style>
	.cabeca {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--espaco-3) var(--espaco-4);
	}
	.escolha {
		flex: 0 1 440px;
	}
	.escolha button {
		padding-inline: var(--espaco-1);
		white-space: nowrap;
	}
	.intro {
		margin: var(--espaco-2) 0 var(--espaco-5);
		max-width: var(--largura-texto-longo);
	}
	/* Four numbers: two by two on a phone, in a line where they fit, in a size
	   that holds a cost with its decimals. */
	.indicadores {
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--espaco-4);
		margin: 0 0 var(--espaco-4);
	}
	.indicador strong {
		font-size: clamp(22px, 5.6vw, 30px);
	}
	@media (min-width: 720px) {
		.indicadores {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	section {
		min-width: 0;
		margin-top: var(--espaco-6);
	}
	details {
		margin-top: var(--espaco-3);
	}
	details .rolagem {
		margin-top: var(--espaco-2);
	}
	/* Two columns of tables where each has room for its names, one on a phone:
	   the short tables pile up beside the long one. */
	.grupos {
		columns: 2 400px;
		column-gap: var(--espaco-5);
	}
	.grupos section {
		break-inside: avoid;
		margin: var(--espaco-6) 0 0;
	}
	td.nome {
		overflow-wrap: anywhere;
	}
	/* On a narrow phone the names need room: the count of calls goes, and the
	   cells come closer. */
	@media (max-width: 480px) {
		.chamadas {
			display: none;
		}
		.grupos th,
		.grupos td {
			padding-inline: var(--espaco-2);
		}
		.grupos th:first-child,
		.grupos td:first-child {
			padding-left: var(--espaco-3);
		}
	}
</style>
