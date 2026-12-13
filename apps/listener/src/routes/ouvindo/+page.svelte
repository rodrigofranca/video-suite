<script lang="ts">
	import { tick } from 'svelte';
	import Cover from '$lib/components/Cover.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { clock, filmHref, indexAt, labelOf, length, sentencesIn, SPEEDS, speedName, wordsOf } from '$lib/listen';
	import { player } from '$lib/player.svelte';

	let t = $derived(player.current);
	let view: 'texto' | 'capitulos' = $state('texto');
	// The text follows the voice until people scroll it themselves.
	let follow = $state(true);
	let list: HTMLOListElement | undefined = $state();

	let chapterTitle = $derived(t && player.chapter >= 0 && t.chapters.length ? t.chapters[player.chapter].title : '');
	let hasText = $derived(!!t && t.passages.length > 0);

	// The passage being said, split into its words with their times, so the
	// word being said is marked (the ouça+ prototype's reading, docs/adr/0050).
	let words = $derived.by(() => {
		const p = t && player.passage >= 0 ? t.passages[player.passage] : undefined;
		return p ? sentencesIn(p, t?.sentences).flatMap(wordsOf) : [];
	});
	// The audio's own time, read every frame while playing: timeupdate comes
	// only a few times a second, too slow for words.
	let wordTime = $state(0);
	$effect(() => {
		wordTime = player.time;
		if (!player.playing) return;
		let frame = requestAnimationFrame(function tick() {
			wordTime = player.now();
			frame = requestAnimationFrame(tick);
		});
		return () => cancelAnimationFrame(frame);
	});
	let word = $derived(indexAt(words, wordTime));

	// Where each chapter starts on the line of the whole title.
	let marks = $derived(
		t && t.chapters.length > 1 && player.total ? t.chapters.slice(1).map((c) => (c.start / player.total) * 100) : []
	);

	// At the end of a title with a film, the second part of the session.
	let ended = $derived(!!t && !player.playing && player.total > 0 && player.time >= player.total - 1);

	$effect(() => {
		if (t && !hasText) view = 'capitulos';
	});

	// Keep the passage being said in view.
	$effect(() => {
		const i = player.passage;
		if (!follow || view !== 'texto' || i < 0 || !list) return;
		tick().then(() => {
			list?.querySelector(`[data-passage="${i}"]`)?.scrollIntoView({ block: 'center', behavior: 'smooth' });
		});
	});

	// One button goes through the speeds, as on a phone's podcast app.
	function nextSpeed() {
		const i = SPEEDS.indexOf(player.rate as (typeof SPEEDS)[number]);
		player.setRate(SPEEDS[(i + 1) % SPEEDS.length]);
	}

	function scrolledByHand() {
		follow = false;
	}

	function backToVoice() {
		follow = true;
		list?.querySelector(`[data-passage="${player.passage}"]`)?.scrollIntoView({ block: 'center', behavior: 'smooth' });
	}

	function onKey(e: KeyboardEvent) {
		const target = e.target as HTMLElement;
		if (target.closest('input, textarea, select, button, a')) return;
		if (e.key === ' ') {
			e.preventDefault();
			player.toggle();
		} else if (e.key === 'ArrowLeft') player.skip(-15);
		else if (e.key === 'ArrowRight') player.skip(30);
	}
</script>

<svelte:head>
	<title>{t ? t.title : 'Ouvindo'} · UOL Ouvir</title>
</svelte:head>
<svelte:window onkeydown={onKey} />

