<script lang="ts">
	import {
		createPreset,
		deletePreset,
		listPresets,
		listVignettes,
		listWatermarks,
		updatePreset,
		vignetteLimits,
		type Preset,
		type PresetInput,
		type Vignette,
		type Watermark
	} from '$lib/api';
	import Library from '$lib/components/Library.svelte';
	import PresetForm from '$lib/components/PresetForm.svelte';
	import { describeCaptions } from '$lib/format';
	import { vignettes as vignetteKind, watermarks as watermarkKind } from '$lib/library';
	import { blankPreset, describeVignettes, describeWatermark, inputOf } from '$lib/presets';

	// Presets and the brand library (docs/adr/0030, 0031). The form and each
	// library are components; this page loads and lists.
	let presets = $state<Preset[] | null>(null);
	let vignettes = $state<Vignette[] | null>(null);
	let watermarks = $state<Watermark[] | null>(null);
	let error = $state('');

	async function load() {
		try {
			[presets, vignettes, watermarks] = await Promise.all([listPresets(), listVignettes(), listWatermarks()]);
			error = '';
		} catch (e) {
			error = (e as Error).message;
		}
	}
	load();

	let editing = $state<string | null>(null); // a preset's id, 'new', or null
	let initial = $state<PresetInput>(blankPreset());
	let confirming = $state(''); // id of the preset asking "delete?"

	function edit(p: Preset | null) {
		initial = p ? inputOf(p) : blankPreset();
		editing = p ? p.id : 'new';
	}

	async function save(input: PresetInput) {
		if (editing === 'new') await createPreset(input);
		else if (editing) await updatePreset(editing, input);
		editing = null;
		await load();
	}

	async function remove(id: string) {
		try {
			await deletePreset(id);
			confirming = '';
			await load();
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<svelte:head><title>Presets · UltraMedia</title></svelte:head>

<h1>Presets</h1>
<p class="legenda intro">
	Um preset guarda o jeito da legenda, o idioma dela, os cortes secos, a abertura, o encerramento e a marca-d'água. Escolha
	um ao exportar um corte.
</p>

{#if error}<p class="aviso" role="alert">{error}</p>{/if}

<section>
	<div class="titulo">
		<h2>Seus presets</h2>
		{#if editing === null}
			<button class="botao" onclick={() => edit(null)} data-testid="new-preset">Criar preset</button>
		{/if}
	</div>

	{#if editing !== null && vignettes}
		{#key editing}
			<PresetForm {initial} {vignettes} watermarks={watermarks ?? []} onsave={save} oncancel={() => (editing = null)} />
		{/key}
	{/if}

	{#if presets && presets.length > 0}
		<ul class="presets" data-testid="presets">
			{#each presets as p (p.id)}
				<li class="cartao">
					<div class="linha">
						<h3>{p.name}</h3>
						<div class="acoes">
							<button class="botao secundario" aria-label="Editar {p.name}" onclick={() => edit(p)} disabled={editing !== null}
								>Editar</button
							>
							<button class="botao perigo" aria-label="Apagar {p.name}" onclick={() => (confirming = p.id)}>Apagar</button>
						</div>
					</div>
					<dl>
						<div>
							<dt>Legenda</dt>
							<dd>{describeCaptions(p)}{p.jumpCuts ? ' · cortes secos' : ''}</dd>
						</div>
						<div>
							<dt>Abertura</dt>
							<dd>{describeVignettes(p.introHorizontalId, p.introVerticalId, vignettes ?? [])}</dd>
						</div>
						<div>
							<dt>Encerramento</dt>
							<dd>{describeVignettes(p.outroHorizontalId, p.outroVerticalId, vignettes ?? [], 'nenhum')}</dd>
						</div>
						<div>
							<dt>Marca-d'água</dt>
							<dd>{describeWatermark(p, watermarks ?? [])}</dd>
						</div>
					</dl>
					{#if confirming === p.id}
						<div class="confirmar" role="alert">
							<p>Apagar o preset {p.name}? As vinhetas e as imagens ficam na biblioteca, e os arquivos já exportados também.</p>
							<div class="acoes">
								<button class="botao perigo" onclick={() => remove(p.id)} data-testid="delete-preset-yes">Apagar o preset</button>
								<button class="botao secundario" onclick={() => (confirming = '')}>Cancelar</button>
							</div>
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{:else if presets && editing === null}
		<p class="legenda">Nenhum preset ainda.</p>
	{/if}
</section>

<section>
	<h2>Vinhetas</h2>
	<p class="legenda">
		Aberturas e encerramentos: arquivos MP4 curtos, de até 100 MB e {vignetteLimits.maxSeconds} s, com ou sem som.
	</p>
	<Library kind={vignetteKind} items={vignettes} emptyText="Nenhuma vinheta ainda." onchange={load} />
</section>

<section>
	<h2>Marcas-d'água</h2>
	<p class="legenda">Um logo sobre o corte: PNG, que mantém a transparência, ou JPEG, de até 5 MB e 4096 px de lado.</p>
	<Library kind={watermarkKind} items={watermarks} emptyText="Nenhuma imagem ainda." onchange={load} />
</section>

<style>
	.intro {
		margin: var(--espaco-1) 0 var(--espaco-5);
		max-width: var(--largura-texto-longo);
	}
	section {
		margin-bottom: var(--espaco-8);
	}
	section > .legenda {
		margin: 0;
	}
	.titulo {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--espaco-2) var(--espaco-4);
		margin-bottom: var(--espaco-3);
	}
	.titulo h2 {
		margin: 0;
	}
	.presets {
		display: grid;
		gap: var(--espaco-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.presets .cartao {
		display: grid;
		gap: var(--espaco-3);
	}
	.linha {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--espaco-2) var(--espaco-4);
	}
	.linha h3 {
		margin: 0;
	}
	/* What the preset does: a name and what it is, a line each. */
	dl {
		display: grid;
		gap: var(--espaco-1);
		margin: 0;
		font-size: 14px;
		line-height: 1.5;
	}
	dl > div {
		display: grid;
		grid-template-columns: 112px minmax(0, 1fr);
		gap: var(--espaco-3);
	}
	dt {
		color: var(--esmaecido);
	}
	dd {
		margin: 0;
	}
	.confirmar {
		display: grid;
		gap: var(--espaco-2);
		padding-top: var(--espaco-3);
		border-top: var(--traco) solid var(--borda);
	}
	.confirmar p {
		color: var(--texto);
	}
</style>
