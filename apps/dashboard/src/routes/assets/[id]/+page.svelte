<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { AssetPage } from '$lib/asset-page.svelte';
	import AnalysisPanel from '$lib/components/Analysis.svelte';
	import AssetDetails from '$lib/components/AssetDetails.svelte';
	import ClipList from '$lib/components/Clips.svelte';
	import DeleteVideo from '$lib/components/DeleteVideo.svelte';
	import HlsPlayer, { type Quality } from '$lib/components/HlsPlayer.svelte';
	import JobList from '$lib/components/JobList.svelte';
	import JobSection from '$lib/components/JobSection.svelte';
	import Tabs from '$lib/components/Tabs.svelte';
	import TranscriptPanel from '$lib/components/Transcript.svelte';
	import VideoPlaceholder from '$lib/components/VideoPlaceholder.svelte';
	import { ExportChoices } from '$lib/export-choices.svelte';
	import { formatDay, formatLength, languageName, stateOf } from '$lib/format';
	import { usePageTop } from '$lib/page-top.svelte';
	import { searchLink, startTime } from '$lib/search';

	// The video page shows the state in AssetPage (docs/adr/0037); the parts
	// are components. It works as an application's screen (docs/adr/0042): the
	// video stays in place, and under it one of four views (the transcript,
	// the clips, the summary, the details) scrolls in the room that is left.
	// A wide screen has two columns (docs/adr/0043): the video over the clips
	// or the details, and at its side the transcript or the summary.
	const v = new AssetPage(() => page.params.id!);
	let player = $state<HlsPlayer>();
	// A search result opens the page at its moment (?t=) and keeps the
	// query (?q=) for the way back (docs/adr/0038).
	const start = startTime(page.url.searchParams);
	const searched = page.url.searchParams.get('q')?.trim() ?? '';
	let currentTime = $state(start ?? 0);
	const seek = (t: number) => player?.seek(t);

	const back = searched
		? { href: searchLink(searched), label: `Voltar aos resultados de “${searched}”`, text: `Resultados de “${searched}”` }
		: { href: '/assets', label: 'Voltar aos vídeos', text: 'Vídeos' };

	// On a phone the top band carries the name, the way back and a line about
	// the video: its state while it is not ready, its day, its length and its
	// language.
	let status = $derived(v.asset ? stateOf(v.asset.status) : null);
	let language = $derived(v.transcript.value?.language ?? '');
	let detail = $derived.by(() => {
		const asset = v.asset;
		if (!asset || !status) return '';
		const parts = [formatDay(asset.createdAt)];
		if (asset.status !== 'ready') parts.unshift(status.word);
		if (asset.metadata?.durationSeconds) parts.push(formatLength(asset.metadata.durationSeconds));
		if (language) parts.push(languageName(language));
		return parts.join(' · ');
	});
	usePageTop(() => ({ title: v.asset?.filename ?? 'Vídeo', detail, back }));

	// The views. Until one is picked the page shows the transcript, or the
	// steps while there is no transcript to read. With two columns each has
	// its own pick: the clips or the details under the video, the transcript
	// or the summary at its side.
	type View = 'transcript' | 'clips' | 'summary' | 'details';
	type Under = 'clips' | 'details';
	type Side = 'transcript' | 'summary';
	const twoColumns = new MediaQuery('min-width: 1200px');
	let picked = $state<View | null>(null);
	let pickedUnder = $state<Under | null>(null);
	let pickedSide = $state<Side | null>(null);
	let hasText = $derived(!!v.transcript.value || start !== null);
	let view = $derived<View>(picked ?? (hasText ? 'transcript' : 'details'));
	let under = $derived<Under>(pickedUnder ?? (hasText ? 'clips' : 'details'));
	let side = $derived<Side>(pickedSide ?? 'transcript');
	function pick(to: View) {
		picked = to;
		if (to === 'clips' || to === 'details') pickedUnder = to;
		else pickedSide = to;
	}
	const hidden = (id: View) => (twoColumns.current ? id !== under && id !== side : id !== view);
	let clipCount = $derived(v.clips.value?.clips.length ?? 0);
	let views = $derived<{ id: View; label: string }[]>([
		{ id: 'transcript', label: 'Transcrição' },
		{ id: 'clips', label: clipCount > 0 ? `Cortes · ${clipCount}` : 'Cortes' },
		{ id: 'summary', label: 'Resumo' },
		{ id: 'details', label: 'Detalhes' }
	]);
	const only = <T extends View>(...ids: T[]) => views.filter((t): t is { id: T; label: string } => (ids as View[]).includes(t.id));
	const toDetails = () => pick('details');

	// The player's qualities, chosen in the details (docs/adr/0028).
	let qualities = $state<Quality[]>([]);
	let quality = $state(-1);
	let playing = $state('');

	// The clips: the chosen one, and how they are exported, the same for all.
	let chosen = $state('');
	let clipContext = $derived({
		busy: v.busy,
		hasSubtitles: (v.asset?.subtitles.length ?? 0) > 0,
		wordTimings: v.clips.value?.wordTimings ?? false,
		transcriptLanguage: v.clips.value?.transcriptLanguage ?? '',
		translations: v.clips.value?.translations ?? [],
		tracking: v.trackingFaces,
		translating: v.translating,
		presets: v.presets,
		vignettes: v.vignettes,
		watermarks: v.watermarks,
		segments: v.transcript.value?.segments ?? [],
		duration: v.asset?.metadata?.durationSeconds ?? 0
	});
	const choices = new ExportChoices(() => clipContext);
	const clipActions = {
		onshow: (t: number) => player?.show(t),
		onpreview: (start: number, end: number) => player?.playRange(start, end),
		onexport: v.export.bind(v),
		onedit: v.editClip.bind(v),
		ondelete: v.deleteClip.bind(v)
	};
	let quoteActions = $derived({
		busy: v.busy,
		duration: v.asset?.metadata?.durationSeconds ?? 0,
		onpreview: (start: number, end: number) => player?.playRange(start, end),
		// A clip made from a quote is shown where the clips are, chosen.
		oncreate: async (start: number, end: number, title: string) => {
			const clip = await v.createClip(start, end, title);
			chosen = clip.id;
			pick('clips');
			return clip;
		}
	});
	let suggestNote = $derived(
		v.suggestJob?.status === 'failed'
			? '✗ As sugestões falharam; a etapa Sugestão de cortes, em Detalhes, diz por quê. Ainda dá para criar um corte de uma citação, na Transcrição.'
			: v.suggestJob?.status === 'running'
				? 'Procurando os melhores momentos…'
				: v.suggestJob?.status === 'done'
					? 'Nenhuma sugestão: o vídeo é curto demais, não tem fala ou nenhum trecho se sustenta sozinho. Dá para criar um corte de uma citação, na Transcrição.'
					: 'As sugestões aparecem aqui depois do resumo.'
	);

	async function deleteVideo() {
		await v.deleteVideo();
		await goto('/assets');
	}
