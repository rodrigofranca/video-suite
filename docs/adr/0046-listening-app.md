# O app de ouvir

A API já tinha o catálogo, os capítulos e o texto com os tempos (docs/adr/0045), mas ninguém via nada disso: o painel é a ferramenta de quem processa vídeos, não de quem ouve. Para apresentar o produto, e para alguém de fora entender em um minuto, faltava a cara de um app de ouvir, como os de resumo de livros em áudio.

**Decisão: um segundo app, `apps/listener`, separado do painel: SvelteKit, só no navegador, com o mesmo DS uol, falando só com a parte pública da API (o catálogo e a busca). Ele roda na porta 5174 ao lado do painel (5173), no `make demo` e no `make dev-listener`.**

**Por que separado do painel:**

- Quem ouve e quem publica são pessoas diferentes. O painel tem envio, presets, cortes e custos; o app tem só o que se ouve.
- O app pode mudar de cara para o pitch sem mexer no painel, e o painel não ganha telas que não usa.
- O que é igual não se repete. O design system é a cópia do painel (`apps/dashboard/src/lib/ds`, pelo apelido `$ds`), não uma segunda. O app só tem regras próprias de layout (`src/app.css`).

**As telas:**

- **Início:**
  - Um destaque: o microbook mais novo, ou o primeiro título.
  - As categorias, como botões em pílula. A escolhida fica no endereço (`?categoria=`).
  - **Continue ouvindo**.
  - Uma fileira por formato, nesta ordem: microbooks, podcasts, documentários, audiolivros e artigos.
  - No celular, as fileiras rolam de lado. Em tela larga, viram uma grade de cinco.
- **Título** (`/titulo/{id}`):
  - A capa, o formato e a categoria, o autor, a duração, os capítulos e se a voz é sintética.
  - **Ouvir**, ou **Continuar de 4:12** com **Do começo**.
  - A descrição e os assuntos.
  - Os capítulos com o início e a duração; cada um começa a tocar dali.
- **Ouvindo** (`/ouvindo`): o player.
  - A capa e o capítulo atual.
  - A barra de posição.
  - Os botões: capítulo anterior, -15 s, tocar, +30 s e próximo capítulo.
  - Um botão que passa pelas velocidades: 0,8×, 1×, 1,25×, 1,5× e 2×.
  - Ao lado, o **texto acompanhando a voz**:
    - os parágrafos da narração, ou os segmentos da transcrição num vídeo ou podcast;
    - o trecho que está sendo dito marcado com a barra laranja e mantido no meio da tela;
    - um toque num trecho vai para ele;
    - se a pessoa rola o texto, ele para de seguir a voz até ela tocar em **Seguir a voz**.
  - No celular, os controles ficam fixos no pé da tela, acima da barra de navegação, e o texto rola por baixo. Em tela larga, o player fica parado à esquerda e o texto à direita.
  - Teclado: espaço toca e pausa; as setas voltam 15 s e avançam 30 s.
- **Buscar** (`/buscar?q=`):
  - A busca do arquivo (docs/adr/0038), só com o que está no catálogo.
  - Cada momento achado abre o player naquele segundo.
- **Biblioteca:** o que está pela metade, com quanto falta, e o que foi ouvido até o fim. Cada título sai da lista com um toque.

**O player:**

- Um só elemento `<audio>`, no layout. O título continua tocando de tela em tela, e a barra do que está tocando fica no pé de todas as telas, menos a do player.
- O estado fica num objeto (`lib/player.svelte.ts`) que as telas leem e comandam.
- Os botões da tela de bloqueio e dos fones (Media Session) tocam, pausam, voltam, avançam e pulam capítulos.
- O áudio vem direto do armazenamento (`listen/audio.m4a`, público). Pular para um trecho precisa que o servidor aceite pedidos parciais (`Range`), o que o S3 e o RustFS aceitam.

**O progresso fica no navegador** (`localStorage`), porque não há contas:

- Onde cada título parou, gravado a cada 5 s, ao pausar e ao sair da página.
- Um título é ouvido quando falta menos de 20 s, ou passou de 98%. Da próxima vez, ele começa do zero.
- Ao continuar, ele volta 2 s, para retomar a frase.
- Só grava depois que o título tocou ou mudou de posição. Assim, recarregar a página não anda o lugar para trás.
- Ao recarregar, o último título volta pausado onde parou, na barra do que está tocando.
- A velocidade escolhida também fica guardada.

**Capas:**

- A capa é a imagem da entrada do catálogo, ou o quadro do vídeo.
- Sem nenhuma das duas, a capa é desenhada:
  - o nome do título sobre uma das cores da marca (amarelo, laranja, vermelho ou a faixa escura), sempre a mesma para cada título;
  - com a linha das três cores no alto;
  - num tamanho pequeno, só as iniciais.

**A API:** o CORS aceita mais de uma origem, separadas por vírgula (`DASHBOARD_ORIGIN=http://localhost:5173,http://localhost:5174`), e o CORS do armazenamento inclui as portas do app.

**O que fica de fora:**

- Contas, progresso entre aparelhos, favoritos e baixar para ouvir sem internet.
- O timer para dormir e as notas no texto.
- Um modo de demonstração sem a API. Para ver as telas sem o resto, a API pode ser simulada no navegador, como nos testes visuais.

**Consequências:**

- O DS fica num lugar só. Mudar `apps/dashboard/src/lib/ds` muda os dois apps, e a imagem do app copia essa pasta junto (`infra/docker/listener.Dockerfile`).
- `make test` também roda a checagem de tipos e os testes do app (`make test-listener`).
- As regras que as telas mostram têm testes: nomes dos formatos, durações, onde um título está, capítulo anterior e próximo, progresso e iniciais (`src/lib/*.test.ts`).
