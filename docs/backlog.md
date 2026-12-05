# Backlog

Ideas agreed on but not scheduled yet, newest first. When one is picked up it
becomes an OpenSpec change and leaves this list. Effort is a rough guess:
small (a day or less), medium (a few days), large (a week or more).

The journalism, social media and newsroom ideas were added on 2026-11-09.
On 2026-11-10 three of them were moved to the top, in this order, and all
three are done: search the archive (docs/adr/0038), clip from a quote
(docs/adr/0039) and jump cuts (docs/adr/0040). On 2026-12-05 the dashboard's
new look was agreed, and the rest of it comes before the next feature.
Suggested order from here: the dashboard's new look, steps 2 to 4;
transcript correction and glossary; post copy; face blurring and source
credits; sign-in with approval, then publishing to the networks.

## Dashboard

The new look, with the uol design system, comes in four steps (docs/adr/0041). The first, the base, is done: every screen wears the system, in a light and a dark theme, inside the new frame.

- **Video page on a phone** (medium): tabs for the parts of the video, the transcript in the serif with the highlighter, the list of clips with the bar of the chosen clip, and the export drawer with every choice the page has today (preset, caption style, language and position, start and end). The design system gains a button that deletes, and the page puts its title and the way back in the top band. The page turns to Portuguese.
- **Video page on a wide screen** (medium): two columns, and the clips as a table.
- **The other screens** (medium): search, upload, the brand library, presets and AI usage, in Portuguese. The old button and card classes go, and the page's language becomes `pt-BR`.
- **UOL Text files** (small): the font is for internal use, so its three files go into `apps/dashboard/src/lib/ds/fonts` when the repository is private. Until then the text falls back to Arial.

## Journalism

- **Transcript correction and glossary** (medium): edit the transcript's words before they reach captions and translations, and keep a glossary of names, acronyms and places that Whisper and the language model are given, so a wrong name is not burned into a clip.
- **A clip from several quotes** (medium; to discuss, raised on 2026-12-05): a clip is one continuous range today. A quote can already span several sentences (3 s to 3 min, docs/adr/0039), but lines that are apart in the video cannot be joined, so a 15 to 30 s video made of the best lines needs an editor. Options: (a) mark several ranges in the transcript and join them, in order, into one clip; (b) join clips that already exist into a sequence; (c) ask the language model to propose the assembly for a target length. The jump-cut stage already keeps and joins parts of a clip (docs/adr/0040), so most of the export exists. Open points: how to store a clip with several ranges (a clip has one start and one end), face tracking and captions for each part, and what marks a join (hard cut or a short transition).
- **Speakers and name captions** (medium to large): tell the speakers apart, let someone name each once (name and role), and burn a name caption (lower third) when that person appears; builds on the speaker tracking (docs/adr/0023).
- **Face blurring** (medium): blur chosen faces through a clip, for anonymous sources, minors or people who did not consent; reuses the face detector (docs/adr/0022).
- **Source and date credit** (small): a credit line such as "Images: TV Câmara, 08/11" burned in, kept in the preset next to the watermark (docs/adr/0031).
- **Claims to check** (small): the language model lists numbers and factual claims with their time in the video, for the newsroom to verify; it flags, it does not judge.

## Social media

- **Post copy per network** (small): a title, caption, hashtags and an X thread for each clip, in the clip's language, written by the language model.
- **More shapes** (medium): 1:1 and 4:5 for feeds, and a split screen for interviews and debates that stacks the two people in a 9:16 clip.
- **Export with one click** (small): the preset also keeps the formats, and one button exports all of them.
- **Clip cover** (small to medium): pick a frame and put a title over it, as the cover for Shorts and Reels.
- **Sharper jump cuts** (small to medium): move each cut to where the sound actually goes quiet, since Whisper's word timings can start a word a little early (docs/adr/0040), and ask Whisper to write the fillers it now leaves out, so they can be cut too.
- **Subtitle files** (small): download a clip's captions as SRT or VTT, for platforms where captions are uploaded as a file.
- **Publish and schedule** (large): send clips to YouTube, Instagram, TikTok and X, now or at a set time; needs sign-in and each network's authorization.
- **Transitions for vignettes** (small): a short fade between a vignette and the clip, as a preset choice.

## Newsroom

- **Ingest from a link or live** (large): bring in a press conference, a session or a live stream from its address, and cut clips while it is happening.
- **Parallel workers and GPU transcription** (medium): run several jobs at once and transcribe on a GPU, so a busy news day does not queue up.

## Platform

- **Production readiness: sign-in, roles and approval** (large): accounts with email and password, each person seeing their own videos and presets and admins seeing everything; roles (reporter, editor) and an approval step before a clip is published.
- **Shared LiteLLM instance**: point `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL` at the shared gateway (with a key for UltraMedia) once it exists; the local `litellm` service stays for development.
