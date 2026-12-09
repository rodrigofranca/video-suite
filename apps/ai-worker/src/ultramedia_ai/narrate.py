"""The synthesize-speech job: a text asset's script read aloud by a
text-to-speech provider (docs/adr/0045).

The script is read in order: the title and author, then each chapter, its
title first when there are several, then its paragraphs. A paragraph longer
than the provider takes in one request is split at sentences. The pieces are
joined into one WAV file with short pauses between paragraphs and longer ones
between chapters, written as they arrive (a long book does not stay in
memory), and the time each chapter and paragraph starts and ends is saved
with the script: the app highlights the paragraph being read and jumps to a
chapter from it.
"""

from __future__ import annotations

import logging
import os
import re
import tempfile
import wave
from collections import deque
from concurrent.futures import ThreadPoolExecutor
from typing import Iterator

from . import contracts, tts
from .answers import NotConfigured
from .config import Config
from .runner import JobContext
from .storage import Storage
from .store import Store

ARTIFACT_NARRATION = "narration"

LEAD_IN = 0.4  # seconds of silence before the first word
PAUSE_PARAGRAPH = 0.55
PAUSE_HEADING = 0.8  # after the opening and a chapter's title
PAUSE_CHAPTER = 1.3
TAIL = 1.0

# How the opening and the chapter titles are read, by language.
OPENING = {"pt": "{title}, de {author}.", "en": "{title}, by {author}.", "es": "{title}, de {author}.",
           "fr": "{title}, de {author}.", "de": "{title}, von {author}.", "it": "{title}, di {author}."}
CHAPTER = {"pt": "Capítulo {n}. {title}.", "en": "Chapter {n}. {title}.", "es": "Capítulo {n}. {title}.",
           "fr": "Chapitre {n}. {title}.", "de": "Kapitel {n}. {title}.", "it": "Capitolo {n}. {title}."}

_NAMED = re.compile(r"^(cap[ií]tulo|chapter|chapitre|kapitel|capitolo|parte|part|livro|book|pr[oó]logo|prologue|ep[ií]logo|epilogue)\b", re.IGNORECASE)
_SENTENCE_END = re.compile(r"(?<=[.!?…])[\"'»”)]*\s+")


