# Ouvir: textos narrados, áudio para ouvir e catálogo

A plataforma recebia só vídeo, e tudo o que ela fazia terminava num vídeo para assistir. Agora queremos um app de ouvir, no jeito dos resumos de livro em áudio: microbooks de 12 minutos, audiolivros inteiros, podcasts e documentários, tudo do UOL ou em domínio público, com capítulos e o texto acompanhando a voz. Quase tudo de que isso precisa já existia: a fila de jobs, o outbox, a extração de áudio, a transcrição, a análise e a busca. Faltavam três coisas: um asset que não é vídeo, uma voz para ler um texto e uma vitrine do que dá para ouvir.

**Decisão: o asset passa a ter um tipo (`video`, `audio` ou `text`), e cada tipo tem o seu pipeline. Um texto vira roteiro (`write-script`), o roteiro vira voz (`synthesize-speech`), e todo tipo termina num arquivo para ouvir (`package-audio`). O catálogo é uma tabela à parte, que qualquer asset pode ganhar.**

**Os tipos e os pipelines** (`jobcontracts.Pipelines`, com a ordem de todos os passos em `jobcontracts.Steps`):

- `video`: o de antes, mais `package-audio` depois de `extract-audio`.
- `audio` (MP3, M4A ou WAV no mesmo `POST /assets/upload`): `extract-metadata` → `extract-audio` → `package-audio` → `transcribe-audio` → `analyze-transcript`. Sem miniatura, HLS, clipes nem rostos.
- `text` (`POST /texts`): `write-script` → `synthesize-speech` → `package-audio` → `transcribe-audio` → `analyze-transcript`.
- O passo que deixa o asset `ready` é o que dá algo para tocar (`jobcontracts.PlayableStep`): `transcode-hls` no vídeo, `package-audio` nos outros dois. O outbox decide pelo tipo do asset.
- O próximo job é o próximo pendente do asset na ordem de `Steps` (`NextJobTypes`), então um pipeline sem alguns passos funciona sem regra nova.
- Um re-run só aceita um passo do pipeline do tipo.

**O arquivo para ouvir (`package-audio`, worker de mídia):**

- AAC 96 kb/s, estéreo, 44,1 kHz, em M4A com `faststart`, para tocar em qualquer celular enquanto baixa.
- Volume normalizado (`loudnorm` I=-16 LUFS, TP=-1,5 dB, LRA=11), o alvo comum de podcasts. Vídeo, podcast e narração soam no mesmo volume.
- Fica em `assets/{id}/listen/audio.m4a`, que é público como o HLS (`infra/storage/public-read-policy.json`).
- Num texto, a mesma chamada ao FFmpeg também escreve o FLAC de 16 kHz que a transcrição lê.

**O roteiro (`write-script`, worker de IA):**

- `summary` (o padrão): o modelo, pelo gateway, escreve um resumo falado de N minutos (1 a 30, 12 por padrão; o mínimo era 3 até a docs/adr/0047), a uns 150 palavras por minuto, dividido em capítulos. É um texto para ouvir: sem markdown, sem listas, sem "neste capítulo veremos". Um resumo com menos de 40% das palavras pedidas é recusado. Um texto maior do que cabe num pedido (`LLM_MAX_INPUT_CHARS`, 200 mil caracteres; um romance tem de 300 a 500 mil) é resumido em partes, na ordem, e cada parte recebe a sua fatia das palavras: a primeira apresenta a obra, a última fecha, e os capítulos se juntam num resumo só.
- `full` (audiolivro): o texto inteiro, sem modelo. Ele é dividido nos títulos (markdown, "Capítulo…", algarismos romanos, linhas curtas em maiúsculas) e nos parágrafos. O subtítulo logo abaixo de um título vai junto com o título. O primeiro título, quando é o nome da obra, sai, porque a abertura já o diz.
- O roteiro fica em `scripts.chapters`, junto com o modo, os minutos, o idioma e a voz.

**A voz (`synthesize-speech`, worker de IA):**

