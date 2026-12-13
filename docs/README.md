# Documentation map

## Which document wins

When two documents disagree, the one higher on this list is correct:

1. **[`CONTEXT.md`](../CONTEXT.md)**: domain glossary and current rules (statuses, pipeline, limits).
2. **[`docs/adr/`](adr/)**: architecture decisions, one per file.
3. **[`openspec/specs/`](../openspec/specs/)**: what the code is required to do today. Changes in progress live in `openspec/changes/`.
4. **[PRD v0.1](ultramedia-platform-prd-v0.1.md)** and **[Milestone 1 roadmap](ultramedia-platform-roadmap-milestone-1.md)**: product vision, scope and plan. Their technical details are older than items 1–3.
5. **[`docs/discovery/`](discovery/)**: the original brainstorming and a first PRD draft. Kept for history only.

Ideas agreed on but not scheduled are in the [backlog](backlog.md).

To test listening end to end on a machine with Docker (a text narrated, the listening app, a podcast and a video in the catalog, search), follow [teste-local.md](teste-local.md), in Portuguese.

A prompt to paste into Claude Code on that machine, to bring the project up and test narration with Edge and ElevenLabs, is in [prompt-local.md](prompt-local.md).
The prompt that generates the static export (`make mock`) for a front without the API, such as a Figma Make prototype, is in [prompt-mock.md](prompt-mock.md).

Two runbooks for bringing the stacks up on their own:

- [subir-api.md](subir-api.md): the REST API and the media worker, **without** the AI stack (the API does not call the Python worker; they talk through PostgreSQL, Redis Streams and S3).
- [subir-ia.md](subir-ia.md): the AI stack (`ai-worker` + LiteLLM gateway), either together with everything (`make demo`) or separately, pointing at the Postgres, Redis and S3 of an API running elsewhere.

## Known differences in the PRD and roadmap

These parts of the PRD v0.1 and the roadmap are superseded:

| Topic | PRD / roadmap say | Current rule | Source |
|---|---|---|---|
| Asset statuses | `created`, `processing`, `ready`, `failed` | `uploading`, `processing`, `ready`, `failed` | `CONTEXT.md`, migration 0001 |
| Job statuses | `completed` | `done` | migration 0003, `media-core/domain` |
| When an asset is `ready` | all jobs succeeded | the HLS job succeeded | ADR 0003 |
| Job order | all jobs created and run independently | `extract-metadata` → `generate-thumbnail` → `transcode-hls` → `extract-audio` → `transcribe-audio` → `analyze-transcript` → `suggest-clips`, one at a time | `CONTEXT.md` |
| Tables | `assets`, `media_files`, `processing_jobs`, `job_logs` | `media_assets`, `media_sources`, `processing_jobs`, `job_logs`, `artifacts`, `technical_metadata`, `transcripts`, `analyses`, `clips` | migrations 0001–0011 |
| Upload title | `title` field | only `filename` for now | migration 0001 |
| Health route | `GET /health` | `GET /healthz` | `api-skeleton` spec |
| Local storage | MinIO | RustFS (S3 API) | ADR 0008 |
| Storage variables | `S3_*` (roadmap) / `MINIO_*` (old `.env`) | `S3_*` | `.env.example` |
| ADR numbering | ADR 001–004 inside the PRD | `docs/adr/0004`–`0007` | `docs/adr/` |
| HLS playlist name | `master.m3u8` | `index.m3u8` (the master playlist; one folder per quality, ADR 0028) | `storage.HLSManifestKey` |
| Playback API | `GET /assets/:id/playback` only | also included in `GET /assets/:id` as `playback` | `asset-api` spec |

## Decisions taken in step 2

Confirmed on 2026-11-07 and recorded as ADRs:

- [0009](adr/0009-pipeline-chaining.md): the API creates all job rows and queues the first; the next is queued when a job ends (through the outbox since 0034).
- [0010](adr/0010-public-hls-playback.md): the player reads HLS straight from storage; only `assets/*/hls/*` is public.
- [0011](adr/0011-status-polling.md): the dashboard polls every 3 seconds.
- [0012](adr/0012-hls-js-before-ultramedia.md): `hls.js` until the UltraMedia player is packaged.

## Decisions taken in step 3

- [0013](adr/0013-public-thumbnails.md): thumbnails are public, like the HLS output.
- [0014](adr/0014-signed-urls-for-source-reads.md): the metadata and thumbnail jobs read the source through signed URLs instead of downloading it.

## Decisions taken in Milestone 2

- [0016](adr/0016-python-ai-worker-own-stream.md): the AI worker is Python, reads its own `jobs:ai` stream and mirrors the Go contracts.
- [0017](adr/0017-transcription-after-hls.md): transcription runs after HLS; transcripts in the database, public WebVTT subtitles.
- [0018](adr/0018-llm-gateway-litellm.md): language models only through a LiteLLM gateway; OpenCode is the first provider; the image is pinned by digest.
- [0019](adr/0019-transcript-analysis.md): one analysis per asset after transcription: summary, tags and chapters from one checked JSON answer.