</script>

<svelte:head><title>{v.asset?.filename ?? 'Vídeo'} · UltraMedia</title></svelte:head>

<div class="tela-cheia video">
	{#if v.error}
		<p class="aviso" role="alert">{v.error}</p>
	{:else if !v.asset}
		<p class="carregando esmaecido">Carregando…</p>
	{:else}
		{@const asset = v.asset}
		<!-- The column of the video. Until there is room for two columns its parts and the
		     other column's are the page's own, one under the other. -->
		<div class="coluna principal">
			<!-- On a wide screen the page shows its own title; on a phone the top band does. -->
			<div class="cabeca">
				<a class="de-volta" href={back.href} data-testid={searched ? 'back-to-search' : 'back-to-videos'}>
					<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
						<path d="M15 5l-7 7 7 7" />
					</svg>
					{back.text}
				</a>
				<h1>{asset.filename}</h1>
				{#if status}<span class="selo {status.tone}" data-testid="asset-state">{status.word}</span>{/if}
			</div>

			<figure class="quadro">
				{#if asset.playback}
					<HlsPlayer
						bind:this={player}
						src={asset.playback.manifestUrl}
						poster={asset.thumbnailUrl}
						subtitles={asset.subtitles}
						{start}
						ontime={(t) => (currentTime = t)}
						bind:qualities
						bind:quality
						bind:playing
					/>
				{:else if asset.listen && asset.kind !== 'video'}
					<!-- A sound file or a narrated text: its listening file (docs/adr/0045). -->
					<div class="ouvir" data-testid="listen">
						<p>{asset.kind === 'text' ? 'Narração' : 'Áudio'}</p>
						<audio controls preload="metadata" src={asset.listen.url}></audio>
					</div>
				{:else}
					<VideoPlaceholder {asset} hlsJob={v.hlsJob} text={v.encodingText} />
				{/if}
			</figure>

			<div class="caixa">
				{#if twoColumns.current}
					<Tabs tabs={only('clips', 'details')} bind:value={() => under, pick} label="Cortes e detalhes do vídeo" id="video" few />
				{:else}
					<Tabs tabs={views} bind:value={() => view, pick} label="Vistas do vídeo" id="video" />
				{/if}
				<div class="paineis">
					<div class="painel" class:fora={hidden('clips')} role="tabpanel" id="video-painel-clips" aria-labelledby="video-aba-clips">
						<JobSection
							job={v.transcribeJob}
							ready={!!v.clips.value}
							empty={v.transcript.missing}
							failed="Os cortes dependem da transcrição, que não pôde ser feita."
							emptyText="Sem cortes: o vídeo não tem áudio."
							runningText="Os cortes aparecem aqui depois da transcrição."
							runningId="clips-waiting"
							waiting="Os cortes aparecem aqui depois da transcrição."
							ondetails={toDetails}
						>
							<ClipList
								clips={v.clips.value!.clips}
								table={twoColumns.current}
								bind:chosen 
								context={clipContext}
								{choices}
								actions={clipActions}
								{suggestNote}
							/>
						</JobSection>
					</div>


					<div
						class="painel rola detalhes"
						class:fora={hidden('details')}
						role="tabpanel"
						id="video-painel-details"
						aria-labelledby="video-aba-details"
					>
						<section>
							<h2>Etapas</h2>
							<JobList
								jobs={v.pipelineJobs}
								onRerun={(type) => v.rerun(type)}
								confirmRerun={v.resuggestNote ? { 'suggest-clips': v.resuggestNote } : {}}
							/>
						</section>
						{#if qualities.length > 1}
							<section>
								<h2>Reprodução</h2>
								<label class="campo">
									Qualidade do vídeo
									<select bind:value={quality} data-testid="quality">
										<option value={-1}>Automática{quality === -1 && playing ? ` (${playing})` : ''}</option>
										{#each qualities as q (q.index)}<option value={q.index}>{q.label}</option>{/each}
									</select>
								</label>
							</section>
						{/if}
						<section>
							<h2>Sobre o arquivo</h2>
							<AssetDetails {asset} transcript={v.transcript.value} />
						</section>
						<DeleteVideo filename={asset.filename} busy={v.busy} ondelete={deleteVideo} />
					</div>
				</div>
			</div>
		</div>

		<!-- The column of the text, at the side of the video where there is room. -->
		<div class="coluna lateral caixa">
			{#if twoColumns.current}
				<Tabs tabs={only('transcript', 'summary')} bind:value={() => side, pick} label="Texto do vídeo" id="video" few />
			{/if}
			<div class="paineis">
				<div
					class="painel"
					class:fora={hidden('transcript')}
					role="tabpanel"
					id="video-painel-transcript"
					aria-labelledby="video-aba-transcript"
				>
					<JobSection
						job={v.transcribeJob}
						ready={!!v.transcript.value}
						empty={v.transcript.missing}
						failed="A transcrição não pôde ser feita; a etapa Transcrição diz por quê."
						emptyText="Sem transcrição: o vídeo não tem áudio."
						runningText={`Transcrevendo…${v.transcribeJob && v.transcribeJob.progress > 0 ? ` ${v.transcribeJob.progress}%` : ''}`}
						runningId="transcribing"
						waiting="A transcrição aparece aqui depois da codificação do vídeo e da extração do áudio."
						ondetails={toDetails}
					>
						<TranscriptPanel transcript={v.transcript.value!} {currentTime} focus={start} onseek={seek} quote={quoteActions} />
					</JobSection>
				</div>


				<div
					class="painel rola"
					class:fora={hidden('summary')}
					role="tabpanel"
					id="video-painel-summary"
					aria-labelledby="video-aba-summary"
				>
					<JobSection
						job={v.analyzeJob}
						ready={!!v.analysis.value}
						empty={v.analysis.missing}
						failed="O resumo não pôde ser escrito; a etapa Resumo diz por quê."
						emptyText="Sem resumo: nada foi dito no vídeo."
						runningText="Escrevendo o resumo…"
						runningId="summarizing"
						waiting="O resumo, os assuntos e os capítulos aparecem aqui depois da transcrição."
						ondetails={toDetails}
					>
						<AnalysisPanel analysis={v.analysis.value!} {currentTime} onseek={seek} />
					</JobSection>
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	/* A sound file or a text plays in the video's frame, as a bar. */
	.ouvir {
		display: grid;
		gap: var(--espaco-3);
		justify-items: center;
		width: 100%;
		padding: var(--espaco-4);
		box-sizing: border-box;
		color: var(--faixa-texto);
	}
	.ouvir p {
		margin: 0;
		font-weight: 700;
	}
	.ouvir audio {
		width: min(100%, 480px);
	}
	/* One column: the title (on a wide screen), the video, the tabs and, in the
	   room that is left, the views, one over the other, each with its own
	   scroll, so each one is where it was left; only the picked one shows.
	   The wrappers of the two columns do not count here. */
	.video {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: auto auto auto minmax(0, 1fr);
		min-width: 0;
	}
	.coluna,
	.caixa,
	.paineis {
		display: contents;
	}
	.aviso,
	.carregando {
		margin: var(--espaco-4);
	}

	/* The page's own title: only where the top band keeps the brand. */
	.cabeca {
		display: none;
		grid-row: 1;
	}

	/* The video keeps its place and its shape, and leaves most of the screen to the views. */
	figure.quadro {
		grid-row: 2;
		width: 100%;
		max-height: 40dvh;
	}
	.video :global(.abas) {
		grid-row: 3;
	}
	.painel {
		grid-area: 4 / 1;
		min-width: 0;
		min-height: 0;
		overflow: hidden;
	}
	.painel.rola {
		overflow-y: auto;
		overscroll-behavior: contain;
	}
	.painel.fora {
		visibility: hidden;
	}
	.detalhes {
		display: grid;
		align-content: start;
		gap: var(--espaco-6);
		padding: var(--espaco-4) var(--espaco-4) var(--espaco-6);
	}
	.detalhes h2 {
		margin: 0 0 var(--espaco-3);
	}
	.detalhes .campo {
		max-width: 320px;
	}

	/* On a phone the video goes from side to side. */
	@media (max-width: 900px) {
		figure.quadro {
			border-radius: 0;
		}
	}

	/* Where the top band keeps the brand the page shows its title, and the
	   views take the look of a card. */
	@media (min-width: 901px) {
		.video {
			gap: var(--espaco-3);
		}
		figure.quadro {
			max-height: 36dvh;
		}
		.cabeca {
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			gap: var(--espaco-2) var(--espaco-3);
		}
		.de-volta {
			display: inline-flex;
			align-items: center;
			gap: var(--espaco-1);
			flex-basis: 100%;
			font-size: 14px;
			text-decoration: none;
		}
		.de-volta:hover {
			text-decoration: underline;
		}
		.de-volta svg {
			width: 16px;
			height: 16px;
		}
		h1 {
			font-size: 24px;
		}
	}
	@media (min-width: 901px) and (max-width: 1199px) {
		.painel {
			background: var(--superficie);
			border: var(--traco) solid var(--borda);
			border-radius: var(--raio-cartao);
		}
	}

	/* Two columns (docs/adr/0043): the video, with the clips or the details
	   under it, and the text at its side. Each column has its tabs, and its
	   views fill what is left of its height. */
	@media (min-width: 1200px) {
		.video {
			grid-template-columns: minmax(0, 1fr) clamp(400px, 38%, 560px);
			grid-template-rows: minmax(0, 1fr);
			gap: var(--espaco-5);
		}
		.coluna {
			display: grid;
			grid-template-columns: minmax(0, 1fr);
			min-width: 0;
			min-height: 0;
		}
		.principal {
			grid-template-rows: auto auto minmax(0, 1fr);
			gap: var(--espaco-3);
		}
		.cabeca,
		figure.quadro {
			grid-row: auto;
		}
		.de-volta {
			flex-basis: auto;
		}
		.cabeca h1 {
			flex: 1 1 0;
			min-width: 0;
			overflow: hidden;
			white-space: nowrap;
			text-overflow: ellipsis;
		}
		figure.quadro {
			max-height: 38dvh;
		}
		.caixa {
			display: grid;
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: auto minmax(0, 1fr);
			min-height: 0;
			background: var(--superficie);
			border: var(--traco) solid var(--borda);
			border-radius: var(--raio-cartao);
			overflow: hidden;
		}
		.caixa :global(.abas) {
			grid-row: 1;
			padding-inline: var(--espaco-2);
		}
		.paineis {
			display: grid;
			grid-row: 2;
			grid-template: minmax(0, 1fr) / minmax(0, 1fr);
			min-height: 0;
		}
		.painel {
			grid-area: 1 / 1;
		}
	}
	/* On a short wide screen the video gives room to what is under it. */
	@media (min-width: 1200px) and (max-height: 760px) {
		figure.quadro {
			max-height: 30dvh;
		}
	}
</style>
