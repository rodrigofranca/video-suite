# UltraMedia Platform — Domain Glossary

## Asset

A business entity representing a video, a sound file or a text uploaded by the user. Created once per upload, regardless of file content. Two uploads of the same file = two Assets.

An Asset has exactly one Source in the MVP.

Status is persisted in the database: `uploading → processing → ready | failed`. `uploading` lasts while the file streams to storage; an upload that fails or is rejected deletes the Asset instead of marking it `failed`. The API sets `processing` once the Source and Jobs are saved; the worker sets `ready` or `failed` when the HLS job ends. Dashboard filters and lists by status directly — no on-the-fly derivation.

`ready` = HLS generated and playable (for a sound file or a text: the listening file made). Failures in metadata or thumbnail jobs are visible in Job logs but do not set Asset to `failed`. `failed` = HLS job failed.

An Asset can be deleted when it is not uploading and none of its Jobs is pending or running: its rows go by cascade and every stored file under `assets/{id}/` goes after them (ADR 0027). A single Clip can be deleted the same way, with its exported files.

An Asset has a **kind** (`media_assets.kind`, ADR 0045): `video` (an MP4), `audio` (an MP3, M4A or WAV) or `text` (sent to `POST /texts` to be narrated, as a text or as the address of a UOL article, ADR 0047). The kind decides its Pipeline and which Job makes it `ready`: the HLS Job for a video, the listening file for the others.

**Not**: a physical file, a rendition, or a blob.

## Source

The original physical blob uploaded by the user. Tied 1:1 to an Asset in the MVP. Stored in S3-compatible storage under a generated key (never user-provided path). Never public: the metadata and thumbnail jobs read it through short-lived signed URLs, which are secrets and never logged or stored (ADR 0014).

**Not**: a rendition, a processed output, or an artifact.

## Rendition

A processed version of an Asset produced by a Job (e.g., HLS output, thumbnail). Stored as an Artifact.

In MVP: single HLS rendition only (no ABR). Multi-rendition is post-MVP.

**Not**: the original Source.

## Artifact

Any file output produced by a Job and associated with an Asset: the HLS playlist (`hls`), the thumbnail image (`thumbnail`), the extracted audio (`audio`), subtitles (`subtitles`), exported clips (`clip`), a text's narration (`narration`, a private WAV) and the listening file (`listen`, a public M4A at `listen/audio.m4a`, ADR 0045). Linked to both Asset and Job. HLS output, thumbnails and subtitles are publicly readable (ADR 0010, 0013, 0017); clips are not (ADR 0020).

## Technical metadata

What ffprobe found in the Source, one row per Asset in `technical_metadata`: `{"summary": {...}, "ffprobe": {...}}`. The summary (duration, resolution, codecs, bitrate, frame rate, container, size) is what the dashboard shows; its resolution is the picture as shown, so a portrait phone video stored sideways reads as portrait (ADR 0022); the full ffprobe output is kept for debugging.

## Job

A unit of processing work tied to an Asset. Has a type, input, status, logs, and timestamps. Execution model is opaque to the core — worker can be local, container, queue-based, or external.

Input is a typed Go struct defined in the `job-contracts` package, shared between API and Worker. API serializes to JSON for storage; Worker deserializes by job type. No dynamic schema validation in MVP.

A Job can be run again (`POST /assets/{id}/jobs`) once every Job of its Asset has finished. Each re-run is a new Job row — an attempt — so earlier attempts and their logs stay visible. A re-run runs only that Job; re-running `transcode-hls` puts the Asset back in `processing` (ADR 0015).

## Pipeline

Upload triggers automatic job pipeline: `extract-metadata` → `generate-thumbnail` → `transcode-hls` → `extract-audio` → `transcribe-audio` → `analyze-transcript` → `suggest-clips` → `track-faces` (order in `jobcontracts.Pipeline`). No manual trigger required. Each worker processes one job at a time (no parallelism in MVP).

- `extract-metadata`: ffprobe → technical metadata.
- `generate-thumbnail`: a JPEG (max 1280 px wide) at `AtSecond`, or at the middle of the video when it is shorter; first frame as a last resort.
- `transcode-hls`: HLS in up to four qualities by the picture's short side (1080p, 720p, 480p, 360p, never above the source), with a master playlist at `hls/index.m3u8` (ADR 0028); reports progress (0–99 while encoding, 100 when done). The Asset becomes `ready` here; the next steps run while it is already playable (ADR 0017).
- `extract-audio`: the first audio track as 16 kHz mono FLAC, private. A video without audio is not an error.
- `transcribe-audio`: Whisper (AI worker) → Transcript and WebVTT subtitles.
- `analyze-transcript`: a language model, through the LLM gateway (AI worker) → Analysis. Nothing to do when there is no speech.
- `suggest-clips`: the language model picks Clips from the transcript (AI worker). Nothing to do under 30 seconds of speech.
- `track-faces`: finds who to keep in frame through each Clip, the face or, with several people, whoever speaks, and stores its Face track (AI worker, ADR 0022, 0023). Nothing to do without Clips. Re-running `suggest-clips` runs it again after it (`jobcontracts.RerunWith`).

