<script lang="ts">
	import { metadataUrl, type AssetDetail, type Transcript } from '$lib/api';
	import {
		formatBitrate,
		formatBytes,
		formatClock,
		formatDate,
		formatResolution,
		formatTokens,
		formatUsd,
		languageName,
		plural
	} from '$lib/format';

	// What is known about a video: its media, its file, its transcript, the AI it used.
	let { asset, transcript = null }: { asset: AssetDetail; transcript?: Transcript | null } = $props();
	let meta = $derived(asset.metadata ?? null);
</script>

<dl class="detalhes" data-testid="details">
	{#if meta}
		<dt>Duração</dt>
		<dd>{formatClock(meta.durationSeconds)}</dd>
		{#if meta.width}
			<dt>Resolução</dt>
			<dd>{formatResolution(meta.width, meta.height)}</dd>
		{/if}
		{#if asset.playback && asset.playback.renditions.length > 0}
			<dt>Qualidades</dt>
			<dd data-testid="qualities">{asset.playback.renditions.map((r) => r.name).join(' · ')}</dd>
		{/if}
		<dt>Vídeo</dt>
		<dd>{meta.videoCodec}{meta.frameRate ? ` · ${meta.frameRate} fps` : ''}</dd>
		{#if meta.audioCodec}
			<dt>Áudio</dt>
			<dd>{meta.audioCodec}</dd>
		{/if}
		{#if meta.bitRate}
			<dt>Taxa de bits</dt>
			<dd>{formatBitrate(meta.bitRate)}</dd>
		{/if}
	{/if}
	{#if asset.source}
		<dt>Tamanho</dt>
		<dd>{formatBytes(asset.source.sizeBytes)}</dd>
	{/if}
	<dt>Enviado em</dt>
	<dd>{formatDate(asset.createdAt)}</dd>
	{#if transcript}
		<dt>Transcrição</dt>
		<dd data-testid="transcript-meta">
			{languageName(transcript.language)} · Whisper {transcript.model} · {plural(transcript.segments.length, 'fala', 'falas')}
		</dd>
	{/if}
	<dt>Uso de IA</dt>
	<dd data-testid="ai-usage">
		{#if asset.aiUsage.calls === 0}
			<span class="esmaecido">Nenhum ainda</span>
		{:else}
			{formatTokens(asset.aiUsage.promptTokens + asset.aiUsage.completionTokens)} tokens · {formatUsd(
				asset.aiUsage.costUsd
			)}{asset.aiUsage.unpricedCalls > 0 ? ' + chamadas sem preço' : ''}
			<span class="legenda">
				{asset.aiUsage.byAction
					.map((a) => `${a.label || a.key} ${formatTokens(a.promptTokens + a.completionTokens)}`)
					.join(' · ')} · {plural(asset.aiUsage.calls, 'chamada', 'chamadas')}
			</span>
		{/if}
	</dd>
	{#if asset.source}
		<dt>SHA-256</dt>
		<dd class="codigo">{asset.source.checksum.slice(0, 16)}…</dd>
	{/if}
	{#if asset.playback || meta}
		<dt>Arquivos</dt>
		<dd class="links">
			{#if asset.playback}
				<a href={asset.playback.manifestUrl} target="_blank" rel="noreferrer">Lista HLS</a>
			{/if}
			{#if meta}
				<a href={metadataUrl(asset.id)} target="_blank" rel="noreferrer">JSON do ffprobe</a>
			{/if}
		</dd>
	{/if}
	<dt>ID</dt>
	<dd class="codigo">{asset.id}</dd>
</dl>

<style>
	.detalhes {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		gap: var(--espaco-2) var(--espaco-4);
		margin: 0;
		font-size: 15px;
		line-height: 1.4;
	}
	dt {
		color: var(--esmaecido);
	}
	dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.legenda {
		display: block;
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: var(--espaco-1) var(--espaco-4);
	}
	.codigo {
		font-family: var(--font-mono);
		font-size: 13px;
	}
</style>