## Decisions taken in the AI clipping phase

- [0020](adr/0020-ai-clips.md): the model suggests clips in the pipeline; exports run on request in three formats, with optional burned-in captions, and stay private behind signed download links.
- [0021](adr/0021-word-by-word-captions.md): transcripts keep each word's timing; clip captions come in five styles (highlighted word, word box, karaoke, one word at a time, lines).
- [0022](adr/0022-face-following-vertical-clips.md): a pipeline step finds the main face in each clip (YuNet) and stores a camera path; the `vertical-face` export follows it, falling back to the centre. Rotated phone videos are measured as shown.
- [0023](adr/0023-follow-the-active-speaker.md): with several people on screen, Light-ASD (an audio-visual model, run in ONNX Runtime without PyTorch) tells who is speaking and the vertical crop follows them; re-running clip suggestions tracks faces again.
- [0024](adr/0024-edit-clips-by-hand.md): clips can be adjusted before exporting (start, end, title), snapping to transcript sentences; new times track faces again for that clip and mark older exports as outdated.
- [0025](adr/0025-caption-position-color-and-case.md): burned-in captions can sit at the bottom, middle or top, take one of five accent colors and be all capitals, chosen per export; each style keeps its own look by default.
- [0026](adr/0026-keep-edited-clips-when-suggesting-again.md): suggesting clips again keeps the clips edited by hand and leaves out new suggestions that repeat them; the dashboard asks first, saying what will change.
- [0027](adr/0027-delete-videos-and-clips.md): videos and clips can be deleted from the API and the dashboard, with every stored file; database first, then storage; only while no job runs.
- [0028](adr/0028-adaptive-hls.md): HLS in up to four qualities (1080p, 720p, 480p, 360p) from one FFmpeg run with aligned keyframes; the master playlist keeps the old address; stale HLS files are removed; the player has a quality menu.
- [0029](adr/0029-translated-captions.md): captions in six languages: the language model translates the transcript line for line, once per language, before the first export in it; translated words are placed on the original speech; the player gets the translated subtitles.
- [0030](adr/0030-vignettes-and-presets.md): opening and closing vignettes from a private library, joined to exports in one FFmpeg run (fitted when the shape differs); presets keep the caption choices and the vignettes.
- [0031](adr/0031-watermark.md): a watermark image in presets, in a corner, sized by the clip's shorter side so it matches in both shapes, under the captions and not on the vignettes.
- [0032](adr/0032-ai-usage.md): every call to the language model is recorded with its tokens and the cost LiteLLM reports; totals per video and per period in the dashboard.
- [0033](adr/0033-use-cases-ports-and-adapters.md): a light Clean Architecture in the API: use cases in `apps/api/internal/app` behind small ports, HTTP handlers as adapters, reads stay direct; every command is a use case now (upload, delete, re-run, clip edit and export, presets), and vignettes and watermarks share one library with a strategy per kind of file.
- [0034](adr/0034-outbox-and-domain-events.md): a transactional outbox with domain events: `job.queued` and `job.finished` are recorded with the change, and a relay in the API and the media worker sends jobs to Redis and moves the pipeline on; Redis down no longer fails videos; chaining lives in one place, in Go.
- [0035](adr/0035-export-stages-and-filter-graph.md): clip export as a list of stages (frame, watermark, captions, vignettes) over an FFmpeg filter graph builder, in one FFmpeg run; the job picks the order; HLS uses the builder too; each new effect is one more stage.
- [0036](adr/0036-job-type-table-and-llm-task-template.md): one table of job types (name, label, worker, can run again) feeds the stream, the shared contracts, the API's re-run check and labels, the dashboard and the handler checks; the jobs that ask the language model follow a Template Method (`LLMTask`).
- [0037](adr/0037-dashboard-components-and-state.md): the dashboard in small components, with page state in rune classes (`AssetPage`, `JobResult`, `ExportChoices`), rules in plain functions and the brand library as one component for every kind of file; its first unit tests, with Vitest.
- [0038](adr/0038-archive-search.md): search what was said in every video: one row per transcript segment with a full-text index kept by a trigger, each transcript read with its language's rules and without accents, the query read in every language of the archive; results open the video at the moment.
- [0039](adr/0039-clips-from-a-quote.md): a clip made from a quote: pick the first and last word in the transcript, the range snaps to them with a little room, the quote is the title; `clips.origin` (`suggested` or `quote`), quote clips first and kept when clips are suggested again; finding text in the transcript.
- [0040](adr/0040-jump-cuts.md): jump cuts: an export option, in the preset too, that keeps each word with a little room and cuts the longer pauses and filler sounds, planned from the word timings; one more export stage (trim and concat), after the captions and before the vignettes.
- [0041](adr/0041-dashboard-with-the-uol-design-system.md): the dashboard wears the uol design system: its tokens, components and fonts are copied into `apps/dashboard/src/lib/ds`, `tokens.css` is generated from `tokens.json` and checked by a test, the theme follows the operating system through `data-theme`, and the frame is a bottom bar on a phone and a compact top with the search on a wide screen; the first of four steps, in which every screen changes its look and none changes place; the screens are rebuilt, and turn to Portuguese, in the next three.
- [0042](adr/0042-video-page-on-a-phone.md): the video page fits the screen, in Portuguese: the video stays at the top and four views in tabs (transcript, clips, summary, details) scroll under it and keep their place; the clips are a list with a bar for the chosen one, exporting and editing each open a drawer, the export choices (format included) are one set for the page, the steps are a timeline with Portuguese names from the job table, and the design system gains a button that deletes.
- [0043](adr/0043-video-page-on-a-wide-screen.md): from 1200 px the video page has two columns that fit the screen: the video with the clips or the details under it, and the transcript or the summary at its side, each column with its own tabs; the clips are a table whose rows offer their next step, and the views are not mounted again when the width changes.
- [0044](adr/0044-the-other-screens-in-portuguese.md): the other screens (the list of videos, upload, search, presets with the brand library, AI usage) are made of the design system's pieces, in Portuguese: a video's line says its state only while it is not ready, deleting a preset asks first in its own card, a cost is written the same way in the tables and the chart; the old button and card classes and the English names go, and the design system gains a progress bar and a file field.
- [0045](adr/0045-listening-texts-narration-and-catalog.md): listening: an asset is a video, a sound file or a text, each with its own pipeline; a text becomes a script (a spoken summary of 3 to 30 minutes, or the whole text split in chapters) and a narration by a text-to-speech provider chosen in the configuration (Google, Azure, ElevenLabs, Gemini, any OpenAI-compatible endpoint); every kind ends in a loudness-normalized M4A to listen to; a catalog entry (title, author, category, format, cover) puts any asset in the listening catalog, with chapters and the text following the voice.
- [0046](adr/0046-listening-app.md): the listening app, `apps/listener`, apart from the dashboard and wearing the same design system: the catalog by format and category, a title's page with its chapters, a player that keeps playing from screen to screen with the text following the voice, search that opens the player at the moment, and a library; progress is kept in the browser.
- [0047](adr/0047-uol-articles-from-their-address.md): a UOL article from its address: `POST /texts` takes a `url`, the API reads the page (JSON-LD and `og:` metadata, the body found by its paragraph text, without menus, ads and related links), only from `PAGE_HOSTS` (UOL) and checked again at every redirect; the page fills the catalog entry and its address is kept (`sourceUrl`); an article's summary is 2 minutes by default, opens with the news and is at most half the article; summaries now go from 1 to 30 minutes.
- [0048](adr/0048-voice-kind-and-several-voice-services.md): a female or a male voice, and several voice services at once: `POST /texts` takes `provider` (one of `jobcontracts.TTSProviders`) and `gender` (`female` or `male`), kept in `scripts`; each provider knows a voice of each kind per language (`TTS_<SERVICE>_FEMALE`/`_MALE` replace them); every `TTS_*` setting also exists per service (`TTS_ELEVENLABS_API_KEY`...), and the AI worker keeps every service that has one; `make vozes` reads a sample with each voice into `vozes/index.html`, to compare them by ear.
- [0049](adr/0049-curadoria-e-ouvintes.md): curation per title (`title_extras`: year, genre, cover, featured, a UOL link, the film and the "sessão dupla"; `PUT /assets/{id}/extras`), each listener's progress, rating and saved list by an anonymous `X-Listener` id (`/me`), `GET /home` with rails, sentences with times and `subtitlesUrl` in `GET /catalog/{id}`, the `/files` proxy for a single tunnel, `DASHBOARD_ORIGIN=*`, `AI_ENABLED=false` for the API without the AI stack, the demo summaries written in advance, and `make mock`, a static export.
- [0050](adr/0050-app-do-ouvinte-unificado.md): one listening app, `apps/listener`, using the curation and the listener routes: an anonymous id in `X-Listener`, progress kept in the browser and sent to `PUT /me/progress` (joined with `GET /me` when the app opens, the newer place winning), a rating and a saved list on the title page and "Minha lista" in the library, `GET /home` on the home, the typographic covers, the word being said marked in the player (the sentence's time shared by letters), chapter marks on the time line, and the film of the "sessão dupla" played with hls.js at `/filme/{id}`; the React prototype (ouça+) does not come back.
