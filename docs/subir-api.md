# Subir as APIs (REST + worker de mídia)

Um roteiro para subir **as APIs REST e o worker de mídia sem a stack de IA**: nada de Python, Whisper, `ai-worker` ou gateway LiteLLM. Serve para deploy leve, para um ambiente que só consome o catálogo e o playback, e para o Figma Make, que chama a API REST.

A separação já existe em runtime: a API Go **não** chama o `ai-worker` por HTTP. Os dois falam por PostgreSQL (estado), Redis Streams (fila de jobs) e S3 (arquivos). Por isso a API sobe sozinha. A arquitetura está nas ADRs [0033](adr/0033-use-cases-ports-and-adapters.md) e [0045](adr/0045-listening-texts-narration-and-catalog.md); a stack de IA é o [outro roteiro](subir-ia.md).

## O que sobe

| Serviço | O que é | Porta |
|---|---|---|
| `postgres` | Banco (assets, jobs, transcrições, catálogo) | 5432 |
| `redis` | Fila de jobs (`jobs`, `jobs:ai`) | 6379 |
| `storage` | S3 (RustFS): fontes, HLS, áudio, capas | 9000 (API) / 9001 (console) |
| `storage-init` | Cria o bucket e as políticas públicas (roda uma vez) | — |
| `migrate` | Aplica as migrations do banco (roda uma vez) | — |
| `api` | A API REST (Go) | 8080 |
| `worker` | Worker de mídia (Go/FFmpeg): HLS, thumbnails, arquivo de escuta | — |

O `worker` de mídia é **obrigatório**: sem ele nada fica "pronto" (o HLS do vídeo e o arquivo de escuta do áudio saem dele). `dashboard` (:5173) e `listener` (:5174) são opcionais — são os fronts SvelteKit; o Figma Make não precisa deles.

## Pré-requisitos

- Docker Desktop (ou Docker Engine com Compose v2). Para rodar do código: Go 1.25+, e FFmpeg com libx264 e `ffprobe` para o worker.
- Portas livres: **8080** (API), **5432**, **6379**, **9000** e **9001** (armazenamento). Se usar os fronts, **5173** e **5174**.
- Uns 5 GB livres para as imagens (sem o volume de modelos de IA).

Confira as portas (macOS/Linux):

```sh
for p in 8080 5432 6379 9000 9001 5173 5174; do
  lsof -nP -iTCP:$p -sTCP:LISTEN >/dev/null 2>&1 && echo "porta $p ocupada"
done
```

## 1. Configurar o `.env`

```sh
test -f .env || cp .env.example .env
```

Só interessam as variáveis abaixo (todas têm um valor de desenvolvimento em `.env.example`):

| Variável | Usada por | Para quê |
|---|---|---|
| `DATABASE_URL` | API, migrate | Conexão com o Postgres |
| `REDIS_URL` | API | Fila de jobs |
| `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET` | API, worker | Armazenamento |
| `S3_PUBLIC_URL` | API | Endereço que o navegador usa para ler HLS/capas (no Docker, `http://localhost:9000`) |
| `S3_REGION` | API, worker | Padrão `us-east-1` |
| `API_PORT` | API | Padrão `8080` |
| `DASHBOARD_ORIGIN` | API | CORS: os fronts, separados por vírgula; `*` libera qualquer site (o demo usa `*`, para fronts hospedados fora) |
| `PAGE_HOSTS` | API | Sites cujas matérias `POST /texts` lê de um `url` (padrão `uol.com.br`) |
| `PUBLIC_API_URL` | fronts | Endereço da API usado no build dos fronts |
| `WORKER_NAME` | worker | Nome estável, para retomar o job em andamento após reiniciar |
| `AI_ENABLED` | API | `false` roda sem a stack de IA: o upload cria só os passos de mídia, `POST /texts` é recusado e jobs de IA não podem ser re-rodados. Padrão `true`. |

Não é preciso preencher `OPENCODE_API_KEY` nem `TTS_*` aqui: essas são da stack de IA. Para um ambiente **sem IA de verdade**, use `AI_ENABLED=false` (o `make demo-api` já faz isso).

## 2. Subir com Docker

Só os serviços das APIs, sem IA:

```sh
make demo-api
```

O alvo `make demo-api` roda `AI_ENABLED=false` e sobe apenas:

```sh
docker compose up -d --build --wait \
  postgres redis storage storage-init migrate api worker
```

