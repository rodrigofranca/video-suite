# Testar tudo localmente

Um roteiro para testar a parte de ouvir de ponta a ponta numa máquina com Docker. A decisão de produto está nas ADRs [0045](adr/0045-listening-texts-narration-and-catalog.md) e [0046](adr/0046-listening-app.md).

O que você vai ver funcionando:

1. Um texto virando audiolivro narrado, sem modelo de linguagem.
2. O app do ouvinte tocando esse audiolivro com o texto acompanhando a voz.
3. Um texto virando microbook, resumido pelo modelo.
4. Um podcast (MP3) e um vídeo entrando no catálogo.
5. A busca abrindo o player no momento exato.

## 0. Antes de começar

**O que precisa estar instalado:**

- Docker Desktop (ou Docker Engine com Compose v2), com uns 10 GB livres. As imagens têm FFmpeg, Whisper e Python.
- `git`, `make` e `python3`.
- Internet, porque o worker de IA fala com o serviço de voz.

**Portas que precisam estar livres:**

| Porta | Serviço |
|---|---|
| 5173 | painel |
| 5174 | app do ouvinte |
| 8080 | API |
| 9000 e 9001 | armazenamento |
| 5432 | PostgreSQL |
| 6379 | Redis |
| 4000 | gateway LiteLLM |

## 1. Clonar e configurar

```sh
git clone https://github.com/rodrigofranca/video-suite.git
cd video-suite
git checkout ccr-47cb680e-02l5qu
cp .env.example .env
```

No `.env`, defina a voz:

```sh
TTS_PROVIDER=edge
```

O `edge` usa as vozes do Microsoft Edge, sem chave. A voz padrão é `pt-BR-FranciscaNeural`. Para trocar, use `TTS_VOICE=pt-BR-AntonioNeural` ou `pt-BR-ThalitaMultilingualNeural`. É um serviço não oficial, bom para testar e escolher voz.

A chave do modelo de linguagem (`OPENCODE_API_KEY`) só é necessária no passo 5. Sem ela, todo o resto funciona.

## 2. Subir tudo

```sh
make demo
```

A primeira vez leva alguns minutos, porque são construídas as imagens da API, dos workers, do painel e do app. No fim aparece:

```
UltraMedia is running: dashboard http://localhost:5173, listening app http://localhost:5174, API http://localhost:8080
```

**Confira:**

- `curl localhost:8080/healthz` responde `{"status":"ok"}`.
- `curl localhost:8080/catalog` responde `{"titles":[],...}`, porque o catálogo ainda está vazio.
- http://localhost:5174 abre o app com **Nada para ouvir ainda**.
- http://localhost:5173 abre o painel.

Se algo não subir, rode `docker compose --profile app ps` para ver o estado de cada serviço, e `make demo-logs` para acompanhar os logs.

## 3. Um audiolivro narrado (sem modelo de linguagem)

Mande o texto de exemplo do repositório. São três capítulos, uns 2 minutos de áudio:

```sh
make text FILE=docs/exemplos/ouvir-com-atencao.md TITLE="Ouvir com atenção" AUTHOR="Equipe UOL" CATEGORY=Comportamento MODE=full
```

O comando imprime o ID do novo item. Acompanhe as etapas com ele:

```sh
make jobs ID=<o id>
```

Rode de novo de tempos em tempos. As etapas são estas, nesta ordem:

| Etapa | O que faz | Quanto leva |
|---|---|---|
| Roteiro | divide o texto em capítulos e parágrafos | 1 s |
| Narração | lê em voz alta, trecho a trecho | uns 20 a 40 s |
| Áudio para ouvir | gera o M4A com volume normalizado; aqui o item fica `ready` | poucos s |
| Transcrição | Whisper (na primeira vez, baixa o modelo, uns 140 MB) | de 1 a 2 min |
| Resumo | o modelo de linguagem | **falha sem `OPENCODE_API_KEY`, e tudo bem** |

Com o status em `ready`, aparece uma linha `listen: http://localhost:9000/.../listen/audio.m4a`. Abra no navegador: é a narração.

