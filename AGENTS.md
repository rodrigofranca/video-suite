# AGENTS.md

Guidance for coding agents (OpenCode, Claude Code and others) working in this repository. Above all, how to bring the project up on this machine and check that it works. The person you are helping speaks Portuguese: answer in Portuguese.

Do not run OpenCode's `/init` here: it would rewrite this file.

## What this is

UltraMedia: a video platform (upload, HLS, transcription, chapters, search, AI analysis) that also became a listening platform: texts narrated by a voice service, spoken summaries of books (microbooks), stories read in full, podcasts, documentaries and UOL articles in one catalog. Each title can carry curation (year, cover, a link to UOL, the film the book became) and each listener their progress, rating and saved list (ADR 0049).

A front hosted elsewhere (a Figma Make prototype, say) reaches the local API through a tunnel (`docs/tunel.md`), or reads a static export of the catalog (`make mock`).

| Part | Path | Stack |
|---|---|---|
| API | `apps/api` | Go, PostgreSQL |
| Media worker | `apps/worker` | Go, FFmpeg |
| AI worker | `apps/ai-worker` | Python |
| Dashboard | `apps/dashboard` | SvelteKit, port 5173 |
| Listening app | `apps/listener` | SvelteKit, port 5174 |

The AI worker runs Whisper transcription, scripts written by a language model, and narration through a text-to-speech provider.

Infrastructure runs in Docker: PostgreSQL, Redis, S3 (RustFS) and the LiteLLM gateway.

**Read before changing anything:**

- `README.md`: architecture, API table, configuration.
- `CONTEXT.md`: the glossary.
- `docs/adr/`: decisions, in Portuguese. Listening is in 0045 (pipeline, narration, catalog), 0046 (the listening app), 0047 (UOL articles by link), 0048 (voice kind and several voice services) 0049 (curation, listeners, the API without the AI stack) and 0050 (one listening app using them).
- `docs/teste-local.md`: the manual test, in Portuguese.
- `docs/prompt-local.md`: the person's prompt for bringing it up, loading the books and opening the tunnel.
- `docs/listening-api.md`: the routes a listening front uses (catalog, curation, listeners).
- `docs/subir-api.md` and `docs/subir-ia.md`: the API and the media worker without the AI stack, and the AI stack on its own.
- `docs/tunel.md`: a public address for the local API, and how to check a corporate network.
- `docs/mock-figma-make.md`: the static export for a front without the API (`make mock`), and the text to paste into Figma Make.
- `docs/prompt-mock.md`: the person's prompt for running that flow end to end: narrate the demo titles (`make obras OBRAS=…`), wait for the transcription, `make mock`, validate.

## Bring it up (Docker: the default path)

Do these in order and check each step before going on. Ask the person before anything that deletes data (`down -v`) or touches files outside the repository.

### 1. Check the machine

```sh
docker version && docker compose version   # Docker running, Compose v2
make --version && python3 --version && git --version
```

- If `docker version` fails, Docker is not running. Ask the person to start Docker Desktop. Do not try to install it yourself.
- On a Mac (Apple Silicon included), Docker Desktop needs at least 8 GB of memory (Settings, Resources): Whisper and the builds need it. Use the commands below as written: they work with the macOS `sed`, `lsof` and bash 3.2.
- The first build needs about 10 GB free.
- These ports must be free:

| Port | Service |
|---|---|
| 5173 | dashboard |
| 5174 | listening app |
| 8080 | API |
| 9000 and 9001 | storage |
| 5432 | PostgreSQL |
| 6379 | Redis |
| 4000 | LiteLLM gateway, local only |

Check them with this (macOS/Linux; on Windows use `netstat -ano`):

```sh
for p in 5173 5174 8080 9000 9001 5432 6379 4000; do lsof -nP -iTCP:$p -sTCP:LISTEN >/dev/null 2>&1 && echo "port $p is busy"; done
```

A busy port is often a local PostgreSQL or Redis. Tell the person which process holds it (`lsof -nP -iTCP:<port>`) and let them decide.

### 2. Configure `.env`

```sh
test -f .env || cp .env.example .env
```

`.env` is git-ignored and holds keys: never commit it, print it or paste its keys anywhere.

