# Proposal

## Why

Depois da página do vídeo, as outras telas ainda eram as de antes do visual novo: em inglês, com os botões e os cartões antigos. Este é o quarto e último passo do visual novo (docs/adr/0041).

## What Changes

- A lista de vídeos, o envio, a busca, os presets com a biblioteca e o uso de IA em português, feitos das peças do DS uol.
- A lista de vídeos só diz o estado de quem não está pronto; apagar um preset pede a confirmação no cartão; o custo se escreve igual na tabela e no gráfico.
- Saem as classes antigas de `app.css`, o `StatusBadge` e as versões em inglês dos nomes. `lang="pt-BR"` vai para o `<html>`.
- O DS uol ganha o Progresso, o campo de arquivo e a Escolha com cinco opções.

## Capabilities

### Modified Capabilities

- `dashboard`: as outras telas, e o painel inteiro em português.
- `archive-search`: onde a busca fica no painel e a volta aos resultados.

## Impact

- Código: `apps/dashboard` (`routes/assets`, `routes/upload`, `routes/search`, `routes/presets`, `routes/usage`, `PresetForm.svelte`, `Library.svelte`, `UsageChart.svelte`, `JobList.svelte`, `format.ts`, `presets.ts`, `search.ts`, `library.ts`, `api.ts`, `app.css`, `app.html`, `lib/ds/bundle.css`).
- Docs: ADR 0044, README, docs/README, demo e backlog.