- Um provedor por configuração (`TTS_PROVIDER`), todos por HTTPS simples, sem SDK:
  - `google`: Cloud Text-to-Speech, com as vozes Chirp 3 HD.
  - `azure`: AI Speech, por SSML.
  - `elevenlabs`.
  - `gemini`.
  - `openai`: qualquer `/audio/speech` compatível, inclusive o gateway LiteLLM.
  - `edge`: as vozes do "ler em voz alta" do Microsoft Edge, pelo pacote `edge-tts`. Não pede chave nem conta, e as vozes neurais em português são boas. Mas é um serviço não oficial, sem garantia e que pode parar a qualquer hora: serve para testes pontuais e para escolher voz, não para produção. É o único que não é HTTPS simples, e responde MP3, que o PyAV decodifica.
  - `tone`: sem voz, um tom baixo, só para testar o pipeline sem chave.
- Todos devolvem PCM 16 bits mono. Sem voz configurada, o `edge` escolhe uma do idioma do texto. Um 429 ou 5xx é tentado de novo.
- A ordem da leitura (`reading_plan`):
  1. A abertura: "Título, de Autor."
  2. Cada capítulo pelo nome, quando há mais de um. Um título que já começa com "Capítulo…" não ganha "Capítulo N" na frente.
  3. Os parágrafos, cortados nas frases para caber no limite de cada provedor.
- Pausas fixas entre parágrafos, títulos e capítulos. Ninguém lê de uma vez só.
- O WAV é escrito aos poucos no disco, sem guardar o livro inteiro na memória.
- Os trechos são pedidos alguns de cada vez (`TTS_CONCURRENCY`, 3 por padrão) e escritos na ordem. Um livro tem centenas de trechos, e um depois do outro passariam dos 30 minutos que um job pode durar.
- Os tempos de cada capítulo e parágrafo ficam em `scripts.narration`. O app mostra o texto acompanhando a voz sem precisar transcrever.
- A transcrição roda mesmo assim, para a busca e a análise valerem também para o que foi narrado.

**O catálogo:**

- `catalog_entries`: título, autor, categoria, formato (`microbook`, `audiobook`, `podcast`, `documentary`, `article`), descrição e capa, um por asset.
- `PUT /assets/{id}/catalog` põe qualquer asset no catálogo, e `DELETE` tira (o asset fica).
- Sem formato, o padrão é:
  - podcast para um áudio;
  - documentário para um vídeo;
  - microbook ou audiolivro para um texto, conforme o modo.
- `GET /catalog` lista só o que está pronto e tem arquivo para ouvir: o mais novo primeiro, com as categorias e filtros por categoria e formato.
- `GET /catalog/{id}` traz os capítulos e os trechos com os tempos: os parágrafos da narração, ou os segmentos da transcrição num vídeo ou áudio. É tudo o que um player precisa.
- Sem descrição, vale o resumo da análise. A capa (`coverUrl`) é a da entrada; um vídeo traz também a miniatura (`thumbnailUrl`), para o app usar quando não há capa.

**O que fica de fora:**

- O app de ouvir em si. A API é o que ele usa, e ele vem separado do painel.
- Contas, progresso de quem ouve, downloads offline.
- Uma fila para os limites de cada provedor de voz: um job narra um texto inteiro, poucos trechos de cada vez. Um provedor que recusa por excesso (429) pede `TTS_CONCURRENCY` menor.
- Escolher uma voz por capítulo ou por personagem.
- Direitos autorais. O catálogo aceita qualquer texto, e cabe a quem envia usar obra em domínio público ou do próprio UOL.

**Consequências:**

- `media_assets.kind` existe em todo asset (`video` para os antigos), e o painel continua tratando todos como antes. Um áudio aparece na lista sem miniatura.
- `ffprobe` não falha mais num arquivo sem vídeo (`ProbeAny`). Só falha quando não há nem vídeo nem áudio.
- O contrato compartilhado (`testdata/contracts.json`) agora traz os passos, os pipelines, os tipos e os modos de roteiro. O Python lê os mesmos valores.
- A narração custa caracteres no provedor. Um microbook de 12 minutos tem uns 11 mil caracteres, e um livro inteiro passa de 300 mil, quase a cota gratuita de um mês.
