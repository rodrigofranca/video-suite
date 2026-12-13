#!/usr/bin/env python3
"""Exports the narrated catalog as static files for a front-end prototype (Figma Make, for one) with no API:
no API, no tunnel. Run it after make obras, with make demo up.

    python3 scripts/mock/exportar.py                       # every ready title
    python3 scripts/mock/exportar.py --titulos dom-casmurro,o-cortico --max-minutos 15

Writes, in mock/ (see docs/mock-figma-make.md):

    home.json               the featured title and the rails, as GET /home
    titulos/<slug>.json     each title, as GET /catalog/{id}, with the time of every word
    audios/<slug>.mp3       mono, 48 kbps; cut at --max-minutos
    capas/<slug>.svg        the typographic cover (3:4), in the curation colors

The words' times come from the transcription (Whisper), when it ran; the
text shown is always the script's. Only the Python standard library; the
audio is converted by the ffmpeg on this machine or, failing that, the one
in the worker container.
"""

from __future__ import annotations

import argparse
import json
import re
import shutil
import subprocess
import sys
import unicodedata
import urllib.request
from html import escape
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

# The cover tones: background, text, border (from the design).
TONES = {
    "amarelo": ("#ffcc00", "#121316", "#ffcc00"),
    "laranja": ("#ff8200", "#121316", "#ff8200"),
    "vermelho": ("#ff0023", "#121316", "#ff0023"),
    "papel": ("#f4f2ee", "#121316", "#f4f2ee"),
    "escuro": ("#16181d", "#f4f2ee", "#3a3d45"),
}

# The fields a card or a title page uses; the rest of the API's answer stays out.
CARD = ("id", "title", "author", "format", "label", "year", "genre", "category", "description", "durationSeconds",
        "cover", "audioUrl", "uol", "film", "sessionSeconds", "featured")


def slug(text: str) -> str:
    text = unicodedata.normalize("NFKD", text).encode("ascii", "ignore").decode()
    return re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")


def get(api: str, path: str):
    with urllib.request.urlopen(api.rstrip("/") + path, timeout=30) as resp:
        return json.load(resp)


def minutes(seconds: float) -> str:
    m = round(seconds / 60)
    return f"{m} min" if m < 60 else f"{m // 60} h {m % 60:02d}"


# ---- Covers ----


def cover_svg(lines: list[str], tone: str, label: str, length: str) -> str:
    bg, fg, border = TONES.get(tone, TONES["escuro"])
    w, h, pad = 600, 800, 48
    longest = max((len(x) for x in lines), default=1)
    size = min((w - 2 * pad) / (0.75 * max(longest, 3)), (h - 2 * pad - 150) / (0.96 * max(len(lines), 1)))
    size = round(min(size, 190))
    text = "".join(
        f'<tspan x="{pad}" dy="{size * (0.86 if i == 0 else 0.96):.0f}">{escape(line)}</tspan>' for i, line in enumerate(lines)
    )
    return f"""<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" role="img" aria-label="{escape(' '.join(lines))}">
<rect x="2" y="2" width="{w - 4}" height="{h - 4}" rx="30" fill="{bg}" stroke="{border}" stroke-width="4"/>
<text x="{pad}" y="{pad}" fill="{fg}" font-family="'UOL Text', Arial, Helvetica, sans-serif" font-weight="700" font-size="{size}" letter-spacing="{-0.02 * size:.1f}">{text}</text>
<text x="{pad}" y="{h - pad - 44}" fill="{fg}" font-family="'UOL Text', Arial, Helvetica, sans-serif" font-weight="700" font-size="40">{escape(label)}</text>
<text x="{pad}" y="{h - pad}" fill="{fg}" font-family="'UOL Mono', Menlo, Consolas, monospace" font-weight="700" font-size="40">{escape(length)}</text>
</svg>
"""


# ---- Times of the words ----