| Setting | What to do |
|---|---|
| `TTS_PROVIDER` | Must not be empty, or narration fails. For tests use `edge`: Microsoft Edge's voices, no key, unofficial. |
| `TTS_VOICE` | Optional. `edge` defaults to `pt-BR-FranciscaNeural`. A text can also ask for a female or a male voice. |
| `TTS_<SERVICE>_API_KEY` | Optional: the keys of other voice services (`TTS_ELEVENLABS_API_KEY`, `TTS_GOOGLE_API_KEY`, `TTS_AZURE_API_KEY` with `TTS_AZURE_REGION`...), to compare them (ADR 0048). Like `OPENCODE_API_KEY`, the person pastes them into `.env` themselves. |
| `OPENCODE_API_KEY` | Not needed for the demo: the books' summaries are already written (`docs/exemplos/obras/resumos`). Only for summaries written on the spot (`make text` without `MODE=full`, `make url`) and the "Resumo" step. The person creates it at opencode.ai with credits and pastes it into `.env` themselves. |

To set the voice provider when it is empty:

```sh
grep -Eq '^TTS_PROVIDER=.+' .env || sed -i.bak 's/^TTS_PROVIDER=.*/TTS_PROVIDER=edge/' .env && rm -f .env.bak
```

### 3. Build and start everything

```sh
make demo
```

- This runs `docker compose --profile app up -d --build --wait`.
- The first time takes several minutes: images with FFmpeg, Python and Whisper, plus `npm ci` for both web apps.
- It ends printing the three URLs.
- Run it again after any change to `.env` or the code: it rebuilds and recreates only what changed.
- If it fails, read the logs of the failing service:

```sh
docker compose --profile app ps
docker compose logs <service>
```

The services are `api`, `worker`, `ai-worker`, `dashboard`, `listener`, `migrate`, `storage-init` and `litellm`.

### 4. Check it is up

```sh
curl -s localhost:8080/healthz                      # {"status":"ok"}
curl -s localhost:8080/catalog                      # {"titles":[...],"categories":[...],"formats":[...]}
curl -s -o /dev/null -w '%{http_code}\n' localhost:5173   # 200, dashboard
curl -s -o /dev/null -w '%{http_code}\n' localhost:5174   # 200, listening app
```

### 5. Smoke test: narrate a text end to end

The sample text is original, in three chapters, about 2 minutes of audio. `MODE=full` reads it whole, with no language model involved.

```sh
make text FILE=docs/exemplos/ouvir-com-atencao.md TITLE="Ouvir com atenção" AUTHOR="Equipe UOL" CATEGORY=Comportamento MODE=full
# prints the asset id
make jobs ID=<id>     # run again every ~15 s
```

The steps, in order:

1. **Roteiro**: seconds.
2. **Narração**: about 30 s.
3. **Áudio para ouvir**: the asset turns `ready`, and a `listen:` line shows the M4A URL.
4. **Transcrição**: the first run downloads the Whisper model, about 140 MB.
5. **Resumo**: it **fails without `OPENCODE_API_KEY`, and that is expected**. The title still works.

When `ready`, `curl -s localhost:8080/catalog` lists the title, and http://localhost:5174 shows it under "Audiolivros".

**If Narração fails:**

1. Read the error in `make jobs`, or run `docker compose logs ai-worker`.
2. If it is `edge could not speak`, the Edge service is unreachable: network, proxy or block.
3. Set `TTS_PROVIDER=tone` (a tone, no voice, to prove the pipeline), run `make demo`, and send the text again.
4. Then tell the person. A real, reliable voice needs `google` with `TTS_API_KEY`, which is their call (it costs after the free tier).

### 6. Load the books

```sh
make obras
```

- Sends the 18 works in `docs/exemplos/obras` (11 summaries already written, 7 stories read in full) with their curation: year, cover, UOL link, film. No key needed.
- Narration with Edge takes 45 to 60 minutes in all; O Alienista alone takes 5 to 10. It runs in the background: check with `make jobs ID=<id>` or `curl -s localhost:8080/catalog`.
- Running it again sends only what is missing and refreshes the curation.
- Check the curation: `curl -s localhost:8080/home` lists the featured title and the rails.

### 7. The tunnel (only when the person asks)

For a front hosted elsewhere (Figma Make, say): `scripts/tunel.sh checar` first (it says whether this network can open a tunnel), then `scripts/tunel.sh iniciar`. It prints the public address to give that front. Follow `docs/tunel.md`; if both tunnels are blocked, tell the person the options there (phone hotspot, localhost in Chrome) and let them choose.

