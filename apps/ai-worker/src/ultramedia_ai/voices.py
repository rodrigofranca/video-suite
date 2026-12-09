"""Hear the text-to-speech providers side by side (docs/adr/0048).

Reads one short text with a female and a male voice of every provider that
has its settings (or of the ones named), and writes a WAV file for each, plus
an index.html with a player for each one, to listen to and compare:

    python -m ultramedia_ai.voices --out vozes
    python -m ultramedia_ai.voices --providers edge,elevenlabs --genders male --text "Olá!"

`make vozes` runs it in the AI worker's container, with the TTS_* settings
of .env. Nothing is stored in the database or in S3: it only spends the
providers' characters (about 300 for each voice with the sample text).
"""

from __future__ import annotations

import argparse
import html
import os
import sys
import time
import wave

from . import contracts, tts
from .config import tts_settings
from .narrate import split_for_speech

# Original text, written for this test: a greeting, a time, a date, numbers,
# a question and two names, which are where voices differ most.
SAMPLE = (
    "Olá! Este é um teste de narração do UOL Ouvir. "
    "A reunião começou às 9h30 de terça-feira, 12 de março, com 25 pessoas na sala, "
    "e terminou duas horas depois. "
    "Será que esta voz lê números, datas e perguntas com naturalidade? "
    "Em Dom Casmurro, Machado de Assis conta a história de Bentinho e Capitu."
)

GENDER_WORDS = {"female": "feminina", "male": "masculina"}


def main(argv: list[str] | None = None, env: dict[str, str] | None = None) -> int:
    env = dict(os.environ if env is None else env)
    parser = argparse.ArgumentParser(prog="python -m ultramedia_ai.voices", description=__doc__.split("\n\n")[0])
    parser.add_argument("--providers", default="",
                        help="comma-separated: " + ", ".join(contracts.TTS_PROVIDERS) + " (default: all that are ready)")
    parser.add_argument("--genders", default="female,male", help="female, male or both (default)")
    parser.add_argument("--text", default="", help="the text to read (default: a sample in Portuguese)")
    parser.add_argument("--file", default="", help="a text file to read instead")
    parser.add_argument("--language", default="pt", help="ISO 639-1 code of the text (default pt)")
    parser.add_argument("--out", default="vozes", help="folder for the files (default ./vozes)")
    args = parser.parse_args(argv)

    text = args.text.strip()
    if args.file:
        with open(args.file, encoding="utf-8") as f:
            text = f.read().strip()
    text = text or SAMPLE
    genders = [g.strip() for g in args.genders.split(",") if g.strip()]
    for g in genders:
        if g not in contracts.NARRATION_GENDERS:
            parser.error(f"unknown gender {g!r}: use {', '.join(contracts.NARRATION_GENDERS)}")

    default = (env.get("TTS_PROVIDER") or "").strip().lower()
    timeout = float(env.get("TTS_TIMEOUT_SECONDS") or 120)
    voices = tts.Voices(default, tts_settings(env, default), timeout=timeout)
    names = [n.strip().lower() for n in args.providers.split(",") if n.strip()]
    if not names:
        names = [n for n in voices.ready() if n != "tone"]
        if not names:
            print("no text-to-speech provider is ready: set TTS_PROVIDER or a TTS_<PROVIDER>_API_KEY", file=sys.stderr)
            return 1

    os.makedirs(args.out, exist_ok=True)
    results = []
    for name in names:
        for gender in genders:
            results.append(_try(voices, name, gender, text, args.language, args.out))
            r = results[-1]
            if r["error"]:
                print(f"{name:<11} {gender:<7} ERROR {r['error']}", flush=True)
            else:
                print(f"{name:<11} {gender:<7} {r['voice']:<34} {r['audio']:6.1f} s of audio in {r['took']:5.1f} s"
                      f" -> {r['file']}", flush=True)

    _index(os.path.join(args.out, "index.html"), text, results)
    print(f"\n{sum(1 for r in results if not r['error'])} of {len(results)} voices written; "
          f"open {os.path.join(args.out, 'index.html')} to listen to them side by side")
    return 0 if any(not r["error"] for r in results) else 1


def _try(voices: tts.Voices, name: str, gender: str, text: str, language: str, out: str) -> dict:
    result = {"provider": name, "gender": gender, "voice": "", "audio": 0.0, "took": 0.0,
              "characters": len(text), "file": "", "error": ""}
    started = time.monotonic()
    try:
        provider = voices.get(name)
        provider.check()
        voice = provider.voice_for(language, "", gender)
        result["voice"] = voice
        speeches = [provider.speak(piece, voice=voice, language=language)
                    for piece in split_for_speech(text, provider.max_chars)]
    except tts.TTSError as e:
        result["error"] = str(e)
        return result
    result["took"] = time.monotonic() - started
    rate = speeches[0].rate
    filename = f"{name}-{GENDER_WORDS.get(gender, gender)}.wav"
    with wave.open(os.path.join(out, filename), "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(rate)
        for s in speeches:
            w.writeframes(s.pcm if s.rate == rate else b"")
    result["file"] = filename
    result["audio"] = sum(s.seconds for s in speeches if s.rate == rate)
    return result


def _index(path: str, text: str, results: list[dict]) -> None:
    rows = []
    for r in results:
        if r["error"]:
            player = f"<span class=erro>{html.escape(r['error'])}</span>"
        else:
            player = f"<audio controls preload=none src='{html.escape(r['file'])}'></audio>"
        rows.append(
            f"<tr><td>{html.escape(r['provider'])}</td><td>{GENDER_WORDS.get(r['gender'], r['gender'])}</td>"
            f"<td><code>{html.escape(r['voice'])}</code></td><td>{player}</td>"
            f"<td>{r['took']:.1f} s</td></tr>"
        )
    page = (
        "<!doctype html><html lang=pt-BR><meta charset=utf-8><title>Comparar vozes</title>"
        "<style>body{font-family:system-ui,Arial,sans-serif;margin:2rem;max-width:60rem}"
        "td,th{padding:.4rem .8rem;text-align:left;border-bottom:1px solid #ddd}"
        ".erro{color:#b00020}blockquote{color:#444}</style>"
        "<h1>Comparar vozes</h1>"
        f"<blockquote>{html.escape(text)}</blockquote>"
        "<table><tr><th>Serviço</th><th>Voz</th><th>Nome</th><th>Ouvir</th><th>Tempo para gerar</th></tr>"
        + "".join(rows) + "</table></html>"
    )
    with open(path, "w", encoding="utf-8") as f:
        f.write(page)


if __name__ == "__main__":
    sys.exit(main())