class Narrator:
    """Narrates with the provider and the kind of voice the text asked for,
    or the default provider and its voice (docs/adr/0048)."""

    def __init__(
        self, cfg: Config, storage: Storage, store: Store, voices: tts.Voices | tts.Provider | None,
        log: logging.Logger,
    ):
        if isinstance(voices, tts.Provider):
            voices = tts.Voices.of(voices)
        self.cfg, self.storage, self.store, self.voices, self.log = cfg, storage, store, voices, log

    def __call__(self, ctx: JobContext, payload: str) -> None:
        inp = contracts.SynthesizeSpeechInput.from_json(payload)
        if not contracts.is_id(inp.asset_id) or inp.narration_key != contracts.narration_key(inp.asset_id):
            raise ValueError(f"invalid input: asset_id {inp.asset_id!r}, narration_key {inp.narration_key!r}")
        script = self.store.get_script(inp.asset_id)
        if script is None:
            raise ValueError("the asset has no script: it is not a text")
        asked = script.get("provider") or ""
        if self.voices is None or not (asked or self.voices.default):
            raise NotConfigured("no text-to-speech provider is configured: set TTS_PROVIDER (see .env.example)")
        provider = self.voices.get(asked)
        provider.check()
        if not script["chapters"]:
            raise ValueError("the script is empty: write-script has not run, or failed")
        entry = self.store.get_catalog_entry(inp.asset_id) or {}
        language = script["language"] or "pt"
        voice = provider.voice_for(language, script["voice"], script.get("gender") or "")
        plan = reading_plan(script["chapters"], entry.get("title") or "", entry.get("author") or "", language,
                            provider.max_chars)
        characters = sum(len(piece) for item in plan for piece in item["pieces"])
        ctx.log.info(
            "narrating %d chapters, %d characters, with %s voice %s, in %d requests",
            len(script["chapters"]), characters, provider.name, voice, sum(len(i["pieces"]) for i in plan),
        )

        with tempfile.TemporaryDirectory(prefix=f"narrate-{inp.asset_id}-", dir=self.cfg.temp_dir) as tmp:
            path = os.path.join(tmp, "narration.wav")
            narration, seconds = self._speak(ctx, provider, plan, voice, language, path)
            ctx.log.info("uploading narration key=%s (%.1f s)", inp.narration_key, seconds)
            self.storage.upload_file(inp.narration_key, path, "audio/wav")
        self.store.create_artifact(
            inp.asset_id, ctx.job.id, ARTIFACT_NARRATION, inp.narration_key,
            {"durationSeconds": round(seconds, 3), "characters": characters, "narrator": f"{provider.name}/{voice}"},
        )
        self.store.save_narration(inp.asset_id, ctx.job.id, narration, f"{provider.name}/{voice}", seconds, characters)
        ctx.log.info("narration saved: %s, %d characters", _clock(seconds), characters)

    def _speak(
        self, ctx: JobContext, provider: tts.Provider, plan: list[dict], voice: str, language: str, path: str,
    ) -> tuple[list[dict], float]:
        total = sum(len(i["pieces"]) for i in plan)
        done = 0
        out = None
        rate = 0
        position = 0.0  # seconds written
        chapters: list[dict] = []
        speeches = self._speeches(ctx, provider, [piece for item in plan for piece in item["pieces"]], voice, language)
        try:
            for item in plan:
                for n, _ in enumerate(item["pieces"]):
                    speech = next(speeches)
                    if out is None:
                        rate = speech.rate
                        out = wave.open(path, "wb")
                        out.setnchannels(1)
                        out.setsampwidth(2)
                        out.setframerate(rate)
                        out.writeframes(tts.silence(LEAD_IN, rate))
                        position = LEAD_IN
                    elif speech.rate != rate:
                        raise tts.TTSError(f"the provider changed its sample rate from {rate} to {speech.rate} Hz")
                    if n == 0:
                        start = position
                    out.writeframes(speech.pcm)
                    position += speech.seconds
                    done += 1
                    ctx.progress(min(99, done * 100 // total))
                end = position
                record(chapters, item, start, end)
                pause = item["pause"]
                out.writeframes(tts.silence(pause, rate))
                position += pause
            if out is not None:
                out.writeframes(tts.silence(TAIL, rate))
                position += TAIL
        finally:
            speeches.close()
            if out is not None:
                out.close()
        if out is None:
            raise ValueError("there was nothing to read")
        for c in chapters:
            c.pop("opening", None)
        return chapters, position


    def _speeches(
        self, ctx: JobContext, provider: tts.Provider, pieces: list[str], voice: str, language: str,
    ) -> Iterator[tts.Speech]:
        """The pieces spoken, in order, asking for a few at once
        (TTS_CONCURRENCY): a book has hundreds of pieces, and one after the
        other they would take longer than a job may run."""
        def speak(piece: str) -> tts.Speech:
            return provider.speak(piece, voice=voice, language=language, sleep=ctx.stop.wait, check=ctx.check)

        n = self.cfg.tts_concurrency
        if n <= 1:
            for piece in pieces:
                yield speak(piece)
            return
        with ThreadPoolExecutor(n, thread_name_prefix="tts") as pool:
            ahead: deque = deque()
            waiting = iter(pieces)
            try:
                for piece in waiting:
                    ahead.append(pool.submit(speak, piece))
                    if len(ahead) == n:
                        break
                while ahead:
                    speech = ahead.popleft().result()
                    piece = next(waiting, None)
                    if piece is not None:
                        ahead.append(pool.submit(speak, piece))
                    yield speech
            finally:
                for future in ahead:
                    future.cancel()


def record(chapters: list[dict], item: dict, start: float, end: float) -> None:
    """Adds a read item of the plan to the narration's chapters. The opening
    starts the first chapter, whose title is read next."""
    start, end = round(start, 3), round(end, 3)
    opened = bool(chapters) and chapters[-1].pop("opening", False)
    if item["kind"] == "chapter" and opened:
        chapters[-1]["end"] = end
        return
    if item["kind"] in ("opening", "chapter") or not chapters:
        chapters.append({"title": item["title"], "start": start, "end": end, "paragraphs": []})
        if item["kind"] == "opening":
            chapters[-1]["opening"] = True
    chapter = chapters[-1]
    chapter["end"] = end
    if item["kind"] == "paragraph":
        chapter["paragraphs"].append({"start": start, "end": end, "text": item["text"]})


def reading_plan(chapters: list[dict], title: str, author: str, language: str, max_chars: int) -> list[dict]:
    """What is read, in order: [{"kind", "title", "text", "pieces", "pause"}]:
    the opening, then each chapter's title (when there are several) and its
    paragraphs."""
    lang = language if language in OPENING else "en"
    plan = []
    if title:
        opening = OPENING[lang].format(title=title, author=author) if author else f"{title}."
        plan.append({"kind": "opening", "title": chapters[0]["title"], "text": opening, "pieces": [opening],
                     "pause": PAUSE_HEADING})
    for i, c in enumerate(chapters):
        if len(chapters) > 1:
            heading = c["title"].rstrip(".") + "."
            if not _NAMED.match(c["title"]):  # "CAPÍTULO I. ..." already says which chapter
                heading = CHAPTER[lang].format(n=i + 1, title=c["title"].rstrip("."))
            plan.append({"kind": "chapter", "title": c["title"], "text": heading, "pieces": [heading],
                         "pause": PAUSE_HEADING})
        for j, p in enumerate(c["paragraphs"]):
            pieces = split_for_speech(p, max_chars)
            if pieces:
                last = j == len(c["paragraphs"]) - 1
                plan.append({"kind": "paragraph", "title": c["title"], "text": p, "pieces": pieces,
                             "pause": PAUSE_CHAPTER if last else PAUSE_PARAGRAPH})
    return plan


def split_for_speech(text: str, max_chars: int) -> list[str]:
    """Pieces of at most max_chars, cut at sentence ends (or, for a sentence
    too long, at commas and then spaces)."""
    text = text.strip()
    if len(text) <= max_chars:
        return [text] if text else []
    pieces, current = [], ""
    for sentence in _SENTENCE_END.split(text):
        for part in _fit(sentence, max_chars):
            if current and len(current) + 1 + len(part) > max_chars:
                pieces.append(current)
                current = part
            else:
                current = f"{current} {part}".strip()
    if current:
        pieces.append(current)
    return pieces


def _fit(sentence: str, max_chars: int) -> list[str]:
    if len(sentence) <= max_chars:
        return [sentence]
    parts, current = [], ""
    for word in re.split(r"(?<=[,;:])\s+|\s+", sentence):
        if current and len(current) + 1 + len(word) > max_chars:
            parts.append(current)
            current = word
        else:
            current = f"{current} {word}".strip()
    if current:
        parts.append(current)
    return parts


def _clock(seconds: float) -> str:
    m, s = divmod(round(seconds), 60)
    h, m = divmod(m, 60)
    return f"{h}:{m:02d}:{s:02d}" if h else f"{m}:{s:02d}"
