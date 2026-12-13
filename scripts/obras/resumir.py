#!/usr/bin/env python3
"""Writes the demo's spoken summaries (microbooks) ahead of time, into
docs/exemplos/obras/resumos/<slug>.md, with the AI worker's own prompts and
checks. make obras then sends each one to be read in full, as a microbook:
no language model is needed when the demo runs, and every summary can be
read and corrected before anyone hears it.

    uv run --project apps/ai-worker python scripts/obras/resumir.py            # every summary missing
    uv run --project apps/ai-worker python scripts/obras/resumir.py dom-casmurro --de-novo

The model: LLM_BASE_URL, LLM_API_KEY and LLM_MODEL (default: the gateway).
"""

from __future__ import annotations

import argparse
import json
import logging
import os
import sys
import threading
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

from ultramedia_ai import script as S
from ultramedia_ai.answers import ask
from ultramedia_ai.llm import ChatClient

ROOT = Path(__file__).resolve().parents[2]
WORKS = ROOT / "docs" / "exemplos" / "obras"
OUT = WORKS / "resumos"
MAX_INPUT = int(os.environ.get("LLM_MAX_INPUT_CHARS", 200_000))


class Ctx:
    """What ask() needs of a job."""

    def __init__(self, name: str):
        self.log = logging.getLogger(name)
        self.stop = threading.Event()
        self.cost = 0.0

    def check(self) -> None:
        pass

    def record_usage(self, c) -> None:
        self.cost += c.cost_usd or 0


def requests_for(work: dict, text: str) -> list:
    """The same requests SummaryWriter.plan makes for a book."""
    words = work["minutes"] * S.WORDS_PER_MINUTE
    author_clause = f" and its author, {work['author']},"
    title = work["title"]
    parts = S.split_parts(text, MAX_INPUT - len(S.PART_PROMPT) - len(title) * 3 - 1_000)
    if len(parts) == 1:
        prompt = S.USER_PROMPT.format(
            language="Brazilian Portuguese", minutes=work["minutes"], words=words, max_words=int(words * 1.25),
            chapters="5 to 8", author_clause=author_clause, title=title, text=text,
        )
        return [S.summary_request(prompt, words)]
    share = max(150, words // len(parts))
    out = []
    for i, part in enumerate(parts):
        position = "first" if i == 0 else "last" if i == len(parts) - 1 else "middle"
        prompt = S.PART_PROMPT.format(
            part=i + 1, parts=len(parts), title=title, language="Brazilian Portuguese", words=share,
            max_words=int(share * 1.25), chapters="1 to 2" if share < 600 else "2 to 3",
            position=S.PART_POSITION[position].format(author_clause=author_clause), text=part,
        )
        out.append(S.summary_request(prompt, share))
    return out


def summarize(client: ChatClient, work: dict) -> str:
    slug = Path(work["file"]).stem
    text = S.clean((WORKS / work["file"]).read_text(encoding="utf-8"))
    ctx = Ctx(slug)
    chapters = []
    reqs = requests_for(work, text)
    for req in reqs:
        messages = [{"role": "system", "content": S.SYSTEM_PROMPT}, {"role": "user", "content": req.prompt}]
        answer, _ = ask(client, ctx, messages, req.parse, req.max_tokens)
        chapters += answer
    md = "\n\n".join(f"## {c['title']}\n\n" + "\n\n".join(c["paragraphs"]) for c in chapters) + "\n"
    (OUT / f"{slug}.md").write_text(md, encoding="utf-8")
    n = S.count_words(chapters)
    return f"{slug}: {len(chapters)} capítulos, {n} palavras (~{round(n / S.WORDS_PER_MINUTE)} min), {len(reqs)} pedido(s), US$ {ctx.cost:.2f}"


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("obras", nargs="*", help="slugs (every summary by default)")
    ap.add_argument("--de-novo", action="store_true", help="write again the summaries that exist")
    args = ap.parse_args()
    logging.basicConfig(level=logging.WARNING, format="%(name)s: %(message)s")
    OUT.mkdir(exist_ok=True)
    client = ChatClient(
        os.environ.get("LLM_BASE_URL", "http://localhost:4000/v1"), os.environ.get("LLM_API_KEY", "sk-ultramedia-dev"),
        os.environ.get("LLM_MODEL", "ultramedia-text"), timeout=600,
    )
    catalog = json.loads((WORKS / "catalogo.json").read_text(encoding="utf-8"))
    todo = []
    for work in catalog:
        slug = Path(work["file"]).stem
        if work["mode"] != "summary" or (args.obras and slug not in args.obras):
            continue
        if (OUT / f"{slug}.md").exists() and not args.de_novo:
            print(f"{slug}: já existe")
        else:
            todo.append(work)
    with ThreadPoolExecutor(4) as pool:
        for line in pool.map(lambda w: summarize(client, w), todo):
            print(line, flush=True)
    for work in catalog:
        slug = Path(work["file"]).stem
        if work["mode"] == "summary" and (OUT / f"{slug}.md").exists():
            work["summary"] = f"resumos/{slug}.md"
    (WORKS / "catalogo.json").write_text(json.dumps(catalog, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return 0


if __name__ == "__main__":
    sys.exit(main())
