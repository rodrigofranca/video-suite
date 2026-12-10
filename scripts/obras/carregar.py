#!/usr/bin/env python3
"""Sends the demo's public-domain works (docs/exemplos/obras) to be narrated.

    python3 scripts/obras/carregar.py              # every work
    python3 scripts/obras/carregar.py --integra    # only those read in full: no language model needed
    python3 scripts/obras/carregar.py --resumos    # only the microbooks
    python3 scripts/obras/carregar.py --ao-vivo    # the microbooks written now by the model (OPENCODE_API_KEY)

The microbooks' summaries are written ahead of time (scripts/obras/resumir.py,
docs/exemplos/obras/resumos) and read in full: no language model is needed.

A work already in the catalog, by title, is not sent again, but its UOL Play
curation ("extras": year, cover, UOL link, film) is sent again every time.
With --filme <asset id>, every film plays that video (the demo's placeholder).
Prints each new asset's ID; follow it with make jobs ID=<id>.
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
WORKS = ROOT / "docs" / "exemplos" / "obras"
FORMATS = {"summary": "microbook", "full": "audiobook"}


def main() -> int:
    p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    only = p.add_mutually_exclusive_group()
    only.add_argument("--integra", action="store_true", help="only the works read in full")
    only.add_argument("--resumos", action="store_true", help="only the spoken summaries (microbooks)")
    p.add_argument("--api", default=os.environ.get("API_URL", "http://localhost:8080"))
    p.add_argument("--filme", default=os.environ.get("FILME", ""), help="asset id of a video every film plays")
    p.add_argument("--ao-vivo", action="store_true", help="have the model write the summaries now, not the ones in resumos/")
    p.add_argument("--obras", default=os.environ.get("OBRAS", ""), help="only these works, by file name, comma-separated (dom-casmurro,o-cortico)")
    p.add_argument("--extras", dest="so_extras", action="store_true", help="only send the curation, narrate nothing")
    a = p.parse_args()

    with urllib.request.urlopen(a.api.rstrip("/") + "/catalog", timeout=10) as resp:
        have = {t["title"].casefold(): t["id"] for t in json.load(resp).get("titles", [])}
    for work in json.loads((WORKS / "catalogo.json").read_text(encoding="utf-8")):
        if (a.integra and work["mode"] != "full") or (a.resumos and work["mode"] != "summary"):
            continue
        if a.obras and Path(work["file"]).stem not in {x.strip() for x in a.obras.split(",")}:
            continue
        if work["title"].casefold() in have:
            put_extras(a, have[work["title"].casefold()], work)
            print(f"{work['title']}: já está no catálogo (curadoria atualizada)")
            continue
        if a.so_extras:
            print(f"{work['title']}: ainda não está no catálogo")
            continue
        source, mode = work["file"], work["mode"]
        if work.get("summary") and not a.ao_vivo:
            source, mode = work["summary"], "full"  # the summary written ahead, read as it is
        out = subprocess.run(
            [sys.executable, str(ROOT / "scripts" / "send_text.py"), str(WORKS / source),
             "--title", work["title"], "--author", work["author"], "--category", work["category"],
             "--format", FORMATS[work["mode"]], "--description", work["description"],
             "--mode", mode, "--minutes", str(work["minutes"] or 12), "--api", a.api],
            capture_output=True, text=True,
        )
        if out.returncode != 0:
            print(f"{work['title']}: {out.stderr.strip()}", file=sys.stderr)
            return 1
        put_extras(a, out.stdout.strip(), work)
        kind = "resumo de 12 minutos" if work["mode"] == "summary" else "na íntegra"
        print(f"{work['title']} ({kind}): {out.stdout.strip()}")
    return 0


def put_extras(a: argparse.Namespace, asset_id: str, work: dict) -> None:
    extras = json.loads(json.dumps(work.get("extras", {})))
    film = extras.get("links", {}).get("film")
    if film and a.filme:
        film["playAssetId"] = a.filme
    req = urllib.request.Request(
        f"{a.api.rstrip('/')}/assets/{asset_id}/extras", method="PUT",
        data=json.dumps(extras).encode(), headers={"Content-Type": "application/json"},
    )
    with urllib.request.urlopen(req, timeout=10):
        pass


if __name__ == "__main__":
    sys.exit(main())