O mesmo item aparece no painel (http://localhost:5173), com o nome "Ouvir com atenção.txt", as etapas em **Detalhes** e um player de áudio no lugar do vídeo.

## 4. O app do ouvinte

Abra http://localhost:5174.

**Início:** o título aparece em destaque e na fileira **Audiolivros**, com uma capa desenhada.

**Página do título:** tem os três capítulos e o botão **Ouvir**.

**Player:** confira cada item.

- O trecho falado fica marcado com a barra laranja e acompanha a voz, e a palavra dita fica grifada em amarelo.
- Um toque num parágrafo pula para ele.
- Ao rolar o texto com o mouse, ele para de seguir a voz e aparece **Seguir a voz**.
- Os botões -15 s, +30 s, capítulo anterior e próximo funcionam.
- O botão **1×** passa pelas velocidades.
- O nome do capítulo atual muda quando o capítulo muda.
- No teclado, espaço toca e pausa, e as setas voltam e avançam.

**Áudio contínuo:** com o áudio tocando, vá para **Início**. O áudio continua, e a barra escura no pé da tela mostra o que está tocando.

**Progresso:** pare na metade e recarregue a página (F5).

- O título volta pausado na barra do pé.
- **Continue ouvindo** aparece no Início.
- A **Biblioteca** mostra quanto falta.
- Ouça até o fim: o título vai para **Ouvidos**.
- Na página do título, **Guardar na lista** e uma nota de 1 a 5 estrelas. Os dois aparecem na **Biblioteca**, em **Minha lista**.
- Tudo isso fica também na API, para o identificador anônimo deste navegador. Ele está no `localStorage`, na chave `ouvir.ouvinte` (F12, Application). `curl -s localhost:8080/me -H "X-Listener: <identificador>"` mostra o que foi ouvido, guardado e avaliado.

**Curadoria e sessão dupla** (depois de `make obras`): o Início mostra o destaque e os trilhos **Para ouvir** e **Ouça o livro, veja o filme**, com as capas tipográficas. A página de Dom Casmurro mostra o filme e o link para o UOL Educação. No fim do resumo aparece **Agora, o filme**. Com `make obras QUAIS=extras FILME=<id de um vídeo>`, o filme toca dentro do app.

**Celular:** no Chrome, abra as ferramentas de desenvolvedor (F12) e use o modo de celular (Ctrl+Shift+M). No player, os controles ficam fixos no pé da tela.

Um celular de verdade não alcança o `localhost` da sua máquina. Para isso seria preciso trocar `PUBLIC_API_URL` e `S3_PUBLIC_URL` pelo IP da máquina e refazer o build.

## 5. Um microbook (resumo pelo modelo)

O microbook precisa do modelo de linguagem.

1. No console da [OpenCode](https://opencode.ai), ponha créditos no Zen e crie uma chave.
2. Coloque a chave em `OPENCODE_API_KEY` no `.env`.
3. Rode `make demo` de novo, para recriar os serviços que mudaram.
4. Rode `make llm-check`. Ele deve imprimir `OK`.

O repositório já traz obras prontas, em domínio público (veja a seção 5b). Para um texto seu, use `make text`:

```sh
make text FILE=meu-texto.txt TITLE="Título" AUTHOR="Autor" CATEGORY=Literatura MINUTES=5
```

O modo padrão é `summary`, e `MINUTES` vai de 1 a 30 (o padrão é 12). Comece com 3 a 5 minutos para gastar pouco.

O Roteiro agora chama o modelo e leva de 1 a 2 minutos. O título entra na fileira **Microbooks**. Com a chave, o Resumo também funciona, e a página do título ganha descrição e assuntos.

O texto inteiro do mesmo livro, com `MODE=full`, vira audiolivro. Um livro de verdade leva vários minutos de narração.

## 5b. As obras da demo

Em `docs/exemplos/obras` há nove obras em domínio público, do Projeto Gutenberg, já limpas: sem o cabeçalho e a licença do Gutenberg, sem índice nem notas, com os capítulos marcados.

| Obra | Autor | Vira |
|---|---|---|
| Dom Casmurro | Machado de Assis | microbook de 12 minutos |
| Memórias Póstumas de Brás Cubas | Machado de Assis | microbook |
| O Cortiço | Aluísio Azevedo | microbook |
| Triste Fim de Policarpo Quaresma | Lima Barreto | microbook |
| Iracema | José de Alencar | microbook |
| O Alienista | Machado de Assis | audiolivro, na íntegra (uns 1h50) |
| A Igreja do Diabo | Machado de Assis | audiolivro (uns 17 minutos) |
| Teoria do Medalhão | Machado de Assis | audiolivro (uns 19 minutos) |
| O Espelho | Machado de Assis | audiolivro (uns 20 minutos) |

Para carregar todas:

```sh
make obras                  # todas
make obras QUAIS=integra    # só os quatro contos lidos na íntegra: não precisa da chave
make obras QUAIS=resumos    # só os cinco microbooks: precisa da OPENCODE_API_KEY
```

Uma obra que já está no catálogo não é enviada de novo. Acompanhe cada uma com `make jobs ID=<id>`.

- Os romances são grandes demais para um pedido só ao modelo, então o resumo é feito em duas ou três partes, na ordem. Leva de 1 a 3 minutos e custa de 10 a 20 centavos de dólar por livro.
- Os contos lidos na íntegra estão com a ortografia de hoje ("ele", não "elle"), para a voz ler direito. As palavras são as do autor.
- O Alienista inteiro tem uns 100 mil caracteres de narração, e a Narração leva de 5 a 10 minutos. Com o `edge` não custa nada; no Google, é um terço da cota grátis do mês. Para testar rápido, comece pelos contos curtos.

## 5c. Uma matéria do UOL pelo link

Cole o endereço de uma matéria e ouça o resumo, ou a matéria inteira.

**No painel:** em **Enviar** (http://localhost:5173/upload), na parte **Matéria do UOL**, cole o endereço, escolha **Resumo de uns 2 minutos** ou **A matéria inteira** e clique em **Ouvir esta matéria**. A página do asset abre e mostra as etapas.

**No terminal:**

```sh
make url URL=https://noticias.uol.com.br/...              # resumo de uns 2 minutos (precisa da OPENCODE_API_KEY)
make url URL=https://noticias.uol.com.br/... MODE=full    # a matéria inteira (não precisa da chave)
make url URL=https://noticias.uol.com.br/... MINUTES=1    # resumo de 1 minuto
```

O que conferir:

- O título, o autor, a editoria e a imagem vêm da página. No app, a matéria entra na fileira **Artigos**.
- A página do título no app tem **Ler a matéria no UOL**, que abre a página original.
- O resumo começa pelo fato principal, e tem no máximo metade da matéria.
- Um endereço de outro site é recusado, e o painel diz que só dá para ouvir matérias do UOL.
- Uma matéria só para assinantes, uma galeria ou um vídeo são recusados: a página não tem o texto.

Se uma matéria aberta for recusada por falta de texto, ou o texto vier com sobras (legendas, "leia também"), guarde o HTML da página (no navegador: **Salvar como**) e mande para quem cuida do leitor (`apps/api/internal/page`). Esse leitor foi escrito sem acesso às páginas reais do UOL.

## 5d. Voz feminina ou masculina, e outros serviços de voz

Cada texto pode pedir uma voz feminina ou masculina e o serviço que vai narrar (ADR 0048). Sem pedir nada, vale o `TTS_PROVIDER` do `.env` com a voz dele.

**Comparar as vozes antes de escolher.** Este comando lê um texto curto com a voz feminina e a masculina de cada serviço que tem chave, e grava tudo em `vozes/`:

```sh
make vozes                                   # todos os serviços prontos (o Edge não precisa de chave)
make vozes SERVICOS=edge,elevenlabs          # só esses
make vozes VOZES=male TEXTO="Uma frase sua para testar."
```

Abra `vozes/index.html` no navegador: há um player para cada voz, lado a lado, e o tempo que cada serviço levou. Um serviço sem chave aparece com o motivo do erro.

**Narrar com a voz escolhida:**

```sh
make text FILE=docs/exemplos/ouvir-com-atencao.md TITLE="Ouvir com atenção (masculina)" MODE=full VOZ=masculina
make text FILE=docs/exemplos/ouvir-com-atencao.md TITLE="Ouvir com atenção (ElevenLabs)" MODE=full SERVICO=elevenlabs VOZ=feminina
make url URL=https://noticias.uol.com.br/... VOZ=masculina
```

No painel, a parte **Matéria do UOL** tem **Voz** e **Serviço de voz**.

O que conferir:

- No app, a página do título diz quem narra, por exemplo "voz sintética (Edge, Antonio)".
- Um serviço sem chave falha na etapa **Narração**, e `make jobs` mostra qual variável falta, por exemplo `TTS_ELEVENLABS_API_KEY is not set`.

**As chaves de cada serviço** vão no `.env` (veja o `.env.example`), e depois rode `make demo` de novo:

| Serviço | Variáveis |
|---|---|
| ElevenLabs | `TTS_ELEVENLABS_API_KEY` |
| Google | `TTS_GOOGLE_API_KEY` |
| Azure | `TTS_AZURE_API_KEY` e `TTS_AZURE_REGION` (por exemplo, `brazilsouth`) |
| Gemini | `TTS_GEMINI_API_KEY` |
| OpenAI | `TTS_OPENAI_API_KEY` |

`TTS_<SERVIÇO>_FEMALE` e `TTS_<SERVIÇO>_MALE` trocam a voz de cada tipo, por exemplo pelo ID de uma voz brasileira da biblioteca da ElevenLabs.

## 6. Um podcast e um vídeo no catálogo

**Podcast (MP3, M4A ou WAV):**

1. No painel, clique em **Enviar** e escolha o arquivo.
2. O ID está no endereço da página (`/assets/<id>`).
3. Ponha o item no catálogo:

```sh
curl -X PUT localhost:8080/assets/<id>/catalog -H 'Content-Type: application/json' \
  -d '{"title": "Nome do episódio", "author": "UOL", "category": "Política", "format": "podcast"}'
```

Ele aparece no app quando o **Áudio para ouvir** terminar. O texto que acompanha vem da transcrição, e os capítulos vêm do Resumo, que precisa da chave.

**Vídeo (documentário):** é o mesmo caminho, com um MP4 que tenha fala. Use `"format": "documentary"`, ou deixe o formato de fora, que para vídeo o padrão é documentário. A capa é a miniatura do vídeo. A fila de um vídeo é mais longa, porque também gera HLS, cortes e rostos. O áudio para ouvir sai logo depois da extração do áudio.

**Formatos aceitos:** `microbook`, `audiobook`, `podcast`, `documentary` e `article`.

**Campos opcionais:** `description` e `coverUrl` (o endereço de uma imagem).

## 7. A busca

No app, vá em **Buscar** e procure uma palavra dita em algum título, por exemplo `velocidade` no texto de exemplo. Cada momento achado abre o player naquele segundo.

A busca só acha o que já passou pela **Transcrição**.

## Quando algo dá errado

**A narração falha com "edge could not speak":** o serviço do Edge não respondeu, por rede, proxy ou bloqueio. Para separar o problema:

1. Ponha `TTS_PROVIDER=tone` no `.env`. Esse modo gera só um tom, sem voz, e confirma que o resto funciona.
2. Rode `make demo`.
3. Mande o texto de novo.
4. Para uma voz de verdade com garantia, use `google` com `TTS_API_KEY`.

**Mudei o `.env` e nada mudou:** rode `make demo` de novo. Ele recria só os serviços cuja configuração mudou.

**O título não aparece no app:** ele só aparece quando está `ready` e no catálogo. Confira com `make jobs ID=<id>`. Um texto já entra no catálogo ao ser enviado. Áudio e vídeo precisam do `PUT /assets/<id>/catalog`.

**O Resumo falhou:** isso é esperado sem `OPENCODE_API_KEY`. O título funciona do mesmo jeito, só sem descrição gerada.

**Ver os logs:**

```sh
docker compose logs -f ai-worker
docker compose logs -f worker
docker compose logs -f api
```

**Rodar uma etapa de novo:**

```sh
curl -X POST localhost:8080/assets/<id>/jobs -H 'Content-Type: application/json' -d '{"type": "synthesize-speech"}'
```

Depois de refazer a Narração, refaça também o Áudio para ouvir:

```sh
curl -X POST localhost:8080/assets/<id>/jobs -H 'Content-Type: application/json' -d '{"type": "package-audio"}'
```

Mandar o texto de novo é sempre mais simples.

**Começar do zero:** `docker compose --profile app down -v` apaga os dados, o banco e os arquivos.

**Parar sem apagar nada:** `make down`.

**Sem a fonte UOL Text:** o painel e o app usam Arial no lugar. A fonte é de uso interno e não está no repositório. Copie os três arquivos para `apps/dashboard/src/lib/ds/fonts/` e rode `make demo`. Os dois apps passam a usar a fonte.
