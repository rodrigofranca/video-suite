# Curadoria, ouvintes e a API sem a stack de IA

O catálogo de escuta (docs/adr/0045) tinha o que a narração gera: título, autor, formato, capítulos e trechos. As telas feitas no hackathon (um app de audiolivros dentro de um serviço de streaming) pediam mais coisas: ano e gênero da obra, uma capa mesmo sem imagem, um título em destaque, um link para continuar no UOL, o filme que o livro virou, a frase atual com a palavra grifada e o que cada pessoa já ouviu, avaliou e guardou. O trabalho foi feito à parte, no repositório do evento, e voltou para cá depois.

**Decisão: a API guarda a curadoria de cada título e o estado de cada ouvinte, entrega o texto também em frases com tempo, e pode rodar sem a stack de IA.**

**Curadoria** (`title_extras`, migração 0026; `PUT /assets/{id}/extras`):

- `year`, `genre`, `featured` e a capa tipográfica: `coverLines` (as linhas do título) e `coverTone` (`amarelo`, `laranja`, `vermelho`, `papel` ou `escuro`). Sem capa na curadoria, a API monta uma a partir do título.
- `links.uol`: para onde continuar no UOL (`label`, `why`, `url`).
- `links.film`: o filme da obra (`title`, `year`, `director`, `durationSeconds`, `imageUrl`, `playUrl`). `playAssetId` aponta um vídeo desta plataforma no lugar do filme, e então `playUrl` vira o HLS dele. A API soma a duração do áudio e do filme em `sessionSeconds` (a "sessão dupla").
- Cada título do catálogo ganha também um `label` para a tela: `resumo`, `audiolivro`, `conto`, `podcast`, `documentário` ou `artigo`.
- `make obras` envia a curadoria das 18 obras de demonstração (`docs/exemplos/obras/catalogo.json`); `QUAIS=extras` envia só a curadoria.

**Ouvintes** (`listener_progress`, `listener_ratings`, `listener_saved`):

- Não há login. O front gera um identificador aleatório (6 a 64 letras, números, `-` ou `_`), guarda no aparelho e manda em todo pedido no cabeçalho `X-Listener` (ou `?listener=`). Uma conta, no futuro, só troca de onde vem esse identificador.
- `PUT /me/progress/{id}` (`position`, `finished`), `PUT /me/ratings/{id}` (`stars`, de 1 a 5), `PUT` e `DELETE /me/saved/{id}`, e `GET /me` com tudo junto.
- Com o identificador, cada título do catálogo traz `me`: posição, se terminou, a nota e se está guardado.

**Vitrine e texto** (`GET /home`, `GET /catalog/{id}`):

- `GET /home` devolve o destaque e os trilhos: "Continue ouvindo" (do ouvinte), os livros, os livros com filme e os podcasts e documentários. `GET /catalog?hasFilm=true` filtra os títulos com filme.
- `GET /catalog/{id}` traz, além dos trechos, `sentences`: as frases de cada trecho, com o tempo repartido pelo tamanho de cada uma, para mostrar a anterior, a atual e a próxima. Traz também `subtitlesUrl`, a legenda WebVTT da transcrição, quando existe.

**Arquivos e CORS:**

- `/files/<bucket>/<key>` repassa o armazenamento pela própria API (só `GET` e `HEAD`). Com um túnel só (`scripts/tunel.sh`, docs/tunel.md), um front hospedado fora alcança a API, o áudio e o vídeo; `PUBLIC_FILES_URL` faz os endereços de arquivo apontarem para ele.
- `DASHBOARD_ORIGIN=*` libera qualquer site. O `docker-compose.yml` usa `*`, porque os protótipos rodam em domínios que mudam. Fora da demo, liste as origens.

**A API sem a stack de IA** (`AI_ENABLED=false`, `make demo-api`; docs/subir-api.md e docs/subir-ia.md):

- O upload cria só os passos de mídia (`jobcontracts.MediaPipeline`): o HLS e o arquivo de escuta. `POST /texts` é recusado, e os jobs de IA não podem ser rodados de novo à mão. Nada fica esperando pelo `ai-worker`.
- As duas stacks se falam só pelo PostgreSQL, pelo Redis e pelo S3, então a de IA pode subir em outra máquina.

**Resumos prontos e exportação estática:**

- Os resumos das obras de demonstração estão escritos e revisados em `docs/exemplos/obras/resumos` (`scripts/obras/resumir.py`, com os mesmos prompts do worker). `make obras` narra esses textos como estão, sem modelo de linguagem: a demonstração não precisa de chave e diz sempre o que foi revisado.
- `make mock` exporta os títulos prontos para arquivos estáticos (`mock/`: JSON com o tempo de cada palavra, tirado das palavras do Whisper; MP3; capas em SVG), para um protótipo sem API (docs/mock-figma-make.md).

**Por que assim:**

- Curadoria é editorial e muda sem narrar de novo; por isso fica numa tabela à parte, e os títulos que já existem passam a mostrá-la na hora.
- Guardar o estado do ouvinte no servidor, e não só no navegador, permite somar entre ouvintes: a nota média, o trecho mais grifado, uma retrospectiva do ano.
- Separar a stack de IA deixa a parte de vídeo e catálogo subir leve, sem Python, Whisper nem gateway.

**O que fica de fora:**

- Grifos e reações por trecho: as telas os guardavam no navegador.
- Confirmar o filme num serviço de streaming de verdade: `playUrl` é só um endereço, e as durações das obras de demonstração são aproximadas.
- O app do ouvinte (`apps/listener`) ainda guarda o progresso no navegador e não usa estas rotas. O front do hackathon (React) ficou no repositório do evento.
