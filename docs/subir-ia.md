# Subir a stack de IA

Um roteiro para subir a **stack de IA**: o `ai-worker` (Python: Whisper, modelos de linguagem e texto-para-voz) e o **gateway LiteLLM** que guarda a chave do provedor. Ela lê o stream `jobs:ai`, escreve os resultados no mesmo Postgres e S3 que a API usa.

Ela pode rodar **junto** com as APIs (o caminho do `make demo`) ou **separada**, apontando para o banco, o Redis e o S3 de uma API que está em outro lugar. Esse contrato — mesmo Postgres, mesmo Redis, mesmo bucket S3 — é o que separa as duas stacks. O lado REST está no [outro roteiro](subir-api.md); a decisão do worker Python com stream próprio é a [ADR 0016](adr/0016-python-ai-worker-own-stream.md).

## O que sobe

| Serviço | O que é | Porta |
|---|---|---|
| `litellm` | Gateway de modelos: o único que conhece o provedor e a chave ([ADR 0018](adr/0018-llm-gateway-litellm.md)) | 4000 (só `127.0.0.1`) |
| `ai-worker` | Worker Python: transcreve (Whisper), resume/roteiriza (LLM via gateway) e narra (TTS) | — |

O `ai-worker` depende de `postgres`, `redis`, `storage`, `storage-init`, `migrate` e do `litellm` saudável. Ele só consome jobs que a **API** gravou; sozinho, sem a API, não tem o que processar.

## Pré-requisitos

- Docker Desktop com **pelo menos 8 GB de memória** (Whisper e os builds precisam) e ~10 GB livres.
- **Internet no primeiro start:** o worker baixa o modelo do Whisper (~140 MB), o detector de rostos e o modelo de locutor. Depois ficam no volume `whisper_models`.
- **Uma chave da OpenCode** (`OPENCODE_API_KEY`) para resumos, roteiros e traduções. Sem ela, só esses jobs falham; o resto funciona.
- **Um provedor de voz** em `TTS_PROVIDER` (senão a Narração falha). Para testar: `edge` (sem chave).

## 1. Configurar o `.env`

```sh
test -f .env || cp .env.example .env
```

| Variável | Para quê |
|---|---|
| `OPENCODE_API_KEY` | Chave do provedor atrás do gateway (OpenCode Zen). Crie no console da opencode.ai, ponha créditos e cole aqui. **Nunca** comite o `.env`. |
| `LITELLM_MASTER_KEY`, `LLM_API_KEY` | Chave de admin do gateway e a que o worker manda a ele (já casadas em `.env.example`). |
| `LLM_BASE_URL`, `LLM_MODEL` | Endpoint do gateway e o nome do modelo nele (`ultramedia-text`). No Docker o compose já aponta para `http://litellm:4000/v1`; para rodar do código, `.env.example` usa `http://localhost:4000/v1`. |
| `TTS_PROVIDER` | Voz: `edge` (sem chave), `google`, `azure`, `elevenlabs`, `gemini`, `openai`, ou `tone` (só um tom, para provar o pipeline). **Não deixe vazio** se for narrar. |
| `TTS_API_KEY`, `TTS_VOICE`, `TTS_MODEL`, `TTS_REGION`, `TTS_BASE_URL` | Ajustes do provedor padrão. |
| `TTS_<SERVIÇO>_API_KEY` etc. | Chaves dos outros serviços de voz, se quiser comparar ([ADR 0048](adr/0048-voice-kind-and-several-voice-services.md)). |
| `WHISPER_MODEL` | `tiny`, `base` (padrão), `small`, `medium` — maior é mais preciso e mais lento. |
| `AI_WORKER_NAME` | Nome **estável**: um worker reiniciado retoma o job que estava rodando. |

Para testar rápido, a combinação é:

```sh
# no .env
TTS_PROVIDER=edge
```

A chave do modelo (`OPENCODE_API_KEY`) só é necessária para resumo/roteiro/tradução.

## 2. Subir junto com as APIs (o caminho completo)

```sh
make demo
```

Isso sobe tudo (infra + API + workers + fronts) e constrói as imagens. No fim, `make llm-check` deve imprimir `OK` (com a chave).

Para subir **só a stack de IA e a infraestrutura**, sem os fronts:

```sh
docker compose up -d --build --wait \
  postgres redis storage storage-init migrate litellm ai-worker
```

> `--wait` aguarda `migrate` e `storage-init` terminarem e o `litellm` ficar saudável antes de liberar o `ai-worker`.

## 3. Subir a IA separada da API

O `ai-worker` não importa código da API. Ele só precisa apontar para **o mesmo** Postgres, Redis e S3 que a API usa, e para um gateway LiteLLM alcançável. Assim dá para deixar a API num host e a IA em outro (ou desligar a IA e subir só quando houver o que processar).

**Rodando do código, contra a infra de uma API remota:**