That is a video's Pipeline, plus `package-audio` after `extract-audio`. Each kind has its own (`jobcontracts.Pipelines`; `jobcontracts.Steps` is the order of every step), and the next Job is the next pending one in that order (ADR 0045):

- `audio`: `extract-metadata` → `extract-audio` → `package-audio` → `transcribe-audio` → `analyze-transcript`.
- `text`: `write-script` → `synthesize-speech` → `package-audio` → `transcribe-audio` → `analyze-transcript`.
- `write-script`: the Script, by the language model (a summary) or by splitting the text (the whole text) (AI worker).
- `synthesize-speech`: the Narration, by the text-to-speech provider (AI worker).
- `package-audio`: the listening file, AAC 96 kb/s in M4A at -16 LUFS; for a text it also writes the FLAC that transcription reads. The Asset becomes `ready` here when it is not a video (`jobcontracts.PlayableStep`).

`export-clip` is not in the pipeline: it runs when someone asks for a Clip in a format, and, like a re-run, only when no other Job of the Asset is pending or running.

The API creates all the Job rows as `pending` and queues only the first. When a Job ends, done or failed, the next pending Job of the same Asset is queued (ADR 0009), through the Outbox (ADR 0034). Job statuses: `pending → running → done | failed`.

## Outbox

Domain events recorded in `outbox_events` in the same transaction as the change that caused them, and handled afterwards by a relay (ADR 0034). So work is never lost between the database and the queue. Two events, named in `packages/job-contracts`:

- `job.queued`: a pending Job may run. The relay sends its message to the Job's stream. Recorded by the upload (the first Job), a re-run, an export and a clip edit.
- `job.finished`: a Job ended, done or failed. Recorded by both workers when they save the result. The relay settles the Asset (the HLS Job decides `ready` or `failed`) and queues the next pending Job, writing which in the finished Job's log.

The relay runs inside the API and the media worker; each event is claimed by one relay at a time. It wakes on a PostgreSQL notification and looks every 5 s anyway. A failed event is tried again after 1 s, 2 s, 4 s and so on, up to 5 minutes: with Redis down, Jobs stay `pending` until it is back. Handled events are kept 7 days.

## Transcript

What was said in an Asset, written by the `transcribe-audio` Job: language (detected unless given), full text, segments with start and end times, every word with its start and end (for word-by-word captions; empty for transcripts made before they were saved), and the Whisper model used. One per Asset in `transcripts`; a re-run replaces it. Subtitles are built from it.

### Search

Finding where something was said, across every Asset with a Transcript (ADR 0038). Each Transcript segment is a row of `transcript_segments`, indexed for full-text search with its language's rules and without accents; a trigger keeps the rows in step with the Transcript. A query is read in every language the archive has. A result is a **moment**: a segment with its start and end, the matching words marked. The video page opens at a moment with `?t=` (seconds) and keeps the query in `?q=` for the way back.

### AI usage

What the language model used: one row per call in `llm_usage`, with the Asset, the Job and its type, the model that answered, the tokens in and out, and the cost in US dollars as the gateway priced it (empty when it did not know the price). Every answer counts, also one that was unusable and asked again. Rows stay when their Asset is deleted. Jobs from before calls were recorded were read back from their logs (ADR 0032).

### Vignette

An opening or closing in the library: a short MP4 uploaded once (up to 100 MB and 30 s), private in storage under `library/vignettes/`, joined before or after exported Clips by a Preset (ADR 0030). One in use by a Preset cannot be deleted.

### Watermark

An image in the library (PNG or JPEG, up to 5 MB and 4096 px a side), private in storage under `library/watermarks/`, laid by a Preset over exported Clips: in a corner, below the captions and not over the Vignettes (ADR 0031). One in use by a Preset cannot be deleted.

### Preset

