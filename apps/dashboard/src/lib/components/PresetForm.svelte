<script lang="ts">
	import {
		captionColors,
		captionLanguages,
		captionPositions,
		captionStyles,
		watermarkFileUrl,
		watermarkPositions,
		type PresetInput,
		type Vignette,
		type Watermark
	} from '$lib/api';
	import { capital, captionColorLabel, captionPositionLabel, captionStyleLabel, languageName } from '$lib/format';
	import { cornerLabel, watermarkOpacities, watermarkPreviewStyle, watermarkSizes } from '$lib/presets';

	// A preset being made or changed (docs/adr/0030, 0031): its captions,
	// openings and closings, and watermark, with a preview of the watermark
	// in both shapes.
	let {
		initial,
		vignettes,
		watermarks,
		onsave,
		oncancel
	}: {
		initial: PresetInput;
		vignettes: Vignette[];
		watermarks: Watermark[];
		onsave: (input: PresetInput) => Promise<void>;
		oncancel: () => void;
	} = $props();

	// svelte-ignore state_referenced_locally
	let form = $state<PresetInput>({ ...initial });
	let saving = $state(false);
	let formError = $state('');

	const slots = [
		{ id: 'opening', legend: 'Abertura', h: 'introHorizontalId', v: 'introVerticalId' },
		{ id: 'closing', legend: 'Encerramento', h: 'outroHorizontalId', v: 'outroVerticalId' }
	] as const;

	async function save(e: SubmitEvent) {
		e.preventDefault();
		saving = true;
		formError = '';
		try {
			await onsave(form);
		} catch (err) {
			formError = (err as Error).message;
		} finally {
			saving = false;
		}
	}
</script>

