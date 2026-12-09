#!/usr/bin/env python3
"""Sends the demo's public-domain works (docs/exemplos/obras) to be narrated.

    python3 scripts/obras/carregar.py              # every work
    python3 scripts/obras/carregar.py --integra    # only those read in full: no language model needed
    python3 scripts/obras/carregar.py --resumos    # only the microbooks: needs OPENCODE_API_KEY

A work already in the catalog, by title, is not sent again. Prints each new
asset's ID; follow it with make jobs ID=<id>.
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
    a = p.parse_args()

    with urllib.request.urlopen(a.api.rstrip("/") + "/catalog", timeout=10) as resp:
        have = {t["title"].casefold() for t in json.load(resp).get("titles", [])}
    for work in json.loads((WORKS / "catalogo.json").read_text(encoding="utf-8")):
        if (a.integra and work["mode"] != "full") or (a.resumos and work["mode"] != "summary"):
            continue
        if work["title"].casefold() in have:
            print(f"{work['title']}: já está no catálogo")
            continue
        out = subprocess.run(
            [sys.executable, str(ROOT / "scripts" / "send_text.py"), str(WORKS / work["file"]),
             "--title", work["title"], "--author", work["author"], "--category", work["category"],
             "--format", FORMATS[work["mode"]], "--description", work["description"],
             "--mode", work["mode"], "--minutes", str(work["minutes"]), "--api", a.api],
            capture_output=True, text=True,
        )
        if out.returncode != 0:
            print(f"{work['title']}: {out.stderr.strip()}", file=sys.stderr)
            return 1
        kind = "resumo de 12 minutos" if work["mode"] == "summary" else "na íntegra"
        print(f"{work['title']} ({kind}): {out.stdout.strip()}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
