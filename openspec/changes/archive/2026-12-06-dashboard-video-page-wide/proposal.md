# Proposal

## Why

Em tela larga, a página do vídeo usava a estrutura do celular numa coluna estreita: sobrava tela, e ler a transcrição escondia os cortes. Este é o terceiro dos quatro passos do visual novo (docs/adr/0041): a página como no protótipo de computador.

## What Changes

- A partir de 1200 px, duas colunas que cabem na tela: o vídeo com **Cortes** e **Detalhes** embaixo, e **Transcrição** e **Resumo** ao lado.
- Os cortes numa tabela, com o próximo passo em cada linha e a barra do corte escolhido no pé, numa linha só.
- A página vai até 1440 px, e o topo acompanha.
- O topo deixa de ter 2 px a mais do que as páginas esperam.

## Capabilities

### Modified Capabilities

- `dashboard`: a página do vídeo em tela larga.

## Impact

- Código: `apps/dashboard` (`routes/assets/[id]`, `Clips.svelte`, `ClipBar.svelte`, `Tabs.svelte`, `clips.ts`, `app.css`, `routes/+layout.svelte`).
- Docs: ADR 0043, README, docs/README, demo e backlog.