- A primeira vez demora alguns minutos (imagens com FFmpeg e builds Go).
- Rode de novo depois de mudar o `.env` ou o código: ele recria só o que mudou.
- Quer também os fronts? Acrescente `dashboard listener` ao fim do comando `docker compose` (o alvo `make demo-api` sobe só as APIs).

Se algo não subir, veja o estado e os logs:

```sh
docker compose ps
docker compose logs -f api worker
```

## 3. Subir do código-fonte

Útil quando se mexe no código. Sobe só a infraestrutura **sem** o LiteLLM (o `make up` o inclui):

```sh
docker compose up -d --wait postgres redis storage
docker compose run --rm storage-init
make migrate
```

Depois, em terminais separados:

```sh
make dev-api      # http://localhost:8080
make dev-worker   # HLS + arquivo de escuta
```

Se quiser os fronts: `make dev-dashboard` (:5173) e `make dev-listener` (:5174).

## 4. Conferir

```sh
curl -s localhost:8080/healthz                 # {"status":"ok"}
curl -s localhost:8080/catalog                 # {"titles":[...],"categories":[...],"formats":[...]}
curl -s localhost:8080/home                    # vitrine (destaque e trilhos)
curl -s -o /dev/null -w '%{http_code}\n' localhost:5173   # 200, se subiu o painel
curl -s -o /dev/null -w '%{http_code}\n' localhost:5174   # 200, se subiu o app do ouvinte
```

O console do armazenamento fica em http://localhost:9001 (usuário e senha `ultramedia`).

## 5. O que funciona sem a stack de IA

| Recurso | Sem `ai-worker` |
|---|---|
| Upload de vídeo → metadados, thumbnail, **HLS/playback**, arquivo de escuta | ✅ |
| Upload de áudio (podcast) → metadados, **áudio para ouvir** | ✅ |
| Catálogo, curadoria e ouvintes (`/home`, `/catalog`, `/catalog/{id}`, `/me`, `/assets/{id}/extras`) | ✅ (só leem o banco) |
| Transcrição, legendas, resumo/análise, sugestão de cortes, rostos | ❌ ficam `pending` |
| `POST /texts` (narrar texto, livro ou matéria) | ❌ sem o flag trava no Roteiro (a narração é TTS na IA); com `AI_ENABLED=false` é recusado com erro |
| Descrição de um título pelo resumo da análise | cai no `description` curado |

Ou seja: **conteúdo já produzido antes** (ex.: as obras de `make obras`) continua servido normalmente. O que não nasce sem a IA é conteúdo novo de texto e os metadados inteligentes de vídeo.

## 6. Jobs de IA pendentes travam operações

Se você sobe as APIs **sem** `AI_ENABLED=false`, a API cria um job por passo do pipeline, inclusive os de IA. Num vídeo ou áudio sobram jobs `pending` para sempre, e `DELETE`, editar/exportar clipe e rodar de novo respondem **`409` enquanto há job pendente ou rodando**.

Para evitar isso, rode com `AI_ENABLED=false` — o `make demo-api` já faz. Com o flag, o upload cria só os passos de mídia (`packages/job-contracts` → `MediaPipeline`): os assets de vídeo e áudio ficam completos e apagáveis, `POST /texts` responde com erro (HTTP 500) avisando que a narração precisa da IA, e re-rodar um job de IA é recusado.

Se um asset ficou travado **antes** de ligar o flag: rode a stack de IA para os jobs terminarem (ou falharem — o pipeline avança mesmo quando um job falha, ver [subir-ia.md](subir-ia.md)), ou remova pelo banco.

## 7. Parar e limpar

| Comando | O que faz |
|---|---|
| `make down` | Para tudo; os dados (volumes) ficam |
| `docker compose down` | Para os containers do perfil padrão |

O comando que apaga dados é `docker compose --profile app down -v` (banco, arquivos e volumes). Peça confirmação antes de rodar.

## Quando algo dá errado

- **Porta ocupada:** quase sempre um Postgres ou Redis local. Veja o processo com `lsof -nP -iTCP:<porta>` e decida.
- **`/healthz` não responde:** `docker compose ps` e `docker compose logs api`; confira `DATABASE_URL`, `REDIS_URL` e o storage.
- **Asset "preso" em `processing`:** acompanhe com `curl -s localhost:8080/assets/<id>` (ou `make jobs ID=<id>`); jobs de IA ficam `pending` por desenho quando a IA não está no ar.
- **Playback ou capa com 404:** confira `S3_PUBLIC_URL` e se o `storage-init` criou o bucket e as políticas.
- **Página sem a fonte UOL Text:** esperado; os fronts caem para Arial sem os arquivos da fonte (interna, fora do repositório).