{#if !t}
	<section class="nada">
		<h1>Nada tocando</h1>
		<p>Escolha um título para ouvir.</p>
		<a class="botao" href="/">Ver o catálogo</a>
	</section>
{:else}
	<div class="ouvindo" data-testid="player">
		<section class="painel">
			<div class="capa"><Cover title={t} size="grande" /></div>
			<div class="info">
				<p class="olho">{labelOf(t)}</p>
				<h1><a href="/titulo/{t.id}">{t.title}</a></h1>
				{#if t.author}<p class="autor">{t.author}</p>{/if}
				{#if chapterTitle && t.chapters.length > 1}
					<p class="capitulo" data-testid="current-chapter">
						Capítulo {player.chapter + 1} de {t.chapters.length} · {chapterTitle}
					</p>
				{/if}
			</div>

			<div class="controles">
				<label class="so-leitor" for="posicao">Posição</label>
				<div class="linha-tempo">
					{#each marks as m, i (i)}<span class="marca-capitulo" style="left: {m}%" aria-hidden="true"></span>{/each}
				<input
					id="posicao"
					class="posicao"
					type="range"
					min="0"
					max={Math.max(1, Math.floor(player.total))}
					step="1"
					value={Math.floor(player.time)}
					oninput={(e) => player.seek(Number(e.currentTarget.value))}
					style="--feito: {player.total ? (player.time / player.total) * 100 : 0}%"
					aria-valuetext="{clock(player.time)} de {clock(player.total)}"
					data-testid="seek"
				/>
				</div>
				<div class="tempos">
					<time class="tempo" data-testid="time">{clock(player.time)}</time>
					<button class="velocidade" onclick={nextSpeed} aria-label="Velocidade: {speedName(player.rate)}. Mudar" data-testid="speed">
						{speedName(player.rate)}
					</button>
					<time class="tempo">-{clock(Math.max(0, player.total - player.time))}</time>
				</div>
				<div class="botoes">
					<button class="redondo" onclick={() => player.previousChapter()} aria-label="Capítulo anterior" disabled={t.chapters.length < 2}>
						<Icon name="previous" />
					</button>
					<button class="redondo" onclick={() => player.skip(-15)} aria-label="Voltar 15 segundos">
						<Icon name="back" size={30} />
					</button>
					<button class="redondo principal" onclick={() => player.toggle()} aria-label={player.playing ? 'Pausar' : 'Tocar'} data-testid="toggle">
						{#if player.waiting && player.playing}
							<span class="girando" aria-hidden="true"></span>
						{:else}
							<Icon name={player.playing ? 'pause' : 'play'} size={30} />
						{/if}
					</button>
					<button class="redondo" onclick={() => player.skip(30)} aria-label="Avançar 30 segundos">
						<Icon name="forward" size={30} />
					</button>
					<button class="redondo" onclick={() => player.nextChapter()} aria-label="Próximo capítulo" disabled={t.chapters.length < 2}>
						<Icon name="next" />
					</button>
				</div>
				{#if player.error}<p class="erro" role="alert">{player.error}</p>{/if}
			</div>
			{#if ended && t.film?.playUrl}
				{@const href = filmHref(t)}
				<a class="agora-filme" {href} target={href.startsWith('/') ? undefined : '_blank'} rel="noopener" data-testid="film-next">
					<span class="olho">Sessão dupla</span>
					<span>Agora, o filme: <strong>{t.film.title}</strong>{t.film.durationSeconds ? ' · ' + length(t.film.durationSeconds) : ''}</span>
				</a>
			{/if}
		</section>

		<section class="junto">
			{#if hasText}
				<div class="escolha" role="group" aria-label="Mostrar">
					<button aria-pressed={view === 'texto'} onclick={() => (view = 'texto')}>Texto</button>
					<button aria-pressed={view === 'capitulos'} onclick={() => (view = 'capitulos')}>Capítulos</button>
				</div>
			{/if}

			{#if view === 'texto' && hasText}
				<ol class="falas texto" bind:this={list} onwheel={scrolledByHand} ontouchmove={scrolledByHand} data-testid="passages">
					{#each t.passages as p, i (i)}
						{#if t.chapters.length > 1 && (i === 0 || t.passages[i - 1].chapter !== p.chapter) && t.chapters[p.chapter]}
							<li class="cabeca"><h2>{t.chapters[p.chapter].title}</h2></li>
						{/if}
						<li>
							<button
								data-passage={i}
								class:dito={i < player.passage}
								aria-current={i === player.passage ? 'true' : undefined}
								onclick={() => player.seek(p.start)}
							>
								{#if i === player.passage && words.length}
									{#each words as w, j (j)}<span class="palavra" class:dita={j < word} class:agora={j === word}>{w.text}</span>{' '}{/each}
								{:else}
									{p.text}
								{/if}
							</button>
						</li>
					{/each}
				</ol>
				{#if !follow}
					<button class="botao voltar" onclick={backToVoice} data-testid="follow">Seguir a voz</button>
				{/if}
			{:else}
				<ol class="lista capitulos">
					{#each t.chapters as c, i (i)}
						<li>
							<button onclick={() => player.seek(c.start)} aria-current={player.chapter === i ? 'true' : undefined}>
								<span class="titulo">{c.title}</span>
								<span class="meta"><time class="tempo">{clock(c.start)}</time> · {length(c.end - c.start)}</span>
							</button>
						</li>
					{:else}
						<li class="vazio">Este título não tem capítulos.</li>
					{/each}
				</ol>
			{/if}
		</section>
	</div>
{/if}

<style>
	.nada {
		padding: var(--espaco-10) 0;
	}
	.nada p {
		color: var(--esmaecido);
	}
	.ouvindo {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--espaco-6);
	}
	.painel {
		display: grid;
		gap: var(--espaco-4);
	}
	.capa {
		width: min(200px, 50%);
		margin: 0 auto;
	}
	.info {
		text-align: center;
	}
	.info .olho {
		margin: 0;
	}
	.info h1 {
		font-size: clamp(22px, 3vw, 28px);
	}
	.info h1 a {
		color: inherit;
		text-decoration: none;
	}
	.autor {
		margin: var(--espaco-1) 0 0;
		font-family: var(--font-leitura);
		font-style: italic;
		font-size: 17px;
	}
	.capitulo {
		margin: var(--espaco-2) 0 0;
		font-size: 14px;
		color: var(--esmaecido);
	}

	/* The controls stay at hand: fixed at the foot of a phone's screen, above
	   the bottom bar, while the text scrolls under them. */
	.ouvindo {
		--altura-controles: 132px;
		padding-bottom: var(--altura-controles);
	}
	.controles {
		position: fixed;
		inset: auto 0 var(--altura-barra);
		z-index: 4;
		padding: var(--espaco-2) var(--espaco-4) var(--espaco-2);
		background: var(--fundo);
		border-top: var(--traco) solid var(--borda);
		box-shadow: 0 -8px 24px rgba(0, 0, 0, 0.06);
	}
	.linha-tempo {
		position: relative;
	}
	.marca-capitulo {
		position: absolute;
		top: 4px;
		bottom: 4px;
		width: 2px;
		margin-left: -1px;
		background: var(--fundo);
		pointer-events: none;
		z-index: 1;
	}
	.agora-filme {
		display: flex;
		flex-direction: column;
		gap: var(--espaco-1);
		padding: var(--espaco-4);
		color: var(--faixa-texto);
		text-decoration: none;
		background: var(--faixa);
		border-radius: var(--raio-cartao);
	}
	.agora-filme .olho {
		margin: 0;
		color: var(--amarelo);
	}
	.agora-filme:hover strong {
		text-decoration: underline;
	}
	.palavra {
		transition: color 0.12s;
	}
	.palavra:not(.dita):not(.agora) {
		color: var(--esmaecido);
	}
	.palavra.agora {
		color: var(--texto);
		background: var(--grifo);
		color: var(--sobre-marca);
		border-radius: 3px;
		box-shadow: 0 0 0 2px var(--grifo);
	}
	.posicao {
		width: 100%;
		height: 24px;
		margin: 0;
		accent-color: var(--laranja);
		cursor: pointer;
	}
	.tempos {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.botoes {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--espaco-3);
		margin: 0;
	}
	.redondo {
		display: grid;
		place-items: center;
		width: var(--alvo);
		height: var(--alvo);
		padding: 0;
		color: var(--texto);
		background: none;
		border: 0;
		border-radius: var(--raio-pilula);
		cursor: pointer;
	}
	.redondo:hover:not(:disabled) {
		background: var(--chip);
	}
	.redondo:disabled {
		color: var(--borda-controle);
		cursor: default;
	}
	.redondo:focus-visible {
		outline: var(--traco-foco) solid var(--foco);
		outline-offset: 2px;
	}
	.principal {
		width: 56px;
		height: 56px;
		color: var(--fundo);
		background: var(--texto);
	}
	.principal:hover:not(:disabled) {
		background: var(--esmaecido);
	}
	.girando {
		width: 26px;
		height: 26px;
		border: 3px solid currentColor;
		border-right-color: transparent;
		border-radius: 50%;
		animation: gira 0.8s linear infinite;
	}
	@keyframes gira {
		to {
			transform: rotate(360deg);
		}
	}
	.velocidade {
		min-width: 56px;
		min-height: 28px;
		padding: 0 var(--espaco-2);
		font: inherit;
		font-size: 13px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
		color: var(--texto);
		background: var(--superficie);
		border: var(--traco) solid var(--borda-controle);
		border-radius: var(--raio-pilula);
		cursor: pointer;
	}
	.velocidade:hover {
		background: var(--chip);
	}
	.velocidade:focus-visible {
		outline: var(--traco-foco) solid var(--foco);
		outline-offset: 2px;
	}
	.erro {
		margin: var(--espaco-2) 0 0;
		text-align: center;
		color: var(--erro);
	}

	.junto {
		position: relative;
		min-width: 0;
	}
	.escolha {
		margin-bottom: var(--espaco-3);
	}
	.texto li > button {
		border: 0;
		background: none;
		color: var(--esmaecido);
		border-radius: var(--raio-controle);
		transition: color 0.2s, background 0.2s;
	}
	.texto li > button.dito {
		color: var(--texto);
		opacity: 0.75;
	}
	.texto li > button[aria-current='true'] {
		color: var(--texto);
		background: var(--chip);
		box-shadow: inset var(--traco-aba) 0 0 var(--laranja);
	}
	.cabeca h2 {
		margin: var(--espaco-6) 0 var(--espaco-2);
		padding: 0 var(--espaco-4);
		font-family: var(--font-uol);
		font-size: 13px;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--link);
	}
	.cabeca:first-child h2 {
		margin-top: 0;
	}
	.voltar {
		position: sticky;
		bottom: calc(var(--altura-barra) + var(--altura-controles) + var(--espaco-3));
		display: flex;
		margin: var(--espaco-3) auto 0;
		border-radius: var(--raio-pilula);
	}
	.capitulos {
		border: var(--traco) solid var(--borda);
		border-radius: var(--raio-cartao);
		overflow: hidden;
		background: var(--superficie);
	}
	.capitulos button {
		cursor: pointer;
		border: 0;
		font: inherit;
	}
	.vazio {
		padding: var(--espaco-4);
	}

	/* On a wide screen: the player on the left, staying put, and the text on
	   the right. */
	@media (min-width: 901px) {
		.ouvindo {
			grid-template-columns: 340px minmax(0, 1fr);
			gap: var(--espaco-10);
			align-items: start;
		}
		.painel {
			position: sticky;
			top: var(--espaco-5);
		}
		.capa {
			width: min(260px, 100%);
		}
		.ouvindo {
			padding-bottom: 0;
		}
		.controles {
			position: static;
			padding: 0;
			background: none;
			border: 0;
			box-shadow: none;
		}
		.botoes {
			margin-top: var(--espaco-2);
		}
		.voltar {
			bottom: var(--espaco-5);
		}
	}
</style>
