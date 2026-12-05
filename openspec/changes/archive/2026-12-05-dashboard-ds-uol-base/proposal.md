# Proposal

## Why

O visual do painel era provisório. Em dezembro de 2026 foi escolhido, em protótipos, o do sistema de design uol. Este é o primeiro de quatro passos para levar esse visual ao painel de verdade: a base, em que todas as telas mudam de aparência e nenhuma muda de lugar.

## What Changes

- O DS uol dentro do painel: tokens, componentes e fontes copiados do sistema, com `tokens.css` gerado de `tokens.json` e um teste que confere um com o outro.
- Os tokens do sistema no lugar das cores antigas, em todos os componentes.
- Tema claro e escuro pelo `data-theme`, seguindo o sistema operacional.
- A moldura nova, em português: barra inferior no celular e topo compacto com a busca em tela larga.
- Toda miniatura pedida com CORS, para o player não abrir sem a capa depois de passar pela lista.

## Capabilities

### Modified Capabilities

- `dashboard`: a moldura, o tema e o lugar da busca.

## Impact

- Código: `apps/dashboard` (`src/lib/ds`, `src/app.css`, `src/app.html`, `routes/+layout.svelte`, as cores dos componentes, `scripts/ds-tokens.mjs`).
- Docs: ADR 0041, README, docs/README, demo e backlog.
