# Uma matéria do UOL pelo endereço

Para pôr uma matéria no app de ouvir, alguém tinha de copiar o texto da página, limpar e mandar para `POST /texts` (docs/adr/0045). Na demo e no dia a dia, o natural é colar o link: "quero ouvir esta matéria", ou "quero o resumo dela em dois minutos".

**Decisão: `POST /texts` aceita `{"url": "https://..."}` no lugar de `text`. A API lê a página na hora, antes de criar o asset: tira dela o texto da matéria, o título, o autor, a editoria e a imagem, e segue o caminho de qualquer texto (Roteiro, Narração, Áudio para ouvir). Só páginas do UOL são lidas.**

**Como a página é lida** (`apps/api/internal/page`):

- **Os metadados** que os portais de notícia põem na página para buscadores e redes:
  - o JSON-LD `NewsArticle` (ou `Article` e parentes), sozinho, numa lista ou num `@graph`: `headline`, `author`, `articleSection`, `image`, `description` e, quando há, `articleBody`;
  - as meta tags `og:title`, `og:image`, `og:description`, `article:section` e `author`, quando falta o JSON-LD.
- **O texto da matéria** sai do HTML:
  - o elemento com mais texto em parágrafos (`<p>` com pelo menos 40 letras) é o corpo;
  - dele saem os parágrafos, as citações e os intertítulos (`<h2>`, `<h3>`, que viram capítulos);
  - ficam de fora menus, rodapés, figuras e legendas, anúncios, "leia também", links relacionados, botões de compartilhar e tudo marcado como oculto, pela tag ou pela classe.
- Quando o `articleBody` do JSON-LD é claramente mais longo que o HTML (uma página montada por script), ele vale, dividido em parágrafos.
- O título perde o nome do site ("... - UOL Notícias"). Sem editoria nos metadados, ela vem do endereço: `economia.uol.com.br` vira Economia, `/esporte/` vira Esporte.
- A página é decodificada pelo charset que declara: páginas antigas em ISO-8859-1 também funcionam.

**Só o UOL, e por quê:**

- Os sites lidos estão em `PAGE_HOSTS` (por padrão `uol.com.br`, com os subdomínios). O endereço é checado antes de buscar e de novo em cada redirecionamento: uma página que leva para fora é recusada.
- Também ficam de fora endereços com usuário e senha, outras portas e outros protocolos.
- Assim a API não vira um jeito de buscar endereços quaisquer, inclusive internos, para quem pedir. E o produto é sobre conteúdo do UOL.

**O que o pedido ganha:**

- Os campos do catálogo vazios no pedido vêm da página: título, autor, categoria, descrição e capa. O que o pedido traz vale mais.
- O endereço fica no catálogo (`catalog_entries.source_url`, `sourceUrl` na API), e o app de ouvir mostra **Ler a matéria no UOL**.
- O formato é `article`, lido na íntegra ou resumido.
- O resumo é de 2 minutos por padrão, e o mínimo de qualquer resumo baixa de 3 para 1 minuto. Para uma matéria, o resumo tem no máximo metade das palavras dela: um resumo do tamanho da matéria não é resumo.
- O modelo recebe um pedido próprio para notícia: começar pelo fato principal (o quê, quem, quando, onde), depois o contexto e as consequências, as citações com quem disse, sem opinião. Até 3 minutos, um capítulo só.

**Os erros** dizem o que aconteceu, e o painel os traduz:

- endereço de outro site, ou que leva para outro site: 400;
- página sem o texto (só para assinantes, galeria, vídeo, menos de 400 letras), página que não existe, ou que não é HTML: 400;
- site fora do ar ou lento (20 s): 503, e vale tentar de novo.

**Onde se usa:**

- No painel, na página **Enviar**: um campo para o endereço e a escolha entre o resumo de uns 2 minutos e a matéria inteira.
- No terminal: `make url URL=https://... [MODE=full MINUTES=2]`.

**O que fica de fora:**

- Matérias só para assinantes: só o trecho aberto está na página, e a API recusa em vez de resumir meia matéria.
- Ler a página no navegador de quem pede, para passar pelo login de assinante.
- Vários endereços num resumo só ("o UOL em 5 minutos"). É o próximo passo natural: um capítulo por matéria.
- Acompanhar uma página que muda depois (uma matéria corrigida): o texto é o do momento em que foi lida.

**Consequências:**

- O leitor depende de como o UOL monta as páginas. Se mudar, os metadados (JSON-LD e `og:`) são o que menos muda, e o corpo é achado pelo texto, não por uma classe fixa.
- A API faz uma chamada de rede dentro de um pedido. Ela tem tempo e tamanho limitados (20 s e 5 MB).
- O site pode recusar robôs. A API se apresenta com um `User-Agent` próprio e pede a página em português.
- Os testes usam páginas de exemplo no formato dos portais. Nenhuma página real foi lida nos testes.
