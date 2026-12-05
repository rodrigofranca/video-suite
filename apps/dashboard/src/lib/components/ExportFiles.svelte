<script lang="ts">
	import { clipFileUrl, type Clip, type ClipFormat } from '$lib/api';
	import { describeExport } from '$lib/clips';
	import { clipFormatLabel, formatBytes, languageName } from '$lib/format';
	import { isActive } from '$lib/jobs';

	// The files of a clip, one for each format it was exported in
	// (docs/adr/0020): how the newest export went, what the file has, and the
	// file to watch and to download.
	let { clip, translating = false }: { clip: Clip; translating?: boolean } = $props();

	let exports = $derived(clip.exports.filter((e) => e.ready || e.status === 'failed' || isActive(e)));
	let watching = $state<ClipFormat | ''>('');
</script>

{#if exports.length > 0}
	<section class="arquivos" aria-label="Arquivos" data-testid="files">
		<h3 class="olho">Arquivos</h3>
		<ul>
			{#each exports as ex (ex.format)}
				{@const active = isActive(ex)}
				<li data-testid="file-{ex.format}">
					<div class="linha">
						<div class="sobre">
							<p>
								<strong>{clipFormatLabel(ex.format)}</strong>
								{#if active}
									{#if ex.status === 'pending' && ex.captionLanguage && translating}
										<span class="estado" data-testid="translating">traduzindo para {languageName(ex.captionLanguage)}…</span>
									{:else}
										<span class="estado" data-testid="exporting"
											>exportando…{ex.progress > 0 ? ` ${ex.progress}%` : ''}</span
										>
									{/if}
								{:else if ex.status === 'failed'}
									<span class="estado erro">✗ falhou</span>
								{:else if ex.sizeBytes}
									<span class="legenda">{formatBytes(ex.sizeBytes)}</span>
								{/if}
							</p>
							{#if ex.ready && describeExport(ex)}<p class="legenda">{describeExport(ex)}</p>{/if}
							{#if ex.ready && ex.outdated}
								<p class="estado atencao" data-testid="outdated">! Feito antes da edição: exporte de novo.</p>
							{/if}
							{#if ex.status === 'failed' && ex.error}<p class="legenda erro">{ex.error}</p>{/if}
						</div>
						{#if ex.ready && !active}
							<div class="acoes">
								<button
									class="botao secundario"
									aria-expanded={watching === ex.format}
									onclick={() => (watching = watching === ex.format ? '' : ex.format)}
									data-testid="watch">{watching === ex.format ? 'Fechar' : 'Ver'}</button
								>
								<a class="botao secundario" href={clipFileUrl(clip.id, ex.format)} data-testid="download">Baixar</a>
							</div>
						{/if}
					</div>
					{#if ex.ready && !active && watching === ex.format}
						<figure class="quadro" class:vertical={ex.format !== 'original'}>
							<!-- Captions, when chosen, are burned into the picture. -->
							<!-- svelte-ignore a11y_media_has_caption -->
							<video src={clipFileUrl(clip.id, ex.format, true)} controls playsinline preload="metadata"></video>
						</figure>
					{/if}
				</li>
			{/each}
		</ul>
	</section>
{/if}

<style>
	.arquivos {
		display: grid;
		gap: var(--espaco-1);
	}
	h3 {
		margin: 0;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: grid;
		gap: var(--espaco-1);
		padding: var(--espaco-2) 0;
	}
	li + li {
		border-top: var(--traco) solid var(--borda);
	}
	.linha {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--espaco-2);
	}
	.sobre {
		flex: 1 1 0;
		min-width: 0;
		line-height: 1.35;
	}
	.sobre strong {
		margin-right: var(--espaco-1);
	}
	.acoes {
		flex: none;
		flex-wrap: nowrap;
	}
	.acoes .botao {
		padding-inline: var(--espaco-3);
	}
	p {
		margin: 0;
		white-space: normal;
		overflow-wrap: anywhere;
	}
	.erro {
		color: var(--erro);
	}
	/* The file is watched inside the drawer: its frame is not taller than half of the screen. */
	figure.quadro {
		justify-self: center;
		width: 100%;
		margin-top: var(--espaco-1);
	}
	figure.quadro.vertical {
		width: min(100%, calc(50dvh * 9 / 16));
	}
</style>
