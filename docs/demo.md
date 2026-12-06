# Demo script

A 5-minute walkthrough of the pipeline, from upload to AI summary. It needs Docker and, for the summary, an OpenCode API key.

## Before the demo

```sh
cp .env.example .env   # set OPENCODE_API_KEY for summaries, tags and chapters
make demo              # builds and starts everything (first build takes a few minutes)
make llm-check         # should print OK: the language model answers through the gateway
make sample            # creates samples/sample.mp4: 30 s, 720p, with a tone (no speech)
```

For the transcription and summary part, use an MP4 of a minute or more with someone speaking about a few topics (a phone recording works; chapters only appear for videos that change topic), or `make sample-speech` if your FFmpeg has flite (Ubuntu and Debian builds do). The first `make demo` downloads the Whisper model, so give the AI worker a minute before the first upload.

Open http://localhost:5173. Keep `make demo-logs` running in a terminal if you want to show the worker output.

## Script

1. **The empty dashboard.** "UltraMedia turns raw video into playable, inspectable assets. Everything runs locally: Go API, Go worker with FFmpeg, PostgreSQL, Redis Streams and S3-compatible storage."
2. **Upload.** Click **Enviar vídeo** at the top (**Enviar** in the bottom bar on a phone), pick `samples/sample.mp4` and click **Enviar vídeo →**; the bar shows how much has gone. "The file streams straight to object storage; nothing is buffered in the API."
3. **The pipeline.** The video page opens on **Detalhes** while it processes. "Every step is a job with its own status and logs: metadata with ffprobe, a thumbnail, then the encoding to HLS." Point at the encoding percentage and the thumbnail behind it.
4. **Logs.** Under **Etapas**, tap **Codificação do vídeo** to open its logs: the exact FFmpeg command, timings, segments uploaded. "When something fails, this is where you see why."
5. **Metadata.** Show **Sobre o arquivo** (duration, resolution, codecs, bitrate) and open **JSON do ffprobe**.
6. **Playback.** Press play. "This is HLS, read straight from storage, played with hls.js, in up to four qualities: the player picks the one the connection can take." In **Detalhes**, **Qualidade do vídeo** has **Automática** and each quality.
7. **Transcript and subtitles.** "After the video is playable, the Go worker extracts the audio and a Python worker transcribes it with Whisper, locally." Turn on the subtitles in the player, then open **Transcrição** and tap a line to jump there. "The video stays at the top; only the view under it scrolls." On a wide screen (1200 px or more) the transcript and the summary are at the side of the video, and the clips and the details under it.
8. **Summary, tags and chapters.** Open **Resumo**. "Then a language model reads the transcript and writes a summary, tags and chapters. The call goes through a LiteLLM gateway, so the model or provider can change without touching the code." Tap a chapter to jump there.
9. **Clips.** Open **Cortes**. "The same model picks the moments that work as standalone clips." Tap the first clip: its bar comes up at the foot; the play button shows just that range. (On a wide screen the clips are a table, and each row has its own **Exportar** or **Baixar**.) Tap **Exportar →**: the drawer opens on **9:16 rosto**; tap **Exportar 9:16 rosto →**. Seconds later the bar says **✓ 9:16 rosto pronto** and offers **Baixar**; in the drawer, **Ver** plays the vertical clip, framed on the speaker's face (with two people on screen, it cuts to whoever is talking), with captions that highlight each word as it is said. Export **9:16** too to compare it with the plain centre crop. Under **Mais opções de legenda**, try another **Estilo** (caixa na palavra, karaokê, uma palavra por vez), move it to **Em cima**, pick another color and **Tudo em maiúsculas**, and export again; the choices stay for the next clip. Then tap **Editar**: move the start to the next sentence, rename the clip, **Ouvir**, **Salvar**: the faces are found again for the new range, and the clip says **! exportar de novo**. Last, pick another **Idioma** (say inglês) and export **9:16** again: "The model translates the transcript first, line for line, and the captions come out translated, still in time with the speech." The player now offers the translated subtitles too.
10. **Presets and vignettes.** Open **Presets**, upload a short opening (an MP4 with a logo) and a closing under **Vinhetas**, and a logo under **Marcas-d'água**, then **Criar preset**: pick a caption style and color, the opening for 9:16 clips, the closing, and the watermark (the preview shows it in both shapes). The list says what the preset does, in words. Back on the video, pick the **Preset** in the export drawer and export **9:16 rosto**: "The preset fills in the caption choices, joins the opening and the closing and lays the logo, in one FFmpeg run; an opening made for 16:9 is shown whole over a blurred copy of itself."
11. **What the AI cost.** In **Detalhes**, **Uso de IA** shows the tokens and the cost of the video's summary, clips and translations. Open **Uso de IA** in the menu: "Every call to the language model is recorded with its tokens and the cost the gateway reports; here are the totals per day, action, model and video." Hover a bar for that day's numbers.
12. **Search the archive.** In the search at the top (on a phone, **Buscar** in the bottom bar or the box on **Vídeos**), type a word said in the video, without its accents: "Every transcript is indexed by segment, with its language's rules: accents and word endings don't matter, and a phrase goes in quotes." Tap a moment: the video opens there, with the transcript scrolled to the line; the arrow at the top goes back to the results.
13. **Clip from a quote.** On the video the search opened, tap **Marcar citação** at the foot of the transcript, then the first and the last word of a sentence: "The clip snaps to the words, with a little room so the first syllable is not cut." **Ouvir**, then **Criar corte →**: **Cortes** opens with the new clip chosen, under **Suas citações**, named after the quote, and it exports like any other. Suggesting clips again keeps it.
14. **Jump cuts.** On a clip with pauses, tick **Cortes secos** in the export drawer and export **9:16**: "Only the words stay, with a little room around each; the longer pauses and filler sounds go, as in Reels and TikTok." The file says how long it came out, say "27 s, cortes secos", and the captions still land on each word. A preset can make jump cuts too: **Presets** → **Edição**.
15. **Run a job again.** In **Detalhes**, open **Miniatura** and tap **Rodar de novo**. "A new attempt is added; the earlier one stays in the history."
16. **The list.** Go back to **Vídeos**: thumbnail, day, duration and resolution; a line says its state only while the video is not ready.
17. **Clean up.** Open a test video, go to the end of **Detalhes**, tap **Apagar vídeo** and confirm: "The video, its clips and every stored file are gone; the list no longer shows it."
18. **What's next.** "Next: transcript correction with a glossary, so names come out right; after that, sign-in, to run it on a server."

## After the demo

```sh
make down     # stops everything; data is kept in Docker volumes
```

To start from an empty state, also remove the volumes: `docker compose --profile app down -v`.

See the [known limitations](../README.md#known-limitations) before showing it to others.
