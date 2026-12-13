# Um app de ouvir só: o apps/listener com a curadoria e o ouvinte

Depois do hackathon havia dois fronts de escuta. O `apps/listener` (docs/adr/0046), em SvelteKit e no design system do painel, guardava o progresso só no navegador e não sabia da curadoria. O ouça+, feito em React para o evento, mostrava a curadoria e grifava a palavra dita, mas usava outro design system e a fonte interna, e ficou no repositório do evento. A API ganhou a curadoria e o estado de cada ouvinte (docs/adr/0049), mas nenhum front daqui a usava.

**Decisão: o `apps/listener` é o único app de ouvir. Ele usa as rotas de curadoria e de ouvinte, e trouxe do ouça+ a leitura palavra por palavra e a capa tipográfica. O ouça+ não volta.**

**Quem ouve** (`src/lib/listener.ts`):

- Na primeira visita, o app cria um identificador (`ouvinte-` e 16 dígitos hexadecimais), guarda em `localStorage` e manda em todo pedido no cabeçalho `X-Listener`.
- Sem `localStorage` (navegação privada que o bloqueia), o app funciona sem guardar nada.

**Onde cada título parou** (`src/lib/progress.ts`, `src/lib/player.svelte.ts`):

- O navegador continua guardando a posição a cada poucos segundos, para responder na hora e funcionar sem a API.
- O app manda a posição para a API (`PUT /me/progress/{id}`) a cada 10 s, ao pausar, ao terminar e ao fechar a aba (com `keepalive`).
- Ao abrir, o app junta o que o navegador sabe com o `GET /me`: para cada título vale a posição mais nova. O que só o navegador sabia, inclusive o progresso de antes desta mudança, vai para a API.
- "Tirar da biblioteca" zera a posição também na API.

**Nota e lista:**

- Na página do título, **Guardar na lista** (`PUT` e `DELETE /me/saved/{id}`) e uma nota de 1 a 5 estrelas (`PUT /me/ratings/{id}`). Tocar de novo na mesma nota tira a nota.
- A tela muda na hora. Se a API recusar, ela volta ao que era e avisa.
- A Biblioteca ganhou **Minha lista**, entre **Ouvindo** e **Ouvidos**, e mostra a nota de cada título.

**As telas com a curadoria:**

- **Início:** o destaque e os trilhos vêm de `GET /home`, e o destaque mostra a duração da sessão dupla. **Continue ouvindo** é calculado no app, para mudar assim que algo é ouvido. Com uma categoria escolhida, ou com uma API sem `/home`, as fileiras continuam por formato.
- **Capa:** a tipográfica da curadoria (as linhas e o tom: amarelo, laranja, vermelho, papel ou escuro), no formato 3:4, com o autor, o rótulo e a duração no pé. Sem curadoria, a capa sai do título.
- **Título:** o rótulo (resumo, audiolivro, conto...), gênero e ano, e dois quadros:
  - **Ouça o livro, veja o filme**: o filme, a duração da sessão dupla e **Ver o filme**;
  - **Continue no UOL**: o link para a editoria e o motivo.
- Os capítulos já ouvidos ganham ✓.

**O player:**

- No trecho que está sendo dito, a palavra dita fica grifada. As palavras antes dela ficam escuras e as de depois, apagadas.
- A API dá o tempo de cada frase (`sentences`), não de cada palavra. O app reparte o tempo da frase pelas letras de cada palavra, com uma pausa a mais depois de vírgula e de ponto, como fazia o ouça+.
- O grifo segue o tempo do áudio a cada quadro da tela, não só nos `timeupdate`, que chegam poucas vezes por segundo.
- A linha do tempo mostra onde começa cada capítulo.
- No fim de um título com filme, aparece **Sessão dupla · Agora, o filme**.

**O filme** (`/filme/{id}`):

- Quando a curadoria aponta um vídeo desta plataforma, o filme é uma playlist HLS, e o app a toca na própria página, com hls.js. O Safari toca HLS sozinho. O áudio para quando o filme abre.
- Quando o filme é o endereço de um serviço de streaming, **Ver o filme** abre esse endereço numa nova aba.

**Por que assim:**

- Um front só: o mesmo design system do painel e nenhuma fonte interna no repositório (docs/adr/0046).
- O navegador continua sendo a primeira memória, então o app não fica mais lento nem para de funcionar sem a API. A API soma entre aparelhos e entre ouvintes, como a ADR 0049 queria.
- O grifo por palavra era o que mais chamava a atenção no ouça+, e não precisa de nada novo na API.

**O que fica de fora:**

- O mesmo ouvinte em dois aparelhos: cada navegador tem o seu identificador até existir conta.
- Grifos e reações por trecho.
- O player de vídeo dos podcasts gravados em estúdio, que o ouça+ esboçou: o app continua só de áudio, e só o filme da sessão dupla é vídeo.
