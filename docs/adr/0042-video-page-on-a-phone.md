# A página do vídeo no celular

A página do vídeo era uma coluna só: o player, a transcrição, o resumo, os cortes (cada um num cartão com todas as opções de exportar à vista), as etapas e os detalhes, um embaixo do outro. No celular isso dava muitas telas de rolagem, e o vídeo sumia assim que alguém descia para ler ou cortar. O protótipo escolhido em dezembro de 2026 (docs/adr/0041) resolve isso com o vídeo parado no alto e uma coisa por vez embaixo. Este é o segundo dos quatro passos.

**Decisão: a página do vídeo cabe na tela, com o vídeo no alto e quatro vistas em abas, e passa para o português.**

**A tela que cabe na tela:**

- A raiz da página leva a classe `tela-cheia`, e o `main` que a contém ocupa a altura entre o topo e a barra inferior (`app.css`). Nada rola na página: rola a vista escolhida, por dentro.
- O vídeo fica no Quadro do sistema, com no máximo 40% da altura da tela.
- As quatro vistas ficam montadas, uma sobre a outra, e só a escolhida aparece. Assim cada uma guarda a rolagem e o que estava aberto, e voltar para a transcrição não perde o lugar da leitura.
- No celular, a faixa do topo mostra a seta de voltar, o nome do arquivo e uma linha com o estado (enquanto não está pronto), o dia, a duração e o idioma. A página entrega isso à moldura por `usePageTop` (`page-top.svelte.ts`). Em tela larga a página mostra o próprio título.

**As vistas:** **Transcrição**, **Cortes · N**, **Resumo** e **Detalhes**. A página abre na Transcrição, ou em Detalhes enquanto a transcrição não existe, porque é lá que estão as etapas em andamento. O protótipo tinha três abas; a quarta, Detalhes, recebe o que ele não mostrava: as etapas com os registros, a escolha da qualidade, os dados do arquivo e apagar o vídeo.

**Transcrição:**

- As falas vão na fonte de leitura, com o tempo em mono. A fala que toca leva a marca do sistema.
- O campo de achar fica parado no alto, com "n de N" e os botões de anterior e próximo.
- **Marcar citação** fica no pé. Ao marcar, as palavras viram botões e as marcadas levam o grifo. A barra do pé diz o que tocar e depois mostra o intervalo, **Ouvir** e **Criar corte →**.
- O campo de título saiu da barra: o corte nasce com a citação como título, e o título muda depois, em Editar. É um campo a menos no caminho mais usado.
- Criar o corte abre a vista Cortes, com ele escolhido.

**Cortes:**

- A lista tem dois grupos: **Suas citações**, na ordem do vídeo, e **Sugestões da IA**, da maior nota para a menor. Cada linha tem o título, o intervalo, a duração, a nota e o estado das exportações em símbolo e palavra.
- Tocar numa linha escolhe o corte. O player mostra o começo dele, sem tocar, e a barra do corte aparece no pé, com o botão de ver, **Editar** e a ação principal.
- A ação principal muda com o estado, e é a única com o botão principal: **Exportar →** sem arquivo, **Baixar** com arquivo pronto, **Exportar de novo** quando os arquivos são de antes da edição.
- As escolhas de exportação são uma só para a página (`ExportChoices`), e agora incluem o formato. Quem exporta dez cortes escolhe uma vez.

**Duas gavetas, não uma:**

- **Exportar corte** tem os arquivos já feitos (ver ali mesmo e baixar), o preset, o formato, a legenda, os cortes secos e o botão "Exportar {formato} →". O estilo, o idioma, a posição, a cor e as maiúsculas ficam em **Mais opções de legenda**, fechadas de início.
- **Editar corte** tem o título, o início e o fim (frase anterior, próxima frase, −1 s, +1 s), **Ouvir**, **Salvar** e, no fim, **Apagar corte**.
- O plano punha o ajuste de início e fim na gaveta de exportar. Ficou separado porque são duas tarefas: ajustar muda o corte, e os arquivos antigos passam a valer menos; exportar não muda nada. Juntas, a gaveta não cabia num celular sem rolar até o botão.
- A gaveta é um `dialog` modal: o navegador prende o foco, devolve-o a quem abriu e fecha no Esc. O toque no véu também fecha.

**Detalhes:**

- As etapas são a linha do tempo do sistema, com o estado em símbolo e palavra, a duração ou a porcentagem, os registros ao tocar e **Rodar de novo**.
- Os nomes das etapas vêm da tabela de tipos de job (`packages/job-contracts/registry.go`), que passou para o português: "Codificação do vídeo", "Sugestão de cortes". O `label` é texto para pessoas, e o painel é quem o mostra. O `name` continua em inglês, e as mensagens de erro da API passaram a usar o `name`.
- A escolha da qualidade saiu de baixo do player e veio para cá. É uma escolha rara, e ali ela custava uma linha de tela o tempo todo.

**O que entrou no DS uol** (primeiro no sistema, depois na cópia):

- `botao perigo`, para apagar: contorno e texto na cor de erro, nunca cheio.
- `abas muitas`, para quatro ou mais abas, que cabem em 320 px.
- `button.palavra` nas Falas, a palavra que se toca ao marcar uma citação, com o grifo quando marcada.
- `estado erro` e `estado atencao`, e o `video` do Quadro inteiro, sem cortar.

**Idioma:** a página do vídeo está em português: rótulos, estados, datas, números com vírgula e nomes de idiomas (`format.ts`). A busca e os presets ainda estão em inglês e usam as versões antigas dos mesmos nomes (`captionStyleLabelEn`, `languageNameEn`), que saem no passo 4.

**Limites conhecidos:**

- Em tela larga a página usa a mesma estrutura, na coluna de 960 px. As duas colunas e a tabela de cortes são o passo 3.
- A página de uso de IA, ainda em inglês, mostra os nomes das etapas em português até o passo 4.
- Os registros das etapas e as mensagens de erro da API continuam em inglês.
- No Safari do iPhone o vídeo toca pelo HLS do próprio navegador, que não deixa escolher a qualidade; a escolha não aparece lá.
- Não foi conferido num celular de verdade, só no Chromium em 320 e 390 px.
- A UOL Text continua fora do repositório enquanto ele for público (docs/adr/0041).