<form class="cartao destaque" onsubmit={save} data-testid="preset-form">
	<label class="campo nome">
		Nome
		<input bind:value={form.name} maxlength="60" required placeholder="ex.: Meu canal" data-testid="preset-name" />
	</label>
	<fieldset>
		<legend>Legenda</legend>
		<label class="marcar">
			<input type="checkbox" bind:checked={form.captions} data-testid="preset-captions" />Gravar a legenda no vídeo
		</label>
		{#if form.captions}
			<div class="grade">
				<label class="campo">
					Estilo
					<select bind:value={form.captionStyle} data-testid="preset-style">
						{#each captionStyles as s (s)}<option value={s}>{captionStyleLabel(s)}</option>{/each}
					</select>
				</label>
				<label class="campo">
					Posição
					<select bind:value={form.captionPosition}>
						{#each captionPositions as p (p)}<option value={p}>{captionPositionLabel(p)}</option>{/each}
					</select>
				</label>
				<label class="campo">
					Cor do destaque
					<select bind:value={form.captionColor} data-testid="preset-color">
						<option value="">A do estilo</option>
						{#each captionColors as c (c.name)}<option value={c.name}>{captionColorLabel(c.name)}</option>{/each}
					</select>
				</label>
				<label class="campo">
					Maiúsculas
					<select
						value={form.captionCaps === null ? '' : String(form.captionCaps)}
						onchange={(e) => {
							const v = e.currentTarget.value;
							form.captionCaps = v === '' ? null : v === 'true';
						}}
					>
						<option value="">Como no estilo</option>
						<option value="true">Tudo em maiúsculas</option>
						<option value="false">Como foi dito</option>
					</select>
				</label>
				<label class="campo">
					Idioma
					<select bind:value={form.captionLanguage} data-testid="preset-language">
						<option value="">O do vídeo</option>
						{#each captionLanguages as l (l)}<option value={l}>{capital(languageName(l))}</option>{/each}
					</select>
				</label>
			</div>
		{/if}
	</fieldset>
	<fieldset>
		<legend>Edição</legend>
		<label class="marcar">
			<input type="checkbox" bind:checked={form.jumpCuts} data-testid="preset-jump-cuts" />Cortes secos: tirar as pausas
		</label>
	</fieldset>
	{#each slots as slot (slot.id)}
		<fieldset>
			<legend>{slot.legend}</legend>
			{#if vignettes.length === 0}
				<p class="legenda">Envie uma vinheta, mais abaixo, para usar aqui.</p>
			{:else}
				<div class="grade">
					<label class="campo">
						Para cortes 16:9
						<select bind:value={form[slot.h]} data-testid="preset-{slot.id}-horizontal">
							<option value={null}>Nenhuma</option>
							{#each vignettes as v (v.id)}<option value={v.id}>{v.name}</option>{/each}
						</select>
					</label>
					<label class="campo">
						Para cortes 9:16
						<select bind:value={form[slot.v]} data-testid="preset-{slot.id}-vertical">
							<option value={null}>Nenhuma</option>
							{#each vignettes as v (v.id)}<option value={v.id}>{v.name}</option>{/each}
						</select>
					</label>
				</div>
			{/if}
		</fieldset>
	{/each}
	<p class="legenda">Com uma versão só, os cortes do outro formato mostram a vinheta inteira sobre uma cópia desfocada dela.</p>
	<fieldset>
		<legend>Marca-d'água</legend>
		{#if watermarks.length === 0}
			<p class="legenda">Envie uma imagem, mais abaixo, para usar aqui.</p>
		{:else}
			<div class="grade">
				<label class="campo">
					Imagem
					<select bind:value={form.watermarkId} data-testid="preset-watermark">
						<option value={null}>Nenhuma</option>
						{#each watermarks as w (w.id)}<option value={w.id}>{w.name}</option>{/each}
					</select>
				</label>
				{#if form.watermarkId}
					<label class="campo">
						Canto
						<select bind:value={form.watermarkPosition} data-testid="preset-watermark-position">
							{#each watermarkPositions as p (p)}<option value={p}>{cornerLabel(p)}</option>{/each}
						</select>
					</label>
					<label class="campo">
						Tamanho
						<select bind:value={form.watermarkSize} data-testid="preset-watermark-size">
							{#each watermarkSizes as n (n)}<option value={n}>{n}%</option>{/each}
						</select>
					</label>
					<label class="campo">
						Opacidade
						<select bind:value={form.watermarkOpacity} data-testid="preset-watermark-opacity">
							{#each watermarkOpacities as n (n)}<option value={n}>{n}%</option>{/each}
						</select>
					</label>
				{/if}
			</div>
			{#if form.watermarkId}
				<div class="previas" data-testid="watermark-preview">
					{#each [false, true] as vertical (vertical)}
						<div class="previa">
							<figure class="quadro" class:vertical>
								<img src={watermarkFileUrl(form.watermarkId)} alt="" style={watermarkPreviewStyle(form, vertical)} />
							</figure>
							<span class="legenda">{vertical ? '9:16' : '16:9'}</span>
						</div>
					{/each}
				</div>
				<p class="legenda">
					O tamanho é uma parte do lado menor do corte, então fica igual nos dois formatos. A marca fica sob a legenda e não
					aparece na abertura nem no encerramento.
				</p>
			{/if}
		{/if}
	</fieldset>
	{#if formError}<p class="erro" role="alert">✗ {formError}</p>{/if}
	<div class="acoes">
		<button class="botao" disabled={saving} data-testid="preset-save">{saving ? 'Salvando…' : 'Salvar preset'}</button>
		<button type="button" class="botao secundario" onclick={oncancel}>Cancelar</button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: var(--espaco-4);
		margin-bottom: var(--espaco-4);
	}
	.nome {
		max-width: 400px;
	}
	/* A part of the preset: its name over its fields, with a line above. */
	fieldset {
		display: grid;
		gap: var(--espaco-2);
		min-width: 0;
		margin: 0;
		padding: var(--espaco-3) 0 0;
		border: 0;
		border-top: var(--traco) solid var(--borda);
	}
	legend {
		float: left;
		width: 100%;
		padding: 0;
		font-weight: 700;
	}
	.grade {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
		gap: var(--espaco-3);
	}
	.legenda {
		margin: 0;
	}
	.previas {
		display: flex;
		align-items: flex-end;
		gap: var(--espaco-4);
	}
	.previa {
		display: grid;
		justify-items: center;
		gap: var(--espaco-1);
	}
	.previa figure.quadro {
		width: 160px;
		border-radius: var(--raio-chip);
	}
	.previa figure.quadro.vertical {
		width: 90px;
	}
	.previa img {
		position: absolute;
		height: auto;
	}
	.erro {
		margin: 0;
		color: var(--erro);
	}
</style>