```sh
cd apps/ai-worker
DATABASE_URL='postgres://usuario:senha@host-da-api:5432/ultramedia?sslmode=disable' \
REDIS_URL='redis://host-da-api:6379' \
S3_ENDPOINT='http://host-da-api:9000' \
S3_ACCESS_KEY='...' S3_SECRET_KEY='...' S3_BUCKET='ultramedia' S3_REGION='us-east-1' \
AI_WORKER_NAME='ai-remoto-1' \
LLM_BASE_URL='http://gateway:4000/v1' LLM_API_KEY="$LITELLM_MASTER_KEY" LLM_MODEL='ultramedia-text' \
TTS_PROVIDER='edge' WHISPER_MODEL='base' \
uv run python -m ultramedia_ai
```

- `S3_ENDPOINT` precisa ser alcançável **do lugar onde a IA roda**; o worker lê e grava objetos por ele.
- O gateway (`litellm`) pode rodar em qualquer máquina: basta `LLM_BASE_URL` apontar para ele e `LLM_API_KEY` ser a `master_key` dele. A `OPENCODE_API_KEY` fica **só** no gateway.

**No Docker, apontando para fora:** use um arquivo de override para trocar os endereços fixos dos serviços (`postgres`, `redis`, `storage`) pelos da API remota, por exemplo:

```yaml
# docker-compose.ia-remota.yml  (exemplo; ajuste os endereços)
services:
  ai-worker:
    environment:
      DATABASE_URL: postgres://usuario:senha@host-da-api:5432/ultramedia?sslmode=disable
      REDIS_URL: redis://host-da-api:6379
      S3_ENDPOINT: http://host-da-api:9000
      LLM_BASE_URL: http://gateway:4000/v1
```

```sh
docker compose -f docker-compose.yml -f docker-compose.ia-remota.yml up -d --build --wait ai-worker
```

## 4. Conferir

```sh
make llm-check                      # OK, se a OPENCODE_API_KEY estiver certa
docker compose ps                   # litellm e ai-worker saudáveis
docker compose logs -f ai-worker litellm
```

Narrar um texto de exemplo e acompanhar as etapas:

```sh
make text FILE=docs/exemplos/ouvir-com-atencao.md TITLE="Ouvir com atenção" \
  AUTHOR="Equipe UOL" CATEGORY=Comportamento MODE=full
make jobs ID=<id>                   # rode de tempos em tempos
```

As etapas: **Roteiro** (segundos) → **Narração** (~30 s) → **Áudio para ouvir** (fica `ready`) → **Transcrição** (baixa o Whisper na primeira vez) → **Resumo** (LLM; falha sem a chave, e é esperado).

Comparar vozes lado a lado (de cada serviço que tiver chave, o Edge não precisa):

```sh
make vozes
# abra vozes/index.html
```

## 5. Custos e limites

- **Custo do LLM:** como precificado no gateway. No modelo padrão, um vídeo de 2 minutos custou ~US$ 0,0005; um de 10 minutos fica abaixo de US$ 0,001. Cada vídeo com fala custa uma chamada (duas se a primeira resposta não servir).
- **Um job por vez:** cada worker roda um job por vez; um encode ou transcrição longo atrasa o próximo. Jobs têm limite de **30 minutos**.
- **Transcrição na CPU:** o `base` é bem mais rápido que o tempo real num laptop, mas erra nomes e termos técnicos; modelos maiores são mais precisos e lentos. GPU não está configurada.
- **Transcrições muito longas não são resumidas:** acima de `LLM_MAX_INPUT_CHARS` (~4 h de fala) o job de Resumo falha em vez de cortar o texto.
- **Gateway com uma chave só:** roda com a `master_key` apenas; chaves por projeto exigem o banco dele (servidor compartilhado).
- **Imagem do LiteLLM fixada por digest** no `docker-compose.yml`: atualize de propósito, nunca para uma tag flutuante.

## Quando algo dá errado

- **Narração falha com `edge could not speak`:** o serviço do Edge não respondeu (rede, proxy ou bloqueio). Para isolar, ponha `TTS_PROVIDER=tone`, rode `make demo` e mande o texto de novo. Para voz garantida, use `google` com `TTS_API_KEY`.
- **Resumo falhou:** esperado sem `OPENCODE_API_KEY`. O título funciona, só sem descrição gerada. Confira com `make llm-check`.
- **Mudei o `.env` e nada mudou:** rode `make demo` de novo; ele recria só os serviços cuja configuração mudou.
- **Primeiro start lento ou sem rede:** o worker baixa Whisper (~140 MB), o detector de rostos e o modelo de locutor. Sem internet no primeiro start, ele não sobe.
- **Job parado em `processing`:** um worker reiniciado só retoma o job se `AI_WORKER_NAME` não mudou. Veja `docker compose logs ai-worker`.
- **Erro de modelo/`LLM_*`:** o worker fala com o **gateway**, não com o provedor. O provedor e a chave vivem em `infra/litellm/config.yaml` e no ambiente do `litellm`; trocar de modelo é editar esse arquivo e reiniciar o gateway (`docker compose restart litellm`).

## Parar

```sh
make down                              # para tudo; os dados ficam
docker compose --profile app down -v   # apaga banco, arquivos e o modelo do Whisper (peça confirmação)
```
