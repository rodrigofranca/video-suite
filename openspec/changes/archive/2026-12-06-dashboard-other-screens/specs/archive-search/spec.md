## MODIFIED Requirements

### Requirement: Ir ao momento
No painel, a busca SHALL estar no topo em tela larga e, no celular, em **Buscar**, na barra inferior, e a lista de vídeos SHALL ter uma caixa de busca. A busca SHALL ficar no endereço (`/search?q=`). Cada momento SHALL abrir o vídeo com `?t=` (segundos) e `&q=`: o player SHALL começar ali, a transcrição SHALL rolar até o trecho e marcá-lo, e a volta da página do vídeo SHALL levar aos resultados ("Resultados de “…”").

#### Scenario: Abrir um momento
- **WHEN** o usuário toca num momento em 2:00 de um resultado
- **THEN** o vídeo SHALL abrir parado em 2:00, com o trecho marcado e visível na transcrição
