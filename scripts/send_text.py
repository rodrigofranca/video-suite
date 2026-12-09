#!/usr/bin/env python3
"""Send a text file, or a UOL article's address, to POST /texts to be narrated
(docs/adr/0045, 0047).

    python3 scripts/send_text.py livro.txt --title "O alienista" --author "Machado de Assis" \
        --category Literatura --mode full
    python3 scripts/send_text.py --url https://noticias.uol.com.br/...   # a 2-minute summary
    python3 scripts/send_text.py --url https://noticias.uol.com.br/... --mode full

Prints the new asset's ID; follow it in the dashboard or at GET /assets/{id}.
"""

import argparse
import json
import os
import sys
import urllib.error
import urllib.request


def main() -> int:
    p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    p.add_argument("file", nargs="?", help="a UTF-8 text file (markdown headings or 'Capítulo…' lines become chapters)")
    p.add_argument("--url", default="", help="an article's address, read in place of a file; the page fills title, author...")
    p.add_argument("--title", default="", help="required with a file; with --url, the page's by default")
    p.add_argument("--author", default="")
    p.add_argument("--category", default="")
    p.add_argument("--format", default="", help="microbook, audiobook, podcast, documentary or article")
    p.add_argument("--description", default="")
    p.add_argument("--cover-url", default="")
    p.add_argument("--mode", default="summary", choices=["summary", "full"])
    p.add_argument("--minutes", type=int, default=0, help="a summary's length, 1 to 30 (12 by default; 2 for an article)")
    p.add_argument("--language", default="pt")
    p.add_argument("--voice", default="", help="a voice's name or ID; empty for a voice of --gender, or the default")
    p.add_argument("--gender", default="",
                   help="feminina or masculina (female, male): a voice of that kind; empty for the default voice")
    p.add_argument("--provider", default="",
                   help="google, azure, elevenlabs, gemini, openai, edge or tone; empty for TTS_PROVIDER")
    p.add_argument("--api", default=os.environ.get("API_URL", "http://localhost:8080"))
    a = p.parse_args()
    if bool(a.file) == bool(a.url):
        p.error("give a file or --url, one of them")
    if a.file and not a.title:
        p.error("--title is required with a file")

    gender = {"feminina": "female", "masculina": "male", "f": "female", "m": "male"}.get(a.gender.lower(), a.gender.lower())

    text = ""
    if a.file:
        with open(a.file, encoding="utf-8") as f:
            text = f.read()
    body = {
        "text": text, "url": a.url, "title": a.title, "author": a.author, "category": a.category, "format": a.format,
        "description": a.description, "coverUrl": a.cover_url, "mode": a.mode, "minutes": a.minutes,
        "language": a.language, "voice": a.voice,
        "gender": gender, "provider": a.provider.lower(),
    }
    req = urllib.request.Request(
        a.api.rstrip("/") + "/texts", data=json.dumps(body).encode(), method="POST",
        headers={"Content-Type": "application/json"},
    )
    try:
        with urllib.request.urlopen(req, timeout=90) as resp:
            out = json.load(resp)
    except urllib.error.HTTPError as e:
        print(f"{e.code}: {e.read().decode(errors='replace')}", file=sys.stderr)
        return 1
    print(out["assetId"])
    return 0


if __name__ == "__main__":
    sys.exit(main())