### 8. Hand over

Tell the person:

- the URLs: listening app http://localhost:5174, dashboard http://localhost:5173, API http://localhost:8080;
- the sample title is in the app;
- how many of the 18 works are ready, and that `curl -s localhost:8080/home` shows the rails;
- the tunnel address, if one was opened;
- the next tests are in `docs/teste-local.md`.

`make demo-logs` follows the logs.

## Stop, reset

| Command | What it does |
|---|---|
| `make down` | Stops everything. Data stays in Docker volumes. |
| `docker compose --profile app down -v` | Also deletes the database, the stored files and the Whisper model. Ask first. |

## Run from source (only when someone is changing code)

**Needs:** Go 1.25+, Python 3.12+ with `uv`, Node.js 22+, and FFmpeg with libx264 and `ffprobe`.

```sh
make up        # infrastructure only: postgres, redis, storage, litellm; creates the bucket
make migrate   # database migrations (uses `go run`, no global install)
```

Then one terminal for each of these. They use the same ports as the Docker app services, so `make down` the demo first.

```sh
make dev-api
make dev-worker
make dev-ai-worker
make dev-dashboard
make dev-listener
```

## Tests

```sh
make test             # Go vet + tests, Python, dashboard and listening app (type check + unit tests)
make test-go
make test-ai
make test-dashboard
make test-listener
```

- Tests that need PostgreSQL, Redis, S3 or FFmpeg skip themselves when those are missing.
- With `make up` running, most of them run.
- The web apps need `npm ci` in their folder first.

## Useful commands

| Command | What it does |
|---|---|
| `make help` | Every target |
| `make text FILE=… TITLE=… [AUTHOR= CATEGORY= MODE=summary\|full MINUTES=1..30]` | Sends a text to narrate (`scripts/send_text.py`, every option of `POST /texts`) |
| `make url URL=https://… [MODE=full MINUTES=2]` | Reads a UOL article from its address: a 2-minute summary, or the whole article with `MODE=full`. Only `uol.com.br` pages (`PAGE_HOSTS`). |
| `make vozes [SERVICOS=edge,elevenlabs VOZES=male TEXTO="…"]` | Reads a short sample with the female and the male voice of every voice service that has its key (`TTS_<SERVICE>_API_KEY` in `.env`), into `vozes/index.html`, to compare by ear. `make text` and `make url` take `VOZ=feminina\|masculina` and `SERVICO=…`. |
| `make obras [QUAIS=integra\|resumos\|extras] [OBRAS=a,b] [FILME=<id>]` | Loads the 18 demo works in `docs/exemplos/obras` and their curation, no key needed. `OBRAS=`: only these files (names without `.txt`). `extras`: only the curation. `FILME=<video id>`: every film plays that video. |
| `make mock [TITULOS=a,b] [MAX=15]` | Exports the ready titles to `mock/` for a front without the API (Figma Make, say): JSON with the time of every word, MP3 and covers (`docs/mock-figma-make.md`). Needs `make demo` up. |
| `scripts/tunel.sh checar\|iniciar\|parar` | A public HTTPS address for the local API (`docs/tunel.md`). Also `make tunel`, `make tunel-checar`, `make tunel-parar`. |
| `make jobs ID=<id>` | An asset's steps and its listening file |
| `make llm-check` | Checks `OPENCODE_API_KEY` through the gateway. Prints `OK`. |
| `curl -X PUT localhost:8080/assets/<id>/catalog -H 'Content-Type: application/json' -d '{"title":"…","format":"podcast"}'` | Puts an uploaded sound file or video in the listening catalog |

## Conventions

- Every screen is in Portuguese, in the UOL design system. The listening app reuses the dashboard's copy of the design system (`apps/dashboard/src/lib/ds`, alias `$ds`); there is no second copy.
- The UOL Text font is internal and not in the repository. Without its files the apps fall back to Arial and log 404s for `uol-text-*.woff2`. That is expected, not a bug.
- A decision worth recording gets a new ADR in `docs/adr/`, in Portuguese and in the style of the others. Add it to the map in `docs/README.md`, and update `README.md` and `CONTEXT.md` when behavior changes.
- Job types, pipelines per asset kind and their inputs are defined once in `packages/job-contracts`. Python reads the same values through `testdata/contracts.json`, and a golden test keeps them in step.
- Audiobooks: use only public-domain works or UOL's own content.