def timed(passages: list[dict], sentences: list[dict], words: list[dict]) -> list[dict]:
    """Each sentence with its words and their times. Inside a paragraph, whose
    start and end are exact (each is narrated on its own), the script's words
    take the times of the transcription's words in proportion; without a
    transcription, the paragraph's time is shared by the words' length."""
    out = []
    for p in passages:
        mine = [s for s in sentences if s["start"] >= p["start"] - 0.01 and s["end"] <= p["end"] + 0.01]
        if not mine:
            continue
        heard = [w for w in words if p["start"] <= (w["start"] + w["end"]) / 2 < p["end"]]
        tokens = [(i, t) for i, s in enumerate(mine) for t in s["text"].split()]
        times = []
        if heard:
            n, m = len(tokens), len(heard)
            for k in range(n):
                a = heard[min(m - 1, k * m // n)]
                b = heard[min(m - 1, max(k * m // n, (k + 1) * m // n - 1))]
                times.append([a["start"], b["end"]])
        else:
            total = sum(len(t) + 1 for _, t in tokens)
            at = p["start"]
            for _, t in tokens:
                d = (p["end"] - p["start"]) * (len(t) + 1) / total
                times.append([at, at + d])
                at += d
        for k in range(len(times)):  # in order, without gaps or overlaps
            times[k][0] = max(times[k][0], times[k - 1][1] if k else p["start"])
            times[k][1] = max(times[k][1], times[k][0])
        for k in range(len(times) - 1):
            times[k][1] = times[k + 1][0]
        times[-1][1] = max(times[-1][1], p["end"])
        for i, s in enumerate(mine):
            ws = [{"text": t, "start": round(times[k][0], 2), "end": round(times[k][1], 2)} for k, (j, t) in enumerate(tokens) if j == i]
            if not ws:
                continue
            out.append({"start": ws[0]["start"], "end": ws[-1]["end"], "text": s["text"], "chapter": s["chapter"], "words": ws})
    for a, b in zip(out, out[1:]):
        a["end"] = b["start"]
    return out


# ---- Audio ----


def ffmpeg_cmd() -> list[str] | None:
    if shutil.which("ffmpeg"):
        return ["ffmpeg"]
    probe = subprocess.run(["docker", "compose", "exec", "-T", "worker", "ffmpeg", "-version"], capture_output=True, cwd=ROOT)
    return ["docker", "compose", "exec", "-T", "worker", "ffmpeg"] if probe.returncode == 0 else None


def export_audio(ff: list[str], url: str, path: Path, cut: float | None) -> None:
    if ff[0] == "docker":  # inside the container, the storage is not at localhost
        src = re.sub(r"^http://(localhost|127\.0\.0\.1):9000", "http://storage:9000", url)
        src = re.sub(r"^https?://[^/]+/files/", "http://storage:9000/", src)
        tmp = None
    else:  # download first: ffmpeg would follow the machine's proxy settings
        tmp = path.with_suffix(".src")
        with urllib.request.urlopen(url, timeout=120) as resp, open(tmp, "wb") as f:
            shutil.copyfileobj(resp, f)
        src = str(tmp)
    args = ff + ["-hide_banner", "-loglevel", "error", "-y", "-i", src]
    if cut:
        args += ["-t", f"{cut:.2f}"]
    args += ["-vn", "-ac", "1", "-c:a", "libmp3lame", "-b:a", "48k", "-f", "mp3", "pipe:1"]
    try:
        with open(path, "wb") as f:
            r = subprocess.run(args, stdout=f, stderr=subprocess.PIPE, cwd=ROOT)
    finally:
        if tmp:
            tmp.unlink(missing_ok=True)
    err = r.stderr.decode(errors="replace").strip()
    # ffmpeg can end with 0 after a broken download: check what came out.
    if r.returncode != 0 or path.stat().st_size < 4_000 or "rror" in err:
        raise RuntimeError("o áudio não converteu: " + (err[-300:] or f"{path.stat().st_size} bytes"))


# ---- A title ----


def export_title(api: str, item: dict, out: Path, max_seconds: float, ff: list[str] | None) -> dict:
    s = slug(item["title"])
    d = get(api, f"/catalog/{item['id']}")
    try:
        words = get(api, f"/assets/{item['id']}/transcript").get("words") or []
    except Exception:  # noqa: BLE001 — no transcription yet
        words = []
    sentences = timed(d.get("passages") or [], d.get("sentences") or [], words)
    chapters = d.get("chapters") or []

    full = d.get("durationSeconds") or 0
    cut = None
    if max_seconds and full > max_seconds * 1.1:
        # At the end of the last sentence before the limit.
        ends = [x["end"] for x in sentences if x["end"] <= max_seconds]
        cut = ends[-1] + 0.6 if ends else max_seconds
        sentences = [x for x in sentences if x["end"] <= cut]
        chapters = [dict(c, end=min(c.get("end") or cut, cut)) for c in chapters if c["start"] < cut]

    t = {k: d.get(k) for k in CARD}
    t["id"] = s
    t["durationSeconds"] = round(cut or full, 1)
    if cut:
        t["fullDurationSeconds"] = round(full, 1)
    film = t.get("film") or None
    if film:
        t["sessionSeconds"] = round(t["durationSeconds"] + (film.get("durationSeconds") or 0), 1) if film.get("durationSeconds") else None
        film.pop("playUrl", None)
    cover = d.get("cover") or {"lines": [item["title"].upper()], "tone": "escuro"}
    t["cover"] = {**cover, "image": f"capas/{s}.svg"}
    t["audioUrl"] = f"audios/{s}.mp3"
    t["narrator"] = d.get("narrator") or ""
    t["chapters"] = chapters
    t["sentences"] = sentences

    (out / "capas" / f"{s}.svg").write_text(
        cover_svg(cover["lines"], cover.get("tone", "escuro"), d.get("label") or "", minutes(t["durationSeconds"])), encoding="utf-8")
    if ff:
        export_audio(ff, d["audioUrl"], out / "audios" / f"{s}.mp3", cut)
    (out / "titulos" / f"{s}.json").write_text(json.dumps(t, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    return t


def covers_only(out: Path) -> int:
    """The covers of every demo work, from docs/exemplos/obras/catalogo.json."""
    works = ROOT / "docs" / "exemplos" / "obras"
    (out / "capas").mkdir(parents=True, exist_ok=True)
    for w in json.loads((works / "catalogo.json").read_text(encoding="utf-8")):
        e = w.get("extras") or {}
        if w["mode"] == "summary":
            label, seconds = "resumo", w.get("minutes", 12) * 60
        else:
            label = "conto" if e.get("genre") == "conto" else "audiolivro"
            seconds = len((works / w["file"]).read_text(encoding="utf-8").split()) / 150 * 60  # a narrator's pace
        s = slug(w["title"])
        lines = e.get("coverLines") or [w["title"].upper()]
        (out / "capas" / f"{s}.svg").write_text(cover_svg(lines, e.get("coverTone", "escuro"), label, minutes(seconds)), encoding="utf-8")
        print(f"  capa   {s}.svg")
    return 0


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--api", default="http://localhost:8080")
    ap.add_argument("--saida", default=str(ROOT / "mock"))
    ap.add_argument("--titulos", default="", help="slugs or titles, comma-separated (every ready title by default)")
    ap.add_argument("--max-minutos", type=float, default=15, help="cut longer audio here, at a sentence's end (0: never)")
    ap.add_argument("--sem-audio", action="store_true", help="only the JSON and the covers")
    ap.add_argument("--so-capas", action="store_true", help="only the covers of the demo works, from catalogo.json: no API needed")
    a = ap.parse_args()
    if a.so_capas:
        return covers_only(Path(a.saida))

    out = Path(a.saida)
    for sub in ("titulos", "audios", "capas"):
        (out / sub).mkdir(parents=True, exist_ok=True)
    try:
        catalog = get(a.api, "/catalog")["titles"]
        home = get(a.api, "/home")
    except Exception as e:  # noqa: BLE001
        print(f"A API não respondeu em {a.api} ({e}). Rode make demo e make obras antes.", file=sys.stderr)
        return 1
    wanted = {slug(x) for x in a.titulos.split(",") if x.strip()}
    items = [it for it in catalog if not wanted or slug(it["title"]) in wanted]
    if not items:
        print("Nenhum título pronto no catálogo" + (f" com {a.titulos}" if wanted else "") + ".", file=sys.stderr)
        return 1
    ff = None if a.sem_audio else ffmpeg_cmd()
    if not a.sem_audio and not ff:
        print("Sem ffmpeg: nem nesta máquina nem no contêiner worker (rode make demo). Siga com --sem-audio.", file=sys.stderr)
        return 1

    done: dict[str, dict] = {}
    for it in items:
        try:
            t = export_title(a.api, it, out, a.max_minutos * 60, ff)
        except Exception as e:  # noqa: BLE001
            print(f"  falha  {it['title']}: {e}", file=sys.stderr)
            continue
        done[it["id"]] = t
        clipped = f" (cortado em {minutes(t['durationSeconds'])} de {minutes(t['fullDurationSeconds'])})" if t.get("fullDurationSeconds") else ""
        words = sum(len(x["words"]) for x in t["sentences"])
        print(f"  ok     {t['id']}: {len(t['sentences'])} frases, {words} palavras{clipped}")

    def card(x: dict) -> dict | None:
        t = done.get(x["id"])
        return {k: t.get(k) for k in CARD} if t else None

    rails = []
    for r in home.get("rails", []):
        cards = [c for c in (card(x) for x in r["items"]) if c]
        if cards and r["id"] != "continuar":
            rails.append({"id": r["id"], "title": r["title"], "subtitle": r.get("subtitle", ""), "items": cards})
    featured = card(home["featured"]) if home.get("featured") else None
    if not featured and done:
        featured = next(({k: t.get(k) for k in CARD} for t in done.values() if t.get("film")), None)
    (out / "home.json").write_text(json.dumps({"featured": featured, "rails": rails}, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")

    size = sum(f.stat().st_size for f in out.rglob("*") if f.is_file())
    print(f"\n{len(done)} títulos em {out} ({size / 1e6:.1f} MB). Como usar num protótipo: docs/mock-figma-make.md")
    return 0 if done else 1


if __name__ == "__main__":
    sys.exit(main())
