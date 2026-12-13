# API de escuta: catálogo, curadoria e ouvintes

O que um front de escuta chama: o `apps/listener` usa todas estas rotas ([ADR 0050](adr/0050-app-do-ouvinte-unificado.md)), e um protótipo, como o do Figma Make, pode usar as mesmas. A decisão está na [ADR 0049](adr/0049-curadoria-e-ouvintes.md). Base: `http://localhost:8080`, ou o endereço que `make tunel` imprime ([tunel.md](tunel.md)). O CORS aceita qualquer site e qualquer cabeçalho que o navegador pedir.

## Quem está ouvindo

Não há login. O front cria um identificador aleatório uma vez (6 a 64 letras, números, `-` ou `_`), guarda no `localStorage` e manda em todo pedido:

```
X-Listener: ouvinte-3f9a1c2b
```

Sem ele, as rotas de catálogo funcionam, mas não trazem o campo `me`, e as rotas `/me` respondem 400.

## Rotas

| Rota | Tela | O que faz |
|---|---|---|
| `GET /home` | Início | O destaque e os trilhos |
| `GET /catalog?hasFilm=true&category=&format=` | Trilhos, busca | Lista de títulos |
| `GET /catalog/{id}` | Página do título, players | O título com capítulos e frases no tempo |
| `PUT /me/progress/{id}` | Player | `{"position": 312.5, "finished": false}` a cada ~10 s e ao pausar |
| `PUT /me/ratings/{id}` | Nota | `{"stars": 1..5}`, ou `0` para tirar |
| `PUT /me/saved/{id}` e `DELETE /me/saved/{id}` | Guardar na lista | Sem corpo |
| `GET /me` | Minha lista | `{listening, finished, saved, rated}`, cada um uma lista de títulos |
| `PUT /assets/{id}/extras` | Curadoria | Ano, gênero, capa, vínculo UOL e filme (abaixo) |

As rotas `PUT /me/...` respondem 204.

## Um título

```json
{
  "id": "…", "title": "Dom Casmurro", "author": "Machado de Assis",
  "format": "microbook", "label": "resumo",
  "year": 1899, "genre": "romance", "featured": true,
  "category": "Literatura brasileira", "description": "…",
  "cover": {"lines": ["DOM", "CAS", "MUR", "RO"], "tone": "laranja"},
  "audioUrl": "http://localhost:9000/ultramedia/assets/…/listen/audio.m4a",
  "durationSeconds": 720,
  "uol": {"label": "UOL Educação", "why": "Machado de Assis é presença constante nos vestibulares.", "url": "https://educacao.uol.com.br/"},
  "film": {"title": "Capitu", "year": 1968, "director": "Paulo César Saraceni",
           "durationSeconds": 6300, "imageUrl": "", "playUrl": "…/hls/index.m3u8"},
  "sessionSeconds": 7020,
  "me": {"position": 42.5, "finished": false, "stars": 5, "saved": true}
}
```

- `label`: `resumo`, `audiolivro`, `conto`, `podcast`, `documentário` ou `artigo`, como na tela.
- `cover.tone`: `amarelo`, `laranja`, `vermelho`, `papel` ou `escuro`. Sem curadoria, a capa sai do próprio título.
- `film.playUrl`: um endereço do UOL Play, ou uma playlist HLS (`.m3u8`) nossa, quando a curadoria aponta um vídeo da plataforma no lugar do filme (o da demo). Para tocar `.m3u8` no Chrome, use hls.js.
- `sessionSeconds`: o resumo mais o filme, para "Começar a sessão dupla · 1 h 57".
- `uol`, `film` e `me` podem vir `null` ou ausentes.

## `GET /catalog/{id}`: o player

O título acima, mais:

```json
{
  "chapters": [{"title": "Capítulo 1", "start": 0, "end": 14}],
  "passages": [{"start": 3, "end": 13, "text": "parágrafo inteiro…", "chapter": 0}],
  "sentences": [
    {"start": 3, "end": 10.4, "text": "Uma noite destas, vindo da cidade, encontrei um rapaz.", "chapter": 0},
    {"start": 10.4, "end": 13, "text": "O Dr. Bento sorriu!", "chapter": 0}
  ],
  "subtitlesUrl": null,
  "narrator": "edge/pt-BR-FranciscaNeural"
}
```

- Frase atual: a de `start <= currentTime < end`. Mostre a anterior e a próxima em volta.
- Palavra grifada: os tempos são da frase, não da palavra. Para grifar, divida a frase pelo número de letras de cada palavra.
- "✓ ouvido" num capítulo: `me.finished`, ou `chapter.end <= me.position`.
- `subtitlesUrl`: a legenda WebVTT, quando a transcrição já rodou.

## `GET /home`

```json
{
  "featured": { título },
  "rails": [
    {"id": "continuar", "title": "Continue ouvindo", "subtitle": "…", "items": [títulos]},
    {"id": "ouvir", "title": "Para ouvir", "items": […]},
    {"id": "livro-e-filme", "title": "Ouça o livro, veja o filme", "items": […]},
    {"id": "podcasts", "title": "Podcasts e documentários do UOL", "items": […]}
  ]
}
```

Um trilho vazio não aparece.

## Carregar a demo

```sh
make demo
make obras                        # as 18 obras, já com a curadoria, sem chave
make obras QUAIS=extras           # só reenvia a curadoria (ano, capa, UOL, filme)
make tunel                        # o endereço público para o Figma Make
```

O vídeo do filme: envie um vídeo qualquer pelo painel (http://localhost:5173) e, quando ficar pronto, rode `make obras QUAIS=extras FILME=<id do vídeo>`. Todos os filmes passam a tocar esse vídeo.

As durações dos filmes em `docs/exemplos/obras/catalogo.json` são aproximadas, e nenhum deles foi confirmado no catálogo do UOL Play.
