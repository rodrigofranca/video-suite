# Proposal

## Why

No celular, a página do vídeo era uma coluna longa, e o vídeo sumia assim que alguém descia para ler a transcrição ou exportar um corte. Este é o segundo dos quatro passos do visual novo (docs/adr/0041): a página do vídeo como no protótipo, pensada primeiro para o celular.

## What Changes

- A página cabe na tela: o vídeo no alto e quatro vistas em abas (Transcrição, Cortes, Resumo, Detalhes), cada uma rolando por dentro e guardando o seu lugar.
- No celular, o topo mostra o nome do vídeo, a seta de voltar e uma linha de detalhe.
- A transcrição na fonte de leitura, com o campo de achar no alto e **Marcar citação** no pé; o corte nasce com a citação como título.
- Os cortes numa lista em dois grupos, com a barra do corte escolhido no pé.
- Duas gavetas: **Exportar corte** (arquivos, preset, formato, legenda, cortes secos) e **Editar corte** (título, início, fim, apagar).
- As etapas como linha do tempo, com os nomes em português vindos da tabela de tipos de job; a escolha da qualidade em Detalhes.
- O DS uol ganha o botão de perigo, as abas para quatro ou mais, a palavra que se toca nas Falas e dois estados.
- A página do vídeo passa para o português.

## Capabilities

### Modified Capabilities

- `dashboard`: a página do vídeo.
- `quote-clips`: marcar a citação e achar na transcrição.
- `asset-api`: o `label` dos jobs em português.

## Impact

- Código: `apps/dashboard` (`routes/assets/[id]`, os componentes da página, `format.ts`, `clips.ts`, `jobs.ts`, `quote.ts`, `page-top.svelte.ts`, `src/lib/ds/bundle.css`), `packages/job-contracts` (os rótulos), `apps/api` (a mensagem de "rodar de novo").
- Docs: ADR 0042, README, docs/README, demo e backlog.