A named set of export choices: whether to burn captions, their style, position, color, case and language; an opening and a closing, each with a Vignette for horizontal Clips and one for vertical Clips; a Watermark with its corner, size (a percentage of the Clip's shorter side) and opacity (ADR 0031); and whether to make jump cuts (ADR 0040). An export uses the version in its own shape, else the other one fitted over a blurred copy of itself. The export copies the Preset's Vignette keys and name, so changing the Preset later does not change it.

### Translation

A Transcript in another language, written by the language model in the `translate-transcript` Job for captions in that language (ADR 0029): the Transcript's segments with the same times and translated text, and the translated words placed on the original speech (a word at a given share of its line shows when the same share of the original line was said). One per Asset and language in `transcript_translations`, with translated WebVTT subtitles; a new Transcript removes them. The Job runs before the first export in a language, which waits for it; `jobcontracts.After` says which Job follows one outside the pipeline.

## Analysis

What a language model wrote about an Asset from its Transcript, by the `analyze-transcript` Job: a summary, topic tags and chapters (start in seconds and a title), in the Transcript's language, plus the model that answered. One per Asset in `analyses`; a re-run replaces it (ADR 0019). Chapters always start where a transcript passage starts.

**Not**: technical metadata (ffprobe) or the metadata `summary` object, which describe the file, not its content.

## Script

What a text's narration reads, one per text Asset in `scripts` (ADR 0045): the mode (`summary`, a spoken summary of 1 to 30 minutes written by the language model; or `full`, the whole text split at its headings and paragraphs), the minutes asked, the language, the voice (a name, or a kind: `female` or `male`, and the voice service, ADR 0048), and the chapters (a title and its paragraphs). Written by `write-script`; writing it again clears the Narration.

### Narration

The Script read aloud by a text-to-speech provider (the one the Script asks for, or `TTS_PROVIDER`; ADR 0048): the opening ("Title, by Author."), each chapter's title when there are several, and the paragraphs, with fixed pauses between them. Saved with the Script: when each chapter and paragraph starts and ends, the narrator (provider and voice), the length and the characters sent. The listening app follows the text with these times.

## Catalog entry

How an Asset shows in the listening catalog (`catalog_entries`, ADR 0045): title, author, category, format (`microbook`, `audiobook`, `podcast`, `documentary`, `article`), description and cover. Any kind of Asset can have one; a text gets it when it is sent. The catalog lists only Assets that are `ready` and have a listening file. Removing the entry leaves the Asset.

### Curation

What an editor adds to a Catalog entry for the listening screens, in `title_extras` (ADR 0049): year, genre, a typographic cover (lines and a tone), whether it is featured, a link to continue on UOL, and the film the book became (with its length, for the "sessão dupla": the summary, then the film). Changes without narrating again.

### Listener

Someone listening, known only by an anonymous id the front makes and sends in `X-Listener` (ADR 0049). Each listener has their progress per title, a rating from 1 to 5 and a saved list.

## Clip

A moment of an Asset that works as a short standalone video, suggested by the `suggest-clips` Job: start and end on transcript segment boundaries (10 to 90 seconds), title, reason and a score from 1 to 10. Up to 5 per Asset in `clips`; a new suggestion run replaces them, except the ones edited by hand, which stay, and new suggestions that repeat more than half of one are left out (ADR 0026). A Clip can also be made by someone from a **quote** in the Transcript (ADR 0039): the first and last word picked, the range snapped to them with a little room, the quote as the title; it has no Job and no score (`origin` is `quote`, else `suggested`), comes first in the list and stays when clips are suggested again. Its start, end and title can be adjusted by hand before exporting (3 s to 3 minutes, inside the video; `edited_at` records it, ADR 0024); new times clear its Face track and run `track-faces` for that Clip only. An export (`export-clip`) cuts a Clip into an MP4 in one format, `original`, `vertical` (centre crop, 9:16), `vertical-face` (a 9:16 crop that follows the Face track, or the centre without one) or `vertical-blur` (whole frame over a blurred copy, 9:16), optionally with burned-in captions in one of five styles: `highlight` (the word being said in yellow, the default), `box` (a box behind it), `karaoke` (words fill with color as they are said), `one-word` (only the word being said, big) — these need the Transcript's word timings (ADR 0021) — or `lines` (subtitle lines), at the bottom, middle or top, with an accent color for the highlighted word, the box and the karaoke fill, and optionally in capitals (ADR 0025), in the Transcript's language or in a Translation of it (ADR 0029), and with an opening and a closing Vignette from a Preset (ADR 0030), and optionally with **jump cuts**: only the words are kept, with a little room around each, and longer pauses and filler sounds are cut out, planned from the Transcript's word timings (ADR 0040). Exported files are private and downloaded through signed links (ADR 0020).

An export is one FFmpeg run built from a list of **export stages** (ADR 0035), in the order the job picks: `Frame` (the format), `Watermark`, `Captions` (on top of the watermark), `JumpCuts` (which cut the captions with the picture) and `Vignettes` (last, so they get none of the others). Each stage takes the clip as the stages before left it and adds its filters to the graph; a new effect is one more stage.

**Not**: a Rendition (which is the whole video for playback) or a chapter (which marks a part of the video without cutting it).

## Face track

Who to keep in frame through a Clip, stored with it (`clips.face_track`) by the `track-faces` Job: the share of samples with a face (`coverage`), what it follows (`follows`: `speaker` when several people are on screen together and the video has sound, `face` for the biggest face otherwise), how many people are on screen at once (`people`) and a camera path, the centre of the 9:16 window over time as a share of the picture width, in seconds from the Clip start. Empty when a face is in less than 30% of the Clip or the picture is already narrower than 9:16 (ADR 0022, 0023).

## LLM gateway

The LiteLLM service every language model call goes through (ADR 0018). Services use the OpenAI API with a model name defined in the gateway (`ultramedia-text`); the provider (OpenCode first), its model ID and its key exist only in `infra/litellm/config.yaml` and the gateway's environment.

## Limits

MVP enforces: upload max **2GB**, job processing timeout **30 minutes**. API rejects oversized uploads before storage (by `Content-Length`, or while streaming when the size is unknown) and accepts only `.mp4` files that start with an MP4 `ftyp` box, and sound files (`.mp3`, `.m4a`, `.wav`) that look like one. A text is up to 2 million characters. Worker marks job as `failed` on timeout.

## Monorepo

Directory structure follows monorepo conventions (`apps/`, `packages/`) but no Turborepo/Nx in MVP. Makefile orchestrates builds and dev tasks. Turborepo added when JS packages multiply. Go modules handle `job-contracts` package sharing natively.

## Use case

A command the platform carries out when someone asks for it, apart from how they asked: it checks the request, applies the rules and drives the ports (the store, the queue, the storage), and answers with a kind of problem (invalid, not found, conflict, unavailable, too large, unsupported) instead of an HTTP status. Use cases live in `apps/api/internal/app`; the HTTP handlers translate to and from them, and reads that only show data stay in the HTTP layer (ADR 0033). Every command of the API is one: upload, delete and re-run on videos, edit, delete and export on clips, saving and deleting presets, and the brand library.

## Library

The private brand files that presets use: opening and closing vignettes (ADR 0030) and watermark images (ADR 0031). One use case, `app.Library`, adds and removes them; each kind of file (`app.FileKind`) brings its own checks, size limit and storage key. A file cannot be removed while a preset uses it.

## Player

UltraMedia is the intended primary player in the dashboard, with `hls.js` as the fallback. Until UltraMedia is packaged, the dashboard uses `hls.js` (native HLS where MSE is missing), isolated in `HlsPlayer.svelte` (ADR 0012). No other player dependency in MVP.

The player reads HLS straight from storage: only `assets/*/hls/*`, `assets/*/thumbnails/*`, `assets/*/subtitles/*` and `assets/*/listen/*` are publicly readable; sources and extracted audio stay private (ADR 0010, 0013, 0017). Subtitles are sidecar WebVTT `<track>` files.

## Worker

Process that picks pending Jobs and executes them. Separate from the API process. Two kinds, each reading its own stream (ADR 0016):

- **Media worker** (Go, `apps/worker`): stream `jobs`, group `workers`; FFmpeg jobs, including `export-clip` and `package-audio`.
- **AI worker** (Python, `apps/ai-worker`): stream `jobs:ai`, group `ai-workers`; `transcribe-audio`, `analyze-transcript`, `suggest-clips`, `track-faces`, `translate-transcript`, `write-script` and `synthesize-speech`. It mirrors the media worker's lifecycle, and its contracts are checked against `packages/job-contracts/testdata/contracts.json`.

`jobcontracts.StreamFor` decides which stream a Job goes to, from the **job type table** (`jobcontracts.JobTypes`, ADR 0036): each type's name, the label people see, the worker that runs it and whether it can run again by hand. The API, the dashboard and both workers read it, and tests check that each worker handles exactly its types. The AI worker's jobs that ask the language model follow one template (`LLMTask`): check the input, plan the requests, check every prompt's length, ask, save.

Queue: Redis Streams (XADD/XREADGROUP) for at-least-once delivery and job re-claim on worker crash. Only the Outbox relay writes to it. NATS is a future upgrade path.

Queue message: fields `job_id`, `type` and `payload` (JSON of the typed input), defined in `packages/job-contracts`. The PostgreSQL job row is the source of truth; the message only says which job to run. The worker acks every message, even when the job fails. It does not ack a job interrupted by shutdown (the job stays `running`), and on restart it first re-runs messages it received but never acked, so `WORKER_NAME` (and `AI_WORKER_NAME`) must stay stable. A duplicate delivery of a finished job is skipped.
